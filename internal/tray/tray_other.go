//go:build !linux

package tray

import (
	"context"
	"errors"
	"log"
)

// waitForTray reports that there is no tray on this operating system yet.
func waitForTray(context.Context) bool {
	log.Print("The tray isn't supported on this operating system yet, but printing works without it.")
	return false
}

func menuText(text string) string { return text }

func openInEditor(string) error {
	return errors.New("not supported on this operating system yet")
}
