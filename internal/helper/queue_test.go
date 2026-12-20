package helper_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"warehouse-barcode-helper/internal/helper"
	"warehouse-barcode-helper/internal/printer"
)

// slowPrinter is a fake printer that stops halfway through every job until the
// test lets it go on. Like the kernel, it allows only one opener at a time.
type slowPrinter struct {
	fakePrinter
	inUse   atomic.Bool
	opening func()          // called by Open, if set
	halfway chan string     // gets each job's data once half of it was accepted
	goOn    chan error      // nil accepts the other half, an error ends the job
	ended   <-chan struct{} // closed when the test ends, so a failed one can't hang
}

func newSlowPrinter(t *testing.T) *slowPrinter {
	return &slowPrinter{
		fakePrinter: fakePrinter{connected: []printer.Printer{kassen}},
		halfway:     make(chan string),
		goOn:        make(chan error),
		ended:       t.Context().Done(),
	}
}

func (s *slowPrinter) Open(p printer.Printer) (printer.Session, error) {
	if s.opening != nil {
		s.opening()
	}
	if !s.inUse.CompareAndSwap(false, true) {
		return nil, errors.New("another program is using it")
	}
	session, err := s.fakePrinter.Open(p)
	return &slowSession{session, s}, err
}

type slowSession struct {
	printer.Session
	printer *slowPrinter
}

func (s *slowSession) Close() error {
	s.printer.inUse.Store(false)
	return s.Session.Close()
}

func (s *slowSession) Write(data []byte) (int, error) {
	if string(data) == "~HS" {
		return s.Session.Write(data)
	}
	half := len(data) / 2
	s.Session.Write(data[:half])
	select {
	case s.printer.halfway <- string(data):
	case <-s.printer.ended:
		return half, errors.New("the test ended")
	}
	select {
	case err := <-s.printer.goOn:
		if err != nil {
			return half, err
		}
	case <-s.printer.ended:
		return half, errors.New("the test ended")
	}
	n, err := s.Session.Write(data[half:])
	return half + n, err
}

// waitFor returns the next value, or fails the test if none comes.
func waitFor[T any](t *testing.T, what string, values <-chan T) T {
	t.Helper()
	select {
	case v := <-values:
		return v
	case <-time.After(10 * time.Second):
		t.Fatalf("gave up waiting for %s", what)
		panic("unreachable")
	}
}

// send starts a print request and returns where its reply will come. A caller
// that leaves by ending ctx gets an empty reply.
func send(t *testing.T, ctx context.Context, url, zpl string) <-chan reply {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, "POST", url+"/v1/print", strings.NewReader(printBody(t, "zpl", zpl)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", webApp)
	replies := make(chan reply, 1)
	go func() {
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			replies <- reply{}
			return
		}
		defer res.Body.Close()
		data, _ := io.ReadAll(res.Body)
		replies <- reply{res.StatusCode, res.Header, string(data)}
	}()
	return replies
}

// letArrive gives a request that was just sent time to join the waiting jobs,
// which nothing outside the Helper can see.
func letArrive() { time.Sleep(50 * time.Millisecond) }

func wantPrinted(t *testing.T, r reply) {
	t.Helper()
	if r.status != http.StatusOK {
		t.Errorf("got %d %s, want the job printed", r.status, r.body)
	}
}

func TestSimultaneousJobsPrintWholeInArrivalOrder(t *testing.T) {
	fake := newSlowPrinter(t)
	url := start(t, fake, "")
	jobs := []string{"^XA^FDfirst^XZ", "^XA^FDsecond^XZ", "^XA^FDthird^XZ", "^XA^FDfourth^XZ"}

	var replies []<-chan reply
	for _, zpl := range jobs {
		replies = append(replies, send(t, t.Context(), url, zpl))
		letArrive()
	}
	for _, zpl := range jobs {
		if got := waitFor(t, "a job to start", fake.halfway); got != zpl {
			t.Errorf("printing %q, want %q", got, zpl)
		}
		fake.goOn <- nil
	}

	for _, r := range replies {
		wantPrinted(t, waitFor(t, "a reply", r))
	}
	if got, want := fake.got(), strings.Join(jobs, ""); got != want {
		t.Errorf("printer received %q, want %q", got, want)
	}
}

func TestStatusDuringAJobAnswersWithoutTouchingThePrinter(t *testing.T) {
	fake := newSlowPrinter(t)
	url := start(t, fake, "")
	zpl := "^XA^FDlabel^XZ"

	printed := send(t, t.Context(), url, zpl)
	waitFor(t, "the job to start", fake.halfway)
	status := request(t, "GET", url+"/v1/status", "", nil)
	fake.goOn <- nil

	if status.status != http.StatusOK || !strings.Contains(status.body, `"printer":"KASSEN E4602","ready":true,"busy":true`) {
		t.Errorf("status during a job: got %d %s", status.status, status.body)
	}
	wantPrinted(t, waitFor(t, "the reply", printed))
	if got := fake.got(); got != zpl || fake.asked != 1 {
		t.Errorf("printer received %q and %d status requests, want %q and only the job's own", got, fake.asked, zpl)
	}
}

