package helper

import "context"

// PrinterStatus is whether the Label Printer is ready, for the tray.
type PrinterStatus struct {
	Busy    bool   // printing, so a new job would wait its turn
	Code    string // failure code of the problem, or empty when ready
	Message string // the problem in plain English
}

// PrinterStatus finds out what GET /v1/status would reply. It opens the printer,
// unless a job is using it or waiting for it.
func (h *Helper) PrinterStatus(ctx context.Context) PrinterStatus {
	s := h.settings.Load()
	if s == nil {
		return PrinterStatus{Code: codePrinterNotFound, Message: "the settings file has an error"}
	}
	now := h.currentStatus(ctx, s)
	if now.Error != nil {
		return PrinterStatus{Code: now.Error.Code, Message: now.Error.Message}
	}
	return PrinterStatus{Busy: now.Busy}
}

func (h *Helper) currentStatus(ctx context.Context, s *settings) statusReply {
	status := statusReply{Version: Version}
	p, fail := h.findPrinter(s)
	if fail != nil {
		status.Error = fail
		return status
	}
	status.Printer = &p.Name
	status.Busy, status.Error = h.checkInTurn(ctx, p)
	status.Ready = status.Error == nil
	return status
}
