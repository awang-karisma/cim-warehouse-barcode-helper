package helper

import (
	"context"
	"slices"
	"sync"

	"warehouse-barcode-helper/internal/printer"
)

// deliverInTurn delivers a job once all earlier jobs have ended, and logs it.
func (h *Helper) deliverInTurn(ctx context.Context, s *settings, data []byte) (p printer.Printer, fail *failure) {
	defer func() { logJob(len(data), fail) }()
	done, fail := h.queue.waitForJob(ctx)
	if fail != nil {
		return printer.Printer{}, fail
	}
	defer done()
	return h.deliver(ctx, s, data)
}

// checkInTurn checks that a printer is ready. While jobs are using or waiting for
// the printer it only says so, because asking would disturb them.
func (h *Helper) checkInTurn(ctx context.Context, p printer.Printer) (busy bool, fail *failure) {
	done, ok := h.queue.tryForCheck(ctx)
	if !ok {
		return true, nil
	}
	defer done()
	session, fail := h.openReady(p)
	if fail != nil {
		return false, fail
	}
	session.Close()
	return false, nil
}

func callerGone() *failure {
	return &failure{Code: codeCallerGone, Message: "the caller went away before sending started, so nothing was sent"}
}

func shuttingDown() *failure {
	return &failure{Code: codeShuttingDown, Message: "the Helper is shutting down, so nothing was sent"}
}

// queue gives out the Label Printer to one user at a time, in arrival order.
// A user is a job or a status check, since both need to open the printer.
type queue struct {
	mu      sync.Mutex
	inUse   bool
	jobs    int             // jobs using or waiting for the printer
	waiting []chan struct{} // closed when that user's turn comes
	closing chan struct{}   // closed when no more jobs may start
}

// dropJobs makes jobs that are waiting, or still to come, fail.
func (q *queue) dropJobs() { close(q.closing) }

// waitForJob waits until a job may use the printer, and the job must then call
// done. It fails if ctx ended or jobs were dropped first, and the job has then
// lost its place.
func (q *queue) waitForJob(ctx context.Context) (done func(), fail *failure) {
	q.mu.Lock()
	q.jobs++
	turn := q.join()
	q.mu.Unlock()

	done = func() {
		q.mu.Lock()
		defer q.mu.Unlock()
		q.jobs--
		q.leave(turn)
	}
	select {
	case <-turn:
	case <-ctx.Done():
		done()
		return nil, callerGone()
	case <-q.closing:
	}
	// The turn may have come only because the job before it ended after closing.
	select {
	case <-q.closing:
		done()
		return nil, shuttingDown()
	default:
		return done, nil
	}
}

// tryForCheck is waitForJob for a status check, except that it isn't ok right
// away if a job is using the printer or waiting for it. It may wait for another
// status check, which is short.
func (q *queue) tryForCheck(ctx context.Context) (done func(), ok bool) {
	q.mu.Lock()
	if q.jobs > 0 {
		q.mu.Unlock()
		return nil, false
	}
	turn := q.join()
	q.mu.Unlock()

	done = func() {
		q.mu.Lock()
		defer q.mu.Unlock()
		q.leave(turn)
	}
	select {
	case <-turn:
		return done, true
	case <-ctx.Done():
		done()
		return nil, false
	}
}

// join adds a user, whose turn comes when the returned channel is closed. The
// caller holds mu.
func (q *queue) join() chan struct{} {
	turn := make(chan struct{})
	if q.inUse {
		q.waiting = append(q.waiting, turn)
	} else {
		q.inUse = true
		close(turn)
	}
	return turn
}

// leave removes a user, whether or not its turn has come. The caller holds mu.
func (q *queue) leave(turn chan struct{}) {
	if i := slices.Index(q.waiting, turn); i >= 0 {
		q.waiting = slices.Delete(q.waiting, i, i+1)
		return
	}
	if len(q.waiting) == 0 {
		q.inUse = false
		return
	}
	close(q.waiting[0])
	q.waiting = slices.Delete(q.waiting, 0, 1)
}
