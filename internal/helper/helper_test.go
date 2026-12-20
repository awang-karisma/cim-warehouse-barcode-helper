package helper_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"warehouse-barcode-helper/internal/helper"
	"warehouse-barcode-helper/internal/printer"
)

const webApp = "https://labels.example.com"

var kassen = printer.Printer{Name: "KASSEN E4602", Path: "lp0", ZPL: true}

// fakePrinter stands in for the USB connection and records what it receives.
type fakePrinter struct {
	mu        sync.Mutex
	connected []printer.Printer
	openErr   error
	failAfter int               // bytes accepted before a write fails; 0 means never
	received  map[string][]byte // without status requests

	asked    int      // status requests received
	replies  []string // what a status request makes it send, piece by piece; nil means ready
	unread   []string // pieces sent and not read yet
	readErr  error    // given instead of a timeout when nothing is unread
	askErr   error    // given when a status request is written
	stuck    bool     // a status request is never accepted
	babbling bool     // always has more to read
}

func (f *fakePrinter) Find() ([]printer.Printer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.connected, nil
}

func (f *fakePrinter) connect(printers ...printer.Printer) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.connected = printers
}

func (f *fakePrinter) Open(p printer.Printer) (printer.Session, error) {
	if f.openErr != nil {
		return nil, f.openErr
	}
	return &fakeSession{f, p.Path}, nil
}

// got returns everything received by all printers.
func (f *fakePrinter) got() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var all []byte
	for _, data := range f.received {
		all = append(all, data...)
	}
	return string(all)
}

type fakeSession struct {
	printer *fakePrinter
	path    string
}

func (s *fakeSession) Close() error { return nil }

func (s *fakeSession) ReadWithin(limit time.Duration, buf []byte) (int, error) {
	f := s.printer
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case f.babbling:
		return copy(buf, "0"), nil
	case len(f.unread) > 0:
		n := copy(buf, f.unread[0])
		if f.unread[0] = f.unread[0][n:]; f.unread[0] == "" {
			f.unread = f.unread[1:]
		}
		return n, nil
	case f.readErr != nil:
		return 0, f.readErr
	}
	return 0, os.ErrDeadlineExceeded // without waiting, to keep tests fast
}

// ask answers a status request.
func (f *fakePrinter) ask() (int, error) {
	f.asked++
	if f.askErr != nil {
		return 0, f.askErr
	}
	if f.replies == nil {
		f.unread = append(f.unread, readyReply)
	}
	f.unread = append(f.unread, f.replies...)
	return len("~HS"), nil
}

