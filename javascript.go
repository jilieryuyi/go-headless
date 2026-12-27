package goheadless

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	headlessjs "github.com/jilieryuyi/go-headless/js"
	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

var (
	errScriptSourceBudgetExceeded = errors.New("goheadless: script source budget exceeded")
	errScriptHTTPStatus = errors.New("goheadless: script returned an unsuccessful HTTP status")
	errScriptExecutionInfrastructure = errors.New("goheadless: script execution infrastructure failure")
	errScriptCommitInfrastructure = errors.New("goheadless: script resource commit invariant failure")
)

const (
	maxScriptBytes       = 4 << 20
	maxTotalScriptBytes  = 16 << 20
	scriptExecutionLimit = 5 * time.Second
)


 
// runtimeJobNotifier serializes in-flight asynchronous wake callbacks with
// Runtime-owner cleanup. Clearing the Runtime's notifier alone is insufficient:
// enqueueAsyncJob may already have copied the old callback before detachment.
type runtimeJobNotifier struct {
	mu     sync.Mutex
	active bool
	notify func()
}

func newRuntimeJobNotifier(notify func()) *runtimeJobNotifier {
	return &runtimeJobNotifier{active: true, notify: notify}
}

func (n *runtimeJobNotifier) signal() {
	if n == nil {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.active && n.notify != nil {
		n.notify()
	}
}

func (n *runtimeJobNotifier) close() {
	if n == nil {
		return
	}
	n.mu.Lock()
	n.active = false
	n.notify = nil
	n.mu.Unlock()
}

// browserEventLoop is a navigation-goroutine-owned task/microtask scheduler.
// It deliberately has no internal goroutines or locks: JavaScript Runtime access
// remains serialized by the caller. Resource workers must enqueue completion
// work and let the navigation goroutine drain it.
type browserEventLoop struct {
	runtime *headlessjs.Runtime
	tasks      []func(context.Context) error
	timers     *browserTimerScheduler
	microtasks []func(context.Context) error
	runRuntimeJobs func()
	reportedErrors []error
	pendingScriptErrors []error
	dispatchScriptError func(error) bool
	droppedReportedErrors uint64
	pendingPromiseRejections map[*headlessjs.Promise]headlessjs.Value
	flushingPromiseRejections bool
	pendingPromiseRejectionOrder []*headlessjs.Promise
	pendingHandledPromiseRejections []browserPromiseRejection
	// Active batches remain reachable by close while detached for dispatch.
	flushingPromiseRejectionOrder []*headlessjs.Promise
	flushingHandledPromiseRejections []browserPromiseRejection
	reportedPromiseRejections map[*headlessjs.Promise]headlessjs.Value
	handledPromiseSet map[*headlessjs.Promise]struct{}
	unhandledPromiseRejections []browserPromiseRejection
	handledPromiseRejections []browserPromiseRejection
	dispatchPromiseRejection func(string, browserPromiseRejection) bool
	reportUnhandledPromiseRejection func(browserPromiseRejection)
	droppedPromiseRejectionEvents uint64
	wakeOnce sync.Once
	wakeMu sync.Mutex
	wake chan struct{}
	closed bool
}

const maxMicrotasksPerCheckpoint = 10000
const maxReportedMicrotaskErrors = 100

type browserTimer struct {
	id       uint64
	due      time.Time
	interval time.Duration
	callback func(context.Context) error
}

// browserTimerScheduler is an owner-goroutine-only deadline queue. Its clock is
// injectable so ordering, cancellation and interval behavior can be tested
// without wall-clock sleeps. Host wakeups and JavaScript bindings are layered
// on top by the browser event loop.
type browserTimerScheduler struct {
	now     func() time.Time
	nextID  uint64
	pending map[uint64]*browserTimer
}

func newBrowserTimerScheduler(now func() time.Time) *browserTimerScheduler {
	if now == nil {
		now = time.Now
	}
	return &browserTimerScheduler{now: now, pending: make(map[uint64]*browserTimer)}
}

func (s *browserTimerScheduler) schedule(delay, interval time.Duration, callback func(context.Context) error) (uint64, error) {
	if s == nil {
		return 0, fmt.Errorf("goheadless: nil timer scheduler")
	}
	if callback == nil {
		return 0, fmt.Errorf("goheadless: cannot schedule a nil timer callback")
	}
	if delay < 0 {
		delay = 0
	}
	if interval < 0 {
		interval = 0
	}
	s.nextID++
	if s.nextID == 0 {
		s.nextID++
	}
	id := s.nextID
	if s.pending == nil {
		s.pending = make(map[uint64]*browserTimer)
	}
	s.pending[id] = &browserTimer{id: id, due: s.now().Add(delay), interval: interval, callback: callback}
	return id, nil
}

func (s *browserTimerScheduler) clear(id uint64) bool {
	if s == nil || id == 0 {
		return false
	}
	if _, ok := s.pending[id]; !ok {
		return false
	}
	delete(s.pending, id)
	return true
}

// takeDue returns the earliest expired timer, breaking equal-deadline ties by
// registration ID. Intervals are rescheduled from the current checkpoint time
// to avoid a burst of catch-up callbacks after a delayed owner wake.
func (s *browserTimerScheduler) takeDue(now time.Time) (browserTimer, bool) {
	if s == nil {
		return browserTimer{}, false
	}
	var selected *browserTimer
	for _, timer := range s.pending {
		if timer.due.After(now) {
			continue
		}
		if selected == nil || timer.due.Before(selected.due) || (timer.due.Equal(selected.due) && timer.id < selected.id) {
			selected = timer
		}
	}
	if selected == nil {
		return browserTimer{}, false
	}
	result := *selected
	if selected.interval > 0 {
		selected.due = now.Add(selected.interval)
	} else {
		delete(s.pending, selected.id)
	}
	return result, true
}

func (s *browserTimerScheduler) nextDeadline() (time.Time, bool) {
	if s == nil {
		return time.Time{}, false
	}
	var next time.Time
	found := false
	for _, timer := range s.pending {
		if !found || timer.due.Before(next) {
			next = timer.due
			found = true
		}
	}
	return next, found
}


// notifyRuntimeJobs is safe to call from arbitrary host goroutines. It only
// signals the navigation owner; JavaScript is always drained by that owner.
func (l *browserEventLoop) notifyRuntimeJobs() {
	if l == nil { return }
	l.wakeMu.Lock()
	defer l.wakeMu.Unlock()
	if l.closed { return }
	l.wakeOnce.Do(func() { l.wake = make(chan struct{}, 1) })
	select { case l.wake <- struct{}{}: default: }
}

// waitForRuntimeJobs blocks until the runtime notifier signals pending work.
// The caller must then perform the checkpoint on the Runtime owner goroutine.
func (l *browserEventLoop) waitForRuntimeJobs(ctx context.Context) error {
	if l == nil { return fmt.Errorf("goheadless: nil browser event loop") }
	if ctx == nil { return fmt.Errorf("goheadless: nil browser event-loop context") }
	l.wakeMu.Lock()
	if l.closed {
		l.wakeMu.Unlock()
		return fmt.Errorf("goheadless: browser event loop is closed")
	}
	l.wakeOnce.Do(func() { l.wake = make(chan struct{}, 1) })
	wake := l.wake
	l.wakeMu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-wake:
		// A select may choose wake even when the context is already canceled.
		// Return the cancellation and put the notification back for an active waiter.
		if err := ctx.Err(); err != nil {
			l.notifyRuntimeJobs()
			return err
		}
		l.wakeMu.Lock()
		closed := l.closed
		l.wakeMu.Unlock()
		if closed { return fmt.Errorf("goheadless: browser event loop is closed") }
		return nil
	}
}

// close releases queued work, Promise lifecycle records, and callbacks when
// the owning Runtime is shutting down. It must run on the Runtime owner thread.
func (l *browserEventLoop) close() {
	if l == nil {
		return
	}
	l.wakeMu.Lock()
	if !l.closed {
		l.closed = true
		l.wakeOnce.Do(func() { l.wake = make(chan struct{}, 1) })
		close(l.wake)
	}
	l.wakeMu.Unlock()
	for i := range l.tasks {
		l.tasks[i] = nil
	}
	l.tasks = nil
	for i := range l.microtasks {
		l.microtasks[i] = nil
	}
	l.microtasks = nil
	l.runRuntimeJobs = nil
	if l.runtime != nil {
		l.runtime.SetJobQueueAfterJob(nil)
		l.runtime.SetJobQueueNotifier(nil)
		l.runtime.SetPromiseRejectionTracker(nil)
		l.runtime = nil
	}
	if l.timers != nil { l.timers.pending = nil; l.timers = nil }
	for i := range l.reportedErrors {
		l.reportedErrors[i] = nil
	}
	l.reportedErrors = nil
	for i := range l.pendingScriptErrors { l.pendingScriptErrors[i] = nil }
	l.pendingScriptErrors = nil
	l.dispatchScriptError = nil
	l.pendingPromiseRejections = nil
	l.pendingPromiseRejectionOrder = nil
	l.pendingHandledPromiseRejections = nil
	for i := range l.flushingPromiseRejectionOrder {
		l.flushingPromiseRejectionOrder[i] = nil
	}
	l.flushingPromiseRejectionOrder = nil
	for i := range l.flushingHandledPromiseRejections {
		l.flushingHandledPromiseRejections[i] = browserPromiseRejection{}
	}
	l.flushingHandledPromiseRejections = nil
	l.reportedPromiseRejections = nil
	l.handledPromiseSet = nil
	l.unhandledPromiseRejections = nil
	l.handledPromiseRejections = nil
	l.dispatchPromiseRejection = nil
	l.reportUnhandledPromiseRejection = nil
}

func (l *browserEventLoop) enqueueTask(task func(context.Context) error) error {
	if l == nil { return fmt.Errorf("goheadless: nil browser event loop") }
	if l.closed { return fmt.Errorf("goheadless: browser event loop is closed") }
	if task == nil { return fmt.Errorf("goheadless: cannot enqueue a nil task") }
	l.tasks = append(l.tasks, task)
	return nil
}

func (l *browserEventLoop) enqueueMicrotask(task func(context.Context) error) error {
	if l == nil { return fmt.Errorf("goheadless: nil browser event loop") }
	if l.closed { return fmt.Errorf("goheadless: browser event loop is closed") }
	if task == nil { return fmt.Errorf("goheadless: cannot enqueue a nil microtask") }
	l.microtasks = append(l.microtasks, task)
	return nil
}

// reportScriptError queues an ordinary script exception for Window error-event
// dispatch after the current Runtime job, or at the next checkpoint flush.
func (l *browserEventLoop) reportScriptError(err error) {
	if l == nil || l.closed || err == nil { return }
	if len(l.pendingScriptErrors) < maxReportedMicrotaskErrors {
		l.pendingScriptErrors = append(l.pendingScriptErrors, err)
	} else {
		l.droppedReportedErrors++
	}
}

func (l *browserEventLoop) flushScriptErrors() error {
	if l == nil || l.closed || len(l.pendingScriptErrors) == 0 { return nil }
	pending := l.pendingScriptErrors
	l.pendingScriptErrors = nil
	for _, err := range pending {
		if l.closed { return fmt.Errorf("goheadless: browser event loop is closed") }
		unhandled := true
		if l.dispatchScriptError != nil {
			unhandled = l.dispatchScriptError(err)
		}
		if l.closed { return fmt.Errorf("goheadless: browser event loop is closed") }
		if unhandled {
			if len(l.reportedErrors) < maxReportedMicrotaskErrors {
				l.reportedErrors = append(l.reportedErrors, err)
			} else {
				l.droppedReportedErrors++
			}
		}
	}
	return nil
}

// performMicrotaskCheckpoint drains to quiescence, including microtasks queued
// by other microtasks. The cap prevents an accidental self-replenishing queue
// from monopolizing navigation forever.
func (l *browserEventLoop) performMicrotaskCheckpoint(ctx context.Context) error {
	if l == nil { return fmt.Errorf("goheadless: nil browser event loop") }
	if ctx == nil { return fmt.Errorf("goheadless: nil browser event-loop context") }
	if l.closed { return fmt.Errorf("goheadless: browser event loop is closed") }
	if err := ctx.Err(); err != nil { return err }
	if l.runRuntimeJobs != nil { l.runRuntimeJobs() }
	if err := l.flushScriptErrors(); err != nil { return err }
	if l.closed { return fmt.Errorf("goheadless: browser event loop is closed") }
	if err := ctx.Err(); err != nil { return err }
	for count := 0; len(l.microtasks) > 0; count++ {
		if err := ctx.Err(); err != nil { return err }
		if count >= maxMicrotasksPerCheckpoint {
			return fmt.Errorf("goheadless: microtask checkpoint exceeded %d tasks", maxMicrotasksPerCheckpoint)
		}
		task := l.microtasks[0]
		l.microtasks[0] = nil
		l.microtasks = l.microtasks[1:]
		if err := task(ctx); err != nil { return fmt.Errorf("goheadless: execute microtask: %w", err) }
		if l.closed { return fmt.Errorf("goheadless: browser event loop is closed") }
		if err := ctx.Err(); err != nil { return err }
		if l.runRuntimeJobs != nil { l.runRuntimeJobs() }
		if err := l.flushScriptErrors(); err != nil { return err }
		if l.closed { return fmt.Errorf("goheadless: browser event loop is closed") }
	}
	if err := l.flushScriptErrors(); err != nil { return err }
	if err := ctx.Err(); err != nil { return err }
	l.flushPromiseRejections()
	if err := ctx.Err(); err != nil { return err }
	return nil
}

type browserPromiseRejection struct {
	Promise *headlessjs.Promise
	Reason headlessjs.Value
}

func (l *browserEventLoop) trackPromiseRejection(promise *headlessjs.Promise, operation headlessjs.PromiseRejectionOperation) {
	if l == nil || l.closed || promise == nil {
		return
	}
	switch operation {
	case headlessjs.PromiseRejectionReject:
		// Host trackers may report the same transition more than once. Once a
		// Promise is pending or already reported, another reject notification
		// must not create a second unhandled-rejection record.
		if _, pending := l.pendingPromiseRejections[promise]; pending {
			return
		}
		if _, reported := l.reportedPromiseRejections[promise]; reported {
			return
		}
		if _, handled := l.handledPromiseSet[promise]; handled {
			return
		}
		if l.pendingPromiseRejections == nil {
			l.pendingPromiseRejections = make(map[*headlessjs.Promise]headlessjs.Value)
		}
		if len(l.pendingPromiseRejections) >= maxReportedMicrotaskErrors {
			l.droppedPromiseRejectionEvents++
			return
		}
		l.pendingPromiseRejections[promise] = promise.Result()
		l.pendingPromiseRejectionOrder = append(l.pendingPromiseRejectionOrder, promise)
	case headlessjs.PromiseRejectionHandle:
		if l.handledPromiseSet == nil {
			l.handledPromiseSet = make(map[*headlessjs.Promise]struct{})
		}
		if len(l.handledPromiseSet) < maxReportedMicrotaskErrors {
			l.handledPromiseSet[promise] = struct{}{}
		}
		if _, pending := l.pendingPromiseRejections[promise]; pending {
			delete(l.pendingPromiseRejections, promise)
			for i, queued := range l.pendingPromiseRejectionOrder {
				if queued == promise {
					// Clear the old tail before shrinking the slice. Otherwise the
					// backing array keeps the handled Promise alive.
					copy(l.pendingPromiseRejectionOrder[i:], l.pendingPromiseRejectionOrder[i+1:])
					last := len(l.pendingPromiseRejectionOrder) - 1
					l.pendingPromiseRejectionOrder[last] = nil
					l.pendingPromiseRejectionOrder = l.pendingPromiseRejectionOrder[:last]
					break
				}
			}
			return
		}
		if reason, reported := l.reportedPromiseRejections[promise]; reported {
			delete(l.reportedPromiseRejections, promise)
			if len(l.handledPromiseRejections) < maxReportedMicrotaskErrors {
				rejection := browserPromiseRejection{Promise: promise, Reason: reason}
				l.handledPromiseRejections = append(l.handledPromiseRejections, rejection)
				l.pendingHandledPromiseRejections = append(l.pendingHandledPromiseRejections, rejection)
			} else {
				l.droppedPromiseRejectionEvents++
			}
		}
	}
}

func (l *browserEventLoop) flushPromiseRejections() {
	if l == nil || l.closed || l.flushingPromiseRejections {
		return
	}
	// Reentrant checkpoints must not overtake the detached FIFO batch that
	// is currently dispatching. Newly tracked rejections remain queued for
	// the next outer checkpoint.
	l.flushingPromiseRejections = true
	pendingOrder := l.pendingPromiseRejectionOrder
	l.pendingPromiseRejectionOrder = nil
	l.flushingPromiseRejectionOrder = pendingOrder
	var handledQueue []browserPromiseRejection
	pendingRemaining := pendingOrder
	var handledRemaining []browserPromiseRejection
	defer func() {
		recovered := recover()
		if recovered != nil && !l.closed {
			// The current notification is consumed before invoking host code.
			// Copy the unprocessed tails before clearing the detached backing
			// arrays, because the restored queues must own independent storage.
			if len(pendingRemaining) > 0 {
				restored := make([]*headlessjs.Promise, 0, len(pendingRemaining)+len(l.pendingPromiseRejectionOrder))
				restored = append(restored, pendingRemaining...)
				restored = append(restored, l.pendingPromiseRejectionOrder...)
				l.pendingPromiseRejectionOrder = restored
			}
			if len(handledRemaining) > 0 {
				restored := make([]browserPromiseRejection, 0, len(handledRemaining)+len(l.pendingHandledPromiseRejections))
				restored = append(restored, handledRemaining...)
				restored = append(restored, l.pendingHandledPromiseRejections...)
				l.pendingHandledPromiseRejections = restored
			}
		}
		// close() cannot reach batches detached into these local slices.
		// Clear the complete backing arrays on every exit, including normal
		// completion and reentrant shutdown, so consumed entries are released
		// along with the unprocessed tail.
		for i := range pendingOrder {
			pendingOrder[i] = nil
		}
		for i := range handledQueue {
			handledQueue[i] = browserPromiseRejection{}
		}
		l.flushingPromiseRejectionOrder = nil
		l.flushingHandledPromiseRejections = nil
		l.flushingPromiseRejections = false
		if recovered != nil {
			panic(recovered)
		}
	}()
	// Preserve tracker notification order. A map alone would make the
	// observable unhandledrejection event order nondeterministic.
	for len(pendingRemaining) > 0 {
		promise := pendingRemaining[0]
		pendingRemaining = pendingRemaining[1:]
		// Dispatch can synchronously retire this Runtime. Do not repopulate
		// diagnostics or dispatch further notifications after close cleared
		// the event loop's retained state.
		if l.closed {
			for j := range pendingRemaining {
				pendingRemaining[j] = nil
			}
			return
		}
		reason, pending := l.pendingPromiseRejections[promise]
		if !pending {
			continue
		}
		// Remove the pending entry before dispatch so a handler attached during
		// unhandledrejection observes the reported state, not the pending state.
		delete(l.pendingPromiseRejections, promise)
		if len(l.unhandledPromiseRejections) < maxReportedMicrotaskErrors {
			rejection := browserPromiseRejection{Promise: promise, Reason: reason}
			l.unhandledPromiseRejections = append(l.unhandledPromiseRejections, rejection)
			// Publish the reported state before invoking script. A handler
			// attached from inside unhandledrejection must observe this Promise
			// as already reported and produce the matching handled transition.
			if l.reportedPromiseRejections == nil {
				l.reportedPromiseRejections = make(map[*headlessjs.Promise]headlessjs.Value)
			}
			if len(l.reportedPromiseRejections) < maxReportedMicrotaskErrors {
				l.reportedPromiseRejections[promise] = reason
			}
			canceled := false
			if l.dispatchPromiseRejection != nil {
				canceled = l.dispatchPromiseRejection("unhandledrejection", rejection)
			}
			if !canceled && l.reportUnhandledPromiseRejection != nil {
				l.reportUnhandledPromiseRejection(rejection)
			}
			if l.closed {
				for j := range pendingRemaining {
					pendingRemaining[j] = nil
				}
				return
			}
		} else {
			l.droppedPromiseRejectionEvents++
		}
	}

	// The handled transition is queued rather than dispatched from Goja's
	// rejection tracker callback. This avoids re-entering page script while
	// Promise internals are still processing the handler attachment.
	handledQueue = l.pendingHandledPromiseRejections
	l.pendingHandledPromiseRejections = nil
	l.flushingHandledPromiseRejections = handledQueue
	handledRemaining = handledQueue
	for len(handledRemaining) > 0 {
		rejection := handledRemaining[0]
		handledRemaining = handledRemaining[1:]
		if l.closed {
			for i := range handledRemaining {
				handledRemaining[i] = browserPromiseRejection{}
			}
			return
		}
		if l.dispatchPromiseRejection != nil {
			l.dispatchPromiseRejection("rejectionhandled", rejection)
		}
		if l.closed {
			for i := range handledRemaining {
				handledRemaining[i] = browserPromiseRejection{}
			}
			return
		}
	}
}

func (l *browserEventLoop) runNextTask(ctx context.Context) (bool, error) {
	if l == nil { return false, fmt.Errorf("goheadless: nil browser event loop") }
	if ctx == nil { return false, fmt.Errorf("goheadless: nil browser event-loop context") }
	if l.closed { return false, fmt.Errorf("goheadless: browser event loop is closed") }
	if err := ctx.Err(); err != nil { return false, err }
	if l.timers != nil {
		for {
			timer, ok := l.timers.takeDue(l.timers.now())
			if !ok { break }
			callback := timer.callback
			if err := l.enqueueTask(func(taskCtx context.Context) error { return callback(taskCtx) }); err != nil {
				return false, err
			}
		}
	}
	if len(l.tasks) == 0 { return false, nil }
	task := l.tasks[0]
	l.tasks[0] = nil
	l.tasks = l.tasks[1:]
	if err := task(ctx); err != nil { return true, fmt.Errorf("goheadless: execute event-loop task: %w", err) }
	if err := l.performMicrotaskCheckpoint(ctx); err != nil { return true, err }
	return true, nil
}

func (l *browserEventLoop) runUntilIdle(ctx context.Context) error {
	if l == nil { return fmt.Errorf("goheadless: nil browser event loop") }
	for {
		run, err := l.runNextTask(ctx)
		if err != nil { return err }
		if !run { return nil }
	}
}

