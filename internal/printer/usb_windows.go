package printer

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

// Windows' own USB printer driver, usbprint.sys, offers each USB printer as a
// device under this interface, whatever printer driver is installed. Using it
// directly skips the print queue, which would give no way to read a reply.
var usbPrinters = windows.GUID{Data1: 0x28d78fad, Data2: 0x5a12, Data3: 0x11d1, Data4: [8]byte{0xae, 0x5b, 0x00, 0x00, 0xf8, 0x03, 0xa8, 0xc2}}

const (
	getDeviceID = 0x220034 // IOCTL_USBPRINT_GET_1284_ID

	chunkSize = 8192
	// stallLimit is how long a printer may take to accept one chunk. It is long
	// because a printer with a full buffer first prints labels to make room.
	stallLimit = 60 * time.Second
	// deviceIDLimit is how long a printer may take to say what it is.
	deviceIDLimit = 2 * time.Second
)

// USB connects to printers through Windows' USB printer device.
type USB struct{}

func (USB) Find() ([]Printer, error) {
	paths, err := windows.CM_Get_Device_Interface_List("", &usbPrinters, windows.CM_GET_DEVICE_INTERFACE_LIST_PRESENT)
	if err != nil {
		return nil, err
	}
	var found []Printer
	var problems []error
	for _, path := range paths {
		if path == "" {
			continue
		}
		id, err := readDeviceID(path)
		if err != nil {
			problems = append(problems, fmt.Errorf("can't ask a USB printer what it is: %w", err))
			continue
		}
		name, zpl := parseDeviceID(id)
		found = append(found, Printer{Name: name, Path: path, ZPL: zpl})
	}
	if len(found) == 0 {
		return nil, errors.Join(problems...)
	}
	return found, nil
}

func readDeviceID(path string) (string, error) {
	s, err := openUSB(path)
	if err != nil {
		return "", err
	}
	defer s.Close()
	buf := make([]byte, 1024)
	n, err := s.transfer(deviceIDLimit, buf, func(o *windows.Overlapped) error {
		return windows.DeviceIoControl(s.device, getDeviceID, nil, 0, &buf[0], uint32(len(buf)), nil, o)
	})
	if err != nil {
		return "", err
	}
	id := buf[:n]
	if n >= 2 && id[0] < ' ' {
		id = id[2:] // the length, which comes first
	}
	return string(id), nil
}

func (USB) Open(p Printer) (Session, error) { return openUSB(p.Path) }

func openUSB(path string) (*usbSession, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	device, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return nil, err
	}
	return &usbSession{device: device}, nil
}

type usbSession struct {
	device windows.Handle
	unread []byte // received but not returned yet

	mu        sync.Mutex
	closed    bool
	transfers sync.WaitGroup
}

// Close ends transfers still going.
func (s *usbSession) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return os.ErrClosed
	}
	s.closed = true
	s.mu.Unlock()
	windows.CancelIoEx(s.device, nil) // fails harmlessly if there are none
	s.transfers.Wait()
	return windows.CloseHandle(s.device)
}

func (s *usbSession) Write(data []byte) (int, error) {
	sent := 0
	for sent < len(data) {
		chunk := data[sent:min(sent+chunkSize, len(data))]
		n, err := s.transfer(stallLimit, chunk, func(o *windows.Overlapped) error {
			return windows.WriteFile(s.device, chunk, nil, o)
		})
		sent += n
		switch {
		case errors.Is(err, os.ErrDeadlineExceeded):
			return sent, fmt.Errorf("it accepted nothing for %v", stallLimit)
		case err != nil:
			return sent, err
		case n == 0:
			return sent, errors.New("it accepted nothing")
		}
	}
	return sent, nil
}

func (s *usbSession) ReadWithin(limit time.Duration, buf []byte) (int, error) {
	deadline := time.Now().Add(limit)
	for len(s.unread) == 0 {
		// Room for whole USB packets, whatever the size of buf.
		packet := make([]byte, 4096)
		n, err := s.transfer(max(0, time.Until(deadline)), packet, func(o *windows.Overlapped) error {
			return windows.ReadFile(s.device, packet, nil, o)
		})
		s.unread = packet[:n]
		if n > 0 {
			break
		}
		if err != nil {
			return 0, err
		}
		// A printer may send an empty packet, which isn't the end of its data.
		if !time.Now().Before(deadline) {
			return 0, os.ErrDeadlineExceeded
		}
		time.Sleep(10 * time.Millisecond)
	}
	n := copy(buf, s.unread)
	s.unread = s.unread[n:]
	return n, nil
}

// transfer starts a transfer that uses buf and waits for it to end, or cancels
// it at the limit. It returns how many bytes were transferred in either case.
func (s *usbSession) transfer(limit time.Duration, buf []byte, start func(*windows.Overlapped) error) (int, error) {
	done, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(done)
	overlapped := &windows.Overlapped{HEvent: done}
	// Windows goes on using both after start returns.
	var pinner runtime.Pinner
	defer pinner.Unpin()
	pinner.Pin(overlapped)
	pinner.Pin(&buf[0])

	// Starting under the lock means Close can't miss this transfer.
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return 0, os.ErrClosed
	}
	err = start(overlapped)
	if err != nil && !errors.Is(err, windows.ERROR_IO_PENDING) {
		s.mu.Unlock()
		return 0, err
	}
	s.transfers.Add(1)
	s.mu.Unlock()
	defer s.transfers.Done()

	event, waitErr := windows.WaitForSingleObject(done, uint32((limit+time.Millisecond-1)/time.Millisecond))
	ended := waitErr == nil && event == windows.WAIT_OBJECT_0
	if !ended {
		windows.CancelIoEx(s.device, overlapped) // fails harmlessly if it has just ended
	}
	var n uint32
	err = windows.GetOverlappedResult(s.device, overlapped, &n, true)
	if !ended && errors.Is(err, windows.ERROR_OPERATION_ABORTED) {
		err = os.ErrDeadlineExceeded
	}
	return int(n), err
}
