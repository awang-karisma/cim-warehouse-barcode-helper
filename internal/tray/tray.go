// Package tray shows the Helper in the desktop's tray, with a menu of Status,
// Settings and Quit. The Helper works the same without it.
package tray

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"runtime"
	"time"

	"fyne.io/systray"

	"warehouse-barcode-helper/internal/helper"
)

const name = "Warehouse Barcode Helper"

const (
	// checkInterval is how long to wait between asking the printer for its
	// status. Not every tray says when its menu opens, so the status is kept
	// current all the time. Asking opens the printer and a new job waits for it:
	// about 0.1 seconds, or 2 if the printer is silent. At this interval few jobs
	// meet a check, and a fixed problem still clears while someone looks.
	checkInterval = 10 * time.Second
	// refreshInterval is how often to look at what doesn't need the printer: the
	// settings error, and whether a job is still printing.
	refreshInterval = time.Second
	// maxStatusLength keeps the menu from getting too wide, in characters. The
	// log has settings errors in full.
	maxStatusLength = 90
)

// icon is a label with a barcode, white with a dark edge so that it shows on
// light and dark panels. Its 64 pixels scale evenly to 16 and 32.
//
//go:embed icon.png
var icon []byte

// Start shows the tray in the background once the desktop has one. Quit in its
// menu calls quit, which should end ctx.
func Start(ctx context.Context, h *helper.Helper, settingsPath string, quit func()) {
	go func() {
		if !waitForTray(ctx) {
			return
		}
		runtime.LockOSThread() // Windows delivers a tray's events to one thread
		systray.Run(func() { fill(ctx, h, settingsPath, quit) }, nil)
	}()
}

// fill adds the icon and menu, and keeps the status current in the background.
func fill(ctx context.Context, h *helper.Helper, settingsPath string, quit func()) {
	systray.SetIcon(icon)
	systray.SetTitle(name)
	status := systray.AddMenuItem("Status: checking the printer", "")
	status.Disable() // only text
	settings := systray.AddMenuItem("Settings", "")
	stop := systray.AddMenuItem("Quit", "")

	// A click is lost unless something is waiting for it.
	go func() {
		for range settings.ClickedCh {
			go func() {
				if err := openInEditor(settingsPath); err != nil {
					log.Printf("Can't open the settings in a text editor, so open %s yourself: %v", settingsPath, err)
				}
			}()
		}
	}()
	go func() {
		for range stop.ClickedCh {
			quit()
		}
	}()
	go showStatus(ctx, h, func(text string) {
		status.SetTitle(menuText("Status: " + text))
		systray.SetTooltip(name + ": " + text)
	})
}

// showStatus calls show whenever the status changes, until ctx ends.
func showStatus(ctx context.Context, h *helper.Helper, show func(string)) {
	var shown string
	var printer helper.PrinterStatus
	var nextCheck time.Time
	for {
		var text string
		if err := h.SettingsError(); err != nil {
			text = settingsProblem(err)
			nextCheck = time.Time{} // ask as soon as it's fixed
		} else {
			if !time.Now().Before(nextCheck) {
				printer = h.PrinterStatus(ctx)
				nextCheck = time.Now().Add(checkInterval)
				if printer.Busy {
					nextCheck = time.Time{} // this didn't open the printer
				}
			}
			text = printerText(printer)
		}
		if text = shorten(text); text != shown && ctx.Err() == nil {
			show(text)
			shown = text
		}
		select {
		case <-ctx.Done():
			show("quitting after the current job")
			return
		case <-time.After(refreshInterval):
		}
	}
}

func printerText(s helper.PrinterStatus) string {
	switch {
	case s.Busy:
		return "printing"
	case s.Code == "":
		return "ready"
	case s.Code == "printer_not_answering":
		return "the printer isn't answering" // the message is too technical
	default:
		return s.Message
	}
}

func settingsProblem(err error) string {
	// Without the file's path, which comes first and is long.
	if cause := errors.Unwrap(err); cause != nil {
		err = cause
	}
	return "settings error: " + err.Error()
}

func shorten(text string) string {
	if all := []rune(text); len(all) > maxStatusLength {
		return string(all[:maxStatusLength-1]) + "…"
	}
	return text
}