// installBrowserEventLoopBindings connects Promise reactions and native
// queueMicrotask callbacks to the navigation-owned FIFO job checkpoint.
// queueMicrotask callbacks are ordinary jobs, not Promise reactions: thrown
// exceptions are reported independently and do not become Promise rejections.
func installBrowserEventLoopBindings(runtime *headlessjs.Runtime, loop *browserEventLoop) error {
	if runtime == nil || loop == nil { return fmt.Errorf("goheadless: JavaScript event loop requires a runtime and loop") }
	loop.runtime = runtime
	loop.runRuntimeJobs = runtime.RunJobs
	runtime.SetJobQueueAfterJob(func() { _ = loop.flushScriptErrors() })
	if loop.timers == nil { loop.timers = newBrowserTimerScheduler(nil) }
	runtime.SetJobQueueNotifier(loop.notifyRuntimeJobs)
	runtime.SetPromiseRejectionTracker(loop.trackPromiseRejection)
	if err := runtime.Set("setTimeout", func(call headlessjs.FunctionCall) headlessjs.Value {
		callback, ok := headlessjs.AssertFunction(call.Argument(0))
		if !ok { panic(runtime.NewTypeError("timer callback must be a function")) }
		delay := call.Argument(1).ToNumber().ToFloat()
		if math.IsNaN(delay) || delay < 0 { delay = 0 }
		if math.IsInf(delay, 1) || delay > float64(math.MaxInt64)/float64(time.Millisecond) { delay = float64(math.MaxInt64)/float64(time.Millisecond) }
		id, err := loop.timers.schedule(time.Duration(delay*float64(time.Millisecond)), 0, func(context.Context) error {
			if _, callbackErr := callback(headlessjs.Undefined()); callbackErr != nil {
				loop.reportScriptError(fmt.Errorf("setTimeout callback: %w", callbackErr))
			}
			return nil
		})
		if err != nil { panic(runtime.NewTypeError(err.Error())) }
		return runtime.ToValue(id)
	}); err != nil { return fmt.Errorf("goheadless: install setTimeout: %w", err) }
	if err := runtime.Set("setInterval", func(call headlessjs.FunctionCall) headlessjs.Value {
		callback, ok := headlessjs.AssertFunction(call.Argument(0))
		if !ok { panic(runtime.NewTypeError("timer callback must be a function")) }
		delay := call.Argument(1).ToNumber().ToFloat()
		if math.IsNaN(delay) || delay < 0 { delay = 0 }
		if math.IsInf(delay, 1) || delay > float64(math.MaxInt64)/float64(time.Millisecond) { delay = float64(math.MaxInt64)/float64(time.Millisecond) }
		interval := time.Duration(delay*float64(time.Millisecond))
		if interval == 0 { interval = time.Millisecond }
		id, err := loop.timers.schedule(interval, interval, func(context.Context) error {
			if _, callbackErr := callback(headlessjs.Undefined()); callbackErr != nil {
				loop.reportScriptError(fmt.Errorf("setInterval callback: %w", callbackErr))
			}
			return nil
		})
		if err != nil { panic(runtime.NewTypeError(err.Error())) }
		return runtime.ToValue(id)
	}); err != nil { return fmt.Errorf("goheadless: install setInterval: %w", err) }
	clearTimer := func(call headlessjs.FunctionCall) headlessjs.Value {
		id := call.Argument(0).ToNumber().ToInteger()
		if id > 0 { loop.timers.clear(uint64(id)) }
		return headlessjs.Undefined()
	}
	if err := runtime.Set("clearTimeout", clearTimer); err != nil { return fmt.Errorf("goheadless: install clearTimeout: %w", err) }
	if err := runtime.Set("clearInterval", clearTimer); err != nil { return fmt.Errorf("goheadless: install clearInterval: %w", err) }
	if err := runtime.Set("queueMicrotask", func(call headlessjs.FunctionCall) headlessjs.Value {
		callback, ok := headlessjs.AssertFunction(call.Argument(0))
		if !ok {
			panic(runtime.NewTypeError("queueMicrotask callback must be a function"))
		}
		runtime.EnqueueJob(func() {
			if loop.closed {
				return
			}
			if _, callbackErr := callback(headlessjs.Undefined()); callbackErr != nil {
				loop.reportScriptError(fmt.Errorf("queueMicrotask callback: %w", callbackErr))
			}
		})
		return headlessjs.Undefined()
	}); err != nil {
		return fmt.Errorf("goheadless: install queueMicrotask: %w", err)
	}
	return nil
}

// parserScriptExecutionSession owns one JS realm and DOM bridge for a resumable
// HTML parser lifecycle. It deliberately performs no resource I/O; the
// navigation checkpoint handler fetches source before calling Execute.
type parserScriptExecutionSession struct {
	notifyChange func(*Document, bool)
	owner *pageRuntimeOwner
	bridge *jsDOMBridge
	eventLoop *browserEventLoop
	document *Document
	baseURL *url.URL
	executor ScriptExecutor
	totalBytes int
	executedNodes map[*xhtml.Node]struct{}
	pendingChanges atomic.Int64
	committed atomic.Bool
}

// parserScriptExecutionHost supplies the Page-specific services used by a
// parser session. Keeping these dependencies explicit lets child Frames own
// isolated Runtime realms without borrowing the Page's active JavaScript owner.
type parserScriptExecutionHost struct {
	frame *Frame
	ownerContext context.Context
	localStorage func(*url.URL) (*Storage, error)
	sessionStorage func() *Storage
	notifyChange func(*Document, bool)
	rejectionHandler func(any)
	scriptExecutor ScriptExecutor
}

func (p *Page) newParserScriptExecutionSession(doc *Document, baseURL *url.URL, generations ...uint64) (*parserScriptExecutionSession, error) {
	if p == nil {
		return nil, fmt.Errorf("goheadless: parser script execution requires a page and document")
	}
	host := parserScriptExecutionHost{
		frame: p.MainFrame(),
		ownerContext: context.Background(),
		localStorage: func(originURL *url.URL) (*Storage, error) {
			if originURL == nil { return NewStorage(), nil }
			return p.browserContext.LocalStorage(originURL.String())
		},
		sessionStorage: p.SessionStorage,
		notifyChange: func(document *Document, _ bool) {
			// Parser-time mutations are published after navigation commit, but
			// they must still share the Page's single notification drainer.
			p.notifyChange(document)
		},
		rejectionHandler: p.unhandledPromiseRejectionHandler,
		scriptExecutor: p.pipeline.scriptExecutor,
	}
	return newParserScriptExecutionSessionWithHost(doc, baseURL, generations, host)
}

func newParserScriptExecutionSessionWithHost(doc *Document, baseURL *url.URL, generations []uint64, host parserScriptExecutionHost) (*parserScriptExecutionSession, error) {
	if doc == nil || doc.root == nil {
		return nil, fmt.Errorf("goheadless: parser script execution requires a document")
	}
	if host.ownerContext == nil { return nil, fmt.Errorf("goheadless: parser script execution owner context must not be nil") }
	if host.localStorage == nil || host.sessionStorage == nil || host.notifyChange == nil {
		return nil, fmt.Errorf("goheadless: parser script execution host is incomplete")
	}
	generation := uint64(1)
	if len(generations) > 0 { generation = generations[0] }
	executor := host.scriptExecutor
	if executor == nil { executor = headlessJSScriptExecutor{} }
	session := &parserScriptExecutionSession{
		notifyChange: host.notifyChange,
		document: doc, baseURL: cloneURL(baseURL), executor: executor,
		executedNodes: make(map[*xhtml.Node]struct{}),
	}
	session.eventLoop = &browserEventLoop{}
	if handler := host.rejectionHandler; handler != nil {
		session.eventLoop.reportUnhandledPromiseRejection = func(rejection browserPromiseRejection) {
			defer func() {
				if recovered := recover(); recovered != nil {
					rejectionHandlerErr, ok := recovered.(error)
					if !ok {
						rejectionHandlerErr = fmt.Errorf("host rejection handler panicked: %v", recovered)
					}
					if len(session.eventLoop.reportedErrors) < maxReportedMicrotaskErrors {
						session.eventLoop.reportedErrors = append(session.eventLoop.reportedErrors, rejectionHandlerErr)
					} else { session.eventLoop.droppedReportedErrors++ }
				}
			}()
			handler(rejection.Reason.Export())
		}
	}
	var bridge *jsDOMBridge
	runtimeNotifier := newRuntimeJobNotifier(func() {
		// The notifier only wakes the navigation/event-loop coordinator.
		// Runtime jobs are drained at explicit owner-thread checkpoints; waking
		// the owner loop here would run microtasks outside those checkpoints.
		session.eventLoop.notifyRuntimeJobs()
	})
	owner, ownerErr := newPageRuntimeOwnerForGeneration(host.ownerContext, generation, func(runtime *headlessjs.Runtime) error {
		runtime.SetMaxCallStackSize(256)
		localStorage, storageErr := host.localStorage(baseURL)
		if storageErr != nil { return fmt.Errorf("goheadless: initialize parser localStorage: %w", storageErr) }
		sessionStorage := host.sessionStorage()
		if sessionStorage == nil { return fmt.Errorf("goheadless: initialize parser sessionStorage: host is closed") }
		bridge = newJSDOMBridge(runtime, doc, localStorage, sessionStorage, host.frame)
		session.bridge = bridge
		bridge.eventLoop = session.eventLoop
		session.eventLoop.dispatchPromiseRejection = bridge.dispatchPromiseRejection
		session.eventLoop.dispatchScriptError = bridge.dispatchScriptError
		if err := bridge.install(); err != nil { return fmt.Errorf("goheadless: initialize JavaScript DOM: %w", err) }
		if err := installBrowserEventLoopBindings(runtime, session.eventLoop); err != nil { return fmt.Errorf("goheadless: initialize JavaScript event loop: %w", err) }
		doc.onChange = func() {
			if session.committed.Load() {
				host.notifyChange(doc, false)
				return
			}
			session.pendingChanges.Add(1)
			if session.committed.Load() {
				for count := session.pendingChanges.Swap(0); count > 0; count-- { host.notifyChange(doc, false) }
			}
		}
		return nil
	}, nil, func(runtime *headlessjs.Runtime) {
		// Runtime shutdown is a cancellation boundary, not an event-loop
		// checkpoint. Running queued JavaScript here can execute arbitrary
		// user callbacks after the realm has been retired and can prevent
		// owner.close from ever completing (for example, a queued infinite
		// microtask). Pending jobs and Promise-rejection notifications are
		// discarded by close below.
		// Detach and quiesce callbacks that may already have been copied by an
		// asynchronous enqueue before unregistering the Runtime notifier. This
		// prevents a stale callback from waking the retired owner after cleanup.
		runtimeNotifier.close()
		runtime.SetJobQueueNotifier(nil)
		runtime.SetPromiseRejectionTracker(nil)
		if bridge != nil { bridge.Close() }
		session.eventLoop.close()
	})
	if ownerErr != nil { return nil, ownerErr }
	session.owner = owner
	owner.setTimerHooks(
		func() (time.Time, bool) { return session.eventLoop.timers.nextDeadline() },
		func(runtime *headlessjs.Runtime) {
			if _, err := session.eventLoop.runNextTask(host.ownerContext); err != nil && host.ownerContext.Err() == nil {
				if len(session.eventLoop.reportedErrors) < maxReportedMicrotaskErrors {
					session.eventLoop.reportedErrors = append(session.eventLoop.reportedErrors, fmt.Errorf("timer callback: %w", err))
				} else { session.eventLoop.droppedReportedErrors++ }
			}
		},
	)
	_, runtimeNotifierErr := owner.doForGeneration(context.Background(), generation, func(runtime *headlessjs.Runtime) (any, error) {
		runtime.SetJobQueueNotifier(runtimeNotifier.signal)
		return nil, nil
	})
	if runtimeNotifierErr != nil {
		owner.close()
		return nil, runtimeNotifierErr
	}
	return session, nil
}

// dispatchLifecycleEvent changes Document.readyState and dispatches a browser
// lifecycle event on the Runtime owner. Listener-created jobs are checkpointed
// before navigation advances to the next lifecycle phase.
func (s *parserScriptExecutionSession) dispatchLifecycleEvent(ctx context.Context, target, eventType, readyState string) error {
	if s == nil || s.owner == nil || s.bridge == nil {
		return fmt.Errorf("goheadless: parser lifecycle session is not initialized")
	}
	if ctx == nil {
		return fmt.Errorf("goheadless: parser lifecycle context must not be nil")
	}
	_, err := s.owner.doForGeneration(ctx, s.owner.generation, func(runtime *headlessjs.Runtime) (any, error) {
		eventTarget := s.bridge.documentTarget
		if target == "window" {
			eventTarget = s.bridge.windowTarget
		} else if target != "document" {
			return nil, fmt.Errorf("goheadless: unsupported lifecycle event target %q", target)
		}
		if readyState != "" {
			s.bridge.readyState = readyState
		}
		dispatchEvent := func(targetObject *headlessjs.Object, name string) error {
			dispatch, ok := headlessjs.AssertFunction(targetObject.Get("dispatchEvent"))
			if !ok {
				return fmt.Errorf("goheadless: lifecycle EventTarget is unavailable")
			}
			event, err := runtime.New(runtime.Get("Event"), runtime.ToValue(name))
			if err != nil {
				return err
			}
			_, err = dispatch(targetObject, event)
			return err
		}
		// Document.readyState belongs to the Document, so its transition event
		// must always target document even when the associated lifecycle event
		// (for example window load) targets the Window.
		if readyState != "" {
			if err := dispatchEvent(s.bridge.documentTarget, "readystatechange"); err != nil {
				return nil, err
			}
		}
		if eventType != "" {
			if err := dispatchEvent(eventTarget, eventType); err != nil {
				return nil, err
			}
		}
		if err := s.eventLoop.performMicrotaskCheckpoint(ctx); err != nil {
			return nil, err
		}
		return nil, nil
	})
	return err
}

// isRecoverableClassicScriptFailure keeps cancellation, Runtime shutdown and
// explicit resource limits navigation-fatal while isolating ordinary script
// fetch, HTTP-status and execution failures.
func isRecoverableClassicScriptFailure(err error) bool {
	if err == nil { return false }
	// Goja interruptions are uncatchable execution-control signals. Some carry
	// context cancellation/deadline errors (handled below), but arbitrary host
	// interrupts must never be converted into ordinary Window script errors.
	var interrupted *headlessjs.InterruptedError
	if errors.As(err, &interrupted) {
		return false
	}
	var stackOverflow *headlessjs.StackOverflowError
	if errors.As(err, &stackOverflow) {
		return false
	}
	return !errors.Is(err, context.Canceled) &&
		!errors.Is(err, context.DeadlineExceeded) &&
		!errors.Is(err, errPageRuntimeOwnerClosed) &&
		!errors.Is(err, errPageRuntimeOwnerStaleGeneration) &&
		!errors.Is(err, errPageRuntimeOwnerCompletionQueueFull) &&
		!errors.Is(err, errPageRuntimeOwnerCompletionSequenceExhausted) &&
		!errors.Is(err, errPageRuntimeOwnerInvalidCompletion) &&
		!errors.Is(err, errResourceBudgetExceeded) &&
		!errors.Is(err, errScriptSourceBudgetExceeded) &&
		!errors.Is(err, errScriptExecutionInfrastructure) &&
		!errors.Is(err, errScriptCommitInfrastructure)
}

// reportRecoverableScriptFailure dispatches the script element error event only
// for failures whose scope is limited to that classic script.
func (s *parserScriptExecutionSession) reportRecoverableScriptFailure(ctx context.Context, script pageScript, err error) error {
	if !isRecoverableClassicScriptFailure(err) { return err }
	if script.node == nil { return err }
	if dispatchErr := s.dispatchScriptError(ctx, script.node); dispatchErr != nil { return dispatchErr }
	return nil
}

// dispatchScriptError reports a recoverable classic-script failure on its
// originating script element. It runs on the Runtime owner and checkpoints
// listener-created microtasks before the scheduler advances.
func (s *parserScriptExecutionSession) dispatchScriptError(ctx context.Context, node *xhtml.Node) error {
	if s == nil || s.owner == nil || s.bridge == nil || s.document == nil {
		return fmt.Errorf("goheadless: parser script error session is not initialized")
	}
	if ctx == nil {
		return fmt.Errorf("goheadless: script error event context must not be nil")
	}
	if node == nil || node.Type != xhtml.ElementNode || node.Data != "script" {
		return fmt.Errorf("goheadless: script error event requires a script element")
	}
	_, err := s.owner.doForGeneration(ctx, s.owner.generation, func(runtime *headlessjs.Runtime) (any, error) {
		if s.bridge.closed {
			return nil, errPageRuntimeOwnerClosed
		}
		target := s.bridge.elementValue(&Element{node: node, document: s.document})
		targetObject, ok := target.(*headlessjs.Object)
		if !ok {
			return nil, fmt.Errorf("goheadless: script error EventTarget is unavailable")
		}
		dispatch, ok := headlessjs.AssertFunction(targetObject.Get("dispatchEvent"))
		if !ok {
			return nil, fmt.Errorf("goheadless: script error dispatchEvent is unavailable")
		}
		options := runtime.NewObject()
		if err := options.Set("bubbles", false); err != nil { return nil, err }
		if err := options.Set("cancelable", false); err != nil { return nil, err }
		event, err := runtime.New(runtime.Get("Event"), runtime.ToValue("error"), options)
		if err != nil { return nil, err }
		if _, err := dispatch(targetObject, event); err != nil { return nil, err }
		if err := s.eventLoop.performMicrotaskCheckpoint(ctx); err != nil { return nil, err }
		return nil, nil
	})
	return err
}

// commitChanges publishes buffered parser-time DOM mutations after the
// candidate document becomes active. The double-check in the owner hook avoids
// losing a mutation racing with the commit boundary.
func (s *parserScriptExecutionSession) commitChanges() {
	if s == nil {
		return
	}
	s.committed.Store(true)
	for count := s.pendingChanges.Swap(0); count > 0; count-- {
		s.notifyChange(s.document, true)
	}
}

// Execute runs one already-fetched classic script on the candidate's
// persistent Runtime owner. Scheduling order is enforced by the caller.
func (s *parserScriptExecutionSession) Execute(ctx context.Context, candidate *navigationCandidate, record ScriptRecord, source string) error {
	if s == nil || s.owner == nil || s.eventLoop == nil || s.document == nil || s.executor == nil {
		return fmt.Errorf("goheadless: parser script execution session is not initialized")
	}
	if ctx == nil {
		return fmt.Errorf("goheadless: JavaScript execution context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if record.Kind != ScriptKindClassic {
		return fmt.Errorf("goheadless: parser execution session only accepts classic scripts")
	}
	if len(source) > maxScriptBytes || s.totalBytes > maxTotalScriptBytes-len(source) {
		return fmt.Errorf("%w: parser script source exceeds the configured size limit", errScriptSourceBudgetExceeded)
	}
	execCtx, cancel := context.WithTimeout(ctx, scriptExecutionLimit)
	defer cancel()
	execution := ScriptExecution{
		Record: record, Source: source, Document: s.document,
		BaseURL: cloneURL(s.baseURL),
	}
	if candidate == nil {
		return fmt.Errorf("goheadless: parser script execution requires a navigation candidate")
	}
	generation := candidate.sequence
	if generation == 0 {
		generation = s.owner.generation
	}
	_, err := s.owner.doForGeneration(execCtx, generation, func(runtime *headlessjs.Runtime) (any, error) {
		execution.Runtime = runtime
		executionSucceeded := false
		if err := s.eventLoop.enqueueTask(func(taskCtx context.Context) error {
			executeErr := s.executor.Execute(taskCtx, execution)
			if executeErr != nil {
				if _, isRuntimeExecutor := s.executor.(headlessJSScriptExecutor); !isRuntimeExecutor || !isRecoverableClassicScriptFailure(executeErr) { return executeErr }
				s.eventLoop.reportScriptError(fmt.Errorf("classic script %s: %w", scriptErrorSourceLabel(record), executeErr))
				return nil
			}
			executionSucceeded = true
			return nil
		}); err != nil {
			return nil, fmt.Errorf("%w: enqueue parser script task: %v", errScriptExecutionInfrastructure, err)
		}
		if ran, err := s.eventLoop.runNextTask(execCtx); err != nil {
			return nil, err
		} else if !ran {
			return nil, fmt.Errorf("%w: parser script task was not scheduled", errScriptExecutionInfrastructure)
		}
		if executionSucceeded {
			recorded := execution
			recorded.Runtime = nil
			candidate.scripts = append(candidate.scripts, recorded)
		}
		return nil, nil
	})
	if err != nil {
		return err
	}
	s.totalBytes += len(source)
	if record.node != nil {
		s.executedNodes[record.node] = struct{}{}
	}
	return nil
}

type pageScript struct {
	node       *xhtml.Node
	src        string
	code       string
	order      int
	scheduling ScriptScheduling
}

type scriptParserState uint8

const (
	scriptParserStateParsing scriptParserState = iota
	scriptParserStatePausedForBlockingScript
	scriptParserStateCompleted
	scriptParserStateFailed
)

// scriptParserLifecycle models the pause/resume boundary needed by a future
// incremental HTML parser. It does not itself make x/net/html parsing incremental.
type scriptParserLifecycle struct {
	state scriptParserState
	pausedOrder int
}

func (l *scriptParserLifecycle) pauseForBlockingScript(script pageScript) error {
	if l == nil { return fmt.Errorf("goheadless: nil script parser lifecycle") }
	if l.state != scriptParserStateParsing { return fmt.Errorf("goheadless: cannot pause script parser in state %d", l.state) }
	if script.scheduling != ScriptSchedulingParserBlocking { return fmt.Errorf("goheadless: only parser-blocking scripts can pause parsing") }
	l.state = scriptParserStatePausedForBlockingScript
	l.pausedOrder = script.order
	return nil
}

func (l *scriptParserLifecycle) resumeAfterBlockingScript() error {
	if l == nil { return fmt.Errorf("goheadless: nil script parser lifecycle") }
	if l.state != scriptParserStatePausedForBlockingScript { return fmt.Errorf("goheadless: cannot resume script parser in state %d", l.state) }
	l.state = scriptParserStateParsing
	return nil
}

func (l *scriptParserLifecycle) complete() error {
	if l == nil { return fmt.Errorf("goheadless: nil script parser lifecycle") }
	if l.state != scriptParserStateParsing { return fmt.Errorf("goheadless: cannot complete script parser in state %d", l.state) }
	l.state = scriptParserStateCompleted
	return nil
}

func (l *scriptParserLifecycle) fail() {
	if l != nil && l.state != scriptParserStateCompleted { l.state = scriptParserStateFailed }
}

// scriptParserCoordinator connects incremental classic-script discovery to the
// parser-blocking execution boundary. It is intentionally tokenizer-level: the
// HTML5 tree builder remains a separate parser implementation until an
// incremental tree-builder API can preserve the complete WHATWG insertion-mode
// semantics.
type scriptParserCoordinator struct {
	lifecycle scriptParserLifecycle
	async     []pageScript
	deferred  []pageScript
}

func (c *scriptParserCoordinator) Parse(ctx context.Context, reader io.Reader, execute func(context.Context, pageScript) error) error {
	if c == nil {
		return fmt.Errorf("goheadless: nil script parser coordinator")
	}
	if execute == nil {
		return fmt.Errorf("goheadless: nil parser script executor")
	}
	if c.lifecycle.state != scriptParserStateParsing {
		return fmt.Errorf("goheadless: parser coordinator is not ready (state %d)", c.lifecycle.state)
	}
	err := scanHTMLScriptTokensContext(ctx, reader, func(script pageScript) error {
		switch script.scheduling {
		case ScriptSchedulingAsync:
			c.async = append(c.async, script)
			return nil
		case ScriptSchedulingDefer:
			c.deferred = append(c.deferred, script)
			return nil
		default:
			if err := c.lifecycle.pauseForBlockingScript(script); err != nil {
				return err
			}
			if err := execute(ctx, script); err != nil {
				c.lifecycle.fail()
				return fmt.Errorf("goheadless: execute parser-blocking script %d: %w", script.order, err)
			}
			return c.lifecycle.resumeAfterBlockingScript()
		}
	})
	if err != nil {
		c.lifecycle.fail()
		return err
	}
	return c.lifecycle.complete()
}

// DeferredScripts returns a copy of deferred scripts in document order. They
// are not executed by Parse; the navigation scheduler owns their later timing.
func (c *scriptParserCoordinator) DeferredScripts() []pageScript {
	if c == nil {
		return nil
	}
	return append([]pageScript(nil), c.deferred...)
}

// AsyncScripts returns a copy of async scripts in discovery order. Fetch
// completion and event-loop scheduling remain the responsibility of the
// navigation scheduler.
func (c *scriptParserCoordinator) AsyncScripts() []pageScript {
	if c == nil {
		return nil
	}
	return append([]pageScript(nil), c.async...)
}

type pageScriptExecutionPlan struct {
	ordered        []pageScript
	parserBlocking []pageScript
	async          []pageScript
	deferScripts   []pageScript
}

// executionOrder returns a deterministic grouping for diagnostics only.
// The live navigation scheduler runs external async scripts as fetches complete
// at safe Runtime-owner boundaries; they may execute before or after defer
// scripts and DOMContentLoaded. Deferred scripts remain document-ordered.
func (p pageScriptExecutionPlan) executionOrder() []pageScript {
	ordered := make([]pageScript, 0, len(p.ordered))
	ordered = append(ordered, p.parserBlocking...)
	ordered = append(ordered, p.async...)
	ordered = append(ordered, p.deferScripts...)
	return ordered
}

// planPageScriptExecution groups classic scripts by scheduling class while
// preserving document order within each class. The navigation scheduler may
// subsequently reorder external async scripts by fetch completion.
func planPageScriptExecution(scripts []pageScript) pageScriptExecutionPlan {
	ordered := append([]pageScript(nil), scripts...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].order < ordered[j].order })
	plan := pageScriptExecutionPlan{ordered: ordered}
	for _, script := range ordered {
		switch script.scheduling {
		case ScriptSchedulingAsync:
			plan.async = append(plan.async, script)
		case ScriptSchedulingDefer:
			plan.deferScripts = append(plan.deferScripts, script)
		default:
			plan.parserBlocking = append(plan.parserBlocking, script)
		}
	}
	return plan
}

