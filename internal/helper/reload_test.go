package helper_test

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"warehouse-barcode-helper/internal/helper"
	"warehouse-barcode-helper/internal/printer"
)

const otherApp = "https://test.example.com"

// logged holds everything logged by the tests in this package. Each test finds
// its own lines by the path of its settings file.
var logged = func() *logBuffer {
	b := &logBuffer{}
	log.SetOutput(b)
	return b
}()

type logBuffer struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(p)
}

// errorsFor returns the logged settings errors about one file.
func (b *logBuffer) errorsFor(path string) []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var found []string
	for line := range strings.Lines(b.text.String()) {
		if strings.Contains(line, path) && strings.Contains(line, "Settings error") {
			found = append(found, line)
		}
	}
	return found
}

func settingsText(address string, port int, extra string) string {
	return fmt.Sprintf("allowed_addresses:\n  - %s\nport: %d\n%s", address, port, extra)
}

func localURL(port int) string { return fmt.Sprintf("http://127.0.0.1:%d", port) }

// save writes to the settings file directly.
func save(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// replace swaps in a new settings file, as many editors do when saving.
func replace(t *testing.T, path, content string) {
	t.Helper()
	save(t, path+".new", content)
	if err := os.Rename(path+".new", path); err != nil {
		t.Fatal(err)
	}
}

func waitUntil(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("gave up waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// served reports whether the Helper answers requests from a web address. It is
// false too when nothing listens.
func served(t *testing.T, url, address string) bool {
	t.Helper()
	req, err := http.NewRequest("GET", url+"/v1/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", address)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == http.StatusOK
}

func TestSavedAddressesAndPrinterApplyWithoutRestart(t *testing.T) {
	t.Parallel()
	for name, write := range map[string]func(*testing.T, string, string){"written directly": save, "file replaced": replace} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			second := printer.Printer{Name: "Zebra ZD220", Path: "lp2", ZPL: true}
			fake := &fakePrinter{connected: []printer.Printer{kassen, second}}
			port := freePort(t)
			path := writeSettings(t, settingsText(webApp, port, "printer: KASSEN E4602\n"))
			run(t, path, fake)

			write(t, path, settingsText(otherApp, port, "printer: Zebra ZD220\n"))

			waitUntil(t, "the new address", func() bool { return served(t, localURL(port), otherApp) })
			if served(t, localURL(port), webApp) {
				t.Error("the removed address is still served")
			}
			r := request(t, "POST", localURL(port)+"/v1/print", printBody(t, "zpl", "^XA^XZ"), func(r *http.Request) {
				r.Header.Set("Origin", otherApp)
			})
			if r.status != http.StatusOK || r.body != `{"printer":"Zebra ZD220"}` {
				t.Errorf("got %d %s", r.status, r.body)
			}
		})
	}
}

// waitForError waits for a settings error that mentions all the given texts.
func waitForError(t *testing.T, h *helper.Helper, mentions ...string) {
	t.Helper()
	waitUntil(t, fmt.Sprintf("a settings error mentioning %q", mentions), func() bool {
		err := h.SettingsError()
		if err == nil {
			return false
		}
		for _, text := range mentions {
			if !strings.Contains(err.Error(), text) {
				return false
			}
		}
		return true
	})
}

func TestMistakeLeavesThePreviousSettingsActive(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		settings string
		mentions []string
	}{
		"not YAML":                     {"port: 80\nprinter: 'KASSEN\n", []string{"line"}},
		"misspelled setting":           {"allowed_adresses: []\n", []string{"line 1", "allowed_adresses"}},
		"port that isn't a number":     {"printer: KASSEN E4602\nport: abc\n", []string{"line 2", "port", "abc"}},
		"port out of range":            {"\n\nport: 70000\n", []string{"line 3", "70000"}},
		"address with a path":          {"allowed_addresses:\n  - https://a.example\n  - https://labels.example.com/app\n", []string{"line 3", "https://labels.example.com/app"}},
		"address without a scheme":     {"allowed_addresses: [labels.example.com]\n", []string{"line 1", "labels.example.com"}},
		"address with a wildcard":      {"allowed_addresses: ['https://*.example.com']\n", []string{"line 1", "*.example.com"}},
		"address left blank":           {"allowed_addresses:\n  -\n", []string{"line 2"}},
		"address that isn't in a list": {"allowed_addresses: https://labels.example.com\n", []string{"line 1", "list"}},
		"empty file":                   {"", []string{"empty"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			port := freePort(t)
			path := writeSettings(t, settingsText(webApp, port, ""))
			h := run(t, path, &fakePrinter{})

			save(t, path, tt.settings)

			waitForError(t, h, append(tt.mentions, path)...)
			if !served(t, localURL(port), webApp) {
				t.Error("the previous settings are no longer active")
			}
			if lines := logged.errorsFor(path); len(lines) != 1 || !strings.Contains(lines[0], h.SettingsError().Error()) {
				t.Errorf("logged %q, want one line with the error", lines)
			}

			save(t, path, settingsText(otherApp, port, ""))

			waitUntil(t, "the corrected settings", func() bool { return served(t, localURL(port), otherApp) })
			if err := h.SettingsError(); err != nil {
				t.Errorf("after the correction the error is still %v", err)
			}
		})
	}
}

