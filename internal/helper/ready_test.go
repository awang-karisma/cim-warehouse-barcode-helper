package helper_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// The KASSEN's replies to a status request, recorded in ticket 01.
const (
	readyReply = "\x02412,0,0,0121,000,0,1,1,000,0,0,0\x03\r\n" +
		"\x02033,0,0,0,1,1,1,1,00000000,1,000\x03\r\n" +
		"\x021234,1\x03\r\n"
	coverOpenReply = "\x02412,0,0,0121,000,0,1,1,000,0,0,0\x03\r\n" +
		"\x02033,0,1,0,1,1,1,0,00000000,1,000\x03\r\n" +
		"\x021234,1\x03\r\n"
	printingReply = "\x02412,0,0,0118,000,0,1,1,000,0,0,0\x03\r\n" +
		"\x02033,0,0,0,1,1,1,0,00000000,1,000\x03\r\n" +
		"\x021234,1\x03\r\n"
)

// Out of paper and paused weren't seen on the KASSEN, so these are its ready
// reply with the standard ZPL field set.
var (
	paperOutReply = strings.Replace(readyReply, "412,0,0", "412,1,0", 1)
	pausedReply   = strings.Replace(readyReply, "412,0,0", "412,0,1", 1)
)

// wantNotReady checks that a print request and a status request both give this
// reason, and that nothing but status requests is sent to the printer.
func wantNotReady(t *testing.T, fake *fakePrinter, code string) {
	t.Helper()
	fake.connect(kassen)
	url := start(t, fake, "")

	r := request(t, "POST", url+"/v1/print", printBody(t, "zpl", "^XA^XZ"), nil)
	status := request(t, "GET", url+"/v1/status", "", nil)

	wantFailure(t, r, http.StatusServiceUnavailable, code, false)
	wantFailure(t, status, http.StatusOK, code, false)
	if !strings.Contains(status.body, `"printer":"KASSEN E4602","ready":false`) {
		t.Errorf("status doesn't say the printer was found but isn't ready: %s", status.body)
	}
	if fake.got() != "" {
		t.Errorf("printer received %q", fake.got())
	}
}

// wantReady checks that the printer counts as ready, so a job is delivered whole.
func wantReady(t *testing.T, fake *fakePrinter) {
	t.Helper()
	fake.connect(kassen)
	url := start(t, fake, "")

	r := request(t, "POST", url+"/v1/print", printBody(t, "zpl", "^XA^XZ"), nil)

	if r.status != http.StatusOK || fake.got() != "^XA^XZ" {
		t.Errorf("got %d %s, printer received %q", r.status, r.body, fake.got())
	}
}

func TestPrinterWithAProblemGetsOnlyTheStatusRequest(t *testing.T) {
	everything := strings.Replace(coverOpenReply, "412,0,0", "412,1,1", 1)
	tests := []struct{ name, reply, code string }{
		{"cover open", coverOpenReply, "cover_open"},
		{"out of paper", paperOutReply, "out_of_paper"},
		{"paused", pausedReply, "paused"},
		{"all three", everything, "cover_open"},
		{"out of paper and paused", strings.Replace(readyReply, "412,0,0", "412,1,1", 1), "out_of_paper"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakePrinter{replies: []string{tt.reply}}
			wantNotReady(t, fake, tt.code)
			if fake.asked != 2 {
				t.Errorf("printer received %d status requests, want one per request", fake.asked)
			}
		})
	}
}

func TestReadyReplies(t *testing.T) {
	for name, replies := range map[string][]string{
		"ready":                {readyReply},
		"while printing":       {printingReply},
		"one byte at a time":   strings.Split(readyReply, ""),
		"no final line ending": {strings.TrimSuffix(readyReply, "\r\n")},
	} {
		t.Run(name, func(t *testing.T) { wantReady(t, &fakePrinter{replies: replies}) })
	}
}

func TestGarbledOrPartialReplyIsNotAnAnswer(t *testing.T) {
	lines := strings.SplitAfter(readyReply, "\r\n")
	for name, reply := range map[string]string{
		"first line only":            lines[0],
		"two lines":                  lines[0] + lines[1],
		"cut off before the end":     strings.TrimSuffix(readyReply, "\x03\r\n"),
		"missing the start":          readyReply[1:],
		"missing the first line":     lines[1] + lines[2],
		"lines out of order":         lines[1] + lines[0] + lines[2],
		"end of another reply first": lines[2] + readyReply,
		"first line repeated":        lines[0] + readyReply,
		"more after the reply":       readyReply + "\x02412,",
		"no framing":                 strings.NewReplacer("\x02", "", "\x03", "").Replace(readyReply),
		"missing STX":                strings.Replace(readyReply, "\x02033", "033", 1),
		"missing ETX":                strings.Replace(readyReply, "\x03", "", 1),
		"lost field":                 strings.Replace(readyReply, "412,0,0,", "412,0,", 1),
		"extra field":                strings.Replace(readyReply, "033,0,0,", "033,0,0,0,", 1),
		"empty paper field":          strings.Replace(readyReply, "412,0,", "412,,", 1),
		"impossible cover field":     strings.Replace(readyReply, "033,0,0", "033,0,7", 1),
		"stray bytes in a field":     strings.Replace(readyReply, "0121", "0\x0021", 1),
		"something else":             "^XA^HH^XZ",
	} {
		t.Run(name, func(t *testing.T) {
			wantNotReady(t, &fakePrinter{replies: []string{reply}}, "printer_not_answering")
		})
	}
}

func TestStatusRequestThatFailsMeansNothingWasSent(t *testing.T) {
	unplugged := errors.New("unplugged")
	for name, fake := range map[string]*fakePrinter{
		"silence":           {replies: []string{}},
		"can't be sent":     {askErr: unplugged},
		"can't be answered": {replies: []string{}, readErr: unplugged},
	} {
		t.Run(name, func(t *testing.T) { wantNotReady(t, fake, "printer_not_answering") })
	}
}

func TestStatusGivesTheReasonAPrinterCannotBeOpened(t *testing.T) {
	wantNotReady(t, &fakePrinter{openErr: errors.New("permission denied")}, "printer_not_answering")
}

func TestLateReplyIsNotTakenForTheNewOne(t *testing.T) {
	t.Run("late ready, now open", func(t *testing.T) {
		wantNotReady(t, &fakePrinter{unread: []string{readyReply}, replies: []string{coverOpenReply}}, "cover_open")
	})
	t.Run("late open, now ready", func(t *testing.T) {
		wantReady(t, &fakePrinter{unread: []string{coverOpenReply[:50], coverOpenReply[50:]}})
	})
}

func TestUnresponsivePrinterGivesUpWithinTheTimeLimit(t *testing.T) {
	for name, fake := range map[string]*fakePrinter{
		"never accepts the status request": {stuck: true},
		"never stops sending":              {babbling: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			began := time.Now()
			wantNotReady(t, fake, "printer_not_answering")
			if took := time.Since(began); took > 10*time.Second {
				t.Errorf("a print and a status request took %v", took)
			}
		})
	}
}

func TestPrinterThatRecoversPrintsAgain(t *testing.T) {
	fake := &fakePrinter{replies: []string{coverOpenReply}}
	wantNotReady(t, fake, "cover_open")
	fake.replies = nil
	wantReady(t, fake)
}