// scanHTMLScriptTokens discovers classic script elements directly from the HTML
// tokenizer without requiring a completed DOM. It is an incremental discovery
// primitive; DOM tree construction and parser pause/resume are not yet wired.
func scanHTMLScriptTokens(reader io.Reader, visit func(pageScript) error) error {
	return scanHTMLScriptTokensContext(context.Background(), reader, visit)
}

// scanHTMLScriptTokensContext incrementally discovers classic scripts while
// honoring cancellation between tokenizer reads.
func scanHTMLScriptTokensContext(ctx context.Context, reader io.Reader, visit func(pageScript) error) error {
	if ctx == nil { return fmt.Errorf("goheadless: nil HTML token context") }
	if reader == nil { return fmt.Errorf("goheadless: nil HTML token reader") }
	if visit == nil { return fmt.Errorf("goheadless: nil script token visitor") }
	if err := ctx.Err(); err != nil { return err }
	tokenizer := xhtml.NewTokenizer(contextReader{ctx: ctx, reader: reader})
	tokenizer.SetMaxBuf(maxScriptBytes + 1024) // Allow one bounded script token plus its closing markup.
	var current *pageScript
	order := 0
	totalInlineBytes := 0
	for {
		if err := ctx.Err(); err != nil { return err }
		switch tokenizer.Next() {
		case xhtml.ErrorToken:
			if err := tokenizer.Err(); err != nil && err != io.EOF { return err }
			if current != nil { return fmt.Errorf("goheadless: unterminated script element") }
			return nil
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			name, hasAttr := tokenizer.TagName()
			if !strings.EqualFold(string(name), "script") { continue }
			if current != nil { return fmt.Errorf("goheadless: nested script start token") }
			script := pageScript{order: order, scheduling: ScriptSchedulingParserBlocking}
			order++
			scriptType := ""
			for hasAttr {
				key, value, more := tokenizer.TagAttr()
				switch strings.ToLower(string(key)) {
				case "src": script.src = string(value)
				case "type":
					scriptType = strings.ToLower(strings.TrimSpace(strings.SplitN(string(value), ";", 2)[0]))
				case "async": script.scheduling = ScriptSchedulingAsync
				case "defer": if script.scheduling != ScriptSchedulingAsync { script.scheduling = ScriptSchedulingDefer }
				}
				hasAttr = more
			}
			switch scriptType {
			case "", "text/javascript", "application/javascript", "text/ecmascript", "application/ecmascript":
				current = &script
			default:
				// Module scripts and data blocks are not classic scripts. Keep
				// their position in the document order, but do not emit them.
			}
		case xhtml.TextToken:
			if current != nil && current.src == "" {
				text := tokenizer.Text()
				if len(text) > maxScriptBytes-len(current.code) {
					return fmt.Errorf("goheadless: inline script exceeds %d byte limit", maxScriptBytes)
				}
				if len(text) > maxTotalScriptBytes-totalInlineBytes {
					return fmt.Errorf("goheadless: total inline script source exceeds %d byte limit", maxTotalScriptBytes)
				}
				totalInlineBytes += len(text)
				current.code += string(text)
			}
		case xhtml.EndTagToken:
			name, _ := tokenizer.TagName()
			if current != nil && strings.EqualFold(string(name), "script") {
				// Classic inline scripts execute as parser-inserted scripts in
				// document order; async/defer only affect external classic scripts.
				if current.src == "" {
					current.scheduling = ScriptSchedulingParserBlocking
				}
				if err := visit(*current); err != nil { return err }
				current = nil
			}
		}
	}
}

// headlessJSScriptExecutor adapts the page's existing Goja realm to the engine-neutral
// ScriptExecutor contract. Replacing the engine no longer changes navigation's
// script discovery, resource loading, or scheduling code.
func scriptErrorSourceLabel(record ScriptRecord) string {
	if record.SourceURL != nil { return record.SourceURL.Redacted() }
	if record.Order > 0 { return fmt.Sprintf("inline script %d", record.Order) }
	return "inline script"
}

// redactScriptSourceURL returns a safe diagnostic label for an external script URL.
// Invalid URLs deliberately omit their raw input because malformed userinfo may
// still contain credentials.
func redactScriptSourceURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "invalid script URL"
	}
	return parsed.Redacted()
}

type headlessJSScriptExecutor struct{}

func scriptExecutionSourceName(record ScriptRecord) string {
	if record.SourceURL != nil {
		return record.SourceURL.Redacted()
	}
	if record.Order > 0 {
		return fmt.Sprintf("inline-script-%d", record.Order)
	}
	return "inline-script"
}

