// Package helper delivers print data from listed web addresses to the Label
// Printer unchanged, through an HTTP service on the loopback address.
package helper

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"warehouse-barcode-helper/internal/printer"
)

// Version is reported by the status request. Release builds set it with -ldflags
// to the version that semantic-release planned.
var Version = "0.0.0-dev"

// Helper is the local HTTP service with its settings and printer connection.
type Helper struct {
	settings     atomic.Pointer[settings] // nil until the file has been valid once
	settingsFile settingsFile
	conn         printer.Connection
	queue        queue // shared by the old and new server while the port changes

	stateMu     sync.Mutex // guards the fields below
	listener    net.Listener
	settingsErr error
}

// New reads the settings file, creating it if missing, and starts listening on
// the loopback address. If the file is invalid, the Helper listens on the
// default port and refuses every request until the file is fixed.
func New(settingsPath string, conn printer.Connection) (*Helper, error) {
	h := &Helper{
		conn:         conn,
		queue:        queue{closing: make(chan struct{})},
		settingsFile: settingsFile{path: settingsPath},
	}
	port := defaultPort
	if s := h.loadSettings(); s != nil {
		port = s.Port
	}
	listener, err := listen(port)
	if err != nil {
		return nil, fmt.Errorf("can't listen for requests: %w", err)
	}
	h.listener = listener
	return h, nil
}

func listen(port int) (net.Listener, error) {
	return net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
}

// Addr is the address the Helper listens on. It changes with the port in the
// settings.
func (h *Helper) Addr() string {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	return h.listener.Addr().String()
}

// Serve answers requests and applies saved settings until ctx ends. It then
// drops the jobs still waiting and lets the one being sent finish. A Helper
// serves only once.
func (h *Helper) Serve(ctx context.Context) error {
	var retiring sync.WaitGroup // servers on earlier ports, finishing their requests
	defer retiring.Wait()
	server, failed := h.startServer(h.listener)
	for {
		select {
		case err := <-failed:
			return err
		case <-ctx.Done():
			h.queue.dropJobs()
			return server.Shutdown(context.Background())
		case <-time.After(pollInterval):
			if listener := h.reload(); listener != nil {
				old := server
				server, failed = h.startServer(listener)
				retiring.Go(func() { old.Shutdown(context.Background()) })
			}
		}
	}
}

func (h *Helper) startServer(listener net.Listener) (*http.Server, <-chan error) {
	// No ReadTimeout: it would also cancel the request while a long job is sent.
	server := &http.Server{Handler: h.handler(), ReadHeaderTimeout: 10 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	return server, failed
}
