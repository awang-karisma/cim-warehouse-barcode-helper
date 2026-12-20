// Package instance keeps a user from running two Helpers at once, because only
// one may use the Label Printer.
package instance

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// held keeps the lock file open, and so locked, until the process ends.
var held *os.File

// Claim makes this process the user's only Helper until it ends, however it
// ends. It fails if another Helper is running, whatever its settings or port.
func Claim() error {
	file, err := openLock()
	if err != nil {
		return err
	}
	lock := wholeFile()
	err = unix.FcntlFlock(file.Fd(), unix.F_SETLK, &lock)
	if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EACCES) {
		pid, _ := holder(file)
		file.Close()
		return fmt.Errorf("another Helper is already running (process %d), so this one won't start", pid)
	}
	if err != nil {
		file.Close()
		return fmt.Errorf("can't lock %s: %w", file.Name(), err)
	}
	held = file
	return nil
}

// Running returns the process of the user's running Helper, or 0 if there is none.
func Running() (pid int, err error) {
	file, err := openLock()
	if err != nil {
		return 0, err
	}
	defer file.Close()
	return holder(file)
}

// openLock opens the lock file, which is never removed: a Helper could
// otherwise lock a new one while another still holds the old one.
func openLock() (*os.File, error) {
	folder := os.Getenv("XDG_RUNTIME_DIR")
	if folder == "" {
		folder = fmt.Sprintf("/run/user/%d", os.Getuid())
	}
	file, err := os.OpenFile(filepath.Join(folder, "warehouse-barcode-helper.lock"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("can't check whether another Helper is running: %w", err)
	}
	return file, nil
}

// holder asks the kernel who has the lock, so it is never out of date.
func holder(file *os.File) (pid int, err error) {
	lock := wholeFile()
	if err := unix.FcntlFlock(file.Fd(), unix.F_GETLK, &lock); err != nil {
		return 0, fmt.Errorf("can't check whether another Helper is running: %w", err)
	}
	if lock.Type == unix.F_UNLCK {
		return 0, nil
	}
	return int(lock.Pid), nil
}

func wholeFile() unix.Flock_t {
	return unix.Flock_t{Type: unix.F_WRLCK, Whence: io.SeekStart}
}