func (headlessJSScriptExecutor) Execute(ctx context.Context, execution ScriptExecution) error {
	runtime, ok := execution.Runtime.(*headlessjs.Runtime)
	if !ok || runtime == nil {
		return fmt.Errorf("JavaScript realm is not initialized")
	}
	if ctx == nil {
		return fmt.Errorf("JavaScript context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Preserve the script URL in the engine's compiled Program so runtime
	// exceptions carry a real filename and source position in their stack.
	_, err := runtime.RunScript(scriptExecutionSourceName(execution.Record), execution.Source)
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	return err
}

// boundedScriptTextContent copies script text only while both the per-script
// and document-wide inline source budgets remain available.
func boundedScriptTextContent(root *xhtml.Node, remainingScriptBytes, remainingTotalBytes int) (string, int, error) {
	if remainingScriptBytes < 0 || remainingTotalBytes < 0 {
		return "", 0, fmt.Errorf("goheadless: invalid script source budget")
	}
	var builder strings.Builder
	total := 0
	var visit func(*xhtml.Node) error
	visit = func(node *xhtml.Node) error {
		if node == nil { return nil }
		if node.Type == xhtml.TextNode {
			n := len(node.Data)
			if n > remainingScriptBytes-total {
				return fmt.Errorf("goheadless: inline script exceeds %d byte limit", maxScriptBytes)
			}
			if n > remainingTotalBytes-total {
				return fmt.Errorf("goheadless: total inline script source exceeds %d byte limit", maxTotalScriptBytes)
			}
			builder.WriteString(node.Data)
			total += n
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if err := visit(child); err != nil { return err }
		}
		return nil
	}
	if err := visit(root); err != nil { return "", total, err }
	return builder.String(), total, nil
}

func (p *Page) executeDocumentScripts(ctx context.Context, doc *Document, baseURL *url.URL, navigationSeq uint64, candidate *navigationCandidate, parserSessions ...*parserScriptExecutionSession) (*pageRuntimeOwner, error) {
	var parserSession *parserScriptExecutionSession
	if len(parserSessions) > 0 { parserSession = parserSessions[0] }
	if ctx == nil { return nil, fmt.Errorf("goheadless: JavaScript execution context must not be nil") }
	if p == nil || doc == nil || doc.root == nil { return nil, nil }
	if candidate == nil { return nil, fmt.Errorf("navigation candidate is not initialized") }

	var scripts []pageScript
	var extractionErr error
	scriptOrder, totalInlineBytes := 0, 0
	priorScriptBytes := 0
	if parserSession != nil { priorScriptBytes = parserSession.totalBytes }
	walk(doc.root, func(node *xhtml.Node) {
		if extractionErr != nil || !isExecutableHTMLScriptNode(node) { return }
		scriptType := strings.ToLower(strings.TrimSpace(strings.Split(attribute(node, "type"), ";")[0]))
		scheduling := ScriptSchedulingParserBlocking
		if hasAttribute(node, "async") { scheduling = ScriptSchedulingAsync
		} else if hasAttribute(node, "defer") { scheduling = ScriptSchedulingDefer }
		currentOrder := scriptOrder
		scriptOrder++
		if parserSession != nil {
			if _, alreadyExecuted := parserSession.executedNodes[node]; alreadyExecuted { return }
		}
		switch scriptType {
		case "", "text/javascript", "application/javascript", "text/ecmascript", "application/ecmascript":
			src, code := attribute(node, "src"), ""
			if src == "" {
				// The async/defer attributes do not make an inline classic
				// script a deferred network task; it executes in document order.
				scheduling = ScriptSchedulingParserBlocking
				var sourceBytes int
				code, sourceBytes, extractionErr = boundedScriptTextContent(node, maxScriptBytes, maxTotalScriptBytes-priorScriptBytes-totalInlineBytes)
				totalInlineBytes += sourceBytes
			}
			scripts = append(scripts, pageScript{node: node, src: src, code: code, order: currentOrder, scheduling: scheduling})
		case "module":
			// Module entry points are fetched by the navigation resource pipeline,
			// but module parsing, dependency loading, and evaluation are not yet
			// implemented. Keep them out of the classic-script execution queue
			// without making an otherwise valid document navigation fail.
		}
	})
	if extractionErr != nil {
		return nil, extractionErr
	}

	plan := planPageScriptExecution(scripts)
	execCtx, cancel := context.WithTimeout(ctx, scriptExecutionLimit)
	defer cancel()
	if parserSession == nil {
		var err error
		parserSession, err = p.newParserScriptExecutionSession(doc, baseURL, navigationSeq)
		if err != nil {
			return nil, fmt.Errorf("goheadless: initialize candidate JavaScript Runtime owner: %w", err)
		}
		candidate.runtimeOwner = parserSession.owner
	}
	if parserSession.owner == nil || parserSession.eventLoop == nil {
		return nil, fmt.Errorf("goheadless: candidate JavaScript Runtime owner is not initialized")
	}
	totalBytes := priorScriptBytes
	// Track external script bytes already represented in totalBytes. Candidate
	// resources can include a required script that was committed before slower
	// async siblings finish; those pending bytes must remain part of the aggregate
	// source budget until their execution is accounted for.
	executedExternalBytes := 0
	executedInlineBytes := 0
	for _, resource := range candidate.loadedResources {
		if resource != nil && resource.Request.Kind == ResourceKindClassicScript {
			executedExternalBytes += len(resource.Body)
		}
	}
	committedExternalBytes := func() int {
		total := 0
		for _, resource := range candidate.loadedResources {
			if resource != nil && resource.Request.Kind == ResourceKindClassicScript {
				total += len(resource.Body)
			}
		}
		return total
	}
	remainingSourceBytes := maxTotalScriptBytes-priorScriptBytes-totalInlineBytes
	if remainingSourceBytes < 0 { return nil, fmt.Errorf("%w: total script source exceeds the configured size limit", errScriptSourceBudgetExceeded) }
	scriptBudget := newChildResourceBudget(int64(remainingSourceBytes), candidate.budget)
	// Async fetches get an independent source budget so a concurrently
	// downloaded parser/defer script cannot consume their reserved allowance.
	// Their bytes are charged to the navigation budget when committed below.
	asyncScriptBudget := NewResourceBudget(int64(remainingSourceBytes))
	// Async fetch workers reserve source bytes before their Runtime-owner
	// completion is published. Track bytes already represented by committed
	// async resources so required scripts can include queued-but-uncommitted
	// async responses in their aggregate budget check without double-counting.
	asyncCommittedSourceBytes := 0
	pendingAsyncSourceBytes := func() int {
		// Only bytes reserved by async workers but not yet represented by
		// committed async resources remain pending. Clamp defensively because
		// committed accounting is updated on the navigation goroutine.
		pending := int(asyncScriptBudget.Used()) - asyncCommittedSourceBytes
		if pending < 0 {
			return 0
		}
		return pending
	}
	aggregateSourceBytes := func() int {
		pending := committedExternalBytes() - executedExternalBytes
		if pending < 0 { pending = 0 }
		pendingInline := totalInlineBytes - executedInlineBytes
		if pendingInline < 0 { pendingInline = 0 }
		// Required parser/defer work must account for every outstanding async
		// reservation. Async execution uses the committed-only checkpoint below.
		return totalBytes + pending + pendingInline + pendingAsyncSourceBytes()
	}
	executor := p.pipeline.scriptExecutor
	if executor == nil { executor = headlessJSScriptExecutor{} }
	eventLoop := parserSession.eventLoop
	ownerGeneration := candidate.sequence
	if ownerGeneration == 0 {
		ownerGeneration = navigationSeq
	}
	execute := func(script pageScript, source, sourceURL string, resolvedURL *url.URL, index int, includePendingAsyncReservations bool) error {
		// Bound each script independently. The owner request watcher observes
		// this context, so cancellation and Runtime interruption stay serialized.
		scriptCtx, cancelScript := context.WithTimeout(execCtx, scriptExecutionLimit)
		defer cancelScript()
		if err := scriptCtx.Err(); err != nil { return fmt.Errorf("goheadless: JavaScript execution interrupted before script %d: %w", index+1, err) }
		if script.node != nil && script.node.Parent == nil { return nil }
		if len(source) > maxScriptBytes {
			return fmt.Errorf("%w: one script source exceeds the configured size limit", errScriptSourceBudgetExceeded)
		}
		// The source is already represented either by a committed external
		// resource or by the reserved inline-source total. Validate the full
		// aggregate before marking it as executed to avoid double-counting it.
		executionAggregateBytes := aggregateSourceBytes()
		if !includePendingAsyncReservations {
			// This async resource has already passed the committed-only budget
			// check and is now represented by candidate.loadedResources. Do not
			// reject its execution because slower sibling fetches hold reservations
			// that will be checked independently when each sibling is committed.
			executionAggregateBytes -= pendingAsyncSourceBytes()
		}
		if executionAggregateBytes > maxTotalScriptBytes {
			return fmt.Errorf("%w: aggregate script source budget exceeded", errResourceBudgetExceeded)
		}
		totalBytes += len(source)
		if script.src != "" {
			executedExternalBytes += len(source)
		} else {
			executedInlineBytes += len(source)
		}
		recordURL := resolvedURL
		if script.src != "" {
			if finalURL, parseErr := url.Parse(sourceURL); parseErr == nil { recordURL = finalURL }
		}
		record := ScriptRecord{SourceURL: recordURL, InlineSource: script.code, Kind: ScriptKindClassic, Scheduling: script.scheduling, Order: script.order, External: script.src != ""}
		_, err := parserSession.owner.doForGeneration(scriptCtx, ownerGeneration, func(runtime *headlessjs.Runtime) (any, error) {
			execution := ScriptExecution{Record: record, Source: source, Document: doc, BaseURL: cloneURL(baseURL), Runtime: runtime}
			scriptTaskCompleted := false
			scriptExecutionSucceeded := false
			if err := eventLoop.enqueueTask(func(taskCtx context.Context) error {
				executeErr := executor.Execute(taskCtx, execution)
				scriptTaskCompleted = true
				if executeErr != nil {
					if _, isRuntimeExecutor := executor.(headlessJSScriptExecutor); !isRuntimeExecutor || !isRecoverableClassicScriptFailure(executeErr) { return executeErr }
					eventLoop.reportScriptError(fmt.Errorf("classic script %s: %w", scriptErrorSourceLabel(record), executeErr))
					return nil
				}
				scriptExecutionSucceeded = true
				return nil
			}); err != nil {
				return nil, fmt.Errorf("%w: enqueue script task: %v", errScriptExecutionInfrastructure, err)
			}
			// The event loop may already contain earlier tasks (for example,
			// work queued by async completions or timers). Running one task is
			// not sufficient evidence that this script ran: it could consume an
			// unrelated task and incorrectly advance parser/defer ordering.
			// Keep pumping FIFO tasks and their microtask checkpoints until this
			// exact script task has completed.
			for !scriptTaskCompleted {
				if err := scriptCtx.Err(); err != nil {
					return nil, fmt.Errorf("goheadless: execute script task %d interrupted: %w", index+1, err)
				}
				ran, err := eventLoop.runNextTask(scriptCtx)
				if err != nil {
					label := sourceURL
					if label == "" { label = fmt.Sprintf("inline script %d", index+1) }
					return nil, fmt.Errorf("goheadless: execute %s: %w", label, err)
				}
				if !ran {
					return nil, fmt.Errorf("%w: script task %d was not scheduled", errScriptExecutionInfrastructure, index+1)
				}
			}
			// The Runtime task may finish concurrently with navigation/observer
			// cancellation. Recheck on the owner thread before publishing this
			// execution in candidate diagnostics; the outer check after doForGeneration
			// is too late because the record would already have been appended.
			if err := scriptCtx.Err(); err != nil {
				return nil, fmt.Errorf("goheadless: script execution canceled before recording: %w", err)
			}
			// Only successfully completed classic scripts are published as
			// executed candidate scripts. A thrown exception must not make a
			// failed script look like a successful execution in diagnostics.
			if scriptExecutionSucceeded {
				recorded := execution
				recorded.Runtime = nil
				candidate.scripts = append(candidate.scripts, recorded)
			}
			return nil, nil
		})
		if err == nil {
			err = scriptCtx.Err()
		}
		return err
	}
	fetchAndCommit := func(script pageScript) (string, string, *url.URL, error) {
		if baseURL == nil { return "", "", nil, fmt.Errorf("goheadless: page URL is unavailable") }
		reference, err := url.Parse(script.src)
		if err != nil { return "", "", nil, fmt.Errorf("goheadless: invalid script URL %s: %w", redactScriptSourceURL(script.src), err) }
		resolved := baseURL.ResolveReference(reference)
		fetched, err := p.fetchScriptResource(execCtx, resolved, scriptBudget, int64(remainingSourceBytes))
		if err != nil { return "", "", nil, err }
		if fetched == nil || fetched.resource == nil {
			return "", "", nil, fmt.Errorf("%w: required script fetch returned an incomplete resource", errScriptCommitInfrastructure)
		}
		// This fast path is used when no concurrent async results remain (or
		// the fetcher does not opt into concurrency). Revalidate against the
		// aggregate source already executed/committed before publishing the
		// newly fetched resource; the child fetch budget alone cannot account
		// for bytes consumed by independently budgeted async scripts.
		remainingAggregateBytes := maxTotalScriptBytes - aggregateSourceBytes()
		if len(fetched.resource.Body) > remainingAggregateBytes {
			return "", "", nil, fmt.Errorf("%w: aggregate script source budget exceeded before script commit", errResourceBudgetExceeded)
		}
		source, finalURL, err := p.commitFetchedScriptResource(execCtx, fetched, navigationSeq, candidate)
		return source, finalURL, resolved, err
	}

	// Async network work starts before parser-blocking JavaScript is evaluated.
	// Workers only fetch; callbacks, candidate writes and JS execution stay here.
	asyncExternal := make([]pageScript, 0, len(plan.async))
	for _, script := range plan.async { if script.src != "" { asyncExternal = append(asyncExternal, script) } }
	var asyncResults <-chan completedScriptFetch
	var asyncDone <-chan error
	if len(asyncExternal) > 0 {
		if fetcher, ok := p.pipeline.fetcher.(ConcurrentResourceFetcher); ok && fetcher.SupportsConcurrentFetch() {
			var startErr error
			asyncResults, asyncDone, startErr = p.startAsyncScriptResourceFetches(execCtx, parserSession.owner, asyncExternal, baseURL, asyncScriptBudget, int64(remainingSourceBytes))
			if startErr != nil { return nil, startErr }
		}
	}
	asyncFinished := false
	asyncRemaining := len(asyncExternal)
	defer func() {
		if asyncDone != nil && !asyncFinished {
			cancel()
			<-asyncDone // Join fetch workers; the buffered completion channel owns late results.
		}
	}()

	// Async scripts are independent tasks: run completed fetches at safe
	// Runtime-owner boundaries, but never hold parser completion or defer
	// execution hostage to a slower async sibling.
	processAsyncCompletion := func(completed completedScriptFetch) (completionErr error) {
		// Every delivered result owns exactly one decrement, regardless of
		// whether the script loaded, executed, or reported a recoverable error.
		defer func() {
			asyncRemaining--
			if asyncRemaining == 0 && asyncDone != nil {
				select {
				case workerErr := <-asyncDone:
					if workerErr != nil && completionErr == nil {
						completionErr = fmt.Errorf("goheadless: load async scripts: %w", workerErr)
					}
				case <-execCtx.Done():
					if completionErr == nil {
						completionErr = fmt.Errorf("goheadless: async script workers did not settle: %w", execCtx.Err())
					}
				case <-parserSession.owner.done:
					cancel()
					if completionErr == nil {
						completionErr = parserSession.owner.closedError()
					}
				}
				asyncFinished = true
			}
		}()
		// A result may already be buffered when navigation cancellation wins
		// the same scheduler checkpoint. Cancellation is terminal: do not
		// report a recoverable script error, commit its resource, or enter JS.
		if err := execCtx.Err(); err != nil {
			return fmt.Errorf("goheadless: async script completion interrupted: %w", err)
		}
		if completed.err != nil {
			// A fatal sibling fetch cancels the worker-pool context. Other
			// in-flight workers then report context.Canceled, but those
			// secondary results must not mask the original fatal result that
			// is still being delivered through asyncResults. Parent/navigation
			// cancellation was handled above via execCtx.Err().
			if errors.Is(completed.err, context.Canceled) && asyncDone != nil {
				return nil
			}
			if errors.Is(completed.err, errScriptHTTPStatus) && completed.fetched != nil {
				// HTTP status is known from the fetched response, not the
				// network operation. Preserve request-observer delivery on the
				// navigation goroutine while keeping this non-executable result
				// off the Runtime completion queue.
				_, _, commitErr := p.commitFetchedScriptResource(execCtx, completed.fetched, navigationSeq, candidate)
				if commitErr != nil && !errors.Is(commitErr, errScriptHTTPStatus) {
					return fmt.Errorf("goheadless: commit async script %s: %w", redactScriptSourceURL(completed.script.src), commitErr)
				}
			}
			if err := parserSession.reportRecoverableScriptFailure(execCtx, completed.script, completed.err); err != nil {
				return fmt.Errorf("goheadless: load async script %s: %w", redactScriptSourceURL(completed.script.src), err)
			}
			return nil
		}
		if completed.fetched == nil || completed.fetched.resource == nil {
			return fmt.Errorf("%w: async script fetch returned an incomplete resource", errScriptCommitInfrastructure)
		}
		bodyBytes := len(completed.fetched.resource.Body)
		// Reservations for every in-flight async fetch are included when a
		// required parser/defer script is checked. At async commit time, however,
		// only this completion and already committed sources are authoritative:
		// counting reservations for slower siblings would reject the first
		// completion whenever the full worker pool temporarily reserves more
		// bytes than remain after a required script was committed.
		pendingAsync := int(asyncScriptBudget.Used()) - asyncCommittedSourceBytes
		if pendingAsync < 0 {
			pendingAsync = 0
		}
		committedAggregateBytes := aggregateSourceBytes() - pendingAsync
		if committedAggregateBytes > maxTotalScriptBytes-bodyBytes {
			return fmt.Errorf("%w: aggregate script source budget exceeded while committing async script", errResourceBudgetExceeded)
		}
		if !candidate.budget.Reserve(int64(bodyBytes)) {
			return fmt.Errorf("%w: navigation resource budget exhausted while committing async script", errResourceBudgetExceeded)
		}
		source, sourceURL, err := p.commitFetchedScriptResource(execCtx, completed.fetched, navigationSeq, candidate)
		if err != nil {
			// Cancellation initiated by this resource's observer is navigation-
			// fatal. Do not route it through the recoverable script-error path.
			if ctxErr := execCtx.Err(); ctxErr != nil {
				return fmt.Errorf("goheadless: async script commit interrupted: %w", ctxErr)
			}
			// HTTP status failures are navigation-fatal for parser-blocking
			// scripts, but an async script reports its own error event and does
			// not prevent sibling async scripts or the load event from settling.
			if errors.Is(err, errScriptHTTPStatus) {
				if dispatchErr := parserSession.dispatchScriptError(execCtx, completed.script.node); dispatchErr != nil {
					return fmt.Errorf("goheadless: commit async script %s: %w", redactScriptSourceURL(completed.script.src), dispatchErr)
				}
				return nil
			}
			if reportErr := parserSession.reportRecoverableScriptFailure(execCtx, completed.script, err); reportErr != nil {
				return fmt.Errorf("goheadless: commit async script %s: %w", redactScriptSourceURL(completed.script.src), reportErr)
			}
			return nil
		}
		asyncCommittedSourceBytes += bodyBytes
		if err := execute(completed.script, source, sourceURL, completed.fetched.finalURL, completed.script.order, false); err != nil {
			if reportErr := parserSession.reportRecoverableScriptFailure(execCtx, completed.script, err); reportErr != nil {
				return reportErr
			}
		}
		return nil
	}
	processAsyncResult := func(wait bool) (bool, error) {
		if asyncRemaining == 0 || asyncResults == nil {
			return false, nil
		}
		var completed completedScriptFetch
		if wait {
			select {
			case completed = <-asyncResults:
			case <-execCtx.Done():
				return false, fmt.Errorf("goheadless: async script loading interrupted: %w", execCtx.Err())
			case <-parserSession.owner.done:
				return false, parserSession.owner.closedError()
			}
		} else {
			select {
			case completed = <-asyncResults:
			default:
				return false, nil
			}
		}
		return true, processAsyncCompletion(completed)
	}
	drainReadyAsyncResults := func() error {
		for {
			processed, err := processAsyncResult(false)
			if err != nil {
				return err
			}
			if !processed {
				if err := execCtx.Err(); err != nil {
					return err
				}
				// Do not queue another Runtime-owner request while the bounded
				// completion queue is saturated. Pump one async result first:
				// this either observes the fatal queue-full result or lets the
				// owner drain capacity before lifecycle dispatch is enqueued.
				if asyncResults != nil && asyncRemaining > 0 &&
					cap(parserSession.owner.completions) > 0 &&
					len(parserSession.owner.completions) == cap(parserSession.owner.completions) {
					processed, err = processAsyncResult(true)
					if err != nil {
						return err
					}
					if processed {
						continue
					}
				}
				return nil
			}
		}
	}

	// Required parser/defer script fetches run independently so the navigation
	// goroutine can keep applying completed async fetches at safe script-task
	// boundaries while the required resource is still in flight.
	fetchRequiredAndPump := func(script pageScript) (string, string, *url.URL, error) {
		if asyncResults == nil || asyncRemaining == 0 {
			return fetchAndCommit(script)
		}
		if baseURL == nil { return "", "", nil, fmt.Errorf("goheadless: page URL is unavailable") }
		reference, err := url.Parse(script.src)
		if err != nil { return "", "", nil, fmt.Errorf("goheadless: invalid script URL %s: %w", redactScriptSourceURL(script.src), err) }
		resolved := baseURL.ResolveReference(reference)
		type requiredFetchResult struct { fetched *fetchedScriptResource; err error }
		required := make(chan requiredFetchResult, 1)
		go func() {
			// Required parser/defer fetches must not reserve bytes from the
			// async-only source budget: async workers have priority at the
			// next navigation checkpoint, and the required response is
			// revalidated against totalBytes before it is committed.
			fetched, fetchErr := p.fetchScriptResource(execCtx, resolved, candidate.budget, int64(remainingSourceBytes))
			required <- requiredFetchResult{fetched: fetched, err: fetchErr}
		}()
		stopRequiredFetch := func() {
			cancel()
			<-required // Fetch workers must honor the shared execution context.
		}
		for {
			select {
			case result := <-required:
				if err := execCtx.Err(); err != nil {
					return "", "", nil, fmt.Errorf("goheadless: required script loading interrupted: %w", err)
				}
				if result.err != nil { return "", "", nil, result.err }
				// Prefer async completions already delivered at this checkpoint
				// before advancing the parser/defer script sequence.
				if err := drainReadyAsyncResults(); err != nil { return "", "", nil, err }
				// Async scripts may have consumed source budget while this fetch
				// was in flight. Revalidate against the navigation-owned total
				// immediately before committing the concurrently fetched resource.
				if result.fetched == nil || result.fetched.resource == nil {
					return "", "", nil, fmt.Errorf("%w: required script fetch returned an incomplete resource", errScriptCommitInfrastructure)
				}
				// aggregateSourceBytes already includes all async reservations
				// not yet represented by committed async resources. Do not subtract
				// those reservations a second time when validating this required fetch.
				remainingAggregateBytes := maxTotalScriptBytes - aggregateSourceBytes()
				if len(result.fetched.resource.Body) > remainingAggregateBytes {
					return "", "", nil, fmt.Errorf("%w: aggregate script source budget exceeded (including outstanding async reservations)", errResourceBudgetExceeded)
				}
				source, sourceURL, commitErr := p.commitFetchedScriptResource(execCtx, result.fetched, navigationSeq, candidate)
				return source, sourceURL, resolved, commitErr
			case completed := <-asyncResults:
				if err := processAsyncCompletion(completed); err != nil {
					stopRequiredFetch()
					return "", "", nil, err
				}
			case <-execCtx.Done():
				stopRequiredFetch()
				return "", "", nil, fmt.Errorf("goheadless: required script loading interrupted: %w", execCtx.Err())
			case <-parserSession.owner.done:
				stopRequiredFetch()
				return "", "", nil, parserSession.owner.closedError()
			}
		}
	}

	for index, script := range plan.parserBlocking {
		source, sourceURL := script.code, ""
		var resolved *url.URL
		scriptReady := true
		if script.src != "" {
			var err error
			source, sourceURL, resolved, err = fetchRequiredAndPump(script)
			if err != nil {
				if reportErr := parserSession.reportRecoverableScriptFailure(execCtx, script, err); reportErr != nil {
					return nil, fmt.Errorf("goheadless: load script %s: %w", redactScriptSourceURL(script.src), reportErr)
				}
				scriptReady = false
			}
		} else if baseURL != nil { sourceURL = baseURL.String() }
		if scriptReady {
			if err := execute(script, source, sourceURL, resolved, index, true); err != nil {
				return nil, err
			}
		}
		if err := drainReadyAsyncResults(); err != nil { return nil, err }
	}

	// Inline classic scripts with async attributes still execute as parser
	// discovered scripts; only external async scripts are independently queued.
	for index, script := range plan.async {
		if script.src != "" {
			continue
		}
		sourceURL := ""
		if baseURL != nil { sourceURL = baseURL.String() }
		if err := execute(script, script.code, sourceURL, nil, index, true); err != nil {
			return nil, err
		}
	}
	if err := drainReadyAsyncResults(); err != nil { return nil, err }

	if err := parserSession.dispatchLifecycleEvent(execCtx, "document", "", "interactive"); err != nil {
		return nil, fmt.Errorf("goheadless: transition document to interactive: %w", err)
	}

	for index, script := range plan.deferScripts {
		if err := drainReadyAsyncResults(); err != nil { return nil, err }
		source, sourceURL := script.code, ""
		var resolved *url.URL
		scriptReady := true
		if script.src != "" {
			var err error
			source, sourceURL, resolved, err = fetchRequiredAndPump(script)
			if err != nil {
				if reportErr := parserSession.reportRecoverableScriptFailure(execCtx, script, err); reportErr != nil {
					return nil, fmt.Errorf("goheadless: load deferred script %s: %w", redactScriptSourceURL(script.src), reportErr)
				}
				scriptReady = false
			}
		} else if baseURL != nil { sourceURL = baseURL.String() }

		// Fetching a deferred script can take arbitrarily long and pumps async
		// fetch completions while it waits. Those async script tasks may enqueue
		// Promise jobs, so the checkpoint before the fetch is not sufficient:
		// drain again on the Runtime owner immediately before executing defer.
		if _, err := parserSession.owner.doForGeneration(execCtx, ownerGeneration, func(runtime *headlessjs.Runtime) (any, error) {
			if err := eventLoop.performMicrotaskCheckpoint(execCtx); err != nil {
				return nil, fmt.Errorf("goheadless: checkpoint before deferred script: %w", err)
			}
			return nil, nil
		}); err != nil {
			return nil, err
		}
		if scriptReady {
			if err := execute(script, source, sourceURL, resolved, index, true); err != nil {
				return nil, err
			}
		}
		// Do not pump another ready async script after the deferred-script
		// sequence. DOMContentLoaded is independent of async script completion;
		// dispatch it before waiting for remaining async work below.
	}
	if err := parserSession.dispatchLifecycleEvent(execCtx, "document", "DOMContentLoaded", ""); err != nil {
		return nil, fmt.Errorf("goheadless: dispatch DOMContentLoaded: %w", err)
	}

	// DOMContentLoaded does not wait for async scripts. The navigation still
	// waits for them before commit/load, matching the load-event dependency.
	if asyncResults != nil {
		for asyncRemaining > 0 {
			if _, err := processAsyncResult(true); err != nil {
				return nil, err
			}
		}
		if asyncDone != nil && !asyncFinished {
			if err := <-asyncDone; err != nil {
				return nil, fmt.Errorf("goheadless: load async scripts: %w", err)
			}
			asyncFinished = true
		}
	} else {
		// Fetchers without concurrent opt-in retain sequential I/O, but async
		// scripts are not allowed to delay defer execution or DOMContentLoaded.
		for index, script := range plan.async {
			if script.src == "" {
				continue
			}
			source, sourceURL, resolved, err := fetchAndCommit(script)
			if err != nil {
				if reportErr := parserSession.reportRecoverableScriptFailure(execCtx, script, err); reportErr != nil {
					return nil, fmt.Errorf("goheadless: load async script %s: %w", redactScriptSourceURL(script.src), reportErr)
				}
				continue
			}
			if err := execute(script, source, sourceURL, resolved, index, true); err != nil {
				if reportErr := parserSession.reportRecoverableScriptFailure(execCtx, script, err); reportErr != nil {
					return nil, reportErr
				}
			}
		}
	}
	return parserSession.owner, nil
}

func (p *Page) fetchScript(ctx context.Context, scriptURL *url.URL, navigationSeq uint64, budget *ResourceBudget) (string, string, error) {
	return p.fetchScriptForCandidate(ctx, scriptURL, navigationSeq, budget, nil)
}

func (p *Page) fetchScriptForCandidate(ctx context.Context, scriptURL *url.URL, navigationSeq uint64, budget *ResourceBudget, candidate *navigationCandidate) (string, string, error) {
	return p.fetchScriptForCandidateWithLimit(ctx, scriptURL, navigationSeq, budget, candidate, int64(maxTotalScriptBytes))
}

type fetchedScriptResource struct {
	resource *ResourceResponse
	finalURL *url.URL
	request *http.Request
	response *http.Response
}

const maxConcurrentScriptFetches = 4

type completedScriptFetch struct {
	script pageScript
	fetched *fetchedScriptResource
	completedAt time.Time
	err error
	observed bool
}

// startAsyncScriptResourceFetches streams each completed fetch through a bounded
// channel. The caller drains the channel on the navigation goroutine and is
// therefore the only code that commits resources or touches the JS runtime.
func (p *Page) startAsyncScriptResourceFetches(ctx context.Context, owner *pageRuntimeOwner, scripts []pageScript, baseURL *url.URL, budget *ResourceBudget, remainingBytes int64) (<-chan completedScriptFetch, <-chan error, error) {
	if ctx == nil { return nil, nil, fmt.Errorf("goheadless: async script fetch context must not be nil") }
	if err := ctx.Err(); err != nil { return nil, nil, err }
	if owner == nil { return nil, nil, errPageRuntimeOwnerClosed }
	// Do not start network workers when the Runtime that owns their
	// completion callbacks has already begun or completed shutdown.
	select {
	case <-owner.stop:
		return nil, nil, owner.closedError()
	case <-owner.done:
		return nil, nil, owner.closedError()
	default:
	}
	fetcher, ok := p.pipeline.fetcher.(ConcurrentResourceFetcher)
	if !ok || !fetcher.SupportsConcurrentFetch() { return nil, nil, fmt.Errorf("goheadless: resource fetcher does not opt in to concurrent fetches") }
	// Capability negotiation can block while navigation cancellation or Runtime
	// shutdown begins. Revalidate both owners before creating worker state.
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	select {
	case <-owner.stop:
		return nil, nil, owner.closedError()
	case <-owner.done:
		return nil, nil, owner.closedError()
	default:
	}
	type fetchJob struct { script pageScript; target *url.URL; err error }
	jobs := make(chan fetchJob, len(scripts))
	for _, script := range scripts {
		if script.src == "" { continue }
		if baseURL == nil {
			jobs <- fetchJob{script: script, err: fmt.Errorf("goheadless: page URL is unavailable")}
			continue
		}
		reference, err := url.Parse(script.src)
		if err != nil {
			jobs <- fetchJob{script: script, err: fmt.Errorf("goheadless: invalid async script URL %s: %w", redactScriptSourceURL(script.src), err)}
			continue
		}
		jobs <- fetchJob{script: script, target: baseURL.ResolveReference(reference)}
	}
	close(jobs)
	jobCount := len(jobs)
	results := make(chan completedScriptFetch, jobCount)
	done := make(chan error, 1)
	if jobCount == 0 { close(results); done <- nil; close(done); return results, done, nil }
	workerCount := jobCount
	if workerCount > maxConcurrentScriptFetches { workerCount = maxConcurrentScriptFetches }
	// Keep the caller's cancellation signal separate from the internal worker
	// pool context. A fatal task cancels fetchCtx, but must not affect done.
	parentDone := ctx.Done()
	fetchCtx, cancel := context.WithCancel(ctx)
	// Runtime shutdown owns the lifetime of callbacks queued to that Runtime.
	// Stop network work as soon as the owner begins closing, even when the
	// navigation context has not yet been canceled by its caller.
	ownerWatcherDone := make(chan struct{})
	go func() {
		defer close(ownerWatcherDone)
		select {
		case <-owner.stop:
			cancel()
		case <-fetchCtx.Done():
		}
	}()
	ownerShutdownError := func() error {
		if isClosed(owner.stop) || isClosed(owner.done) {
			return owner.closedError()
		}
		return nil
	}
	var sourceBudgetMu sync.Mutex
	var reservedSourceBytes int64
	var acceptedMu sync.Mutex
	acceptedCompletions := 0
	handoffFailed := false
	// Acknowledgements are emitted only after an accepted Runtime-owner
	// completion has published its apply/discard result to the result stream.
	// The coordinator uses them to distinguish finished fetches from finished
	// handoffs without making the fetch workers wait on the Runtime owner.
	delivered := make(chan struct{}, jobCount)
	var workers sync.WaitGroup
	// Completion delivery belongs to the Runtime owner queue: apply publishes
	// successful results, while discard publishes a terminal shutdown result.
	for worker := 0; worker < workerCount; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for {
				select {
				case <-fetchCtx.Done(): return
				case job, open := <-jobs:
					if !open { return }
					// A select may choose a buffered job even when cancellation is
					// already ready. Recheck before starting network work so a
					// canceled pool cannot begin another fetch after handoff failure.
					if err := fetchCtx.Err(); err != nil {
						if ownerErr := ownerShutdownError(); ownerErr != nil {
							err = ownerErr
						}
						results <- completedScriptFetch{script: job.script, completedAt: time.Now(), err: err}
						return
					}
					// The owner may close after the entry preflight but before
					// this worker claims its first job. Do not rely solely on the
					// watcher goroutine being scheduled before network work starts.
					if ownerErr := ownerShutdownError(); ownerErr != nil {
						results <- completedScriptFetch{script: job.script, completedAt: time.Now(), err: ownerErr}
						return
					}
					var fetched *fetchedScriptResource
					err := job.err
					if err == nil { fetched, err = p.fetchScriptResource(fetchCtx, job.target, budget, remainingBytes) }
					// A fetcher may finish with an ordinary transport error (or even
					// success) after shutdown begins. Runtime closure takes precedence:
					// no result from that point can be committed to the closed owner.
					if ownerErr := ownerShutdownError(); ownerErr != nil {
						err = ownerErr
					}
					completedAt := time.Now()
					if err == nil && fetched != nil && fetched.resource != nil &&
						(fetched.resource.StatusCode < http.StatusOK || fetched.resource.StatusCode >= http.StatusMultipleChoices) {
						err = fmt.Errorf("%w: %d", errScriptHTTPStatus, fetched.resource.StatusCode)
					}
					if err == nil {
						sourceBudgetMu.Lock()
						bodyBytes := int64(len(fetched.resource.Body))
						if bodyBytes > remainingBytes-reservedSourceBytes {
							err = fmt.Errorf("%w: aggregate script source budget exceeded", errResourceBudgetExceeded)
						} else { reservedSourceBytes += bodyBytes }
						sourceBudgetMu.Unlock()
					}
					completed := completedScriptFetch{script: job.script, fetched: fetched, completedAt: completedAt, err: err}
					publish := func(result completedScriptFetch) { results <- result }
					// A recoverable fetch failure has no Runtime-side state to
					// apply. Publish it directly instead of routing a no-op
					// completion through the owner queue; the navigation
					// goroutine will dispatch the element error event on the
					// owner at its normal scheduler boundary. This also keeps a
					// transient network failure independent of owner handoff.
					if errors.Is(err, errPageRuntimeOwnerClosed) {
						publish(completed)
						continue
					}
					if err != nil && isRecoverableClassicScriptFailure(err) {
						publish(completed)
						continue
					}
					completion := pageRuntimeHostCompletion{
						generation: owner.generation, kind: "async-script-resource",
						apply: func(_ *headlessjs.Runtime, _ any, completionErr error) {
							result := completed
							if completionErr != nil { result.err = completionErr }
							publish(result)
							delivered <- struct{}{}
						},
						discard: func(discardErr error) {
							result := completed
							result.err = discardErr
							publish(result)
							delivered <- struct{}{}
						},
					}
					if enqueueErr := owner.enqueueNextHostCompletion(completion); enqueueErr != nil {
						completed.err = enqueueErr
						publish(completed)
						acceptedMu.Lock()
						handoffFailed = true
						acceptedMu.Unlock()
						cancel()
						return
					}
					acceptedMu.Lock()
					acceptedCompletions++
					acceptedMu.Unlock()
					if err != nil && !isRecoverableClassicScriptFailure(err) { cancel(); return }
				}
			}
		}()
	}
	go func() {
		workers.Wait()
		// A fatal fetch error or parent cancellation can stop the bounded worker
		// pool while jobs are still queued. Give every unclaimed script one
		// terminal result as well; the navigation coordinator accounts for
		// asyncRemaining by result count and must never wait for work that was
		// abandoned when the pool was canceled.
		for job := range jobs {
			terminalErr := fetchCtx.Err()
			// Distinguish Runtime shutdown from ordinary navigation or
			// worker-pool cancellation for jobs that never reached a worker.
			// The owner-closed error is the terminal outcome for every script
			// whose Runtime handoff can no longer be performed.
			if ownerErr := ownerShutdownError(); ownerErr != nil {
				terminalErr = ownerErr
			}
			if terminalErr == nil {
				terminalErr = context.Canceled
			}
			results <- completedScriptFetch{
				script: job.script, completedAt: time.Now(), err: terminalErr,
			}
		}
		cancel()
		<-ownerWatcherDone
		// Report a parent-context error only when the parent cancellation
		// signal actually fired. Internal worker-pool cancellation is private
		// to fetchCtx and fatal task errors travel through results.
		var coordinatorErr error
		acceptedMu.Lock()
		accepted := acceptedCompletions
		failedHandoff := handoffFailed
		acceptedMu.Unlock()
		// Fetch completion is not Runtime handoff completion. Keep the
		// coordinator alive until every accepted completion has published its
		// terminal result, unless the caller cancels first. This lets parent
		// cancellation promptly release navigation while preserving queued
		// results for the owner to apply or discard later.
		for deliveredCount := 0; !failedHandoff && deliveredCount < accepted; deliveredCount++ {
			if parentDone == nil {
				<-delivered
				continue
			}
			select {
			case <-delivered:
			case <-parentDone:
				coordinatorErr = ctx.Err()
				deliveredCount = accepted
			}
			if coordinatorErr != nil {
				break
			}
		}
		if coordinatorErr == nil && parentDone != nil {
			select {
			case <-parentDone:
				coordinatorErr = ctx.Err()
			default:
			}
		}
		done <- coordinatorErr
		close(done)
	}()
	return results, done, nil
}

