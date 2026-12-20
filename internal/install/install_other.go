//go:build !linux

// Package install puts the Helper in the user's own folders, starts it at every
// login, and undoes both.
package install

import (
	"errors"
	"io"
)

var errUnsupported = errors.New("installing isn't supported on this operating system yet")

// Install is not available on this operating system yet.
func Install(out io.Writer, settings string) error { return errUnsupported }

// Uninstall is not available on this operating system yet.
func Uninstall(out io.Writer, settings string) error { return errUnsupported }

// Started does nothing on this operating system yet.
func Started() {}
