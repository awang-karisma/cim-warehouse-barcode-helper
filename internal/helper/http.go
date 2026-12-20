package helper

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
)

// maxRequestSize limits a print request's JSON body.
const maxRequestSize = 10 << 20

type statusReply struct {
	Version string   `json:"version"`
	Printer *string  `json:"printer"`
	Ready   bool     `json:"ready"`
	Busy    bool     `json:"busy"` // printing, so a new job would wait its turn
	Error   *failure `json:"error,omitzero"`
}

type printRequest struct {
	Language string `json:"language"`
	Data     string `json:"data"`
}

type printReply struct {
	Printer string `json:"printer"`
}

type failureReply struct {
	Error *failure `json:"error"`
}

func (h *Helper) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/status", h.status)
	mux.HandleFunc("POST /v1/print", h.print)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		message := fmt.Sprintf("there is no %s %s", r.Method, r.URL.Path)
		reply(w, http.StatusNotFound, failureReply{&failure{Code: codeInvalidRequest, Message: message}})
	})
	return h.listedOnly(mux)
}

// listedOnly passes on requests from the web addresses in the settings, and
// answers their preflight checks.
func (h *Helper) listedOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Vary", "Origin")
		// A website can point its own domain at this computer, but the browser
		// then sends that domain as the Host.
		if !ownHost(r) {
			refuse(w, &failure{Code: codeAddressNotAllowed, Message: fmt.Sprintf("%q isn't the Helper's own address", r.Host)})
			return
		}
		s := h.settings.Load()
		if s == nil {
			// The web addresses are unknown, so this is the same refusal as for
			// an unlisted one. No web page can read it; the log has the details.
			refuse(w, &failure{Code: codeAddressNotAllowed, Message: "the settings file has an error, so no web address is allowed until it's fixed"})
			return
		}
		origin := r.Header.Get("Origin")
		if !slices.Contains(s.AllowedAddresses, origin) {
			refuse(w, &failure{Code: codeAddressNotAllowed, Message: fmt.Sprintf("the web address %q isn't listed in the settings", origin)})
			return
		}
		header.Set("Access-Control-Allow-Origin", origin)
		if r.Method != http.MethodOptions {
			next.ServeHTTP(w, withSettings(r, s))
			return
		}
		header.Set("Access-Control-Allow-Methods", "GET, POST")
		header.Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
			header.Set("Access-Control-Allow-Private-Network", "true")
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

// ownHost reports whether the request's Host is the loopback address and port
// it arrived on.
func ownHost(r *http.Request) bool {
	local := r.Context().Value(http.LocalAddrContextKey).(net.Addr).String()
	_, port, _ := net.SplitHostPort(local)
	return r.Host == local || r.Host == "localhost:"+port
}

func (h *Helper) status(w http.ResponseWriter, r *http.Request) {
	status := statusReply{Version: Version}
	if p, fail := h.findPrinter(settingsFor(r)); fail != nil {
		status.Error = fail
	} else {
		status.Printer = &p.Name
		status.Busy, status.Error = h.checkInTurn(r.Context(), p)
		status.Ready = status.Error == nil
	}
	reply(w, http.StatusOK, status)
}

func (h *Helper) print(w http.ResponseWriter, r *http.Request) {
	req, fail := readPrintRequest(w, r)
	if fail != nil {
		refuse(w, fail)
		return
	}
	p, fail := h.deliverInTurn(r.Context(), settingsFor(r), []byte(req.Data))
	if fail != nil {
		refuse(w, fail)
		return
	}
	reply(w, http.StatusOK, printReply{p.Name})
}

func readPrintRequest(w http.ResponseWriter, r *http.Request) (req printRequest, fail *failure) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestSize))
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		// Take in some of the rest, so that the browser gets to read the reply.
		io.CopyN(io.Discard, r.Body, 10*maxRequestSize)
		return req, &failure{Code: codeRequestTooLarge, Message: fmt.Sprintf("the request is larger than %d bytes", maxRequestSize)}
	}
	if err != nil {
		return req, &failure{Code: codeInvalidRequest, Message: fmt.Sprintf("can't read the request: %v", err)}
	}
	// This also refuses text that isn't valid Unicode, which couldn't be
	// delivered unchanged.
	if err := json.Unmarshal(body, &req); err != nil {
		return req, &failure{Code: codeInvalidRequest, Message: fmt.Sprintf("the request isn't valid JSON: %v", err)}
	}
	if req.Language == "" || req.Data == "" {
		return req, &failure{Code: codeInvalidRequest, Message: "the request needs a language and data"}
	}
	if req.Language != "zpl" {
		return req, &failure{Code: codeUnsupportedLanguage, Message: fmt.Sprintf("the printer language %q isn't supported, only zpl", req.Language)}
	}
	return req, nil
}

func refuse(w http.ResponseWriter, fail *failure) {
	reply(w, httpStatus(fail.Code), failureReply{fail})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store") // an old status would mislead
	w.WriteHeader(status)
	json.MarshalWrite(w, body) // a failure here means the caller has gone away
}
