package helper_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"warehouse-barcode-helper/internal/helper"
	"warehouse-barcode-helper/internal/printer"
)

// runUntilQuit runs the Helper until quit is called, and then gives what Serve
// returned.
func runUntilQuit(t *testing.T, conn printer.Connection) (address string, quit func(), stopped <-chan error) {
	t.Helper()
	path := writeSettings(t, settingsText(webApp, freePort(t), ""))
	h, err := helper.New(path, conn)
	if err != nil {
		t.Fatal(err)
	}
	ctx, quit := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- h.Serve(ctx) }()
	return h.Addr(), quit, ended
}

// waitUntilClosed waits until the Helper accepts no new requests.
func waitUntilClosed(t *testing.T, address string) {
	t.Helper()
	waitUntil(t, "the Helper to stop listening", func() bool {
		c, err := net.Dial("tcp", address)
		if err == nil {
			c.Close()
		}
		return err != nil
	})
}

func TestQuitFinishesTheJobBeingSentAndDropsTheWaitingOnes(t *testing.T) {
	logged := captureLog(t)
	fake := newSlowPrinter(t)
	address, quit, stopped := runUntilQuit(t, fake)

	first := send(t, t.Context(), "http://"+address, "^XAFIRST^XZ")
	waitFor(t, "the first job to start", fake.halfway)
	second := send(t, t.Context(), "http://"+address, "^XASECOND^XZ")
	third := send(t, t.Context(), "http://"+address, "^XATHIRD^XZ")
	letArrive()
	quit()

	// Both hear it at once, not only when the first job has ended.
	for _, dropped := range []<-chan reply{second, third} {
		wantFailure(t, waitFor(t, "a dropped job's reply", dropped), http.StatusServiceUnavailable, "shutting_down", false)
		if line := waitFor(t, "a dropped job's log line", logged.added); !strings.Contains(line, "result=dropped code=shutting_down") {
			t.Errorf("logged %q, want the dropped job", line)
		}
	}
	waitUntilClosed(t, address)
	fake.goOn <- nil

	wantPrinted(t, waitFor(t, "the first job's reply", first))
	if err := waitFor(t, "the Helper to stop", stopped); err != nil {
		t.Errorf("Serve: %v", err)
	}
	if got := fake.got(); got != "^XAFIRST^XZ" {
		t.Errorf("printer received %q, want only the first job", got)
	}
}

func TestJobStillArrivingAtQuitIsDropped(t *testing.T) {
	fake := &fakePrinter{connected: []printer.Printer{kassen}}
	address, quit, stopped := runUntilQuit(t, fake)
	body := printBody(t, "zpl", "^XALATE^XZ")

	c, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	// The Helper asks for the body once it is handling the request.
	fmt.Fprintf(c, "POST /v1/print HTTP/1.1\r\nHost: %s\r\nOrigin: %s\r\nContent-Length: %d\r\nExpect: 100-continue\r\n\r\n", address, webApp, len(body))
	in := bufio.NewReader(c)
	if line, err := in.ReadString('\n'); err != nil || !strings.Contains(line, "100 Continue") {
		t.Fatalf("got %q, %v, want to be asked for the body", line, err)
	}
	in.ReadString('\n')
	quit()
	waitUntilClosed(t, address)
	io.WriteString(c, body)

	res, err := http.ReadResponse(in, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	wantFailure(t, reply{res.StatusCode, res.Header, string(data)}, http.StatusServiceUnavailable, "shutting_down", false)
	if err := waitFor(t, "the Helper to stop", stopped); err != nil {
		t.Errorf("Serve: %v", err)
	}
	if fake.got() != "" || fake.asked != 0 {
		t.Errorf("printer received %q and %d status requests, want nothing", fake.got(), fake.asked)
	}
}
