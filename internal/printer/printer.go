// Package printer connects the Helper to the USB printers on a Print Station.
package printer

import (
	"io"
	"time"
)

// Printer is a connected USB printer.
type Printer struct {
	Name string // manufacturer and model, such as "KASSEN E4602"
	Path string // where the operating system finds it, such as "/dev/usb/lp0"
	ZPL  bool   // identifies itself as a ZPL printer
}

// Connection is all the Helper knows about the operating system's printing.
type Connection interface {
	// Find lists the USB printers connected right now.
	Find() ([]Printer, error)
	// Open gets a printer ready to receive data. If it fails, nothing was sent.
	// Write returns once the printer has accepted all the data, or has accepted
	// nothing for too long. After a failed Write, some data may have been sent.
	Open(Printer) (Session, error)
}

// Session is an open printer. Closing it doesn't wait for a Write still going.
type Session interface {
	io.WriteCloser
	// ReadWithin waits for the printer to send something and returns at least
	// one byte of it, often only part of a reply. If nothing arrives within the
	// limit, the error is os.ErrDeadlineExceeded.
	ReadWithin(limit time.Duration, buf []byte) (int, error)
}