// fetchAsyncScriptResources downloads async external scripts with a bounded
// worker pool. It returns results in actual fetch-completion order. Workers
// only touch the concurrency-safe fetcher and ResourceBudget; navigation
// callbacks, candidate mutation, and JavaScript execution remain on the caller.
func (p *Page) fetchAsyncScriptResources(ctx context.Context, scripts []pageScript, baseURL *url.URL, budget *ResourceBudget, remainingBytes int64) ([]completedScriptFetch, error) {
	if ctx == nil { return nil, fmt.Errorf("goheadless: async script fetch context must not be nil") }
	if err := ctx.Err(); err != nil { return nil, err }
	if len(scripts) == 0 { return nil, nil }
	fetcher, ok := p.pipeline.fetcher.(ConcurrentResourceFetcher)
	if !ok || !fetcher.SupportsConcurrentFetch() {
		return nil, fmt.Errorf("goheadless: resource fetcher does not opt in to concurrent fetches")
	}
	// Capability negotiation may block or race with caller cancellation.
	// Recheck before allocating the job queue and starting worker goroutines.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if baseURL == nil { return nil, fmt.Errorf("goheadless: resolve async script: page URL is unavailable") }
	type fetchJob struct { script pageScript; target *url.URL }
	jobs := make(chan fetchJob, len(scripts))
	for _, script := range scripts {
		if script.src == "" { continue }
		reference, err := url.Parse(script.src)
		if err != nil { return nil, fmt.Errorf("goheadless: invalid async script URL %s: %w", redactScriptSourceURL(script.src), err) }
		jobs <- fetchJob{script: script, target: baseURL.ResolveReference(reference)}
	}
	close(jobs)
	jobCount := len(jobs)
	if jobCount == 0 { return nil, nil }
	workerCount := jobCount
	if workerCount > maxConcurrentScriptFetches { workerCount = maxConcurrentScriptFetches }
	fetchCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan completedScriptFetch, jobCount)
	var sourceBudgetMu sync.Mutex
	var reservedSourceBytes int64
	var workers sync.WaitGroup
	for worker := 0; worker < workerCount; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for {
				select {
				case <-fetchCtx.Done():
					return
				case job, open := <-jobs:
					if !open { return }
					if err := fetchCtx.Err(); err != nil {
						results <- completedScriptFetch{script: job.script, completedAt: time.Now(), err: err}
						return
					}
					fetched, err := p.fetchScriptResource(fetchCtx, job.target, budget, remainingBytes)
					completedAt := time.Now()
					if err == nil {
						sourceBudgetMu.Lock()
						bodyBytes := int64(len(fetched.resource.Body))
						if bodyBytes > remainingBytes-reservedSourceBytes {
							err = fmt.Errorf("%w: aggregate script source budget exceeded", errResourceBudgetExceeded)
						} else {
							reservedSourceBytes += bodyBytes
						}
						sourceBudgetMu.Unlock()
					}
					results <- completedScriptFetch{script: job.script, fetched: fetched, completedAt: completedAt, err: err}
					if err != nil { cancel(); return }
				}
			}
		}()
	}
	go func() { workers.Wait(); close(results) }()
	completed := make([]completedScriptFetch, 0, jobCount)
	var firstErr error
	for result := range results {
		completed = append(completed, result)
		if result.err != nil && firstErr == nil && result.err != context.Canceled {
			firstErr = result.err
		}
	}
	sort.SliceStable(completed, func(i, j int) bool { return completed[i].completedAt.Before(completed[j].completedAt) })
	if firstErr != nil { return completed, firstErr }
	if err := ctx.Err(); err != nil { return completed, err }
	for _, result := range completed {
		if result.err != nil { return completed, result.err }
	}
	return completed, nil
}

// fetchScriptResource performs network I/O and builds immutable notification
// snapshots. It deliberately does not mutate navigationCandidate or invoke
// page callbacks, so callers may safely run it in bounded fetch workers.
func (p *Page) fetchScriptResource(ctx context.Context, scriptURL *url.URL, budget *ResourceBudget, remainingBytes int64) (*fetchedScriptResource, error) {
	if p == nil || p.pipeline.fetcher == nil {
		return nil, fmt.Errorf("%w: resource loader is not initialized", errScriptCommitInfrastructure)
	}
	return fetchScriptResourceWithHost(ctx, p.pipeline.fetcher, p.pipeline.maxResourceBytes, scriptURL, budget, remainingBytes)
}

// fetchScriptResourceWithHost performs navigation-neutral classic-script
// fetching and response snapshot construction. Navigation ownership, observer
// delivery, and cancellation classification remain with the caller.
func fetchScriptResourceWithHost(
	ctx context.Context,
	fetcher ResourceFetcher,
	maxResourceBytes int64,
	scriptURL *url.URL,
	budget *ResourceBudget,
	remainingBytes int64,
) (*fetchedScriptResource, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: script fetch context must not be nil", errScriptCommitInfrastructure)
	}
	if fetcher == nil {
		return nil, fmt.Errorf("%w: resource loader is not initialized", errScriptCommitInfrastructure)
	}
	if scriptURL == nil || (scriptURL.Scheme != "http" && scriptURL.Scheme != "https") || scriptURL.Host == "" {
		return nil, fmt.Errorf("unsupported script URL")
	}
	requestHeaders := make(http.Header)
	requestHeaders.Set("Accept", "*/*")
	return fetchScriptResourceWithRequest(ctx, fetcher, maxResourceBytes, ResourceRequest{
		URL: cloneURL(scriptURL), Kind: ResourceKindClassicScript,
		Initiator: "script", Method: http.MethodGet, Header: requestHeaders,
	}, budget, remainingBytes)
}

// fetchScriptResourceWithRequest shares bounded fetch and response-snapshot
// construction across Page and child Frame navigations while preserving the
// caller's frame-specific request metadata (initiator and source node).
func fetchScriptResourceWithRequest(
	ctx context.Context,
	fetcher ResourceFetcher,
	maxResourceBytes int64,
	resourceRequest ResourceRequest,
	budget *ResourceBudget,
	remainingBytes int64,
) (*fetchedScriptResource, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: script fetch context must not be nil", errScriptCommitInfrastructure)
	}
	if fetcher == nil {
		return nil, fmt.Errorf("%w: resource loader is not initialized", errScriptCommitInfrastructure)
	}
	if resourceRequest.URL == nil || (resourceRequest.URL.Scheme != "http" && resourceRequest.URL.Scheme != "https") || resourceRequest.URL.Host == "" {
		return nil, fmt.Errorf("unsupported script URL")
	}
	maxBytes := int64(maxScriptBytes)
	if remainingBytes <= 0 {
		return nil, fmt.Errorf("%w: no remaining script source budget", errScriptSourceBudgetExceeded)
	}
	if maxResourceBytes > 0 && maxResourceBytes < maxBytes {
		maxBytes = maxResourceBytes
	}
	if remainingBytes < maxBytes {
		maxBytes = remainingBytes
	}
	resourceRequest.URL = cloneURL(resourceRequest.URL)
	if resourceRequest.Kind == ResourceKindDocument { resourceRequest.Kind = ResourceKindClassicScript }
	if resourceRequest.Method == "" { resourceRequest.Method = http.MethodGet }
	// Header is a map: clone it before applying defaults so the helper never
	// mutates request metadata owned by the caller.
	resourceRequest.Header = resourceRequest.Header.Clone()
	if resourceRequest.Header == nil { resourceRequest.Header = make(http.Header) }
	if resourceRequest.Header.Get("Accept") == "" { resourceRequest.Header.Set("Accept", "*/*") }
	// ResourceFetcher implementations are caller-supplied and may not
	// reliably short-circuit an already-canceled context. Do not start a
	// request after cancellation, and let cancellation win over a late
	// transport error or successful response.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	resource, err := fetcher.Fetch(ctx, resourceRequest, maxBytes, budget)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, redactResourceFetchError(err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if resource == nil {
		return nil, fmt.Errorf("resource loader returned an empty response")
	}
	finalURL := resource.FinalURL
	if finalURL == nil {
		finalURL = resourceRequest.URL
	}
	httpRequest := &http.Request{Method: resourceRequest.Method, URL: cloneURL(finalURL), Header: resourceRequest.Header.Clone()}
	response := new(http.Response)
	if resource.Response != nil {
		*response = *resource.Response
		if resource.Response.Request != nil {
			response.Request = resource.Response.Request.Clone(ctx)
		}
	}
	// ResourceResponse's top-level fields are the canonical immutable snapshot.
	httpRequest.URL = cloneURL(finalURL)
	response.StatusCode = resource.StatusCode
	response.Header = resource.Header.Clone()
	response.Request = resourceObserverRequest(httpRequest, response, resource.ResponseRequestMetadataComplete)
	httpRequest = response.Request
	response.Body = io.NopCloser(strings.NewReader(string(resource.Body)))
	return &fetchedScriptResource{
		resource: resource, finalURL: cloneURL(finalURL),
		request: httpRequest, response: response,
	}, nil
}

// commitFetchedScriptResource applies navigation-visible side effects on the
// caller's goroutine after a fetch has completed.
func (p *Page) commitFetchedScriptResource(ctx context.Context, fetched *fetchedScriptResource, navigationSeq uint64, candidate *navigationCandidate) (string, string, error) {
	if p == nil {
		return "", "", fmt.Errorf("%w: page script host is unavailable", errScriptCommitInfrastructure)
	}
	return commitFetchedScriptResourceWithHost(ctx, fetched, candidate,
		func(request *http.Request, response *http.Response, body []byte) {
			p.notifyRequest(request, response, body, navigationSeq)
		},
		func(finalURL *url.URL, cause error) error {
			return p.navigationCancellationError(navigationSeq, finalURL.Redacted(), cause)
		},
	)
}

// commitFetchedScriptResourceWithHost applies the navigation-independent
// portion of a fetched classic-script response. The injected callbacks own
// observer delivery and cancellation classification, allowing child Frames
// to reuse the same status, candidate-resource, and source-return semantics.
func commitFetchedScriptResourceWithHost(
	ctx context.Context,
	fetched *fetchedScriptResource,
	candidate *navigationCandidate,
	notify func(*http.Request, *http.Response, []byte),
	classifyCancellation func(*url.URL, error) error,
) (string, string, error) {
	if ctx == nil {
		return "", "", fmt.Errorf("%w: script commit context must not be nil", errScriptCommitInfrastructure)
	}
	if fetched == nil || fetched.resource == nil || fetched.finalURL == nil {
		return "", "", fmt.Errorf("%w: fetched script resource is incomplete", errScriptCommitInfrastructure)
	}
	if notify == nil || classifyCancellation == nil {
		return "", "", fmt.Errorf("%w: script commit host is incomplete", errScriptCommitInfrastructure)
	}
	// Do not publish a request observer event for work that was already
	// canceled before the commit boundary. Keep the post-notification check:
	// observers are allowed to cancel navigation synchronously, and that
	// cancellation must still prevent candidate mutation and script execution.
	if err := ctx.Err(); err != nil {
		return "", "", classifyCancellation(fetched.finalURL, err)
	}
	notify(fetched.request, fetched.response, fetched.resource.Body)
	if err := ctx.Err(); err != nil {
		return "", "", classifyCancellation(fetched.finalURL, err)
	}
	if fetched.resource.StatusCode < http.StatusOK || fetched.resource.StatusCode >= http.StatusMultipleChoices {
		return "", "", fmt.Errorf("%w: %d", errScriptHTTPStatus, fetched.resource.StatusCode)
	}
	if candidate != nil {
		candidate.loadedResources = append(candidate.loadedResources, fetched.resource)
	}
	return string(fetched.resource.Body), fetched.finalURL.String(), nil
}

func (p *Page) fetchScriptForCandidateWithLimit(ctx context.Context, scriptURL *url.URL, navigationSeq uint64, budget *ResourceBudget, candidate *navigationCandidate, remainingBytes int64) (string, string, error) {
	fetched, err := p.fetchScriptResource(ctx, scriptURL, budget, remainingBytes)
	if err != nil {
		return "", "", err
	}
	return p.commitFetchedScriptResource(ctx, fetched, navigationSeq, candidate)
}

func runPageJavaScript(ctx context.Context, runtime *headlessjs.Runtime, source string) error {
	_, err := runPageJavaScriptValue(ctx, runtime, source)
	return err
}

func runPageJavaScriptValue(ctx context.Context, runtime *headlessjs.Runtime, source string) (headlessjs.Value, error) {
	if ctx == nil {
		return nil, fmt.Errorf("JavaScript context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// The Runtime owner is the single authority for interruption. Its request
	// watcher interrupts this execution when ctx is canceled and joins that
	// watcher before clearing the Runtime's interrupt flag. A second watcher
	// here could race Interrupt against ClearInterrupt and poison the next run.
	value, err := runtime.RunString(source)
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	return value, err
}

type browserDOMEventState struct {
	eventType string
	timeStamp float64
	detail headlessjs.Value
	bubbles bool
	cancelable bool
	composed bool
	target headlessjs.Value
	currentTarget headlessjs.Value
	eventPhase int
	defaultPrevented bool
	dispatching bool
	propagationStopped bool
	immediatePropagationStopped bool
	passiveDispatch bool
	path []headlessjs.Value
}

type browserEventListener struct {
	callback headlessjs.Value
	capture bool
	once bool
	passive bool
	signal *headlessjs.Object
	abortCallback headlessjs.Value
}

type browserAbortSignalState struct {
	aborted bool
	reason headlessjs.Value
}

type jsFrameDocumentFacade struct {
	target *WindowProxy
	generation uint64
	object *headlessjs.Object
}

type jsDOMBridge struct {
	frame                   *Frame
	windowProxies           map[*xhtml.Node]*headlessjs.Object
	windowProxyTargets      map[*xhtml.Node]*WindowProxy
	documentFacades         map[*xhtml.Node]*jsFrameDocumentFacade
	runtime                 *headlessjs.Runtime
	localStorage            *Storage
	sessionStorage          *Storage
	storagePrototype        *headlessjs.Object
	storageAreas            map[*headlessjs.Object]*Storage
	storageTargets           map[*headlessjs.Object]*headlessjs.Object
	materializedStorageKeys  map[*headlessjs.Object]map[string]bool
	timeOrigin              time.Time
	readyState              string
	document                *Document
	documentTarget          *headlessjs.Object
	windowTarget            *headlessjs.Object
	elements                map[*xhtml.Node]*headlessjs.Object
	nodes                   map[*headlessjs.Object]*Element
	eventListeners          map[*headlessjs.Object]map[string][]browserEventListener
	eventStates             map[*headlessjs.Object]*browserDOMEventState
	abortSignalStates       map[*headlessjs.Object]*browserAbortSignalState
	abortControllerSignals  map[*headlessjs.Object]*headlessjs.Object
	eventLoop               *browserEventLoop
	closed                  bool
}

func newJSDOMBridge(runtime *headlessjs.Runtime, document *Document, localStorage, sessionStorage *Storage, frames ...*Frame) *jsDOMBridge {
	bridge := &jsDOMBridge{
		windowProxies: make(map[*xhtml.Node]*headlessjs.Object),
		windowProxyTargets: make(map[*xhtml.Node]*WindowProxy),
		documentFacades: make(map[*xhtml.Node]*jsFrameDocumentFacade),
		runtime: runtime, timeOrigin: time.Now(), readyState: "loading", document: document,
		localStorage: localStorage, sessionStorage: sessionStorage,
		elements: make(map[*xhtml.Node]*headlessjs.Object),
		nodes: make(map[*headlessjs.Object]*Element),
		eventListeners: make(map[*headlessjs.Object]map[string][]browserEventListener),
		eventStates: make(map[*headlessjs.Object]*browserDOMEventState),
		abortSignalStates: make(map[*headlessjs.Object]*browserAbortSignalState),
		abortControllerSignals: make(map[*headlessjs.Object]*headlessjs.Object),
	}
	if len(frames) > 0 { bridge.frame = frames[0] }
	return bridge
}

// domStringArgument applies Web IDL DOMString conversion to a required argument.
// Symbol is rejected because implicit DOMString conversion uses ECMAScript ToString,
// which throws for Symbol primitives (unlike Symbol.prototype.toString()).
func (b *jsDOMBridge) domString(value headlessjs.Value, method string) string {
	converted := value.ToString()
	// ToString on an Object first performs ToPrimitive. A custom valueOf or
	// toString may therefore produce a Symbol even when the original argument
	// itself was not a Symbol.
	if _, ok := converted.(*headlessjs.Symbol); ok {
		panic(b.runtime.NewTypeError(fmt.Sprintf("%s: cannot convert a Symbol value to a string", method)))
	}
	return converted.String()
}

func (b *jsDOMBridge) domStringArgument(call headlessjs.FunctionCall, index int, method string) string {
	if index < 0 || index >= len(call.Arguments) {
		panic(b.runtime.NewTypeError(fmt.Sprintf("%s requires argument %d", method, index+1)))
	}
	return b.domString(call.Argument(index), method)
}

func (b *jsDOMBridge) install() error {
	rt := b.runtime
	document := rt.NewObject()
	requireArguments := func(call headlessjs.FunctionCall, count int, method string) {
		if len(call.Arguments) < count {
			panic(rt.NewTypeError(fmt.Sprintf("%s requires at least %d argument(s)", method, count)))
		}
	}
	if err := document.Set("createElement", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Document.createElement")
		element, err := b.document.CreateElement(b.domStringArgument(call, 0, "Document.createElement"))
		if err != nil { panic(rt.NewGoError(err)) }
		return b.elementValue(element)
	}); err != nil { return err }
	if err := document.Set("getElementById", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Document.getElementById")
		return b.elementValue(b.document.GetElementByID(b.domStringArgument(call, 0, "Document.getElementById")))
	}); err != nil { return err }
	if err := document.Set("querySelector", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Document.querySelector")
		return b.elementValue(b.document.QuerySelector(b.domStringArgument(call, 0, "Document.querySelector")))
	}); err != nil { return err }
	if err := document.Set("querySelectorAll", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Document.querySelectorAll")
		matches := b.document.QuerySelectorAll(b.domStringArgument(call, 0, "Document.querySelectorAll"))
		values := make([]interface{}, 0, len(matches))
		for _, element := range matches { values = append(values, b.elementValue(element)) }
		return rt.NewArray(values...)
	}); err != nil { return err }
	if err := document.Set("getElementsByTagName", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Document.getElementsByTagName")
		matches := b.document.GetElementsByTagName(b.domStringArgument(call, 0, "Document.getElementsByTagName"))
		values := make([]interface{}, 0, len(matches))
		for _, element := range matches { values = append(values, b.elementValue(element)) }
		return rt.NewArray(values...)
	}); err != nil { return err }
	if err := document.Set("getElementsByClassName", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Document.getElementsByClassName")
		matches := b.document.GetElementsByClassName(b.domStringArgument(call, 0, "Document.getElementsByClassName"))
		values := make([]interface{}, 0, len(matches))
		for _, element := range matches { values = append(values, b.elementValue(element)) }
		return rt.NewArray(values...)
	}); err != nil { return err }

	titleGetter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return rt.ToValue(b.document.Title()) })
	titleSetter := rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if title := b.document.QuerySelector("title"); title != nil {
			_ = title.SetTextContent(b.domStringArgument(call, 0, "Document.title"))
		}
		return headlessjs.Undefined()
	})
	if err := document.DefineAccessorProperty("title", titleGetter, titleSetter, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { return err }
	if err := document.DefineAccessorProperty("readyState", rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
		return rt.ToValue(b.readyState)
	}), headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { return err }
	for _, entry := range []struct{name, tag string}{
		{name: "body", tag: "body"}, {name: "head", tag: "head"}, {name: "documentElement", tag: "html"},
	} {
		tag := entry.tag
		getter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
			elements := b.document.GetElementsByTagName(tag)
			if len(elements) == 0 { return headlessjs.Null() }
			return b.elementValue(elements[0])
		})
		if err := document.DefineAccessorProperty(entry.name, getter, headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { return err }
	}
	if err := rt.Set("document", document); err != nil { return err }
	b.documentTarget = document
	if err := b.installEventConstructor(); err != nil { return err }
	if err := b.installAbortController(); err != nil { return err }

	window := rt.GlobalObject()
	b.windowTarget = window
	if err := b.installEventTarget(window); err != nil { return err }
	if err := b.installEventTarget(document); err != nil { return err }
	if err := window.Set("document", document); err != nil { return err }
	if err := window.Set("window", window); err != nil { return err }
	if err := window.Set("self", window); err != nil { return err }
	if err := document.Set("defaultView", window); err != nil { return err }
	if b.localStorage == nil || b.sessionStorage == nil { return fmt.Errorf("goheadless: page storage is not initialized") }
	if err := b.installStorageInterface(); err != nil { return err }
	localStorageObject, err := b.storageObject(b.localStorage)
	if err != nil { return fmt.Errorf("goheadless: install localStorage object: %w", err) }
	if err := window.Set("localStorage", localStorageObject); err != nil { return err }
	sessionStorageObject, err := b.storageObject(b.sessionStorage)
	if err != nil { return fmt.Errorf("goheadless: install sessionStorage object: %w", err) }
	if err := window.Set("sessionStorage", sessionStorageObject); err != nil { return err }

	console := rt.NewObject()
	noop := func(headlessjs.FunctionCall) headlessjs.Value { return headlessjs.Undefined() }
	for _, method := range []string{"log", "info", "warn", "error", "debug"} {
		if err := console.Set(method, noop); err != nil { return err }
	}
	return rt.Set("console", console)
}



// installStorageInterface installs the shared Web IDL Storage interface prototype.
func (b *jsDOMBridge) installStorageInterface() error {
	rt := b.runtime
	if b.storageAreas == nil { b.storageAreas = make(map[*headlessjs.Object]*Storage) }
	if b.storageTargets == nil { b.storageTargets = make(map[*headlessjs.Object]*headlessjs.Object) }
	if b.materializedStorageKeys == nil { b.materializedStorageKeys = make(map[*headlessjs.Object]map[string]bool) }
	syncMaterializedKey := func(receiver *headlessjs.Object, key string, exists bool, value string) {
		target := b.storageTargets[receiver]
		if target == nil || !b.materializedStorageKeys[receiver][key] { return }
		if exists {
			_ = target.Set(key, b.runtime.ToValue(value))
			return
		}
		if err := target.Delete(key); err == nil {
			delete(b.materializedStorageKeys[receiver], key)
		}
	}
	syncMaterializedKeys := func(receiver *headlessjs.Object) {
		target := b.storageTargets[receiver]
		if target == nil { return }
		for key := range b.materializedStorageKeys[receiver] {
			if err := target.Delete(key); err == nil {
				delete(b.materializedStorageKeys[receiver], key)
			}
		}
	}
	constructor := func(headlessjs.ConstructorCall) *headlessjs.Object {
		panic(rt.NewTypeError("Illegal constructor"))
	}
	if err := rt.Set("Storage", constructor); err != nil { return err }
	storageConstructor := rt.Get("Storage").ToObject(rt)
	prototypeValue := storageConstructor.Get("prototype")
	prototype, ok := prototypeValue.(*headlessjs.Object)
	if !ok || prototype == nil { return fmt.Errorf("goheadless: Storage constructor has no object prototype") }
	b.storagePrototype = prototype

	storageForReceiver := func(call headlessjs.FunctionCall, method string) *Storage {
		receiver, ok := call.This.(*headlessjs.Object)
		if !ok || receiver == nil {
			panic(rt.NewTypeError("Illegal invocation: Storage."+method+" called on an incompatible receiver"))
		}
		storage := b.storageAreas[receiver]
		if storage == nil {
			panic(rt.NewTypeError("Illegal invocation: Storage."+method+" called on an incompatible receiver"))
		}
		return storage
	}
	defineMethod := func(name string, method func(headlessjs.FunctionCall) headlessjs.Value) error {
		return prototype.DefineDataProperty(name, rt.ToValue(method), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE, headlessjs.FLAG_FALSE)
	}
	if err := defineMethod("getItem", func(call headlessjs.FunctionCall) headlessjs.Value {
		storage := storageForReceiver(call, "getItem")
		if len(call.Arguments) == 0 { panic(rt.NewTypeError("Storage.getItem requires an argument")) }
		value, ok := storage.GetItem(b.domStringArgument(call, 0, "Storage.getItem"))
		if !ok { return headlessjs.Null() }
		return rt.ToValue(value)
	}); err != nil { return err }
	if err := defineMethod("setItem", func(call headlessjs.FunctionCall) headlessjs.Value {
		storage := storageForReceiver(call, "setItem")
		if len(call.Arguments) < 2 { panic(rt.NewTypeError("Storage.setItem requires two arguments")) }
		key, value := b.domStringArgument(call, 0, "Storage.setItem"), b.domStringArgument(call, 1, "Storage.setItem")
		storage.SetItem(key, value)
		syncMaterializedKey(call.This.(*headlessjs.Object), key, true, value)
		return headlessjs.Undefined()
	}); err != nil { return err }
	if err := defineMethod("removeItem", func(call headlessjs.FunctionCall) headlessjs.Value {
		storage := storageForReceiver(call, "removeItem")
		if len(call.Arguments) == 0 { panic(rt.NewTypeError("Storage.removeItem requires an argument")) }
		key := b.domStringArgument(call, 0, "Storage.removeItem")
		storage.RemoveItem(key)
		syncMaterializedKey(call.This.(*headlessjs.Object), key, false, "")
		return headlessjs.Undefined()
	}); err != nil { return err }
	if err := defineMethod("clear", func(call headlessjs.FunctionCall) headlessjs.Value {
		receiver := call.This.(*headlessjs.Object)
		storageForReceiver(call, "clear").Clear()
		syncMaterializedKeys(receiver)
		return headlessjs.Undefined()
	}); err != nil { return err }
	if err := defineMethod("key", func(call headlessjs.FunctionCall) headlessjs.Value {
		storage := storageForReceiver(call, "key")
		if len(call.Arguments) == 0 { panic(rt.NewTypeError("Storage.key requires an argument")) }
		key, ok := storage.Key(int(call.Argument(0).ToInteger()))
		if !ok { return headlessjs.Null() }
		return rt.ToValue(key)
	}); err != nil { return err }
	lengthGetter := rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		return rt.ToValue(storageForReceiver(call, "length").Length())
	})
	if err := prototype.DefineAccessorProperty("length", lengthGetter, headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_FALSE); err != nil {
		return err
	}
	return nil
}