func TestJobThatArrivesDuringAStatusCheckWaitsForIt(t *testing.T) {
	fake := newSlowPrinter(t)
	checking, goOn := make(chan string, 1), make(chan struct{})
	var opened atomic.Int32
	fake.opening = func() {
		if opened.Add(1) == 1 {
			checking <- "the status check"
			<-goOn
		}
	}
	url := start(t, fake, "")

	status := make(chan reply, 1)
	go func() { status <- request(t, "GET", url+"/v1/status", "", nil) }()
	waitFor(t, "the status check", checking)
	printed := send(t, t.Context(), url, "^XA^XZ")
	letArrive()
	if n := opened.Load(); n != 1 {
		t.Errorf("the printer was opened %d times during the check", n)
	}
	close(goOn)

	if r := waitFor(t, "the status", status); !strings.Contains(r.body, `"ready":true,"busy":false`) {
		t.Errorf("status: got %d %s", r.status, r.body)
	}
	waitFor(t, "the job to start", fake.halfway)
	fake.goOn <- nil
	wantPrinted(t, waitFor(t, "the reply", printed))
}

func TestJobAfterAStuckOneProceeds(t *testing.T) {
	fake := newSlowPrinter(t)
	url := start(t, fake, "")

	stuck := send(t, t.Context(), url, "^XASTUCK^XZ")
	waitFor(t, "the stuck job to start", fake.halfway)
	next := send(t, t.Context(), url, "^XANEXT^XZ")
	letArrive()
	fake.goOn <- errors.New("it accepted nothing for 1m0s")

	wantFailure(t, waitFor(t, "the stuck job's reply", stuck), http.StatusBadGateway, "interrupted", true)
	if got := waitFor(t, "the next job to start", fake.halfway); got != "^XANEXT^XZ" {
		t.Errorf("printing %q, want the next job", got)
	}
	fake.goOn <- nil
	wantPrinted(t, waitFor(t, "the next job's reply", next))
	if got, want := fake.got(), "^XAST"+"^XANEXT^XZ"; got != want {
		t.Errorf("printer received %q, want %q with nothing sent again", got, want)
	}
}

func TestPrinterStillBusyAfterAStuckJobFailsTheNextOneWithNothingSent(t *testing.T) {
	fake := newSlowPrinter(t)
	url := start(t, fake, "")

	fake.inUse.Store(true) // the kernel still holds the stuck job's last chunk
	r := waitFor(t, "a reply", send(t, t.Context(), url, "^XAEARLY^XZ"))
	wantFailure(t, r, http.StatusServiceUnavailable, "printer_not_answering", false)

	fake.inUse.Store(false)
	later := send(t, t.Context(), url, "^XALATER^XZ")
	waitFor(t, "the later job to start", fake.halfway)
	fake.goOn <- nil
	wantPrinted(t, waitFor(t, "a reply", later))
	if got := fake.got(); got != "^XALATER^XZ" {
		t.Errorf("printer received %q, want only the later job", got)
	}
}

// stderrLog collects what the Helper logs during a test.
type stderrLog struct {
	mu    sync.Mutex
	lines []string
	added chan string
}

func captureLog(t *testing.T) *stderrLog {
	l := &stderrLog{added: make(chan string, 100)}
	before := log.Writer()
	log.SetOutput(l)
	t.Cleanup(func() { log.SetOutput(before) })
	return l
}

func (l *stderrLog) Write(line []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, string(line))
	l.added <- string(line)
	return len(line), nil
}

func (l *stderrLog) all() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "")
}

func TestLogRecordsEachJobButNeverItsData(t *testing.T) {
	logged := captureLog(t)
	fake := newSlowPrinter(t)
	url := start(t, fake, "")
	body := func(zpl string) <-chan reply { return send(t, t.Context(), url, zpl) }
	wantLine := func(want string) {
		t.Helper()
		line := waitFor(t, "a log line", logged.added)
		if !regexp.MustCompile(`^\d{4}/\d\d/\d\d \d\d:\d\d:\d\d ` + want).MatchString(line) {
			t.Errorf("logged %q, want the time and %s", line, want)
		}
	}

	printed := body("^XASECRET é^XZ") // 15 bytes, as é takes two
	waitFor(t, "the job to start", fake.halfway)
	fake.goOn <- nil
	waitFor(t, "a reply", printed)
	wantLine(`INFO job bytes=15 result=sent\n$`)

	interrupted := body("^XASECRET^XZ")
	waitFor(t, "the job to start", fake.halfway)
	fake.goOn <- errors.New("unplugged")
	waitFor(t, "a reply", interrupted)
	wantLine(`WARN job bytes=12 result=failed code=interrupted message=".*unplugged"\n$`)

	fake.connect()
	waitFor(t, "a reply", body("^XASECRET^XZ"))
	wantLine(`WARN job bytes=12 result=failed code=printer_not_found message=".*"\n$`)

	// Refused requests never became jobs. The JSON errors quote the request.
	for _, refused := range []string{
		`SECRET`, `{"SECRET":1,"SECRET":2}`, `{"language":"zpl","data":"\SECRET"}`,
		`{"language":"zpl","data":["SECRET"]}`, `{"language":"SECRET","data":"SECRET"}`,
	} {
		if r := request(t, "POST", url+"/v1/print", refused, nil); r.status != http.StatusBadRequest {
			t.Errorf("%s: got %d %s", refused, r.status, r.body)
		}
	}
	if got := logged.all(); strings.Contains(got, "SECRET") || strings.Count(got, "\n") != 3 {
		t.Errorf("want 3 lines without print data, logged:\n%s", got)
	}
}