func (s *fakeSession) Write(data []byte) (int, error) {
	f := s.printer
	if f.stuck {
		select {}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if string(data) == "~HS" {
		return f.ask()
	}
	var err error
	if f.failAfter > 0 && len(data) > f.failAfter {
		data, err = data[:f.failAfter], errors.New("unplugged")
	}
	if f.received == nil {
		f.received = map[string][]byte{}
	}
	f.received[s.path] = append(f.received[s.path], data...)
	return len(data), err
}

// start runs the Helper with the web app listed and returns its base URL.
func start(t *testing.T, conn printer.Connection, extraSettings string) string {
	t.Helper()
	return startListing(t, conn, webApp, extraSettings)
}

func startListing(t *testing.T, conn printer.Connection, address, extraSettings string) string {
	t.Helper()
	port := freePort(t)
	path := writeSettings(t, fmt.Sprintf("allowed_addresses:\n  - %s\nport: %d\n%s", address, port, extraSettings))
	h, err := helper.New(path, conn)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() { stopped <- h.Serve(ctx) }()
	t.Cleanup(func() {
		stop()
		if err := <-stopped; err != nil {
			t.Errorf("Serve: %v", err)
		}
	})
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

func writeSettings(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

type reply struct {
	status int
	header http.Header
	body   string
}

// request sends a request from the listed web app, unless edit changes it.
func request(t *testing.T, method, url, body string, edit func(*http.Request)) reply {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", webApp)
	if edit != nil {
		edit(req)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return reply{res.StatusCode, res.Header, string(data)}
}

// printBody builds a print request the way a browser's JSON.stringify would.
func printBody(t *testing.T, language, data string) string {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(map[string]string{"language": language, "data": data}); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// wantFailure checks a failed reply's code, message and whether data may have been sent.
func wantFailure(t *testing.T, r reply, status int, code string, mayHaveSent bool) {
	t.Helper()
	var body struct {
		Error struct {
			Code        string
			Message     string
			MayHaveSent *bool
		}
	}
	if err := json.Unmarshal([]byte(r.body), &body); err != nil {
		t.Fatalf("reply %d %q is not JSON: %v", r.status, r.body, err)
	}
	e := body.Error
	if r.status != status || e.Code != code || e.Message == "" || e.MayHaveSent == nil || *e.MayHaveSent != mayHaveSent {
		t.Errorf("got %d %s, want %d with code %s, a message and mayHaveSent %v", r.status, r.body, status, code, mayHaveSent)
	}
}

func TestPrintDeliversExactlyTheBytesSent(t *testing.T) {
	fake := &fakePrinter{connected: []printer.Printer{kassen}}
	url := start(t, fake, "")
	zpl := "^XA^CI28\r\n^FD000123 é 日本 \U0001F4E6 <&> \"\\\" \x00\x1b\t^FS^XZ\n"

	r := request(t, "POST", url+"/v1/print", printBody(t, "zpl", zpl), nil)

	if r.status != http.StatusOK || r.body != `{"printer":"KASSEN E4602"}` {
		t.Errorf("got %d %s", r.status, r.body)
	}
	if got := fake.got(); got != zpl {
		t.Errorf("printer received %q, want %q", got, zpl)
	}
}

func TestStatusNamesThePrinter(t *testing.T) {
	url := start(t, &fakePrinter{connected: []printer.Printer{kassen}}, "")

	r := request(t, "GET", url+"/v1/status", "", nil)

	want := `{"version":"` + helper.Version + `","printer":"KASSEN E4602","ready":true}`
	if r.status != http.StatusOK || r.body != want {
		t.Errorf("got %d %s, want %s", r.status, r.body, want)
	}
}

func TestChoosingThePrinter(t *testing.T) {
	office := printer.Printer{Name: "HP LaserJet", Path: "lp1"}
	second := printer.Printer{Name: "Zebra ZD220", Path: "lp2", ZPL: true}
	twin := printer.Printer{Name: "KASSEN E4602", Path: "lp3", ZPL: true}

	tests := []struct {
		name      string
		connected []printer.Printer
		chosen    string
		want      string   // printer used, or empty for printer not found
		explains  []string // mentioned in the message when not found
	}{
		{name: "only ZPL printer", connected: []printer.Printer{office, kassen}, want: "lp0"},
		{name: "no printer"},
		{name: "no ZPL printer", connected: []printer.Printer{office}, explains: []string{"HP LaserJet"}},
		{name: "several, none chosen", connected: []printer.Printer{kassen, second}, explains: []string{"KASSEN E4602", "Zebra ZD220"}},
		{name: "several, one chosen", connected: []printer.Printer{kassen, second}, chosen: "zebra zd220", want: "lp2"},
		{name: "chosen printer does not identify as ZPL", connected: []printer.Printer{office, kassen}, chosen: "HP LaserJet", want: "lp1"},
		{name: "chosen printer missing", connected: []printer.Printer{kassen}, chosen: "Zebra ZD220", explains: []string{"KASSEN E4602", "Zebra ZD220"}},
		{name: "several with the chosen name", connected: []printer.Printer{kassen, twin}, chosen: "KASSEN E4602", explains: []string{"KASSEN E4602"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakePrinter{connected: tt.connected}
			extra := ""
			if tt.chosen != "" {
				extra = "printer: " + tt.chosen + "\n"
			}
			url := start(t, fake, extra)

			r := request(t, "POST", url+"/v1/print", printBody(t, "zpl", "^XA^XZ"), nil)
			status := request(t, "GET", url+"/v1/status", "", nil)

			if tt.want != "" {
				if r.status != http.StatusOK || string(fake.received[tt.want]) != "^XA^XZ" || fake.got() != "^XA^XZ" {
					t.Errorf("got %d %s, printers received %q", r.status, r.body, fake.received)
				}
				return
			}
			wantFailure(t, r, http.StatusServiceUnavailable, "printer_not_found", false)
			wantFailure(t, status, http.StatusOK, "printer_not_found", false)
			if !strings.Contains(status.body, `"printer":null`) {
				t.Errorf("status names a printer: %s", status.body)
			}
			for _, name := range tt.explains {
				if !strings.Contains(r.body, name) {
					t.Errorf("message doesn't mention %s: %s", name, r.body)
				}
			}
			if fake.got() != "" {
				t.Errorf("printers received %q", fake.received)
			}
		})
	}
}

func TestReconnectingThePrinterNeedsNoRestart(t *testing.T) {
	fake := &fakePrinter{}
	url := start(t, fake, "")
	body := printBody(t, "zpl", "^XA^XZ")

	wantFailure(t, request(t, "POST", url+"/v1/print", body, nil), http.StatusServiceUnavailable, "printer_not_found", false)

	moved := kassen
	moved.Path = "lp1"
	fake.connect(moved)
	if r := request(t, "POST", url+"/v1/print", body, nil); r.status != http.StatusOK {
		t.Errorf("after connecting: got %d %s", r.status, r.body)
	}

	fake.connect()
	wantFailure(t, request(t, "POST", url+"/v1/print", body, nil), http.StatusServiceUnavailable, "printer_not_found", false)
	if fake.got() != "^XA^XZ" {
		t.Errorf("printer received %q", fake.got())
	}
}

func TestPrinterThatCannotBeOpenedGetsNothing(t *testing.T) {
	fake := &fakePrinter{connected: []printer.Printer{kassen}, openErr: errors.New("permission denied")}
	url := start(t, fake, "")

	r := request(t, "POST", url+"/v1/print", printBody(t, "zpl", "^XA^XZ"), nil)

	wantFailure(t, r, http.StatusServiceUnavailable, "printer_not_answering", false)
}

func TestPrinterFailingPartwaySaysLabelsMayHavePrinted(t *testing.T) {
	fake := &fakePrinter{connected: []printer.Printer{kassen}, failAfter: 3}
	url := start(t, fake, "")

	r := request(t, "POST", url+"/v1/print", printBody(t, "zpl", "^XA^XZ"), nil)

	wantFailure(t, r, http.StatusBadGateway, "interrupted", true)
	if fake.got() != "^XA" {
		t.Errorf("printer received %q, want only the first 3 bytes", fake.got())
	}
}

func TestOnlyListedAddressesOnTheHelpersOwnHostAreServed(t *testing.T) {
	fake := &fakePrinter{connected: []printer.Printer{kassen}}
	url := start(t, fake, "")
	port := url[strings.LastIndex(url, ":"):]
	origin := func(value string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set("Origin", value) }
	}
	host := func(value string) func(*http.Request) {
		return func(r *http.Request) { r.Host = value }
	}

	refused := map[string]func(*http.Request){
		"missing origin":       func(r *http.Request) { r.Header.Del("Origin") },
		"null origin":          origin("null"),
		"unlisted origin":      origin("https://evil.example"),
		"other scheme":         origin("http://labels.example.com"),
		"other port":           origin(webApp + ":8443"),
		"subdomain":            origin("https://a.labels.example.com"),
		"longer domain":        origin(webApp + ".evil.example"),
		"host is another name": host("labels.example.com" + port),
		"host on another port": host("127.0.0.1:1"),
		"host without a port":  host("127.0.0.1"),
	}
	requests := []struct{ method, path string }{
		{"POST", "/v1/print"}, {"GET", "/v1/status"}, {"OPTIONS", "/v1/print"}, {"GET", "/"},
	}
	for name, edit := range refused {
		for _, req := range requests {
			t.Run(name+" "+req.method+" "+req.path, func(t *testing.T) {
				r := request(t, req.method, url+req.path, printBody(t, "zpl", "^XA^XZ"), edit)
				wantFailure(t, r, http.StatusForbidden, "address_not_allowed", false)
				if got := r.header.Get("Access-Control-Allow-Origin"); got != "" {
					t.Errorf("reply lets %q read it", got)
				}
			})
		}
	}
	if fake.got() != "" {
		t.Errorf("printer received %q", fake.got())
	}

	for _, allowed := range []string{"127.0.0.1" + port, "localhost" + port} {
		if r := request(t, "GET", url+"/v1/status", "", host(allowed)); r.status != http.StatusOK {
			t.Errorf("host %s: got %d %s", allowed, r.status, r.body)
		}
	}
}

func TestListedAddressesCanReadReplies(t *testing.T) {
	url := start(t, &fakePrinter{}, "")

	for _, r := range []reply{
		request(t, "GET", url+"/v1/status", "", nil),
		request(t, "POST", url+"/v1/print", "not JSON", nil),
	} {
		if got := r.header.Get("Access-Control-Allow-Origin"); got != webApp {
			t.Errorf("Access-Control-Allow-Origin is %q", got)
		}
		if got := r.header.Get("Vary"); got != "Origin" {
			t.Errorf("Vary is %q", got)
		}
		if got := r.header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control is %q, so a browser could show an old status", got)
		}
	}
}

func TestPreflightForListedAddress(t *testing.T) {
	url := start(t, &fakePrinter{}, "")

	r := request(t, "OPTIONS", url+"/v1/print", "", func(r *http.Request) {
		r.Header.Set("Access-Control-Request-Method", "POST")
		r.Header.Set("Access-Control-Request-Headers", "content-type")
		r.Header.Set("Access-Control-Request-Private-Network", "true")
	})

	if r.status != http.StatusNoContent {
		t.Errorf("got %d %s", r.status, r.body)
	}
	for name, want := range map[string]string{
		"Access-Control-Allow-Origin":          webApp,
		"Access-Control-Allow-Methods":         "GET, POST",
		"Access-Control-Allow-Headers":         "Content-Type",
		"Access-Control-Allow-Private-Network": "true",
	} {
		if got := r.header.Get(name); got != want {
			t.Errorf("%s is %q, want %q", name, got, want)
		}
	}
}

func TestBadRequestsAreRefused(t *testing.T) {
	fake := &fakePrinter{connected: []printer.Printer{kassen}}
	url := start(t, fake, "")

	tests := []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"empty body", "POST", "/v1/print", "", 400, "invalid_request"},
		{"not JSON", "POST", "/v1/print", "^XA^XZ", 400, "invalid_request"},
		{"wrong type", "POST", "/v1/print", `{"language":"zpl","data":5}`, 400, "invalid_request"},
		{"two documents", "POST", "/v1/print", `{"language":"zpl","data":"^XA^XZ"}{}`, 400, "invalid_request"},
		{"no data", "POST", "/v1/print", `{"language":"zpl"}`, 400, "invalid_request"},
		{"no language", "POST", "/v1/print", `{"data":"^XA^XZ"}`, 400, "invalid_request"},
		{"bytes that are not UTF-8", "POST", "/v1/print", "{\"language\":\"zpl\",\"data\":\"\xff\"}", 400, "invalid_request"},
		{"half a surrogate pair", "POST", "/v1/print", `{"language":"zpl","data":"\ud83d"}`, 400, "invalid_request"},
		{"other language", "POST", "/v1/print", `{"language":"tspl","data":"CLS"}`, 400, "unsupported_language"},
		{"too large", "POST", "/v1/print", printBody(t, "zpl", strings.Repeat("0", 10<<20)), 413, "request_too_large"},
		{"unknown path", "GET", "/v2/status", "", 404, "invalid_request"},
		{"wrong method", "GET", "/v1/print", "", 404, "invalid_request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := request(t, tt.method, url+tt.path, tt.body, nil)
			wantFailure(t, r, tt.status, tt.code, false)
		})
	}
	if fake.got() != "" {
		t.Errorf("printer received %q", fake.got())
	}
}

