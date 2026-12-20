package helper

import "net/http"

// Failure codes are part of the API: the web app picks its messages by them.
const (
	codeAddressNotAllowed   = "address_not_allowed"
	codeInvalidRequest      = "invalid_request"
	codeUnsupportedLanguage = "unsupported_language"
	codeRequestTooLarge     = "request_too_large"
	codePrinterNotFound     = "printer_not_found"
	codeOutOfPaper          = "out_of_paper"
	codeCoverOpen           = "cover_open"
	codePaused              = "paused"
	codePrinterNotAnswering = "printer_not_answering"
	codeInterrupted         = "interrupted"
	codeShuttingDown        = "shutting_down"

	// codeCallerGone is only seen in the log.
	codeCallerGone = "caller_gone"
)

// failure tells the caller why a request failed.
type failure struct {
	Code    string `json:"code"`
	Message string `json:"message"` // plain English, for logs
	// MayHaveSent says whether some labels may have printed, so the caller
	// knows when it is safe to offer a retry.
	MayHaveSent bool `json:"mayHaveSent"`
}

func httpStatus(code string) int {
	switch code {
	case codeAddressNotAllowed:
		return http.StatusForbidden
	case codeRequestTooLarge:
		return http.StatusRequestEntityTooLarge
	case codePrinterNotFound, codeOutOfPaper, codeCoverOpen, codePaused, codePrinterNotAnswering, codeShuttingDown:
		return http.StatusServiceUnavailable
	case codeInterrupted:
		return http.StatusBadGateway
	default:
		return http.StatusBadRequest
	}
}
