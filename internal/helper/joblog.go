package helper

import "log/slog"

// logJob records how a job of size bytes ended. The default logger adds the
// time and writes to stderr.
//
// It is only for jobs, not for refused requests: the JSON errors of those quote
// the request, which could put print data in the log.
func logJob(size int, fail *failure) {
	switch {
	case fail == nil:
		slog.Info("job", "bytes", size, "result", "sent")
	case fail.Code == codeCallerGone || fail.Code == codeShuttingDown:
		slog.Warn("job", "bytes", size, "result", "dropped", "code", fail.Code, "message", fail.Message)
	default:
		slog.Warn("job", "bytes", size, "result", "failed", "code", fail.Code, "message", fail.Message)
	}
}