func TestWaitingJobIsDroppedWhenItsCallerLeaves(t *testing.T) {
	logged := captureLog(t)
	fake := newSlowPrinter(t)
	url := start(t, fake, "")

	first := send(t, t.Context(), url, "^XAFIRST^XZ")
	waitFor(t, "the first job to start", fake.halfway)
	ctx, leave := context.WithCancel(t.Context())
	send(t, ctx, url, "^XALEFT^XZ")
	letArrive()
	last := send(t, t.Context(), url, "^XALAST^XZ")
	letArrive()

	leave()
	if line := waitFor(t, "the dropped job's log line", logged.added); !strings.Contains(line, "bytes=10 result=dropped code=caller_gone") {
		t.Errorf("logged %q, want the dropped job", line)
	}
	fake.goOn <- nil
	wantPrinted(t, waitFor(t, "the first reply", first))
	waitFor(t, "the last job to start", fake.halfway)
	fake.goOn <- nil
	wantPrinted(t, waitFor(t, "the last reply", last))
	if got := fake.got(); got != "^XAFIRST^XZ^XALAST^XZ" {
		t.Errorf("printer received %q, want only the first and last jobs", got)
	}
}

func TestJobIsDroppedWhenItsCallerLeavesJustBeforeSending(t *testing.T) {
	// The Helper only learns that a caller left a moment later, and sending in
	// that moment is fine, so this allows more time on each attempt.
	for _, pause := range []time.Duration{20 * time.Millisecond, 200 * time.Millisecond, 2 * time.Second} {
		logged := captureLog(t)
		fake := newSlowPrinter(t)
		url := start(t, fake, "")
		ctx, leave := context.WithCancel(t.Context())
		fake.opening = func() {
			leave()
			time.Sleep(pause)
		}

		send(t, ctx, url, "^XALEFT^XZ")
		select {
		case <-fake.halfway:
			fake.goOn <- nil
		case line := <-logged.added:
			if !strings.Contains(line, "result=dropped") || fake.got() != "" {
				t.Errorf("logged %q and printer received %q, want the job dropped", line, fake.got())
			}
			return
		}
	}
	t.Error("the job was sent although its caller had left")
}

func TestJobIsFinishedWhenItsCallerLeavesDuringSending(t *testing.T) {
	logged := captureLog(t)
	fake := newSlowPrinter(t)
	url := start(t, fake, "")

	ctx, leave := context.WithCancel(t.Context())
	left := send(t, ctx, url, "^XALEFT^XZ")
	waitFor(t, "the job to start", fake.halfway)
	leave()
	waitFor(t, "the caller to leave", left)
	letArrive() // the same, for the news that the caller left
	fake.goOn <- nil

	if line := waitFor(t, "a log line", logged.added); !strings.Contains(line, "result=sent") {
		t.Errorf("logged %q, want the job sent", line)
	}
	if got := fake.got(); got != "^XALEFT^XZ" {
		t.Errorf("printer received %q, want the whole job", got)
	}
}

func TestShutdownLetsTheJobInProgressFinish(t *testing.T) {
	fake := newSlowPrinter(t)
	port := freePort(t)
	h, err := helper.New(writeSettings(t, fmt.Sprintf("allowed_addresses: [%s]\nport: %d\n", webApp, port)), fake)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- h.Serve(ctx) }()

	printed := send(t, t.Context(), "http://"+h.Addr(), "^XALAST^XZ")
	waitFor(t, "the job to start", fake.halfway)
	stop()
	for { // until shutdown has begun
		c, err := net.Dial("tcp", h.Addr())
		if err != nil {
			break
		}
		c.Close()
	}
	fake.goOn <- nil

	wantPrinted(t, waitFor(t, "the reply", printed))
	if err := waitFor(t, "the Helper to stop", stopped); err != nil {
		t.Errorf("Serve: %v", err)
	}
	if got := fake.got(); got != "^XALAST^XZ" {
		t.Errorf("printer received %q, want the whole job", got)
	}
}