func TestSameMistakeIsLoggedOnce(t *testing.T) {
	t.Parallel()
	path := writeSettings(t, settingsText(webApp, freePort(t), ""))
	h := run(t, path, &fakePrinter{})

	save(t, path, "port: first\n")
	waitForError(t, h, "first")
	save(t, path, "port: first\n# the same mistake, saved again\n")
	time.Sleep(time.Second) // long enough to be noticed
	save(t, path, "port: second\n")
	waitForError(t, h, "second")

	if lines := logged.errorsFor(path); len(lines) != 2 {
		t.Errorf("logged %q, want each mistake once", lines)
	}
}

func TestHalfFinishedSavesAreIgnored(t *testing.T) {
	t.Parallel()
	port := freePort(t)
	path := writeSettings(t, settingsText(webApp, port, ""))
	h := run(t, path, &fakePrinter{})

	// Keep saving for long enough that the Helper is sure to look at unfinished
	// files. Each one differs, as in real saves.
	for i := range 40 {
		pause := 40 * time.Millisecond
		switch {
		case i == 0:
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			pause = 100 * time.Millisecond
		case i == 1:
			save(t, path, "")
			pause = 100 * time.Millisecond
		case i%2 == 0:
			save(t, path, fmt.Sprintf("# save %d\nallowed_addr", i)) // invalid
		default:
			save(t, path, fmt.Sprintf("# save %d\nport: %d\n", i, port)) // valid, but lists no address
		}
		time.Sleep(pause)
		if !served(t, localURL(port), webApp) {
			t.Fatalf("save %d: the address was refused during a save", i)
		}
		save(t, path, settingsText(webApp, port, fmt.Sprintf("# save %d\n", i)))
		time.Sleep(10 * time.Millisecond)
	}
	save(t, path, settingsText(otherApp, port, ""))

	waitUntil(t, "the last save", func() bool { return served(t, localURL(port), otherApp) })
	if lines := logged.errorsFor(path); len(lines) != 0 || h.SettingsError() != nil {
		t.Errorf("logged %q for files that were completed at once", lines)
	}
}

func TestDeletedFileLeavesThePreviousSettingsActive(t *testing.T) {
	t.Parallel()
	port := freePort(t)
	path := writeSettings(t, settingsText(webApp, port, ""))
	h := run(t, path, &fakePrinter{})

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	waitForError(t, h, path, "missing")
	if !served(t, localURL(port), webApp) {
		t.Error("the previous settings are no longer active")
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("the deleted file was created again")
	}
}

// heldPrinter holds the first job until the test releases it.
type heldPrinter struct {
	*fakePrinter
	taken         atomic.Bool
	held, release chan struct{}
}

func (p *heldPrinter) Find() ([]printer.Printer, error) {
	if p.taken.CompareAndSwap(false, true) {
		close(p.held)
		<-p.release
	}
	return p.fakePrinter.Find()
}

func TestNewPortTakesOverWhileAJobFinishesOnTheOldOne(t *testing.T) {
	t.Parallel()
	second := printer.Printer{Name: "Zebra ZD220", Path: "lp2", ZPL: true}
	conn := &heldPrinter{
		fakePrinter: &fakePrinter{connected: []printer.Printer{kassen, second}},
		held:        make(chan struct{}),
		release:     make(chan struct{}),
	}
	oldPort, newPort := freePort(t), freePort(t)
	path := writeSettings(t, settingsText(webApp, oldPort, "printer: KASSEN E4602\n"))
	h := run(t, path, conn)
	release := sync.OnceFunc(func() { close(conn.release) })
	t.Cleanup(release) // lets the Helper stop if the test fails early

	req, err := http.NewRequest("POST", localURL(oldPort)+"/v1/print", strings.NewReader(printBody(t, "zpl", "^XA^XZ")))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", webApp)
	job := make(chan string, 1)
	go func() {
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			job <- err.Error()
			return
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		job <- fmt.Sprint(res.StatusCode, " ", string(body), " ", err)
	}()
	<-conn.held

	save(t, path, settingsText(otherApp, newPort, "printer: Zebra ZD220\n"))

	waitUntil(t, "the new port", func() bool { return served(t, localURL(newPort), otherApp) })
	if want := fmt.Sprintf("127.0.0.1:%d", newPort); h.Addr() != want {
		t.Errorf("Addr is %s, want %s", h.Addr(), want)
	}
	waitUntil(t, "the old port to close", func() bool {
		c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", oldPort))
		if err == nil {
			c.Close()
		}
		return err != nil
	})
	release()
	if got, want := <-job, `200 {"printer":"KASSEN E4602"} <nil>`; got != want {
		t.Errorf("the job in progress got %s, want %s", got, want)
	}
}

