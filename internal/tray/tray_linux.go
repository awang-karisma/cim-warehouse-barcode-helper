package tray

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"syscall"

	"github.com/godbus/dbus/v5"
)

// watcher is the D-Bus name that a desktop's tray has while it is running.
const watcher = "org.kde.StatusNotifierWatcher"

// waitForTray waits until the desktop has a tray, and logs once if it has none
// yet. After that, systray itself comes back when the tray restarts. It returns
// false if there can be no tray or ctx ended.
func waitForTray(ctx context.Context) bool {
	bus, err := dbus.SessionBusPrivateNoAutoStartup(dbus.WithContext(ctx))
	if err == nil {
		defer bus.Close()
		if err = bus.Auth(nil); err == nil {
			err = bus.Hello()
		}
	}
	// Listening starts before asking, so a tray that starts in between is seen.
	changes := make(chan *dbus.Signal, 10)
	if err == nil {
		bus.Signal(changes)
		err = bus.AddMatchSignal(
			dbus.WithMatchSender("org.freedesktop.DBus"),
			dbus.WithMatchInterface("org.freedesktop.DBus"),
			dbus.WithMatchMember("NameOwnerChanged"),
			dbus.WithMatchArg(0, watcher),
		)
	}
	var running bool
	if err == nil {
		err = bus.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, watcher).Store(&running)
	}
	switch {
	case ctx.Err() != nil:
		return false
	case err != nil:
		log.Printf("The tray is missing, but printing works without it: can't reach the desktop session: %v", err)
		return false
	case running:
		return true
	}
	log.Print("The tray is missing, but printing works without it. The icon appears if a tray starts.")
	for change := range changes { // closed when ctx ends or the desktop session does
		var name, before, after string
		if dbus.Store(change.Body, &name, &before, &after) == nil && name == watcher && after != "" {
			return true
		}
	}
	return false
}

// menuText keeps underscores, which otherwise mark a menu item's shortcut key.
func menuText(text string) string { return strings.ReplaceAll(text, "_", "__") }

// openInEditor opens a file in the default program for plain text. xdg-open
// would look for one for YAML, which many desktops don't have, and then try a
// web browser.
func openInEditor(path string) error {
	out, err := exec.Command("xdg-mime", "query", "default", "text/plain").Output()
	if err != nil {
		return fmt.Errorf("can't look up the default text editor: %w", err)
	}
	editor := strings.TrimSpace(string(out))
	if editor == "" {
		return errors.New("no default program is set for text/plain")
	}
	cmd := exec.Command("gtk-launch", editor, path)
	if _, err := exec.LookPath("gtk-launch"); err != nil {
		cmd = exec.Command("xdg-open", path)
	}
	// Its own session, so that Ctrl+C for the Helper doesn't end the editor.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Run(); err != nil { // may last until the editor is closed
		return fmt.Errorf("%s with %s: %w", cmd.Args[0], editor, err)
	}
	return nil
}
