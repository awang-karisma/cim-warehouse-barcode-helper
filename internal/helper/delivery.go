package helper

import (
	"context"
	"fmt"
	"strings"

	"warehouse-barcode-helper/internal/printer"
)

// deliver sends data to the Label Printer unchanged and returns the printer used.
// Once sending has started it goes on to the end, even if the caller leaves.
func (h *Helper) deliver(ctx context.Context, data []byte) (printer.Printer, *failure) {
	p, fail := h.findPrinter()
	if fail != nil {
		return p, fail
	}
	session, err := h.conn.Open(p)
	if err != nil {
		return p, &failure{Code: codePrinterNotAnswering, Message: fmt.Sprintf("can't open %s: %v", p.Name, err)}
	}
	defer session.Close()
	if ctx.Err() != nil {
		return p, callerGone()
	}
	if _, err := session.Write(data); err != nil {
		return p, &failure{
			Code:        codeInterrupted,
			Message:     fmt.Sprintf("%s stopped accepting data, so some labels may have printed: %v", p.Name, err),
			MayHaveSent: true,
		}
	}
	return p, nil
}

// findPrinter looks up the printer named in the settings, or else the only
// connected ZPL printer.
func (h *Helper) findPrinter() (printer.Printer, *failure) {
	notFound := func(format string, args ...any) (printer.Printer, *failure) {
		return printer.Printer{}, &failure{Code: codePrinterNotFound, Message: fmt.Sprintf(format, args...)}
	}

	connected, err := h.conn.Find()
	if err != nil {
		return notFound("can't look for USB printers: %v", err)
	}
	chosen := h.settings.Printer
	var matches []printer.Printer
	for _, p := range connected {
		if chosen == "" && p.ZPL || chosen != "" && strings.EqualFold(p.Name, chosen) {
			matches = append(matches, p)
		}
	}
	switch {
	case len(matches) == 1:
		return matches[0], nil
	case len(connected) == 0:
		return notFound("no USB printer is connected and switched on")
	case len(matches) == 0 && chosen != "":
		return notFound("the printer in the settings, %q, isn't connected; found: %s", chosen, names(connected))
	case len(matches) == 0:
		return notFound("no connected USB printer identifies itself as ZPL; found: %s", names(connected))
	case chosen != "":
		return notFound("several connected printers are named %q; leave only one connected", chosen)
	default:
		return notFound("several ZPL printers are connected: %s; choose one in the settings", names(matches))
	}
}

func names(printers []printer.Printer) string {
	var all []string
	for _, p := range printers {
		all = append(all, p.Name)
	}
	return strings.Join(all, ", ")
}
