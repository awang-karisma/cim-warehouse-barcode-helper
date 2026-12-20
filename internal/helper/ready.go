package helper

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"time"

	"warehouse-barcode-helper/internal/printer"
)

// openReady opens a printer and checks that it is ready to print.
func (h *Helper) openReady(p printer.Printer) (printer.Session, *failure) {
	session, err := h.conn.Open(p)
	if err != nil {
		return nil, &failure{Code: codePrinterNotAnswering, Message: fmt.Sprintf("can't open %s: %v", p.Name, err)}
	}
	if fail := checkReady(session, p.Name); fail != nil {
		session.Close()
		return nil, fail
	}
	return session, nil
}

// checkReady asks an open printer for its status. If several problems are
// reported, it gives the one to fix first: an open cover can also read as out of
// paper or paused, and a printer may pause itself when it runs out.
func checkReady(session printer.Session, name string) *failure {
	answer, err := askStatus(session)
	if err != nil {
		return &failure{Code: codePrinterNotAnswering, Message: fmt.Sprintf("%s didn't answer the status request: %v", name, err)}
	}
	fields := statusReplyFormat.FindSubmatch(answer)
	if fields == nil {
		return &failure{Code: codePrinterNotAnswering, Message: fmt.Sprintf("%s gave a status reply that can't be read: %q", name, answer)}
	}
	outOfPaper, paused, coverOpen := fields[1][0] == '1', fields[2][0] == '1', fields[3][0] == '1'
	switch {
	case coverOpen:
		return &failure{Code: codeCoverOpen, Message: fmt.Sprintf("the cover of %s is open", name)}
	case outOfPaper:
		return &failure{Code: codeOutOfPaper, Message: fmt.Sprintf("%s is out of paper", name)}
	case paused:
		return &failure{Code: codePaused, Message: fmt.Sprintf("%s is paused", name)}
	}
	return nil
}

const (
	// answerLimit is how long asking a printer for its status may take.
	answerLimit = 2 * time.Second
	// quietTime is how long a printer must send nothing before it is asked. An
	// unread reply takes a moment to arrive after the printer is opened.
	quietTime = 100 * time.Millisecond
	// maxStatusReply is several times the length of a real reply.
	maxStatusReply = 1024
)

// statusReplyFormat is ZPL's reply to ~HS: three lines of 12, 11 and 2 fields.
// It captures out of paper, paused and cover open. The other fields vary while
// printing and between printers, so any value is accepted there.
var statusReplyFormat = regexp.MustCompile(
	`^\x02\w+,([01]),([01])(?:,\w+){9}\x03\r\n` +
		`\x02\w+,\w+,([01])(?:,\w+){8}\x03\r\n` +
		`\x02\w+,\w+\x03(?:\r\n)?$`)

// askStatus sends the status request and returns the reply up to the end of its
// third line, or whatever arrived within the time limit.
func askStatus(session printer.Session) ([]byte, error) {
	deadline := time.Now().Add(answerLimit)
	buf := make([]byte, 256)

	// Throw away a reply to an earlier request that came too late.
	for {
		_, err := session.ReadWithin(quietTime, buf)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			break
		}
		if err != nil {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, errors.New("it keeps sending other data")
		}
	}

	// Writing can take much longer than the limit if the printer is stuck.
	written := make(chan error, 1)
	go func() {
		_, err := session.Write([]byte("~HS"))
		written <- err
	}()
	select {
	case err := <-written:
		if err != nil {
			return nil, err
		}
	case <-time.After(time.Until(deadline)):
		return nil, fmt.Errorf("it didn't accept it within %v", answerLimit)
	}

	var answer []byte
	for bytes.Count(answer, []byte("\x03")) < 3 && len(answer) < maxStatusReply {
		n, err := session.ReadWithin(time.Until(deadline), buf)
		answer = append(answer, buf[:n]...)
		if errors.Is(err, os.ErrDeadlineExceeded) && len(answer) > 0 {
			break // what did arrive helps to explain the failure
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return nil, fmt.Errorf("nothing arrived within %v", answerLimit)
		}
		if err != nil {
			return nil, err
		}
	}
	return answer, nil
}
