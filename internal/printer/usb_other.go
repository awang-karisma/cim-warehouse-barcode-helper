//go:build !linux && !windows

package printer

import "errors"

var errUnsupported = errors.New("printing isn't supported on this operating system yet")

// USB is not available on this operating system yet.
type USB struct{}

func (USB) Find() ([]Printer, error) { return nil, errUnsupported }

func (USB) Open(Printer) (Session, error) { return nil, errUnsupported }
