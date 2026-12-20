package helper

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

// pollInterval is how often the settings file is read. Polling its contents
// works the same however an editor saves it, and also through symbolic links
// and when the folder itself is replaced. A change counts once two reads in a
// row agree, so that a half-finished save is ignored.
const pollInterval = 250 * time.Millisecond

// settingsFile remembers what the last looks at the settings file found.
type settingsFile struct {
	path    string
	seen    contents // last look
	handled contents // last one applied or reported

	portInUse bool // the port in the settings couldn't be used yet
}

// contents is what one look at the settings file found, kept comparable.
type contents struct {
	data    string
	problem string // why it couldn't be read, or empty
}

func (f *settingsFile) read() contents {
	data, err := os.ReadFile(f.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return contents{problem: "the file is missing"}
	case err != nil:
		return contents{problem: err.Error()}
	}
	return contents{data: string(data)}
}

func (c contents) parse() (*settings, error) {
	if c.problem != "" {
		return nil, errors.New(c.problem)
	}
	return parseSettings([]byte(c.data))
}

// loadSettings makes the first look at the settings file, creating it if
// missing. It returns nil if there are no valid settings.
func (h *Helper) loadSettings() *settings {
	f := &h.settingsFile
	createErr := createSettings(f.path)
	f.seen = f.read()
	f.handled = f.seen
	s, err := f.seen.parse()
	if err != nil {
		if createErr != nil {
			err = createErr
		}
		h.reportSettings(err)
		return nil
	}
	h.settings.Store(s)
	return s
}

// reload applies the settings file if it has changed. If the port changed, it
// returns the listener that replaces the current one.
//
// If the new port is in use, the Helper stays on the old one, but the other
// changes still apply: a removed web address must not go on printing because of
// an unrelated problem. The new port is tried again at every look, so freeing
// it needs no second save.
func (h *Helper) reload() net.Listener {
	f := &h.settingsFile
	now := f.read()
	settled := now == f.seen
	f.seen = now
	if !settled || now == f.handled && !f.portInUse {
		return nil
	}
	f.handled, f.portInUse = now, false

	s, err := now.parse()
	if err != nil {
		h.reportSettings(err)
		return nil
	}
	var moved net.Listener
	current := h.listener.Addr().(*net.TCPAddr).Port
	if s.Port != current {
		if moved, err = listen(s.Port); err != nil {
			f.portInUse = true
			h.settings.Store(s)
			h.reportSettings(fmt.Errorf("can't use port %d, so the Helper stays on port %d: %w", s.Port, current, err))
			return nil
		}
		h.stateMu.Lock()
		h.listener = moved
		h.stateMu.Unlock()
	}
	h.settings.Store(s)
	h.reportSettings(nil)
	log.Printf("Settings applied; listening on http://%s", h.Addr())
	return moved
}

// SettingsError returns what is wrong with the settings file, or nil once it is
// fixed.
func (h *Helper) SettingsError() error {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	return h.settingsErr
}

// reportSettings records the result of reading the settings file. It logs an
// error only when it differs from the last one.
func (h *Helper) reportSettings(err error) {
	if err != nil {
		err = fmt.Errorf("%s: %w", h.settingsFile.path, err)
	}
	h.stateMu.Lock()
	defer h.stateMu.Unlock() // after logging, so whoever sees the error finds it in the log
	previous := h.settingsErr
	h.settingsErr = err
	if err != nil && (previous == nil || previous.Error() != err.Error()) {
		log.Printf("Settings error in %v", err)
	}
}

type settingsKey struct{}

// withSettings ties a request to the settings it arrived under, so that a save
// doesn't change them halfway.
func withSettings(r *http.Request, s *settings) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), settingsKey{}, s))
}

func settingsFor(r *http.Request) *settings {
	return r.Context().Value(settingsKey{}).(*settings)
}
