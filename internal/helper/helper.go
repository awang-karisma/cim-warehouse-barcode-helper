// Package helper delivers print data from listed web addresses to the Label
// Printer unchanged, through an HTTP service on the loopback address.
package helper

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"warehouse-barcode-helper/internal/printer"
)

// Version is reported by the status request.
const Version = "0.1.0"

// Helper is the local HTTP service with its settings and printer connection.
type Helper struct {
	settings settings
	conn     printer.Connection
	listener net.Listener
	queue    queue
}

// New reads the settings file and starts listening on the loopback address.
func New(settingsPath string, conn printer.Connection) (*Helper, error) {
	s, err := loadSettings(settingsPath)
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Port)))
	if err != nil {
		return nil, fmt.Errorf("can't listen for requests: %w", err)
	}
	return &Helper{settings: s, conn: conn, listener: listener}, nil
}

// Addr is the address the Helper listens on.
func (h *Helper) Addr() string { return h.listener.Addr().String() }

// Serve answers requests until ctx ends, then lets requests in progress finish.
func (h *Helper) Serve(ctx context.Context) error {
	// No ReadTimeout: it would also cancel the request while a long job is sent.
	server := &http.Server{Handler: h.handler(), ReadHeaderTimeout: 10 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(h.listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		return server.Shutdown(context.Background())
	}
}