func TestPortInUseKeepsTheOldPortWorking(t *testing.T) {
	t.Parallel()
	other, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	taken := other.Addr().(*net.TCPAddr).Port
	port := freePort(t)
	path := writeSettings(t, settingsText(webApp, port, ""))
	h := run(t, path, &fakePrinter{})

	save(t, path, settingsText(otherApp, taken, ""))

	waitForError(t, h, path, fmt.Sprint(taken), fmt.Sprint(port))
	if !served(t, localURL(port), otherApp) || served(t, localURL(port), webApp) {
		t.Error("the new addresses don't apply on the old port")
	}

	other.Close()
	waitUntil(t, "the port to be used once it is free", func() bool { return served(t, localURL(taken), otherApp) })
	if err := h.SettingsError(); err != nil {
		t.Errorf("the error is still %v", err)
	}
	if lines := logged.errorsFor(path); len(lines) != 1 {
		t.Errorf("logged %q, want one error", lines)
	}
}

// useFreeDefaultPort is only for tests that don't run in parallel.
func useFreeDefaultPort(t *testing.T) int {
	t.Helper()
	port := freePort(t)
	previous := helper.SetDefaultPort(port)
	t.Cleanup(func() { helper.SetDefaultPort(previous) })
	return port
}

func TestInvalidFileAtStartupRefusesRequestsUntilFixed(t *testing.T) {
	defaultPort, port := useFreeDefaultPort(t), freePort(t)
	fake := &fakePrinter{connected: []printer.Printer{kassen}}
	path := writeSettings(t, settingsText(webApp, port, "prnter: KASSEN E4602\n"))
	h := run(t, path, fake)

	waitForError(t, h, path, "line 4", "prnter")
	for _, req := range []struct{ method, path string }{{"POST", "/v1/print"}, {"GET", "/v1/status"}, {"OPTIONS", "/v1/print"}} {
		r := request(t, req.method, localURL(defaultPort)+req.path, printBody(t, "zpl", "^XA^XZ"), nil)
		wantFailure(t, r, http.StatusForbidden, "address_not_allowed", false)
		if !strings.Contains(r.body, "settings file") {
			t.Errorf("the message doesn't mention the settings file: %s", r.body)
		}
		if got := r.header.Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("reply lets %q read it", got)
		}
	}
	if fake.got() != "" {
		t.Errorf("printer received %q", fake.got())
	}

	save(t, path, settingsText(webApp, port, "printer: KASSEN E4602\n"))

	waitUntil(t, "the fixed settings", func() bool { return served(t, localURL(port), webApp) })
	r := request(t, "POST", localURL(port)+"/v1/print", printBody(t, "zpl", "^XA^XZ"), nil)
	if r.status != http.StatusOK || fake.got() != "^XA^XZ" {
		t.Errorf("got %d %s, printer received %q", r.status, r.body, fake.got())
	}
	if err := h.SettingsError(); err != nil {
		t.Errorf("the error is still %v", err)
	}
}

func TestMissingFileIsCreated(t *testing.T) {
	port := useFreeDefaultPort(t)
	path := filepath.Join(t.TempDir(), "config", "warehouse-barcode-helper", "settings.yaml")
	h := run(t, path, &fakePrinter{})

	if err := h.SettingsError(); err != nil {
		t.Error(err)
	}
	wantFailure(t, request(t, "GET", localURL(port)+"/v1/status", "", nil), http.StatusForbidden, "address_not_allowed", false)
	if files, err := os.ReadDir(filepath.Dir(path)); err != nil || len(files) != 1 {
		t.Errorf("the folder holds %v (%v), want only the settings file", files, err)
	}
	if runtime.GOOS != "windows" {
		for name, want := range map[string]os.FileMode{path: 0o600, filepath.Dir(path): 0o700 | os.ModeDir} {
			if info, err := os.Stat(name); err != nil || info.Mode() != want {
				t.Errorf("%s: got %v (%v), want %v", name, info.Mode(), err, want)
			}
		}
	}

	// Uncommenting the example address is all it takes to allow one.
	created, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(created), "#  - "+webApp, "  - "+webApp, 1)
	save(t, path, edited)
	waitUntil(t, "the edited file", func() bool { return served(t, localURL(port), webApp) })
}

func TestExistingFileIsNotOverwritten(t *testing.T) {
	useFreeDefaultPort(t)
	for name, content := range map[string]string{"valid": settingsText(webApp, freePort(t), "# mine\n"), "invalid": "mine", "empty": ""} {
		t.Run(name, func(t *testing.T) {
			path := writeSettings(t, content)
			run(t, path, &fakePrinter{})
			if got, err := os.ReadFile(path); err != nil || string(got) != content {
				t.Errorf("the file now holds %q (%v), want %q", got, err, content)
			}
		})
	}
}

func TestPortInUseAtStartupIsAnError(t *testing.T) {
	other, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	taken := other.Addr().(*net.TCPAddr).Port

	_, err = helper.New(writeSettings(t, settingsText(webApp, taken, "")), &fakePrinter{})

	if err == nil || !strings.Contains(err.Error(), fmt.Sprint(taken)) {
		t.Errorf("got error %v, want one mentioning port %d", err, taken)
	}
}