// storageObject creates an instance whose methods and length accessor are inherited
// from the realm's shared Storage.prototype.
func (b *jsDOMBridge) storageObject(storage *Storage) (*headlessjs.Object, error) {
	if storage == nil { return nil, fmt.Errorf("goheadless: cannot create Storage object without a storage area") }
	if b.storagePrototype == nil || b.storageAreas == nil {
		return nil, fmt.Errorf("goheadless: Storage interface is not initialized")
	}
	target := b.runtime.NewObject()
	if err := target.SetPrototype(b.storagePrototype); err != nil { return nil, err }
	// Keep the ordinary target empty: the native Proxy supplies the dynamic
	// Storage named/indexed properties while inherited interface members remain
	// ordinary prototype properties.
	b.storageAreas[target] = storage
	hasOwnString := func(property string) bool {
		for _, ownProperty := range target.GetOwnPropertyNames() {
			if ownProperty == property { return true }
		}
		return false
	}
	// Storage named properties are hidden by properties anywhere on the
	// prototype chain. This also keeps inherited interface members visible
	// to the Proxy's has/ownKeys/descriptor traps.
	hasPrototypeString := func(property string) bool {
		for prototype := target.Prototype(); prototype != nil; prototype = prototype.Prototype() {
			for _, ownProperty := range prototype.GetOwnPropertyNames() {
				if ownProperty == property { return true }
			}
		}
		return false
	}
	materializedDescriptors := make(map[string]headlessjs.PropertyDescriptor)
	materializedStorageKeys := make(map[string]bool)
	proxy := b.runtime.NewProxy(target, &headlessjs.ProxyTrapConfig{
		Get: func(_ *headlessjs.Object, property string, _ headlessjs.Value) headlessjs.Value {
			// Materialized Storage keys remain own target properties after
			// preventExtensions, but their configurable values still represent
			// the shared backing area. Read that area on every access so other
			// Page runtimes do not need to mutate this runtime's JS objects.
			if materializedStorageKeys[property] {
				if descriptor, ok := materializedDescriptors[property]; ok && (descriptor.Configurable == headlessjs.FLAG_TRUE || descriptor.Writable == headlessjs.FLAG_TRUE) {
					if value, exists := storage.GetItem(property); exists {
						return b.runtime.ToValue(value)
					}
					return headlessjs.Undefined()
				}
			}
			// Explicitly materialized target properties (for example a
			// descriptor change or a shadow of an inherited member) retain
			// ordinary object semantics. Virtual Storage keys, however, must
			// consult the shared backing area before any incidental target
			// property left by Proxy descriptor processing.
			if _, materialized := materializedDescriptors[property]; materialized {
				return target.Get(property)
			}
			if hasPrototypeString(property) {
				return target.Get(property)
			}
			if value, ok := storage.GetItem(property); ok {
				return b.runtime.ToValue(value)
			}
			if hasOwnString(property) {
				return target.Get(property)
			}
			if value := target.Get(property); !headlessjs.IsUndefined(value) {
				return value
			}
			return headlessjs.Undefined()
		},
		Set: func(_ *headlessjs.Object, property string, value headlessjs.Value, _ headlessjs.Value) bool {
			if hasOwnString(property) {
				if err := target.Set(property, value); err != nil { return false }
				if descriptor, ok := materializedDescriptors[property]; ok && descriptor.Writable == headlessjs.FLAG_TRUE {
					descriptor.Value = value
					materializedDescriptors[property] = descriptor
					if materializedStorageKeys[property] {
						storage.SetItem(property, b.domString(value, "Storage named property assignment"))
					}
				}
				return true
			}
			if hasPrototypeString(property) {
				if err := target.Set(property, value); err != nil { return false }
				// Some inherited properties (for example Object.prototype's
				// __proto__ accessor) handle assignment without creating an own
				// data property. Cache only actual own-property shadows.
				if hasOwnString(property) {
					materializedDescriptors[property] = headlessjs.PropertyDescriptor{
						Value: target.Get(property), Writable: headlessjs.FLAG_TRUE,
						Enumerable: headlessjs.FLAG_TRUE, Configurable: headlessjs.FLAG_TRUE,
					}
				}
				return true
			}
			if !target.IsExtensible() { return false }
			storage.SetItem(property, b.domString(value, "Storage named property assignment"))
			return true
		},
		Has: func(_ *headlessjs.Object, property string) bool {
			if hasOwnString(property) || hasPrototypeString(property) { return true }
			_, ok := storage.GetItem(property)
			return ok
		},
		DeleteProperty: func(_ *headlessjs.Object, property string) bool {
			// Deleting an own property created by shadowing an inherited Storage
			// member must reveal the prototype member again. Only names that are
			// not own target properties are backed by the Storage area.
			if hasOwnString(property) {
				wasStorageKey := materializedStorageKeys[property]
				if err := target.Delete(property); err != nil { return false }
				delete(materializedDescriptors, property)
				delete(materializedStorageKeys, property)
				if wasStorageKey {
					storage.RemoveItem(property)
				}
				return true
			}
			// A Storage key that collides with an inherited interface member is
			// not exposed as a named property. Deleting that inherited member
			// must not delete the hidden entry from the backing Storage area.
			if hasPrototypeString(property) { return true }
			storage.RemoveItem(property)
			return true
		},
		GetOwnPropertyDescriptor: func(_ *headlessjs.Object, property string) headlessjs.PropertyDescriptor {
			if descriptor, ok := materializedDescriptors[property]; ok {
				if !hasOwnString(property) {
					delete(materializedDescriptors, property)
					return headlessjs.PropertyDescriptor{}
				}
				if materializedStorageKeys[property] && (descriptor.Configurable == headlessjs.FLAG_TRUE || descriptor.Writable == headlessjs.FLAG_TRUE) {
					// A non-extensible target must continue reporting its own key,
					// even after the backing Storage entry is removed. Its value can
					// still be reflected dynamically because the target property is
					// configurable.
					if value, exists := storage.GetItem(property); exists {
						descriptor.Value = b.runtime.ToValue(value)
					} else {
						descriptor.Value = headlessjs.Undefined()
					}
					materializedDescriptors[property] = descriptor
					return descriptor
				}
				if descriptor.Writable == headlessjs.FLAG_TRUE {
					descriptor.Value = target.Get(property)
					materializedDescriptors[property] = descriptor
				}
				return descriptor
			}
			if hasOwnString(property) { return headlessjs.PropertyDescriptor{} }
			if hasPrototypeString(property) { return headlessjs.PropertyDescriptor{} }
			// Once the target is non-extensible, a new backing-area key cannot
			// be exposed as a virtual own property without violating Proxy invariants.
			if !target.IsExtensible() { return headlessjs.PropertyDescriptor{} }
			value, ok := storage.GetItem(property)
			if !ok { return headlessjs.PropertyDescriptor{} }
			return headlessjs.PropertyDescriptor{
				Value: b.runtime.ToValue(value), Writable: headlessjs.FLAG_TRUE,
				Enumerable: headlessjs.FLAG_TRUE, Configurable: headlessjs.FLAG_TRUE,
			}
		},
		DefineProperty: func(_ *headlessjs.Object, property string, descriptor headlessjs.PropertyDescriptor) bool {
			if descriptor.IsAccessor() { return false }
			if current, materialized := materializedDescriptors[property]; materialized {
				value := current.Value
				storageBacked := materializedStorageKeys[property]
				if storageBacked {
					if stored, exists := storage.GetItem(property); exists {
						value = b.runtime.ToValue(stored)
					} else {
						// removeItem/clear may leave a configurable own target key
						// behind after preventExtensions. A later descriptor update
						// must operate on its observable undefined value, not
						// recreate a Storage entry containing the string "undefined".
						value = headlessjs.Undefined()
						storageBacked = false
					}
				}
				if descriptor.Value != nil { value = descriptor.Value }
				writable := current.Writable
				if descriptor.Writable != headlessjs.FLAG_NOT_SET { writable = descriptor.Writable }
				enumerable := current.Enumerable
				if descriptor.Enumerable != headlessjs.FLAG_NOT_SET { enumerable = descriptor.Enumerable }
				configurable := current.Configurable
				if descriptor.Configurable != headlessjs.FLAG_NOT_SET { configurable = descriptor.Configurable }

				if current.Configurable != headlessjs.FLAG_TRUE {
					// Non-configurable target properties may still receive compatible
					// partial data-descriptor updates.
					if configurable == headlessjs.FLAG_TRUE || enumerable != current.Enumerable { return false }
					if current.Writable == headlessjs.FLAG_FALSE && writable == headlessjs.FLAG_TRUE { return false }
					if current.Writable == headlessjs.FLAG_FALSE && !value.SameAs(current.Value) { return false }
				}
				if err := target.DefineDataProperty(property, value, writable, configurable, enumerable); err != nil { return false }
				if storageBacked {
					// Keep the Storage entry alive even when seal/freeze makes
					// the materialized JS property non-configurable. Storage API
					// methods operate on the backing area independently of the
					// property's descriptor attributes.
					storage.SetItem(property, b.domString(value, "Storage named property assignment"))
				} else {
					// The backing key was removed by another Storage operation;
					// descriptor changes now harden an ordinary target property.
					delete(materializedStorageKeys, property)
				}
				current.Value, current.Writable = value, writable
				current.Enumerable, current.Configurable = enumerable, configurable
				materializedDescriptors[property] = current
				return true
			}
			if hasOwnString(property) { return false }
			if hasPrototypeString(property) {
				value := descriptor.Value
				if value == nil { value = headlessjs.Undefined() }
				writable, enumerable, configurable := descriptor.Writable, descriptor.Enumerable, descriptor.Configurable
				if writable == headlessjs.FLAG_NOT_SET { writable = headlessjs.FLAG_FALSE }
				if enumerable == headlessjs.FLAG_NOT_SET { enumerable = headlessjs.FLAG_FALSE }
				if configurable == headlessjs.FLAG_NOT_SET { configurable = headlessjs.FLAG_FALSE }
				if err := target.DefineDataProperty(property, value, writable, configurable, enumerable); err != nil { return false }
				materializedDescriptors[property] = headlessjs.PropertyDescriptor{
					Value: value, Writable: writable, Enumerable: enumerable, Configurable: configurable,
				}
				return true
			}
			if !target.IsExtensible() { return false }

			// A virtual Storage property begins as a configurable, writable,
			// enumerable data property. Apply partial descriptors against that
			// current shape instead of treating omitted flags as false.
			existingValue, exists := storage.GetItem(property)
			value := headlessjs.Value(headlessjs.Undefined())
			writable, enumerable, configurable := headlessjs.FLAG_FALSE, headlessjs.FLAG_FALSE, headlessjs.FLAG_FALSE
			if exists {
				value = b.runtime.ToValue(existingValue)
				writable, enumerable, configurable = headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE
			}
			if descriptor.Value != nil { value = descriptor.Value }
			if descriptor.Writable != headlessjs.FLAG_NOT_SET { writable = descriptor.Writable }
			if descriptor.Enumerable != headlessjs.FLAG_NOT_SET { enumerable = descriptor.Enumerable }
			if descriptor.Configurable != headlessjs.FLAG_NOT_SET { configurable = descriptor.Configurable }

			// Keep ordinary Storage data properties virtual. Any descriptor
			// that changes their default attributes is materialized on target,
			// where the engine can enforce the resulting descriptor exactly.
			if writable == headlessjs.FLAG_TRUE && enumerable == headlessjs.FLAG_TRUE && configurable == headlessjs.FLAG_TRUE {
				storage.SetItem(property, b.domString(value, "Storage named property assignment"))
				return true
			}
			if err := target.DefineDataProperty(property, value, writable, configurable, enumerable); err != nil {
				return false
			}
			storage.RemoveItem(property)
			materializedDescriptors[property] = headlessjs.PropertyDescriptor{
				Value: value, Writable: writable,
				Enumerable: enumerable, Configurable: configurable,
			}
			return true
		},
		IsExtensible: func(_ *headlessjs.Object) bool {
			return target.IsExtensible()
		},
		PreventExtensions: func(_ *headlessjs.Object) bool {
			// Materialize all virtual Storage keys before making the ordinary
			// Proxy target non-extensible. Once frozen, ownKeys must report
			// exactly the target's own keys and new virtual keys must be rejected.
			keys := make([]string, 0, storage.Length())
			for index := 0; index < storage.Length(); index++ {
				key, ok := storage.Key(index)
				if ok && !hasPrototypeString(key) { keys = append(keys, key) }
			}
			for _, key := range keys {
				if hasOwnString(key) || hasPrototypeString(key) { continue }
				value, ok := storage.GetItem(key)
				if !ok { continue }
				storedValue := b.runtime.ToValue(value)
				if err := target.DefineDataProperty(key, storedValue, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil {
					return false
				}
				materializedDescriptors[key] = headlessjs.PropertyDescriptor{
					Value: storedValue, Writable: headlessjs.FLAG_TRUE,
					Enumerable: headlessjs.FLAG_TRUE, Configurable: headlessjs.FLAG_TRUE,
				}
			}
			for _, key := range keys {
				// Keep the backing entry after materializing it on the Proxy
				// target. Storage API methods and other Page runtimes share this
				// area; removing it here makes a just-materialized property read
				// as undefined and can cause Object.seal/freeze to snapshot the
				// wrong value. OwnKeys already suppresses duplicate virtual keys
				// by checking hasOwnString.
				materializedStorageKeys[key] = true
			}
			return target.PreventExtensions() == nil
		},
		OwnKeys: func(_ *headlessjs.Object) *headlessjs.Object {
			// Proxy ownKeys must retain every own target key, including symbols,
			// before adding virtual Storage keys. Otherwise symbol properties
			// created on the ordinary target violate Proxy invariants.
			keys := make([]interface{}, 0, len(target.GetOwnPropertyNames())+len(target.GetOwnPropertySymbols())+storage.Length())
			for _, key := range target.GetOwnPropertyNames() { keys = append(keys, key) }
			for _, symbol := range target.GetOwnPropertySymbols() { keys = append(keys, symbol) }
			if !target.IsExtensible() { return b.runtime.NewArray(keys...) }
			for index := 0; index < storage.Length(); index++ {
				key, ok := storage.Key(index)
				if !ok || hasOwnString(key) || hasPrototypeString(key) { continue }
				keys = append(keys, key)
			}
			return b.runtime.NewArray(keys...)
		},
	})
	object, ok := b.runtime.ToValue(proxy).(*headlessjs.Object)
	if !ok || object == nil { return nil, fmt.Errorf("goheadless: failed to create Storage proxy") }
	b.storageAreas[object] = storage
	b.storageTargets[object] = target
	b.materializedStorageKeys[object] = materializedStorageKeys
	return object, nil
}

// installEventConstructor installs a small Event implementation with readonly
// observable state. Dispatch mutates the private state record, never JS properties.
func (b *jsDOMBridge) installEventConstructor() error {
	rt := b.runtime
	constructor := func(call headlessjs.ConstructorCall) *headlessjs.Object {
		eventType := ""
		if len(call.Arguments) > 0 && !headlessjs.IsUndefined(call.Arguments[0]) {
			eventType = b.domString(call.Arguments[0], "Event")
		}
		init := headlessjs.Undefined()
		if len(call.Arguments) > 1 { init = call.Arguments[1] }
		state := &browserDOMEventState{eventType: eventType, timeStamp: float64(time.Since(b.timeOrigin)) / float64(time.Millisecond), detail: headlessjs.Null(), target: headlessjs.Null(), currentTarget: headlessjs.Null()}
		if options, ok := init.(*headlessjs.Object); ok {
			if v := options.Get("bubbles"); v != nil { state.bubbles = v.ToBoolean() }
			if v := options.Get("cancelable"); v != nil { state.cancelable = v.ToBoolean() }
			if v := options.Get("composed"); v != nil { state.composed = v.ToBoolean() }
		}
		object := call.This
		b.eventStates[object] = state
		return object
	}
	if err := rt.Set("Event", constructor); err != nil { return err }
	eventConstructor := rt.Get("Event").ToObject(rt)
	eventPrototype := eventConstructor.Get("prototype").ToObject(rt)
	stateFor := func(this headlessjs.Value) *browserDOMEventState {
		object, ok := this.(*headlessjs.Object)
		if !ok { return nil }
		return b.eventStates[object]
	}
	defineReadonly := func(prototype *headlessjs.Object, name string, getter func(*browserDOMEventState) headlessjs.Value) error {
		return prototype.DefineAccessorProperty(name, rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
			state := stateFor(call.This)
			if state == nil { return headlessjs.Undefined() }
			return getter(state)
		}), headlessjs.Undefined(), headlessjs.FLAG_FALSE, headlessjs.FLAG_TRUE)
	}
	for _, property := range []struct {
		name string
		get func(*browserDOMEventState) headlessjs.Value
	}{
		{"type", func(s *browserDOMEventState) headlessjs.Value { return rt.ToValue(s.eventType) }},
		{"bubbles", func(s *browserDOMEventState) headlessjs.Value { return rt.ToValue(s.bubbles) }},
		{"cancelable", func(s *browserDOMEventState) headlessjs.Value { return rt.ToValue(s.cancelable) }},
		{"composed", func(s *browserDOMEventState) headlessjs.Value { return rt.ToValue(s.composed) }},
		{"target", func(s *browserDOMEventState) headlessjs.Value { return s.target }},
		{"currentTarget", func(s *browserDOMEventState) headlessjs.Value { return s.currentTarget }},
		{"eventPhase", func(s *browserDOMEventState) headlessjs.Value { return rt.ToValue(s.eventPhase) }},
		{"defaultPrevented", func(s *browserDOMEventState) headlessjs.Value { return rt.ToValue(s.defaultPrevented) }},
		{"isTrusted", func(*browserDOMEventState) headlessjs.Value { return rt.ToValue(false) }},
		{"timeStamp", func(s *browserDOMEventState) headlessjs.Value { return rt.ToValue(s.timeStamp) }},
	} {
		if err := defineReadonly(eventPrototype, property.name, property.get); err != nil { return err }
	}
	if err := eventPrototype.Set("preventDefault", func(call headlessjs.FunctionCall) headlessjs.Value {
		if state := stateFor(call.This); state != nil && state.cancelable && !state.passiveDispatch {
			state.defaultPrevented = true
		}
		return headlessjs.Undefined()
	}); err != nil { return err }
	if err := eventPrototype.Set("stopPropagation", func(call headlessjs.FunctionCall) headlessjs.Value {
		if state := stateFor(call.This); state != nil { state.propagationStopped = true }
		return headlessjs.Undefined()
	}); err != nil { return err }
	if err := eventPrototype.Set("stopImmediatePropagation", func(call headlessjs.FunctionCall) headlessjs.Value {
		if state := stateFor(call.This); state != nil {
			state.propagationStopped = true
			state.immediatePropagationStopped = true
		}
		return headlessjs.Undefined()
	}); err != nil { return err }
	if err := eventPrototype.Set("composedPath", func(call headlessjs.FunctionCall) headlessjs.Value {
		state := stateFor(call.This)
		if state == nil || !state.dispatching || len(state.path) == 0 { return rt.NewArray() }
		values := make([]interface{}, 0, len(state.path))
		for _, entry := range state.path { values = append(values, entry) }
		return rt.NewArray(values...)
	}); err != nil { return err }
	promiseRejectionConstructor := func(call headlessjs.ConstructorCall) *headlessjs.Object {
		event := constructor(headlessjs.ConstructorCall{This: call.This, Arguments: call.Arguments})
		init := headlessjs.Undefined()
		if len(call.Arguments) > 1 {
			init = call.Arguments[1]
		}
		promise, reason := headlessjs.Undefined(), headlessjs.Undefined()
		if options, ok := init.(*headlessjs.Object); ok {
			if value := options.Get("promise"); value != nil {
				promise = value
			}
			if value := options.Get("reason"); value != nil {
				reason = value
			}
		}
		if err := event.DefineAccessorProperty("promise", rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return promise }), headlessjs.Undefined(), headlessjs.FLAG_FALSE, headlessjs.FLAG_TRUE); err != nil {
			panic(err)
		}
		if err := event.DefineAccessorProperty("reason", rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return reason }), headlessjs.Undefined(), headlessjs.FLAG_FALSE, headlessjs.FLAG_TRUE); err != nil {
			panic(err)
		}
		return event
	}
	if err := rt.Set("PromiseRejectionEvent", promiseRejectionConstructor); err != nil {
		return err
	}
	errorEventConstructor := func(call headlessjs.ConstructorCall) *headlessjs.Object {
		event := constructor(call)
		init := headlessjs.Undefined()
		if len(call.Arguments) > 1 { init = call.Arguments[1] }
		options, _ := init.(*headlessjs.Object)
		get := func(name string, fallback headlessjs.Value) headlessjs.Value {
			if options == nil { return fallback }
			value := options.Get(name)
			if value == nil || headlessjs.IsUndefined(value) { return fallback }
			return value
		}
		values := map[string]headlessjs.Value{
			"message": get("message", rt.ToValue("")),
			"filename": get("filename", rt.ToValue("")),
			"lineno": get("lineno", rt.ToValue(0)),
			"colno": get("colno", rt.ToValue(0)),
			"error": get("error", headlessjs.Null()),
		}
		for name, value := range values {
			value := value
			if err := event.DefineAccessorProperty(name, rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return value }), headlessjs.Undefined(), headlessjs.FLAG_FALSE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
		}
		return event
	}
	if err := rt.Set("ErrorEvent", errorEventConstructor); err != nil { return err }
	if _, err := rt.RunString("Object.setPrototypeOf(ErrorEvent.prototype, Event.prototype)"); err != nil { return err }
	if _, err := rt.RunString("Object.setPrototypeOf(PromiseRejectionEvent.prototype, Event.prototype)"); err != nil {
		return err
	}
	customConstructor := func(call headlessjs.ConstructorCall) *headlessjs.Object {
		event := constructor(call)
		if len(call.Arguments) > 1 {
			if options, ok := call.Arguments[1].(*headlessjs.Object); ok {
				if value := options.Get("detail"); value != nil && !headlessjs.IsUndefined(value) {
					if state := b.eventStates[event]; state != nil { state.detail = value }
				}
			}
		}
		return event
	}
	if err := rt.Set("CustomEvent", customConstructor); err != nil { return err }
	customPrototype := rt.Get("CustomEvent").ToObject(rt).Get("prototype").ToObject(rt)
	if err := defineReadonly(customPrototype, "detail", func(state *browserDOMEventState) headlessjs.Value {
		return state.detail
	}); err != nil { return err }
	// CustomEvent instances inherit Event state accessors and methods.
	_, err := rt.RunString("Object.setPrototypeOf(CustomEvent.prototype, Event.prototype)")
	return err
}



 // Close releases EventTarget listener registrations and their AbortSignal
 // hooks. It is safe to call more than once and must run on the Runtime owner.
