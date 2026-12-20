package helper_test

import (
	"net/http"
	"strings"
	"testing"

	"warehouse-barcode-helper/internal/helper"
	"warehouse-barcode-helper/internal/printer"
)

func TestPrinterStatusGivesTheSameReasonAsTheStatusRequest(t *testing.T) {
	tests := []struct {
		name string
		fake *fakePrinter
		code string
	}{
		{"ready", &fakePrinter{connected: []printer.Printer{kassen}}, ""},
		{"cover open", &fakePrinter{connected: []printer.Printer{kassen}, replies: []string{coverOpenReply}}, "cover_open"},
		{"silent", &fakePrinter{connected: []printer.Printer{kassen}, replies: []string{}}, "printer_not_answering"},
		{"unplugged", &fakePrinter{}, "printer_not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port := freePort(t)
			h := run(t, writeSettings(t, settingsText(webApp, port, "")), tt.fake)

			got := h.PrinterStatus(t.Context())
			overHTTP := request(t, "GET", localURL(port)+"/v1/status", "", nil)

			if got.Code != tt.code || got.Busy {
				t.Errorf("got %+v, want code %q", got, tt.code)
			}
			if tt.code == "" {
				return
			}
			wantFailure(t, overHTTP, http.StatusOK, tt.code, false)
			if got.Message == "" || !strings.Contains(overHTTP.body, got.Message) {
				t.Errorf("got message %q, but the status request gives %s", got.Message, overHTTP.body)
			}
		})
	}
}

func TestPrinterStatusDuringAJobDoesNotTouchThePrinter(t *testing.T) {
	fake := newSlowPrinter(t)
	port := freePort(t)
	h := run(t, writeSettings(t, settingsText(webApp, port, "")), fake)

	printed := send(t, t.Context(), localURL(port), "^XA^XZ")
	waitFor(t, "the job to start", fake.halfway)
	if got, want := h.PrinterStatus(t.Context()), (helper.PrinterStatus{Busy: true}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	fake.goOn <- nil

	wantPrinted(t, waitFor(t, "the reply", printed))
	if got := fake.got(); got != "^XA^XZ" || fake.asked != 1 {
		t.Errorf("printer received %q and %d status requests, want the job and only its own", got, fake.asked)
	}
}

func TestPrinterStatusWithoutValidSettingsDoesNotTouchThePrinter(t *testing.T) {
	useFreeDefaultPort(t)
	fake := &fakePrinter{connected: []printer.Printer{kassen}}
	h := run(t, writeSettings(t, "port: wrong\n"), fake)

	if got := h.PrinterStatus(t.Context()); got.Code == "" || got.Message == "" || fake.asked != 0 {
		t.Errorf("got %+v after %d status requests, want a problem without asking the printer", got, fake.asked)
	}
}