func TestLargeJobWithinTheLimitIsDeliveredWhole(t *testing.T) {
	fake := &fakePrinter{connected: []printer.Printer{kassen}}
	url := start(t, fake, "")
	zpl := strings.Repeat("0123456789", 1_000_000)

	r := request(t, "POST", url+"/v1/print", printBody(t, "zpl", zpl), nil)

	if r.status != http.StatusOK || fake.got() != zpl {
		t.Errorf("got %d %s, printer received %d bytes", r.status, r.body, len(fake.got()))
	}
}

func TestInvalidSettingsAreReported(t *testing.T) {
	tests := map[string]struct{ settings, mention string }{
		"misspelled setting":       {"allowed_adresses: []\n", "line 1"},
		"port that isn't a number": {"printer: KASSEN E4602\nport: abc\n", "line 2"},
		"port out of range":        {"port: 70000\n", "70000"},
		"address with a path":      {"allowed_addresses: [https://labels.example.com/app]\n", "https://labels.example.com/app"},
		"address without a scheme": {"allowed_addresses: [labels.example.com]\n", "labels.example.com"},
		"address with a wildcard":  {"allowed_addresses: ['https://*.example.com']\n", "*.example.com"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := helper.New(writeSettings(t, tt.settings), &fakePrinter{})
			if err == nil || !strings.Contains(err.Error(), tt.mention) {
				t.Errorf("got error %v, want one mentioning %q", err, tt.mention)
			}
		})
	}
}

func TestListedAddressMayBeWrittenLoosely(t *testing.T) {
	for _, spelling := range []string{"https://Labels.Example.com", "https://labels.example.com/", "https://labels.example.com:443"} {
		t.Run(spelling, func(t *testing.T) {
			url := startListing(t, &fakePrinter{}, spelling, "")
			if r := request(t, "GET", url+"/v1/status", "", nil); r.status != http.StatusOK {
				t.Errorf("got %d %s", r.status, r.body)
			}
		})
	}
}