func (b *jsDOMBridge) Close() {
	if b == nil || b.closed { return }
	b.closed = true
	for target, byType := range b.eventListeners {
		for eventType, listeners := range byType {
			for _, listener := range append([]browserEventListener(nil), listeners...) {
				b.removeEventListenerRegistration(target, eventType, listener.callback, listener.capture)
			}
		}
	}
	clear(b.eventListeners)
	clear(b.eventStates)
	clear(b.abortSignalStates)
	clear(b.abortControllerSignals)
	clear(b.elements)
	clear(b.nodes)
	b.documentTarget = nil
	b.windowTarget = nil
}

// installAbortController provides the native AbortController / AbortSignal
// surface used by addEventListener({signal}). AbortSignal dispatches through the
// same EventTarget implementation as the DOM targets.
func (b *jsDOMBridge) installAbortController() error {
	rt := b.runtime
	signalConstructor := func(call headlessjs.ConstructorCall) *headlessjs.Object {
		panic(rt.NewTypeError("Illegal constructor"))
	}
	if err := rt.Set("AbortSignal", signalConstructor); err != nil { return err }
	signalPrototype := rt.Get("AbortSignal").ToObject(rt).Get("prototype").ToObject(rt)
	if err := signalPrototype.DefineAccessorProperty("aborted", rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if object, ok := call.This.(*headlessjs.Object); ok {
			if state := b.abortSignalStates[object]; state != nil { return rt.ToValue(state.aborted) }
		}
		return rt.ToValue(false)
	}), headlessjs.Undefined(), headlessjs.FLAG_FALSE, headlessjs.FLAG_TRUE); err != nil { return err }
	if err := signalPrototype.DefineAccessorProperty("reason", rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if object, ok := call.This.(*headlessjs.Object); ok {
			if state := b.abortSignalStates[object]; state != nil { return state.reason }
		}
		return headlessjs.Undefined()
	}), headlessjs.Undefined(), headlessjs.FLAG_FALSE, headlessjs.FLAG_TRUE); err != nil { return err }
	if err := signalPrototype.Set("throwIfAborted", func(call headlessjs.FunctionCall) headlessjs.Value {
		if object, ok := call.This.(*headlessjs.Object); ok {
			if state := b.abortSignalStates[object]; state != nil && state.aborted { panic(state.reason) }
		}
		return headlessjs.Undefined()
	}); err != nil { return err }
	controllerConstructor := func(call headlessjs.ConstructorCall) *headlessjs.Object {
		controller := call.This
		signal := rt.NewObject()
		setPrototype, ok := headlessjs.AssertFunction(rt.Get("Object").ToObject(rt).Get("setPrototypeOf"))
		if !ok { panic(rt.NewTypeError("Object.setPrototypeOf is unavailable")) }
		if _, err := setPrototype(rt.Get("Object"), signal, signalPrototype); err != nil { panic(err) }
		b.abortSignalStates[signal] = &browserAbortSignalState{reason: headlessjs.Undefined()}
		if err := b.installEventTarget(signal); err != nil { panic(err) }
		b.abortControllerSignals[controller] = signal
		return controller
	}
	if err := rt.Set("AbortController", controllerConstructor); err != nil { return err }
	controllerPrototype := rt.Get("AbortController").ToObject(rt).Get("prototype").ToObject(rt)
	if err := controllerPrototype.DefineAccessorProperty("signal", rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if controller, ok := call.This.(*headlessjs.Object); ok {
			if signal := b.abortControllerSignals[controller]; signal != nil { return signal }
		}
		return headlessjs.Undefined()
	}), headlessjs.Undefined(), headlessjs.FLAG_FALSE, headlessjs.FLAG_TRUE); err != nil { return err }
	if err := controllerPrototype.Set("abort", func(call headlessjs.FunctionCall) headlessjs.Value {
		// A retained controller may outlive its Page bridge. Treat abort as a
		// harmless no-op after teardown, just like dispatchEvent on closed targets.
		if b.closed { return headlessjs.Undefined() }
		controller, ok := call.This.(*headlessjs.Object)
		if !ok { panic(rt.NewTypeError("AbortController.abort called on incompatible receiver")) }
		signal := b.abortControllerSignals[controller]
		if signal == nil { panic(rt.NewTypeError("AbortController.abort called on incompatible receiver")) }
		state := b.abortSignalStates[signal]
		if state == nil || state.aborted { return headlessjs.Undefined() }
		state.aborted = true
		if len(call.Arguments) > 0 && !headlessjs.IsUndefined(call.Argument(0)) {
			state.reason = call.Argument(0)
		} else {
			reason := rt.NewGoError(fmt.Errorf("This operation was aborted"))
			_ = reason.Set("name", "AbortError")
			state.reason = reason
		}
		event, err := rt.New(rt.Get("Event"), rt.ToValue("abort"))
		if err != nil { panic(err) }
		dispatch, ok := headlessjs.AssertFunction(signal.Get("dispatchEvent"))
		if !ok { panic(rt.NewTypeError("AbortSignal dispatchEvent is unavailable")) }
		if _, err := dispatch(signal, event); err != nil { panic(err) }
		return headlessjs.Undefined()
	}); err != nil { return err }
	return nil
}

// installEventTarget installs the shared listener registration surface on a DOM
// EventTarget object. Propagation is intentionally handled separately.
func (b *jsDOMBridge) installEventTarget(target *headlessjs.Object) error {
	if b.eventListeners[target] == nil {
		b.eventListeners[target] = make(map[string][]browserEventListener)
	}
	if err := target.Set("addEventListener", func(call headlessjs.FunctionCall) headlessjs.Value {
		if b.closed { return headlessjs.Undefined() }
		if len(call.Arguments) < 2 {
			panic(b.runtime.NewTypeError("addEventListener requires an event type and listener"))
		}
		eventType, listener := b.domStringArgument(call, 0, "EventTarget listener registration"), call.Argument(1)
		if headlessjs.IsNull(listener) || headlessjs.IsUndefined(listener) { return headlessjs.Undefined() }
		if _, ok := headlessjs.AssertFunction(listener); !ok {
			// EventListener objects are resolved at dispatch time. Do not read
			// handleEvent here: it may be a dynamic or throwing script getter.
			if _, isObject := listener.(*headlessjs.Object); !isObject { return headlessjs.Undefined() }
		}
		capture, once, passive := false, false, false
		var signal *headlessjs.Object
		if len(call.Arguments) > 2 {
			options := call.Argument(2)
			if object, ok := options.(*headlessjs.Object); ok {
				capture = !headlessjs.IsUndefined(object.Get("capture")) && object.Get("capture") != nil && object.Get("capture").ToBoolean()
				once = object.Get("once") != nil && object.Get("once").ToBoolean()
				passive = object.Get("passive") != nil && object.Get("passive").ToBoolean()
				signalValue := object.Get("signal")
				if signalValue != nil && !headlessjs.IsNull(signalValue) && !headlessjs.IsUndefined(signalValue) {
					var isObject bool
					signal, isObject = signalValue.(*headlessjs.Object)
					if !isObject { panic(b.runtime.NewTypeError("addEventListener signal must be an AbortSignal-like object")) }
					if signal.Get("aborted").ToBoolean() { return headlessjs.Undefined() }
					if _, ok := headlessjs.AssertFunction(signal.Get("addEventListener")); !ok {
						panic(b.runtime.NewTypeError("addEventListener signal must provide addEventListener"))
					}
					if _, ok := headlessjs.AssertFunction(signal.Get("removeEventListener")); !ok {
						panic(b.runtime.NewTypeError("addEventListener signal must provide removeEventListener"))
					}
				}
			} else {
				capture = options.ToBoolean()
			}
		}
		// Removing the last listener deletes the target entry; recreate it on re-registration.
		if b.eventListeners[target] == nil {
			b.eventListeners[target] = make(map[string][]browserEventListener)
		}
		listeners := b.eventListeners[target][eventType]
		for _, existing := range listeners {
			if existing.callback.SameAs(listener) && existing.capture == capture { return headlessjs.Undefined() }
		}
		record := browserEventListener{callback: listener, capture: capture, once: once, passive: passive, signal: signal}
		if signal != nil {
			record.abortCallback = b.runtime.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
				b.removeEventListenerRegistration(target, eventType, listener, capture)
				return headlessjs.Undefined()
			})
		}
		b.eventListeners[target][eventType] = append(listeners, record)
		if signal != nil {
			addAbort, _ := headlessjs.AssertFunction(signal.Get("addEventListener"))
			if _, err := addAbort(signal, b.runtime.ToValue("abort"), record.abortCallback, b.runtime.NewObject()); err != nil {
				b.removeEventListenerRegistration(target, eventType, listener, capture)
				panic(err)
			}
		}
		return headlessjs.Undefined()
	}); err != nil { return err }
	if err := target.Set("removeEventListener", func(call headlessjs.FunctionCall) headlessjs.Value {
		if len(call.Arguments) < 2 {
			panic(b.runtime.NewTypeError("removeEventListener requires an event type and listener"))
		}
		eventType, listener := b.domStringArgument(call, 0, "EventTarget listener registration/removal"), call.Argument(1)
		capture := false
		if len(call.Arguments) > 2 {
			options := call.Argument(2)
			if object, ok := options.(*headlessjs.Object); ok { capture = !headlessjs.IsUndefined(object.Get("capture")) && object.Get("capture") != nil && object.Get("capture").ToBoolean() } else { capture = options.ToBoolean() }
		}
		b.removeEventListenerRegistration(target, eventType, listener, capture)
		return headlessjs.Undefined()
	}); err != nil { return err }
	if err := target.Set("dispatchEvent", func(call headlessjs.FunctionCall) headlessjs.Value {
		if b.closed { return b.runtime.ToValue(true) }
		if len(call.Arguments) < 1 { panic(b.runtime.NewTypeError("dispatchEvent requires an event")) }
		event, ok := call.Argument(0).(*headlessjs.Object)
		if !ok { panic(b.runtime.NewTypeError("dispatchEvent argument must be an object")) }
		state := b.eventStates[event]
		eventType := event.Get("type")
		if state != nil { eventType = b.runtime.ToValue(state.eventType) }
		if eventType == nil || headlessjs.IsUndefined(eventType) || eventType.String() == "" {
			panic(b.runtime.NewTypeError("event type must not be empty"))
		}
		if state != nil {
			if state.dispatching { panic(b.runtime.NewTypeError("event is already being dispatched")) }
			state.dispatching = true
			// Always restore transient dispatch state, including when a host-side
			// property accessor or other unexpected runtime operation panics.
			defer func() {
				state.currentTarget = headlessjs.Null()
				state.eventPhase = 0
				state.dispatching = false
				state.path = nil
			}()
			state.target = target
			state.currentTarget = target
			state.eventPhase = 2
			state.propagationStopped = false
			state.immediatePropagationStopped = false
		} else {
			if targetValue := event.Get("target"); targetValue != nil && !headlessjs.IsNull(targetValue) && !headlessjs.IsUndefined(targetValue) {
				panic(b.runtime.NewTypeError("event is already being dispatched"))
			}
			_ = event.Set("target", target)
			_ = event.Set("currentTarget", target)
			_ = event.Set("eventPhase", 2)
		}
		path := b.eventPropagationPath(target)
		if state != nil {
			state.path = make([]headlessjs.Value, 0, len(path))
			for _, entry := range path { state.path = append(state.path, entry) }
		}
		setCurrent := func(current *headlessjs.Object, phase int) {
			if state != nil {
				state.currentTarget = current
				state.eventPhase = phase
			} else {
				_ = event.Set("currentTarget", current)
				_ = event.Set("eventPhase", phase)
			}
		}
		// Capture travels from the outermost ancestor towards the target.
		reachedTarget := true
		for i := len(path)-1; i >= 1; i-- {
			setCurrent(path[i], 1)
			b.dispatchEventListeners(path[i], eventType.String(), event, true, false)
			if state != nil && state.propagationStopped {
				reachedTarget = false
				break
			}
		}
		// At-target capture and non-capture listeners both run unless immediate
		// propagation was stopped by an earlier listener at the target.
		if reachedTarget {
			setCurrent(target, 2)
			b.dispatchEventListeners(target, eventType.String(), event, true, true)
			if state == nil || !state.immediatePropagationStopped {
				b.dispatchEventListeners(target, eventType.String(), event, false, true)
			}
		}
		// Bubble only when requested, and never after stopPropagation.
		shouldBubble := false
		if state != nil {
			shouldBubble = state.bubbles && !state.propagationStopped
		} else {
			if v := event.Get("bubbles"); v != nil { shouldBubble = v.ToBoolean() }
		}
		if reachedTarget && shouldBubble {
			for i := 1; i < len(path); i++ {
				if state != nil && state.propagationStopped { break }
				setCurrent(path[i], 3)
				b.dispatchEventListeners(path[i], eventType.String(), event, false, false)
			}
		}
		if state != nil {
			return b.runtime.ToValue(!state.defaultPrevented)
		}
		_ = event.Set("currentTarget", headlessjs.Null())
		_ = event.Set("eventPhase", 0)
		prevented := event.Get("defaultPrevented")
		return b.runtime.ToValue(prevented == nil || !prevented.ToBoolean())
	}); err != nil { return err }
	return nil
}

// removeEventListenerRegistration removes one callback/capture registration and
// detaches its AbortSignal hook so completed registrations do not retain targets.
func (b *jsDOMBridge) removeEventListenerRegistration(target *headlessjs.Object, eventType string, callback headlessjs.Value, capture bool) {
	if b == nil || target == nil { return }
	listeners := b.eventListeners[target][eventType]
	for i, existing := range listeners {
		if existing.callback.SameAs(callback) && existing.capture == capture {
			// Compact the slice and clear its old tail slot. A shortened slice
			// alone still retains the removed callback/signal in its backing array,
			// which can keep page objects alive until the bridge is destroyed.
			copy(listeners[i:], listeners[i+1:])
			last := len(listeners) - 1
			listeners[last] = browserEventListener{}
			if last == 0 {
				delete(b.eventListeners[target], eventType)
				if len(b.eventListeners[target]) == 0 {
					delete(b.eventListeners, target)
				}
			} else {
				b.eventListeners[target][eventType] = listeners[:last]
			}
			if existing.signal != nil && existing.abortCallback != nil {
				// The registration is already removed locally. A user-supplied
				// AbortSignal-like object may expose a throwing accessor or method;
				// cleanup must not abort event dispatch or resurrect the listener.
				func() {
					defer func() {
						if recovered := recover(); recovered != nil {
							var err error
						if recoveredErr, ok := recovered.(error); ok { err = recoveredErr } else { err = fmt.Errorf("removeEventListener panicked: %v", recovered) }
						b.reportDOMEventListenerError(eventType, "abort signal cleanup", err)
						}
					}()
					removeValue, getterErr := safeDOMEventPropertyGet(existing.signal, "removeEventListener")
					if getterErr != nil {
						b.reportDOMEventListenerError(eventType, "abort signal cleanup getter", getterErr)
						return
					}
					if removeAbort, ok := headlessjs.AssertFunction(removeValue); ok {
						if _, err := removeAbort(existing.signal, b.runtime.ToValue("abort"), existing.abortCallback, b.runtime.ToValue(false)); err != nil {
							b.reportDOMEventListenerError(eventType, "abort signal cleanup", err)
						}
					}
				}()
			}
			return
		}
	}
}

// safeDOMEventPropertyGet contains exceptions raised by script-defined getters
// so a hostile EventListener object or on<type> property cannot abort dispatch.
func safeDOMEventPropertyGet(object *headlessjs.Object, name string) (value headlessjs.Value, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if recoveredErr, ok := recovered.(error); ok {
				err = recoveredErr
			} else {
				err = fmt.Errorf("property %q getter panicked: %v", name, recovered)
			}
		}
	}()
	return object.Get(name), nil
}

func (b *jsDOMBridge) reportDOMEventListenerError(eventType, phase string, err error) {
	if b == nil || b.eventLoop == nil || err == nil { return }
	wrapped := fmt.Errorf("%s %s: %w", eventType, phase, err)
	if len(b.eventLoop.reportedErrors) < maxReportedMicrotaskErrors {
		b.eventLoop.reportedErrors = append(b.eventLoop.reportedErrors, wrapped)
	} else {
		b.eventLoop.droppedReportedErrors++
	}
}

func (b *jsDOMBridge) dispatchEventListeners(target *headlessjs.Object, eventType string, event *headlessjs.Object, capture bool, atTarget bool) {
	listenerPassiveDispatch := false
	if b == nil || target == nil || event == nil { return }
	dispatch := func(listener headlessjs.Value, passive bool) {
		callback, ok := headlessjs.AssertFunction(listener)
		thisValue := headlessjs.Value(target)
		if !ok {
			if object, isObject := listener.(*headlessjs.Object); isObject {
				handleEvent, getterErr := safeDOMEventPropertyGet(object, "handleEvent")
				if getterErr != nil {
					if b.eventLoop == nil {
						panic(getterErr)
					}
					b.reportDOMEventListenerError(eventType, "handleEvent getter", getterErr)
					return
				}
				callback, ok = headlessjs.AssertFunction(handleEvent)
				thisValue = object
			}
		}
		if !ok { return }
		state := b.eventStates[event]
		previousStatePassive := false
		previousPassiveDispatch := listenerPassiveDispatch
		var originalPreventDefault headlessjs.Value
		if state != nil {
			previousStatePassive = state.passiveDispatch
			state.passiveDispatch = passive
		} else {
			var getterErr error
			originalPreventDefault, getterErr = safeDOMEventPropertyGet(event, "preventDefault")
			if getterErr != nil {
				b.reportDOMEventListenerError(eventType, "preventDefault getter", getterErr)
				originalPreventDefault = headlessjs.Undefined()
			}
			_ = event.Set("preventDefault", func(headlessjs.FunctionCall) headlessjs.Value {
				if listenerPassiveDispatch { return headlessjs.Undefined() }
				cancelable, err := safeDOMEventPropertyGet(event, "cancelable")
				if err != nil {
					b.reportDOMEventListenerError(eventType, "cancelable getter", err)
					return headlessjs.Undefined()
				}
				if cancelable != nil && !cancelable.ToBoolean() { return headlessjs.Undefined() }
				if prevent, ok := headlessjs.AssertFunction(originalPreventDefault); ok {
					if _, err := prevent(event, headlessjs.Undefined()); err != nil {
						b.reportDOMEventListenerError(eventType, "preventDefault", err)
					}
				} else {
					_ = event.Set("defaultPrevented", true)
				}
				return headlessjs.Undefined()
			})
		}
		listenerPassiveDispatch = passive
		defer func() {
			listenerPassiveDispatch = previousPassiveDispatch
			if state != nil {
				state.passiveDispatch = previousStatePassive
			} else {
				_ = event.Set("preventDefault", originalPreventDefault)
			}
			if recovered := recover(); recovered != nil {
				var err error
				if recoveredErr, ok := recovered.(error); ok { err = recoveredErr } else { err = fmt.Errorf("listener panicked: %v", recovered) }
				b.reportDOMEventListenerError(eventType, "listener", err)
			}
		}()
		_, callbackErr := callback(thisValue, event)
		if callbackErr != nil {
			b.reportDOMEventListenerError(eventType, "listener", callbackErr)
		}
	}
	listeners := append([]browserEventListener(nil), b.eventListeners[target][eventType]...)
	for _, listener := range listeners {
		if listener.capture != capture { continue }
		current := b.eventListeners[target][eventType]
		index := -1
		for i, registered := range current {
			if registered.callback.SameAs(listener.callback) && registered.capture == listener.capture { index = i; break }
		}
		if index < 0 { continue }
		if listener.once {
			b.removeEventListenerRegistration(target, eventType, listener.callback, listener.capture)
		}
		dispatch(listener.callback, listener.passive)
		if state := b.eventStates[event]; state != nil && state.immediatePropagationStopped { return }
	}
	if !capture {
		listener, getterErr := safeDOMEventPropertyGet(target, "on"+eventType)
		if getterErr != nil {
			if b.eventLoop == nil {
				panic(getterErr)
			}
			b.reportDOMEventListenerError(eventType, "property handler getter", getterErr)
		} else if listener != nil && !headlessjs.IsNull(listener) && !headlessjs.IsUndefined(listener) {
			dispatch(listener, false)
		}
	}
}

// eventPropagationPath returns [target, parent, ..., document, window]. A
// detached element stops at its highest connected Element ancestor.
func (b *jsDOMBridge) eventPropagationPath(target *headlessjs.Object) []*headlessjs.Object {
	if b == nil || target == nil { return nil }
	path := []*headlessjs.Object{target}
	if target == b.windowTarget { return path }
	if target == b.documentTarget {
		if b.windowTarget != nil { path = append(path, b.windowTarget) }
		return path
	}
	current := b.nodes[target]
	connected := false
	for current != nil {
		parent := current.ParentElement()
		if parent == nil {
			connected = current.node != nil && current.node.Parent != nil && current.node.Parent.Type == xhtml.DocumentNode
			break
		}
		parentValue := b.elementValue(parent)
		parentObject, ok := parentValue.(*headlessjs.Object)
		if !ok || parentObject == nil { break }
		path = append(path, parentObject)
		current = parent
	}
	if connected && b.documentTarget != nil { path = append(path, b.documentTarget) }
	if connected && b.windowTarget != nil { path = append(path, b.windowTarget) }
	return path
}


type scriptErrorEventDetails struct {
	message  string
	filename string
	line     int
	column   int
	error    headlessjs.Value
}

// scriptErrorDetails extracts source metadata from the JavaScript engine's
// exception stack. The original thrown value is exposed as ErrorEvent.error;
// host-side errors retain a string fallback.
func scriptErrorDetails(scriptErr error) scriptErrorEventDetails {
	details := scriptErrorEventDetails{message: scriptErr.Error()}
	var exception *headlessjs.Exception
	if !errors.As(scriptErr, &exception) || exception == nil {
		details.error = headlessjs.Undefined()
		return details
	}
	details.error = exception.Value()
	for _, frame := range exception.Stack() {
		position := frame.Position()
		if position.Filename == "" && position.Line == 0 && position.Column == 0 {
			continue
		}
		details.filename = position.Filename
		details.line = position.Line
		details.column = position.Column
		return details
	}
	// Syntax errors are raised while compiling and therefore have no runtime
	// stack. The engine preserves the parser's structured source position.
	position := exception.Position()
	details.filename = position.Filename
	details.line = position.Line
	details.column = position.Column
	return details
}

