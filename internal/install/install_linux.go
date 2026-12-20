// Package install puts the Helper in the user's own folders, starts it at every
// login, and undoes both.
package install

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"warehouse-barcode-helper/internal/instance"
)

const (
	name = "warehouse-barcode-helper"
	unit = name + ".service"

	// stopLimit is how long a running Helper may take to finish its job. It
	// matches TimeoutStopSec in the service.
	stopLimit = 10 * time.Minute
)

// The service starts the Helper. It is part of the graphical session, so it has
// the environment the tray and a text editor need. Its %h is the home folder,
// which systemd fills in without needing it escaped.
//
//go:embed warehouse-barcode-helper.service
var service []byte

// The autostart entry only starts the service, for desktops that don't start
// graphical-session.target. Starting it twice does nothing.
//
//go:embed warehouse-barcode-helper.desktop
var autostart []byte

// files are the places used, all in the user's own folders.
type files struct {
	program, service, enabled, autostart string
}

func userFiles() (files, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return files{}, err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return files{}, err
	}
	units := filepath.Join(config, "systemd", "user")
	return files{
		program:   filepath.Join(home, ".local", "bin", name),
		service:   filepath.Join(units, unit),
		enabled:   filepath.Join(units, "graphical-session.target.wants", unit),
		autostart: filepath.Join(config, "autostart", name+".desktop"),
	}, nil
}

// Install copies the running program into the user's folders, sets up starting
// at login, and starts the copy, which creates the settings file if missing. A
// Helper already running is stopped once its job has ended. Progress goes to out.
func Install(out io.Writer, settings string) error {
	if err := checkUser(); err != nil {
		return err
	}
	f, err := userFiles()
	if err != nil {
		return err
	}

	// Not the program's path, whose file may have been replaced since it started.
	program, err := os.Open("/proc/self/exe")
	if err != nil {
		return err
	}
	defer program.Close()
	if err := replaceFile(f.program, program, 0o755); err != nil {
		return fmt.Errorf("can't copy the program: %w", err)
	}
	if err := replaceFile(f.service, bytes.NewReader(service), 0o644); err != nil {
		return fmt.Errorf("can't set up starting at login: %w", err)
	}
	if err := replaceFile(f.autostart, bytes.NewReader(autostart), 0o644); err != nil {
		return fmt.Errorf("can't set up starting at login: %w", err)
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	if err := systemctl("enable", unit); err != nil {
		return fmt.Errorf("can't set up starting at login: %w", err)
	}

	if err := stop(out, f); err != nil {
		return err
	}
	systemctl("reset-failed", unit) // or earlier failures could count against this start
	if err := systemctl("start", unit); err != nil {
		return fmt.Errorf("installed, but the Helper didn't start: %w\nThe log says why: journalctl --user -u %s", err, name)
	}
	if _, err := os.Stat(settings); err != nil {
		return fmt.Errorf("the Helper is running, but its settings file isn't where this terminal expects it; XDG_CONFIG_HOME may differ from the desktop session's: %w", err)
	}

	fmt.Fprintf(out, `The Helper is installed and running, and starts at every login.
  Program:   %s
  Settings:  %s
  Log:       journalctl --user -u %s
  Uninstall: "%s" uninstall
`, f.program, settings, name, f.program)
	if systemctl("is-active", "graphical-session.target") != nil {
		fmt.Fprint(out, `
This session doesn't use graphical-session.target, so starting at login depends
on the desktop's own autostart. Check that the Helper runs after the next login.
`)
	}
	return nil
}

// Uninstall stops the Helper once its job has ended and removes everything
// Install added except the settings file.
func Uninstall(out io.Writer, settings string) error {
	if err := checkUser(); err != nil {
		return err
	}
	f, err := userFiles()
	if err != nil {
		return err
	}
	if err := stop(out, f); err != nil {
		return err
	}
	removed := false
	for _, path := range []string{f.enabled, f.autostart, f.service, f.program} {
		switch err := os.Remove(path); {
		case err == nil:
			removed = true
		case !errors.Is(err, fs.ErrNotExist):
			return err
		}
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	systemctl("reset-failed", unit) // forget a failed Helper; there is usually none

	if removed {
		fmt.Fprintln(out, "The Helper is uninstalled.")
	} else {
		fmt.Fprintln(out, "The Helper wasn't installed, so there was nothing to remove.")
	}
	if _, err := os.Stat(settings); err == nil {
		fmt.Fprintf(out, "  Settings kept: %s\n", settings)
	}
	return nil
}

// Started tells systemd, if it started this program, that the Helper is ready.
// Until then Install waits, so that it can report a Helper that fails to start.
func Started() {
	socket := os.Getenv("NOTIFY_SOCKET")
	if socket == "" {
		return
	}
	conn, err := net.Dial("unixgram", socket)
	if err == nil {
		defer conn.Close()
		_, err = conn.Write([]byte("READY=1"))
	}
	if err != nil {
		log.Printf("Can't tell systemd that the Helper has started: %v", err)
	}
}

// checkUser makes sure, before anything changes, that this is the user's own
// account with a systemd session.
func checkUser() error {
	if os.Geteuid() == 0 {
		return errors.New("run this without sudo, as the user who prints: the Helper belongs in that user's own folders")
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		return errors.New("the Helper needs systemd to start at login, but there is no systemctl on this computer")
	}
	if err := systemctl("show", "--property=Version"); err != nil {
		return fmt.Errorf("can't reach this user's systemd session, so nothing was changed; log in to the desktop as this user and run this in a terminal there: %w", err)
	}
	return nil
}

// stop ends the user's running Helper, whether the service or someone in a
// terminal started it, and waits for the job being sent.
func stop(out io.Writer, f files) error {
	pid, err := instance.Running()
	if err != nil {
		return err
	}
	if pid != 0 {
		fmt.Fprintln(out, "Stopping the running Helper. If it is sending a job, this waits for the job to end.")
	}
	// Also when none is running, since the service may be about to restart it.
	if _, err := os.Stat(f.service); err == nil {
		if err := systemctl("stop", unit); err != nil {
			return fmt.Errorf("can't stop the Helper: %w", err)
		}
	}

	signalled := 0
	for deadline := time.Now().Add(stopLimit); ; time.Sleep(100 * time.Millisecond) {
		pid, err := instance.Running()
		if err != nil || pid == 0 {
			return err
		}
		if pid != signalled { // only once, because a second signal would cut off the job
			if err := unix.Kill(pid, unix.SIGTERM); err != nil && err != unix.ESRCH {
				return fmt.Errorf("can't stop the Helper (process %d): %w", pid, err)
			}
			signalled = pid
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the Helper (process %d) hasn't stopped after %v; end it and run this again", pid, stopLimit)
		}
	}
}

func systemctl(args ...string) error {
	output, err := exec.Command("systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl --user %s: %w: %s", strings.Join(args, " "), err, bytes.TrimSpace(output))
	}
	return nil
}

// replaceFile puts a complete new file at path in one step. A program running
// from the old file isn't disturbed, even if it is the one being copied.
func replaceFile(path string, content io.Reader, mode fs.FileMode) error {
	folder := filepath.Dir(path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(folder, "."+name+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name()) // fails harmlessly once renamed
	_, err = io.Copy(temp, content)
	if err := errors.Join(err, temp.Chmod(mode), temp.Sync(), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
