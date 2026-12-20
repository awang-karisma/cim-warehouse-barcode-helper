//go:build !linux

// Package instance keeps a user from running two Helpers at once, because only
// one may use the Label Printer.
package instance

// Claim doesn't check anything on this operating system yet.
func Claim() error { return nil }