// dispatchScriptError reports an ordinary script exception on the Window. Errors
// raised by error listeners are retained as diagnostics by EventTarget dispatch;
// they are deliberately not fed back into this queue.
func (b *jsDOMBridge) dispatchScriptError(scriptErr error) bool {
	if b == nil || b.runtime == nil || b.windowTarget == nil || b.closed || scriptErr == nil { return false }
	rt := b.runtime
	details := scriptErrorDetails(scriptErr)
	init := rt.NewObject()
	_ = init.Set("cancelable", true)
	_ = init.Set("message", details.message)
	_ = init.Set("filename", details.filename)
	_ = init.Set("lineno", details.line)
	_ = init.Set("colno", details.column)
	if details.error == nil {
		_ = init.Set("error", rt.ToValue(details.message))
	} else {
		_ = init.Set("error", details.error)
	}
	event, err := rt.New(rt.Get("ErrorEvent"), rt.ToValue("error"), init)
	if err != nil {
		b.reportDOMEventListenerError("error", "event construction", err)
		return false
	}
	dispatch, ok := headlessjs.AssertFunction(b.windowTarget.Get("dispatchEvent"))
	if !ok {
		b.reportDOMEventListenerError("error", "dispatch", fmt.Errorf("window.dispatchEvent is unavailable"))
		return false
	}
	result, err := dispatch(b.windowTarget, event)
	if err != nil {
		b.reportDOMEventListenerError("error", "dispatch", err)
		return false
	}
	state := b.eventStates[event]
	onerror, getterErr := safeDOMEventPropertyGet(b.windowTarget, "onerror")
	if getterErr != nil {
		b.reportDOMEventListenerError("error", "onerror getter", getterErr)
	} else if handler, ok := headlessjs.AssertFunction(onerror); ok {
		message := event.Get("message")
		filename := event.Get("filename")
		lineno := event.Get("lineno")
		colno := event.Get("colno")
		errorValue := event.Get("error")
		returned, handlerErr := handler(b.windowTarget, message, filename, lineno, colno, errorValue)
		if handlerErr != nil {
			b.reportDOMEventListenerError("error", "onerror handler", handlerErr)
		} else if returned.ToBoolean() && state != nil {
			state.defaultPrevented = true
		}
	}
	return state == nil && result.ToBoolean() || state != nil && !state.defaultPrevented
}


func (b *jsDOMBridge) dispatchPromiseRejection(eventType string, rejection browserPromiseRejection) bool {
	if b == nil || b.runtime == nil || b.windowTarget == nil || b.closed {
		return false
	}
	rt := b.runtime
	init := rt.NewObject()
	_ = init.Set("cancelable", true)
	_ = init.Set("promise", rejection.Promise.Value())
	_ = init.Set("reason", rejection.Reason)
	event, err := rt.New(rt.Get("PromiseRejectionEvent"), rt.ToValue(eventType), init)
	if err != nil {
		b.reportDOMEventListenerError(eventType, "event construction", err)
		return false
	}
	dispatch, ok := headlessjs.AssertFunction(b.windowTarget.Get("dispatchEvent"))
	if !ok {
		b.reportDOMEventListenerError(eventType, "dispatch", fmt.Errorf("window.dispatchEvent is unavailable"))
		return false
	}
	result, err := dispatch(b.windowTarget, event)
	if err != nil {
		b.reportDOMEventListenerError(eventType, "dispatch", err)
		return false
	}
	return !result.ToBoolean()
}

func (b *jsDOMBridge) syncFrameTreeAfterDOMMutation() {
	if b == nil || b.frame == nil || b.frame.page == nil || b.document == nil { return }
	b.frame.page.reconcileFrameTreeAfterDOMMutation(b.document)
}

func (b *jsDOMBridge) elementValue(element *Element) headlessjs.Value {
	if element == nil || element.node == nil { return headlessjs.Null() }
	if existing := b.elements[element.node]; existing != nil { return existing }
	rt := b.runtime
	requireArguments := func(call headlessjs.FunctionCall, count int, method string) {
		if len(call.Arguments) < count {
			panic(rt.NewTypeError(fmt.Sprintf("%s requires at least %d argument(s)", method, count)))
		}
	}
	requireElementArgument := func(call headlessjs.FunctionCall, index int, method string) *Element {
		child := b.elementFromValue(call.Argument(index))
		if child == nil {
			panic(rt.NewTypeError(fmt.Sprintf("%s argument %d must be an Element", method, index+1)))
		}
		return child
	}
	object := rt.NewObject()
	b.elements[element.node] = object
	b.nodes[object] = element
	if err := b.installEventTarget(object); err != nil { panic(err) }


	if err := object.Set("appendChild", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.appendChild")
		child := requireElementArgument(call, 0, "Element.appendChild")
		if err := element.AppendChild(child); err != nil { panic(rt.NewGoError(err)) }
		b.syncFrameTreeAfterDOMMutation()
		return call.Argument(0)
	}); err != nil { panic(err) }
	if err := object.Set("removeChild", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.removeChild")
		child := requireElementArgument(call, 0, "Element.removeChild")
		if err := element.RemoveChild(child); err != nil { panic(rt.NewGoError(err)) }
		b.syncFrameTreeAfterDOMMutation()
		return call.Argument(0)
	}); err != nil { panic(err) }
	if err := object.Set("prependChild", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.prependChild")
		child := requireElementArgument(call, 0, "Element.prependChild")
		if err := element.PrependChild(child); err != nil { panic(rt.NewGoError(err)) }
		b.syncFrameTreeAfterDOMMutation()
		return call.Argument(0)
	}); err != nil { panic(err) }
	if err := object.Set("replaceChild", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 2, "Element.replaceChild")
		newChild := requireElementArgument(call, 0, "Element.replaceChild")
		oldChild := requireElementArgument(call, 1, "Element.replaceChild")
		if err := element.ReplaceChild(newChild, oldChild); err != nil { panic(rt.NewGoError(err)) }
		b.syncFrameTreeAfterDOMMutation()
		return call.Argument(1)
	}); err != nil { panic(err) }
	if err := object.Set("remove", func(headlessjs.FunctionCall) headlessjs.Value {
		if err := element.Remove(); err != nil { panic(rt.NewGoError(err)) }
		b.syncFrameTreeAfterDOMMutation()
		return headlessjs.Undefined()
	}); err != nil { panic(err) }

	if strings.EqualFold(element.node.Data, "iframe") {
		if err := object.DefineAccessorProperty("contentWindow", rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
			if b.frame == nil || b.frame.page == nil { return headlessjs.Null() }
			// DOM mutation notifications may be deferred while this Runtime is
			// executing. Reconcile synchronously before exposing the live proxy.
			b.frame.page.reconcileFrameTreeAfterDOMMutation(b.document)
			child := b.frame.page.frameForOwnerElement(element, b.frame)
			if child == nil { return headlessjs.Null() }
			windowProxy := child.WindowProxy()
			if windowProxy == nil { return headlessjs.Null() }
			if existing := b.windowProxies[element.node]; existing != nil && b.windowProxyTargets[element.node] == windowProxy { return existing }
			proxy := rt.NewObject()
			if err := proxy.DefineAccessorProperty("closed", rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return rt.ToValue(windowProxy.Closed()) }), headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
			if err := proxy.DefineAccessorProperty("url", rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return rt.ToValue(windowProxy.frame.runtimeURL()) }), headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
			if err := proxy.Set("navigate", func(call headlessjs.FunctionCall) headlessjs.Value {
				if len(call.Arguments) < 1 { panic(rt.NewTypeError("WindowProxy.navigate requires a URL")) }
				if err := windowProxy.Navigate(context.Background(), b.domStringArgument(call, 0, "WindowProxy.navigate")); err != nil { panic(rt.NewGoError(err)) }
				return headlessjs.Undefined()
			}); err != nil { panic(err) }
			if err := proxy.Set("sameOrigin", func(headlessjs.FunctionCall) headlessjs.Value { return rt.ToValue(windowProxy.SameOrigin(b.frame.WindowProxy())) }); err != nil { panic(err) }
			b.windowProxies[element.node] = proxy
			b.windowProxyTargets[element.node] = windowProxy
			return proxy
		}), headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
		if err := object.DefineAccessorProperty("contentDocument", rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
			if b.frame == nil || b.frame.page == nil { return headlessjs.Null() }
			b.frame.page.reconcileFrameTreeAfterDOMMutation(b.document)
			child := b.frame.page.frameForOwnerElement(element, b.frame)
			if child == nil { return headlessjs.Null() }
			target := child.WindowProxy()
			caller := b.frame.WindowProxy()
			if target == nil || caller == nil { return headlessjs.Null() }
			// Enforce the browser-facing same-origin boundary before asking the
			// child owner for a Document snapshot. For committed network documents,
			// derive the tuple from the committed URLs as well as the cached Frame
			// origin: navigation must never leave a stale inherited origin capable
			// of authorizing a cross-origin contentDocument read.
			targetURL, callerURL := target.frame.runtimeURL(), caller.frame.runtimeURL()
			if targetURL != "" && callerURL != "" &&
				!strings.HasPrefix(targetURL, "about:") &&
				!strings.HasPrefix(callerURL, "about:") {
				targetOrigin, targetErr := url.Parse(targetURL)
				callerOrigin, callerErr := url.Parse(callerURL)
				if targetErr != nil || callerErr != nil || !sameOriginURL(targetOrigin, callerOrigin) {
					return headlessjs.Null()
				}
			} else if !target.SameOrigin(caller) {
				// about:blank inherits its creator's origin; retain the explicit
				// Frame-origin check for inherited and non-network documents.
				return headlessjs.Null()
			}
			_, generation, snapshotErr := target.DocumentSnapshotFor(caller)
			if snapshotErr != nil || generation == 0 { return headlessjs.Null() }
			if existing := b.documentFacades[element.node]; existing != nil &&
				existing.target == target && existing.generation == generation {
				return existing.object
			}
			facade := rt.NewObject()
			state := &jsFrameDocumentFacade{target: target, generation: generation, object: facade}
			querySnapshots := func(selector string) []FrameElementSnapshot {
				snapshots, err := target.QuerySelectorAllSnapshot(context.Background(), caller, generation, selector)
				if err != nil { panic(rt.NewGoError(err)) }
				return snapshots
			}
			elementValue := func(snapshot FrameElementSnapshot) headlessjs.Value {
				node := rt.NewObject()
				if err := node.Set("tagName", strings.ToUpper(snapshot.TagName)); err != nil { panic(err) }
				if err := node.Set("id", snapshot.ID); err != nil { panic(err) }
				if err := node.Set("textContent", snapshot.TextContent); err != nil { panic(err) }
				return node
			}
			documentSnapshot := func() FrameDocumentSnapshot {
				snapshot, err := target.DocumentSnapshot(context.Background(), caller, generation)
				if err != nil { panic(rt.NewGoError(err)) }
				return snapshot
			}
			for _, property := range []struct {
				name string
				value func(FrameDocumentSnapshot) headlessjs.Value
			}{
				{name: "title", value: func(s FrameDocumentSnapshot) headlessjs.Value { return rt.ToValue(s.Title) }},
				{name: "URL", value: func(s FrameDocumentSnapshot) headlessjs.Value { return rt.ToValue(s.URL) }},
				{name: "readyState", value: func(s FrameDocumentSnapshot) headlessjs.Value { return rt.ToValue(s.ReadyState) }},
				{name: "documentElement", value: func(s FrameDocumentSnapshot) headlessjs.Value { if s.DocumentElement == nil { return headlessjs.Null() }; return elementValue(*s.DocumentElement) }},
				{name: "body", value: func(s FrameDocumentSnapshot) headlessjs.Value { if s.Body == nil { return headlessjs.Null() }; return elementValue(*s.Body) }},
			} {
				property := property
				getter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
					return property.value(documentSnapshot())
				})
				if err := facade.DefineAccessorProperty(property.name, getter, headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
			}
			if err := facade.Set("getElementById", func(call headlessjs.FunctionCall) headlessjs.Value {
				requireArguments(call, 1, "Document.getElementById")
				snapshot, found, err := target.GetElementByIDSnapshot(context.Background(), caller, generation, b.domStringArgument(call, 0, "Document.getElementById"))
				if err != nil { panic(rt.NewGoError(err)) }
				if !found { return headlessjs.Null() }
				return elementValue(snapshot)
			}); err != nil { panic(err) }
			if err := facade.Set("querySelectorAll", func(call headlessjs.FunctionCall) headlessjs.Value {
				requireArguments(call, 1, "Document.querySelectorAll")
				snapshots := querySnapshots(b.domStringArgument(call, 0, "Document.querySelector"))
				values := make([]interface{}, 0, len(snapshots))
				for _, snapshot := range snapshots { values = append(values, elementValue(snapshot)) }
				return rt.NewArray(values...)
			}); err != nil { panic(err) }
			if err := facade.Set("querySelector", func(call headlessjs.FunctionCall) headlessjs.Value {
				requireArguments(call, 1, "Document.querySelector")
				snapshots := querySnapshots(b.domStringArgument(call, 0, "Document.querySelector"))
				if len(snapshots) == 0 { return headlessjs.Null() }
				return elementValue(snapshots[0])
			}); err != nil { panic(err) }
			b.documentFacades[element.node] = state
			return facade
		}), headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
	}

	if err := object.Set("getAttribute", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.getAttribute")
		value, ok := element.GetAttribute(b.domStringArgument(call, 0, "Element.getAttribute"))
		if !ok { return headlessjs.Null() }
		return rt.ToValue(value)
	}); err != nil { panic(err) }
	if err := object.Set("hasAttribute", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.hasAttribute")
		_, ok := element.GetAttribute(b.domStringArgument(call, 0, "Element.hasAttribute"))
		return rt.ToValue(ok)
	}); err != nil { panic(err) }
	if err := object.Set("setAttribute", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 2, "Element.setAttribute")
		if err := element.SetAttribute(b.domStringArgument(call, 0, "Element.setAttribute"), b.domStringArgument(call, 1, "Element.setAttribute")); err != nil { panic(rt.NewGoError(err)) }
		return headlessjs.Undefined()
	}); err != nil { panic(err) }
	if err := object.Set("removeAttribute", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.removeAttribute")
		element.RemoveAttribute(b.domStringArgument(call, 0, "Element.removeAttribute"))
		return headlessjs.Undefined()
	}); err != nil { panic(err) }
	if err := object.Set("querySelector", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.querySelector")
		return b.elementValue(element.QuerySelector(b.domStringArgument(call, 0, "Element.querySelector")))
	}); err != nil { panic(err) }
	if err := object.Set("matches", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.matches")
		return rt.ToValue(element.Matches(b.domStringArgument(call, 0, "Element.matches")))
	}); err != nil { panic(err) }
	if err := object.Set("closest", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.closest")
		return b.elementValue(element.Closest(b.domStringArgument(call, 0, "Element.closest")))
	}); err != nil { panic(err) }
	if err := object.Set("querySelectorAll", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.querySelectorAll")
		matches := element.QuerySelectorAll(b.domStringArgument(call, 0, "Element.querySelectorAll"))
		values := make([]interface{}, 0, len(matches))
		for _, match := range matches { values = append(values, b.elementValue(match)) }
		return rt.NewArray(values...)
	}); err != nil { panic(err) }
	if err := object.Set("getElementsByTagName", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.getElementsByTagName")
		matches := element.GetElementsByTagName(b.domStringArgument(call, 0, "Element.getElementsByTagName"))
		values := make([]interface{}, 0, len(matches))
		for _, match := range matches { values = append(values, b.elementValue(match)) }
		return rt.NewArray(values...)
	}); err != nil { panic(err) }
	if err := object.Set("getElementsByClassName", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "Element.getElementsByClassName")
		matches := element.GetElementsByClassName(b.domStringArgument(call, 0, "Element.getElementsByClassName"))
		values := make([]interface{}, 0, len(matches))
		for _, match := range matches { values = append(values, b.elementValue(match)) }
		return rt.NewArray(values...)
	}); err != nil { panic(err) }

	defineAccessor := func(name string, getter func() string, setter func(string) error) {
		get := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return rt.ToValue(getter()) })
		set := headlessjs.Undefined()
		if setter != nil {
			set = rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
				if err := setter(b.domStringArgument(call, 0, "Element property setter")); err != nil { panic(rt.NewGoError(err)) }
				return headlessjs.Undefined()
			})
		}
		if err := object.DefineAccessorProperty(name, get, set, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
	}
	defineAccessor("textContent", element.TextContent, element.SetTextContent)
	defineAccessor("innerHTML", func() string {
		html, _ := element.InnerHTML()
		return html
	}, element.SetInnerHTML)
	defineAccessor("id", func() string { value, _ := element.GetAttribute("id"); return value }, func(value string) error {
		return element.SetAttribute("id", value)
	})
	defineAccessor("className", func() string { value, _ := element.GetAttribute("class"); return value }, func(value string) error {
		return element.SetAttribute("class", value)
	})

	classList := rt.NewObject()
	tokenList := element.ClassList()
	if err := classList.Set("add", func(call headlessjs.FunctionCall) headlessjs.Value {
		tokens := make([]string, len(call.Arguments))
		for i := range call.Arguments { tokens[i] = b.domStringArgument(call, i, "DOMTokenList.add/remove") }
		if err := tokenList.Add(tokens...); err != nil { panic(rt.NewGoError(err)) }
		return headlessjs.Undefined()
	}); err != nil { panic(err) }
	if err := classList.Set("remove", func(call headlessjs.FunctionCall) headlessjs.Value {
		tokens := make([]string, len(call.Arguments))
		for i := range call.Arguments { tokens[i] = b.domStringArgument(call, i, "DOMTokenList.add/remove") }
		if err := tokenList.Remove(tokens...); err != nil { panic(rt.NewGoError(err)) }
		return headlessjs.Undefined()
	}); err != nil { panic(err) }
	if err := classList.Set("contains", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "DOMTokenList.contains")
		contains, err := tokenList.Contains(b.domStringArgument(call, 0, "DOMTokenList.contains"))
		if err != nil { panic(rt.NewGoError(err)) }
		return rt.ToValue(contains)
	}); err != nil { panic(err) }
	if err := classList.Set("toggle", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "DOMTokenList.toggle")
		var force []bool
		if len(call.Arguments) > 1 && !headlessjs.IsUndefined(call.Argument(1)) {
			force = append(force, call.Argument(1).ToBoolean())
		}
		changed, err := tokenList.Toggle(b.domStringArgument(call, 0, "DOMTokenList.toggle"), force...)
		if err != nil { panic(rt.NewGoError(err)) }
		return rt.ToValue(changed)
	}); err != nil { panic(err) }
	if err := classList.Set("replace", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 2, "DOMTokenList.replace")
		changed, err := tokenList.Replace(b.domStringArgument(call, 0, "DOMTokenList.replace"), b.domStringArgument(call, 1, "DOMTokenList.replace"))
		if err != nil { panic(rt.NewGoError(err)) }
		return rt.ToValue(changed)
	}); err != nil { panic(err) }
	if err := classList.Set("item", func(call headlessjs.FunctionCall) headlessjs.Value {
		requireArguments(call, 1, "DOMTokenList.item")
		value, ok := tokenList.Item(int(call.Argument(0).ToInteger()))
		if !ok { return headlessjs.Null() }
		return rt.ToValue(value)
	}); err != nil { panic(err) }
	classListValue := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return rt.ToValue(tokenList.Value()) })
	if err := classList.DefineAccessorProperty("value", classListValue, rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if err := tokenList.SetValue(b.domStringArgument(call, 0, "DOMTokenList.value")); err != nil { panic(rt.NewGoError(err)) }
		return headlessjs.Undefined()
	}), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
	classListLength := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return rt.ToValue(tokenList.Length()) })
	if err := classList.DefineAccessorProperty("length", classListLength, headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
	if err := object.DefineAccessorProperty("classList", rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value { return classList }), headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
	childrenGetter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
		children := element.Children()
		values := make([]interface{}, 0, len(children))
		for _, child := range children { values = append(values, b.elementValue(child)) }
		return rt.NewArray(values...)
	})
	if err := object.DefineAccessorProperty("children", childrenGetter, headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }

	idGetter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
		value, _ := element.GetAttribute("id")
		return rt.ToValue(value)
	})
	idSetter := rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if err := element.SetAttribute("id", b.domStringArgument(call, 0, "Element.id")); err != nil { panic(rt.NewGoError(err)) }
		return headlessjs.Undefined()
	})
	if err := object.DefineAccessorProperty("id", idGetter, idSetter, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }

	classNameGetter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
		value, _ := element.GetAttribute("class")
		return rt.ToValue(value)
	})
	classNameSetter := rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if err := element.SetAttribute("class", b.domStringArgument(call, 0, "Element.className")); err != nil { panic(rt.NewGoError(err)) }
		return headlessjs.Undefined()
	})
	if err := object.DefineAccessorProperty("className", classNameGetter, classNameSetter, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }

	if element.TagName() == "input" || element.TagName() == "textarea" {
		valueGetter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
			return rt.ToValue(element.Value())
		})
		valueSetter := rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
			if err := element.SetValue(b.domStringArgument(call, 0, "Element.value")); err != nil { panic(rt.NewGoError(err)) }
			return headlessjs.Undefined()
		})
		if err := object.DefineAccessorProperty("value", valueGetter, valueSetter, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
	}

	textContentGetter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
		return rt.ToValue(element.TextContent())
	})
	textContentSetter := rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if err := element.SetTextContent(b.domStringArgument(call, 0, "Element.textContent")); err != nil { panic(rt.NewGoError(err)) }
		return headlessjs.Undefined()
	})
	if err := object.DefineAccessorProperty("textContent", textContentGetter, textContentSetter, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }

	innerHTMLGetter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
		value, err := element.InnerHTML()
		if err != nil { panic(rt.NewGoError(err)) }
		return rt.ToValue(value)
	})
	innerHTMLSetter := rt.ToValue(func(call headlessjs.FunctionCall) headlessjs.Value {
		if err := element.SetInnerHTML(b.domStringArgument(call, 0, "Element.innerHTML")); err != nil { panic(rt.NewGoError(err)) }
		return headlessjs.Undefined()
	})
	if err := object.DefineAccessorProperty("innerHTML", innerHTMLGetter, innerHTMLSetter, headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }

	defineElementAccessor := func(name string, getter func() *Element) {
		get := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
			return b.elementValue(getter())
		})
		if err := object.DefineAccessorProperty(name, get, headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
	}
	defineElementAccessor("parentElement", element.ParentElement)
	defineElementAccessor("firstElementChild", element.FirstElementChild)
	defineElementAccessor("lastElementChild", element.LastElementChild)
	defineElementAccessor("nextElementSibling", element.NextElementSibling)
	defineElementAccessor("previousElementSibling", element.PreviousElementSibling)
	childElementCountGetter := rt.ToValue(func(headlessjs.FunctionCall) headlessjs.Value {
		return rt.ToValue(len(element.Children()))
	})
	if err := object.DefineAccessorProperty("childElementCount", childElementCountGetter, headlessjs.Undefined(), headlessjs.FLAG_TRUE, headlessjs.FLAG_TRUE); err != nil { panic(err) }
	tagName := strings.ToUpper(element.node.Data)
	_ = object.Set("tagName", tagName)
	_ = object.Set("nodeName", tagName)
	return object
}

func (b *jsDOMBridge) elementFromValue(value headlessjs.Value) *Element {
	if value == nil || headlessjs.IsNull(value) || headlessjs.IsUndefined(value) {
		return nil
	}
	object := value.ToObject(b.runtime)
	if element := b.nodes[object]; element != nil {
		return element
	}
	return nil
}
