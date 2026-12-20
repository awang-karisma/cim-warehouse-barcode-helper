package printer

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// The kernel's usblp driver hands the printer at most this much at a time.
const chunkSize = 8192

// stallLimit is how long a printer may take to accept one chunk. It is long
// because a printer with a full buffer first prints labels to make room.
const stallLimit = 60 * time.Second

// USB connects to printers through the kernel's USB printer device, without CUPS.
type USB struct{}

func (USB) Find() ([]Printer, error) {
	devices, err := filepath.Glob("/sys/class/usbmisc/lp*")
	if err != nil {
		return nil, err
	}
	var found []Printer
	for _, device := range devices {
		id, err := os.ReadFile(filepath.Join(device, "device/ieee1284_id"))
		if err != nil {
			continue // just unplugged, or it doesn't identify itself
		}
		name, zpl := parseDeviceID(string(id))
		found = append(found, Printer{Name: name, Path: "/dev/usb/" + filepath.Base(device), ZPL: zpl})
	}
	return found, nil
}

// parseDeviceID reads an IEEE 1284 ID, such as
// "MANUFACTURER:KASSEN;MODEL:E4602;ACTIVE COMMAND:ZPL". The command may have
// more after ZPL, such as a version.
func parseDeviceID(id string) (name string, zpl bool) {
	var maker, model string
	for field := range strings.SplitSeq(id, ";") {
		key, value, _ := strings.Cut(field, ":")
		value = strings.TrimSpace(value)
		switch strings.ToUpper(strings.TrimSpace(key)) {
		case "MANUFACTURER", "MFG":
			maker = value
		case "MODEL", "MDL":
			model = value
		case "COMMAND SET", "CMD", "ACTIVE COMMAND":
			zpl = zpl || strings.Contains(strings.ToUpper(value), "ZPL")
		}
	}
	return strings.TrimSpace(maker + " " + model), zpl
}

func (USB) Open(p Printer) (io.WriteCloser, error) {
	// Not os.OpenFile, which would switch the device to non-blocking writes.
	// Those return before the printer has accepted the data and hide errors.
	fd, err := unix.Open(p.Path, unix.O_RDWR|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.EBUSY) {
		return nil, errors.New("another program is using it")
	}
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: p.Path, Err: err}
	}
	return usbSession{os.NewFile(uintptr(fd), p.Path)}, nil
}

type usbSession struct{ file *os.File }

// Close lets a chunk the printer is still holding up finish in the background;
// the printer can't be opened again until then.
func (s usbSession) Close() error { return s.file.Close() }

func (s usbSession) Write(data []byte) (int, error) {
	// A blocked write can't be given a deadline, so it runs on its own. The
	// channel has room for every chunk, so it never waits for this function.
	accepted := make(chan error, len(data)/chunkSize+1)
	go func() {
		// A signal would cut a write short without telling how much was sent.
		// The thread is never unlocked, so it ends with this goroutine.
		runtime.LockOSThread()
		var all unix.Sigset_t
		for i := range all.Val {
			all.Val[i] = ^all.Val[i]
		}
		if err := unix.PthreadSigmask(unix.SIG_SETMASK, &all, nil); err != nil {
			accepted <- err
			return
		}
		for rest := data; len(rest) > 0; {
			n, err := s.file.Write(rest[:min(chunkSize, len(rest))])
			accepted <- err
			if err != nil {
				return
			}
			rest = rest[n:]
		}
	}()

	sent := 0
	for sent < len(data) {
		select {
		case err := <-accepted:
			if err != nil {
				return sent, err
			}
			sent = min(sent+chunkSize, len(data))
		case <-time.After(stallLimit):
			return sent, fmt.Errorf("it accepted nothing for %v", stallLimit)
		}
	}
	return sent, nil
}
