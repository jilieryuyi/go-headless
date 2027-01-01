package goheadless

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	headlessjs "github.com/jilieryuyi/go-headless/js"
)

var (
	errPageRuntimeOwnerClosed                      = errors.New("goheadless: page Runtime owner is closed")
	errPageRuntimeOwnerStaleGeneration             = errors.New("goheadless: page Runtime owner request has a stale generation")
	errPageRuntimeOwnerCompletionQueueFull         = errors.New("goheadless: page Runtime owner completion queue is full")
	errPageRuntimeOwnerInvalidCompletion           = errors.New("goheadless: invalid page Runtime owner completion")
	errPageRuntimeOwnerCompletionSequenceExhausted = errors.New("goheadless: page Runtime owner completion sequence exhausted")
)

const pageRuntimeOwnerCompletionDedupWindow uint64 = 256

type pageRuntimeOwnerResult struct {
	value any
	err   error
}

// pageRuntimeHostCompletion is a host-side result waiting to be applied by
// its originating Runtime owner. Data must contain only Go-owned values;
// Runtime-bound values must never cross the owner boundary.
type pageRuntimeHostCompletion struct {
	generation uint64
	id         uint64
	kind       string
	data       any
	err        error
	apply      func(*headlessjs.Runtime, any, error)
	discard    func(error)
}

type pageRuntimeOwnerRequest struct {
	ctx          context.Context
	interruptCtx context.Context
	generation   uint64
	run          func(*headlessjs.Runtime) (any, error)
	result       chan pageRuntimeOwnerResult
}

// pageRuntimeOwner is the sole owner of one Page JavaScript Runtime. It creates
// the Runtime on its goroutine, serializes requests, and never exposes
// Runtime-bound values to callers.
type pageRuntimeOwner struct {
	ctx                context.Context
	generation         uint64
	wakeHandler        func(*headlessjs.Runtime)
	cleanupHandler     func(*headlessjs.Runtime)
	requests           chan pageRuntimeOwnerRequest
	completions        chan pageRuntimeHostCompletion
	completionMu       sync.Mutex
	completionsClosed  bool
	discardCompletions atomic.Bool
	completionSequence atomic.Uint64
	wake               chan struct{}
	stop               chan struct{}
	done               chan struct{}
	stopOnce           sync.Once
	closeInfoMu        sync.Mutex
	closeInfo          string
	executing          atomic.Bool
	deadlineLookup     atomic.Bool
	timerHooksMu       sync.RWMutex
	timerDeadline      func() (time.Time, bool)
	timerHandler       func(*headlessjs.Runtime)
	timerHooksVersion  uint64
}

func newPageRuntimeOwner(ctx context.Context, initialize func(*headlessjs.Runtime) error) (*pageRuntimeOwner, error) {
	return newPageRuntimeOwnerForGeneration(ctx, 1, initialize)
}

// newPageRuntimeOwnerForGeneration creates an owner bound to one navigation
// generation. Generation zero is reserved for an uninitialized Page.
func newPageRuntimeOwnerForGeneration(ctx context.Context, generation uint64, initialize func(*headlessjs.Runtime) error, handlers ...func(*headlessjs.Runtime)) (*pageRuntimeOwner, error) {
	if generation == 0 {
		return nil, errors.New("goheadless: page Runtime owner generation must be non-zero")
	}
	if ctx == nil {
		return nil, errors.New("goheadless: page Runtime owner context must not be nil")
	}
	owner := &pageRuntimeOwner{
		ctx:         ctx,
		generation:  generation,
		requests:    make(chan pageRuntimeOwnerRequest),
		completions: make(chan pageRuntimeHostCompletion, 64),
		wake:        make(chan struct{}, 1),
		stop:        make(chan struct{}),
		done:        make(chan struct{}),
	}
	if len(handlers) > 0 {
		owner.wakeHandler = handlers[0]
	}
	if len(handlers) > 1 {
		owner.cleanupHandler = handlers[1]
	}
	initialized := make(chan error, 1)
	go owner.run(ctx, initialize, initialized)
	if err := <-initialized; err != nil {
		<-owner.done
		return nil, err
	}
	return owner, nil
}

// invokePageRuntimeOwnerCallback contains host callback panics at the
// Runtime-owner goroutine boundary so one faulty callback cannot terminate the
// process or permanently strand the owner.
func invokePageRuntimeOwnerCallback(callback func()) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("goheadless: page Runtime owner callback panic: %v", recovered)
		}
	}()
	callback()
	return nil
}

// invokePageRuntimeOwnerCallbackWhileExecuting marks host callbacks that run
// on the owner goroutine as active work. Preserve the prior state because a
// discard callback may be nested inside an already active completion callback.
// setTimerHooks lets a Runtime owner wait for an event-loop deadline and
// dispatch the resulting timer task on the owner goroutine. Hooks are snapshotted
// under a mutex; the callbacks themselves are always invoked by run.
func (o *pageRuntimeOwner) setTimerHooks(deadline func() (time.Time, bool), handler func(*headlessjs.Runtime)) {
	if o == nil {
		return
	}
	// Do not let a late Page update repopulate callback references after the
	// owner has begun shutting down. The second check is serialized with the
	// hook update; run clears the hooks under this same mutex on exit.
	select {
	case <-o.stop:
		return
	case <-o.done:
		return
	case <-o.ctx.Done():
		return
	default:
	}
	o.timerHooksMu.Lock()
	active := !isClosed(o.stop) && !isClosed(o.done) && (o.ctx == nil || o.ctx.Err() == nil)
	o.timerHooksVersion++
	if active {
		o.timerDeadline = deadline
		o.timerHandler = handler
	} else {
		o.timerDeadline = nil
		o.timerHandler = nil
	}
	o.timerHooksMu.Unlock()
	if active {
		select {
		case o.wake <- struct{}{}:
		default:
		}
	}
}

func (o *pageRuntimeOwner) timerHooks() (func() (time.Time, bool), func(*headlessjs.Runtime), uint64) {
	o.timerHooksMu.RLock()
	defer o.timerHooksMu.RUnlock()
	return o.timerDeadline, o.timerHandler, o.timerHooksVersion
}

func (o *pageRuntimeOwner) timerHooksVersionMatches(version uint64) bool {
	o.timerHooksMu.RLock()
	defer o.timerHooksMu.RUnlock()
	return o.timerHooksVersion == version
}

func (o *pageRuntimeOwner) invokeCallbackWhileExecuting(callback func()) error {
	if o == nil {
		return invokePageRuntimeOwnerCallback(callback)
	}
	wasExecuting := o.executing.Load()
	o.executing.Store(true)
	defer o.executing.Store(wasExecuting)
	return invokePageRuntimeOwnerCallback(callback)
}

func (o *pageRuntimeOwner) run(ctx context.Context, initialize func(*headlessjs.Runtime) error, initialized chan<- error) {
	defer func() {
		o.closePendingHostCompletions()
		// Timer hooks may close over Page state. Release both callbacks before
		// publishing owner completion so teardown does not retain that graph.
		o.timerHooksMu.Lock()
		o.timerDeadline = nil
		o.timerHandler = nil
		o.timerHooksMu.Unlock()
		close(o.done)
	}()
	runtime := headlessjs.New()
	// Cleanup belongs to the owner goroutine and must run exactly once on
	// every exit path. On initialization failure, run it before publishing
	// the constructor error so callers cannot observe a failed construction
	// while cleanup is still pending.
	cleanup := func() {
		handler := o.cleanupHandler
		if handler == nil {
			return
		}
		o.cleanupHandler = nil
		// Cleanup is host code and may execute arbitrary JavaScript. Bound
		// it just like other owner callbacks so explicit close or context
		// cancellation cannot leave teardown stuck in a non-terminating script.
		cleanupCtx, cancelCleanup := context.WithTimeout(ctx, scriptExecutionLimit)
		cleanupFinished := make(chan struct{})
		cleanupWatcherFinished := make(chan struct{})
		go func() {
			defer close(cleanupWatcherFinished)
			select {
			case <-cleanupCtx.Done():
				runtime.Interrupt(cleanupCtx.Err())
			case <-o.stop:
				runtime.Interrupt(errPageRuntimeOwnerClosed)
			case <-cleanupFinished:
			}
		}()
		// Preserve the previous execution state because cleanup may be nested
		// in an already active owner callback during initialization failure.
		_ = o.invokeCallbackWhileExecuting(func() { handler(runtime) })
		close(cleanupFinished)
		<-cleanupWatcherFinished
		cancelCleanup()
		runtime.ClearInterrupt()
	}
	defer cleanup()
	if err := ctx.Err(); err != nil {
		cleanup()
		initialized <- err
		return
	}
	if initialize != nil {
		// Initialization may execute arbitrary JavaScript. Keep the same
		// cross-goroutine interruption guarantee as ordinary owner requests.
		initializationFinished := make(chan struct{})
		initializationWatcherFinished := make(chan struct{})
		go func() {
			defer close(initializationWatcherFinished)
			select {
			case <-ctx.Done():
				runtime.Interrupt(ctx.Err())
			case <-initializationFinished:
			}
		}()
		var initializeErr error
		// Initialization owns the Runtime just as ordinary requests do.
		// Mark it active before installing host bindings so any reentrant
		// Page notification is deferred until the owner is fully initialized.
		if callbackErr := o.invokeCallbackWhileExecuting(func() { initializeErr = initialize(runtime) }); callbackErr != nil {
			initializeErr = callbackErr
		}
		close(initializationFinished)
		<-initializationWatcherFinished
		runtime.ClearInterrupt()
		if ctx.Err() != nil {
			initializeErr = ctx.Err()
		}
		if initializeErr != nil {
			cleanup()
			initialized <- initializeErr
			return
		}
	}
	// The notifier may run on any host goroutine, but only wakes this owner.
	runtime.SetJobQueueNotifier(o.notify)
	initialized <- nil

	appliedCompletions := make(map[uint64]struct{})
	var highestCompletionID uint64
	var ownerTimer *time.Timer
	var ownerTimerDue time.Time
	var ownerTimerScheduled bool
	defer func() {
		if ownerTimer != nil {
			ownerTimer.Stop()
		}
	}()
	for {
		// The owner loop is idle between top-level tasks. Normalize the marker
		// before selecting the next task so a recovered host callback can never
		// leak a stale executing state into a later request.
		o.executing.Store(false)
		// Give shutdown priority over every queued event. A plain select may
		// choose a ready completion even when stop is already closed; checking
		// shutdown first guarantees queued completions are drained through the
		// shutdown discard path once the current owner callback returns.
		select {
		case <-o.stop:
			// Explicitly run cleanup before the finalizer drains pending
			// completions. Keep the deferred cleanup as an idempotent fallback
			// for other exit paths.
			cleanup()
			return
		case <-ctx.Done():
			cleanup()
			return
		default:
		}
		var timerC <-chan time.Time
		deadline, handler, hooksVersion := o.timerHooks()
		if deadline != nil {
			var due time.Time
			var ok bool
			// Deadline providers inspect host-side scheduler state rather than
			// executing JavaScript. They still run on the owner goroutine and
			// publish executing=true for callback lifecycle/panic-isolation
			// invariants; deadlineLookup lets Page notifications distinguish this
			// bookkeeping from JavaScript work and preserve synchronous OnChange.
			var deadlineErr error
			// This loop reaches deadline lookup only after normalizing the owner
			// to idle at its top. Set the state explicitly here rather than
			// relying on a nested callback wrapper: the deadline provider must
			// observe executing=true even when it panics.
			func() {
				o.deadlineLookup.Store(true)
				o.executing.Store(true)
				defer func() {
					o.executing.Store(false)
					o.deadlineLookup.Store(false)
				}()
				deadlineErr = invokePageRuntimeOwnerCallback(func() { due, ok = deadline() })
			}()
			// The deadline provider may block while another goroutine replaces
			// the hooks. Do not schedule a timer from that stale snapshot: the
			// replacement's wake notification can otherwise race a ready timer
			// and defer the new deadline lookup until after an obsolete dispatch.
			if !o.timerHooksVersionMatches(hooksVersion) {
				continue
			}
			if deadlineErr == nil && ok {
				ownerTimerDue = due
				ownerTimerScheduled = true
				delay := time.Until(due)
				if delay < 0 {
					delay = 0
				}
				// Reuse one owner-loop timer. A request, completion, or wake may
				// win the select first; stopping/draining before reset prevents
				// abandoned deadline timers from accumulating until expiry.
				if ownerTimer == nil {
					ownerTimer = time.NewTimer(delay)
				} else {
					if !ownerTimer.Stop() {
						select {
						case <-ownerTimer.C:
						default:
						}
					}
					ownerTimer.Reset(delay)
				}
				timerC = ownerTimer.C
			} else {
				ownerTimerScheduled = false
				ownerTimerDue = time.Time{}
				if ownerTimer != nil && !ownerTimer.Stop() {
					select {
					case <-ownerTimer.C:
					default:
					}
				}
			}
		} else {
			ownerTimerScheduled = false
			ownerTimerDue = time.Time{}
			// Removing the deadline hook must also cancel the previously
			// scheduled timer; otherwise a stale callback can still be selected.
			if ownerTimer != nil && !ownerTimer.Stop() {
				select {
				case <-ownerTimer.C:
				default:
				}
			}
		}
		dispatchTimer := func() {
			if handler != nil && o.timerHooksVersionMatches(hooksVersion) {
				timerCtx, cancelTimer := context.WithTimeout(ctx, scriptExecutionLimit)
				timerFinished := make(chan struct{})
				timerWatcherFinished := make(chan struct{})
				go func() {
					defer close(timerWatcherFinished)
					select {
					case <-timerCtx.Done():
						runtime.Interrupt(timerCtx.Err())
					case <-o.stop:
						runtime.Interrupt(errPageRuntimeOwnerClosed)
					case <-timerFinished:
					}
				}()
				func() {
					o.executing.Store(true)
					defer func() {
						defer o.executing.Store(false)
						close(timerFinished)
						<-timerWatcherFinished
						cancelTimer()
						runtime.ClearInterrupt()
					}()
					_ = invokePageRuntimeOwnerCallback(func() { handler(runtime) })
				}()
			}
		}
		select {
		case <-timerC:
			ownerTimerScheduled = false
			ownerTimerDue = time.Time{}
			dispatchTimer()
		case completion := <-o.completions:
			discard := func(err error) {
				if completion.discard != nil {
					_ = o.invokeCallbackWhileExecuting(func() { completion.discard(err) })
				}
			}
			if o.discardCompletions.Load() {
				discard(errPageRuntimeOwnerClosed)
				continue
			}
			if completion.generation != o.generation {
				discard(errPageRuntimeOwnerStaleGeneration)
				continue
			}
			if isClosed(o.stop) || isClosed(ctx.Done()) {
				discard(errPageRuntimeOwnerClosed)
				continue
			}
			if highestCompletionID > completion.id && highestCompletionID-completion.id >= pageRuntimeOwnerCompletionDedupWindow {
				discard(errPageRuntimeOwnerInvalidCompletion)
				continue
			}
			if _, duplicate := appliedCompletions[completion.id]; duplicate {
				discard(errPageRuntimeOwnerInvalidCompletion)
				continue
			}
			appliedCompletions[completion.id] = struct{}{}
			if completion.id > highestCompletionID {
				highestCompletionID = completion.id
				for id := range appliedCompletions {
					if highestCompletionID > id && highestCompletionID-id >= pageRuntimeOwnerCompletionDedupWindow {
						delete(appliedCompletions, id)
					}
				}
			}
			if o.discardCompletions.Load() {
				discard(errPageRuntimeOwnerClosed)
				continue
			}
			if completion.apply != nil {
				completionCtx, cancelCompletion := context.WithTimeout(ctx, scriptExecutionLimit)
				completionFinished := make(chan struct{})
				completionWatcherFinished := make(chan struct{})
				go func() {
					defer close(completionWatcherFinished)
					select {
					case <-completionCtx.Done():
						runtime.Interrupt(completionCtx.Err())
					case <-o.stop:
						runtime.Interrupt(errPageRuntimeOwnerClosed)
					case <-completionFinished:
					}
				}()
				callbackErr := o.invokeCallbackWhileExecuting(func() {
					completion.apply(runtime, completion.data, completion.err)
					// A failed or canceled completion must not start a second
					// JavaScript checkpoint after its callback has been interrupted.
					if completionCtx.Err() == nil && ctx.Err() == nil && !isClosed(o.stop) {
						// Applying a host completion can enqueue JavaScript jobs.
						// Keep the owner marked executing through the checkpoint:
						// jobs may mutate the DOM and notify the Page, which must
						// defer observer delivery until this Runtime callback ends.
						if o.wakeHandler != nil {
							_ = invokePageRuntimeOwnerCallback(func() { o.wakeHandler(runtime) })
						} else {
							_ = invokePageRuntimeOwnerCallback(runtime.RunJobs)
						}
					}
				})
				if callbackErr != nil {
					discard(callbackErr)
				}
				close(completionFinished)
				<-completionWatcherFinished
				cancelCompletion()
				runtime.ClearInterrupt()
			}
		case <-ctx.Done():
			cleanup()
			return
		case <-o.stop:
			cleanup()
			return
		case <-o.wake:
			wakeCtx, cancelWake := context.WithTimeout(ctx, scriptExecutionLimit)
			wakeFinished := make(chan struct{})
			wakeWatcherFinished := make(chan struct{})
			go func() {
				defer close(wakeWatcherFinished)
				select {
				case <-wakeCtx.Done():
					runtime.Interrupt(wakeCtx.Err())
				case <-o.stop:
					runtime.Interrupt(errPageRuntimeOwnerClosed)
				case <-wakeFinished:
				}
			}()
			_ = o.invokeCallbackWhileExecuting(func() {
				if o.wakeHandler != nil {
					_ = invokePageRuntimeOwnerCallback(func() { o.wakeHandler(runtime) })
				} else {
					_ = invokePageRuntimeOwnerCallback(runtime.RunJobs)
				}
			})
			close(wakeFinished)
			<-wakeWatcherFinished
			cancelWake()
			runtime.ClearInterrupt()
			// A wake notification can race an already-due timer. Finish the
			// wake callback and its interrupt watcher first, then dispatch the
			// ready timer before another deadline lookup can replace its due
			// state with a later deadline.
			// A zero-duration timer is not guaranteed to have delivered on
			// its channel yet when this wake branch runs. Compare the recorded
			// deadline as well as the channel so a second deadline lookup cannot
			// move an already-due timer into the future.
			if ownerTimerScheduled && !time.Now().Before(ownerTimerDue) {
				ownerTimerScheduled = false
				ownerTimerDue = time.Time{}
				if ownerTimer != nil && !ownerTimer.Stop() {
					select {
					case <-ownerTimer.C:
					default:
					}
				}
				dispatchTimer()
			} else {
				select {
				case <-timerC:
					ownerTimerScheduled = false
					ownerTimerDue = time.Time{}
					dispatchTimer()
				default:
				}
			}
		case request := <-o.requests:
			select {
			case <-o.stop:
				// A request can be accepted by the handoff select at the same
				// time that shutdown becomes ready. Preserve cancellation
				// precedence even on this post-handoff shutdown path.
				if err := request.ctx.Err(); err != nil {
					request.result <- pageRuntimeOwnerResult{err: err}
				} else if err := ctx.Err(); err != nil {
					request.result <- pageRuntimeOwnerResult{err: err}
				} else {
					request.result <- pageRuntimeOwnerResult{err: errPageRuntimeOwnerClosed}
				}
				cleanup()
				return
			default:
			}
			// The request handoff and parent-context cancellation can become
			// ready together. Recheck the owner context after receiving so a
			// select that chooses the request cannot start work on a canceled
			// Runtime.
			// Request cancellation has precedence over owner cancellation
			// when both become observable at the handoff boundary.
			if err := request.interruptCtx.Err(); err != nil {
				request.result <- pageRuntimeOwnerResult{err: err}
				return
			}
			if err := request.ctx.Err(); err != nil {
				request.result <- pageRuntimeOwnerResult{err: err}
				return
			}
			if err := ctx.Err(); err != nil {
				request.result <- pageRuntimeOwnerResult{err: err}
				return
			}
			if request.generation != o.generation {
				request.result <- pageRuntimeOwnerResult{err: errPageRuntimeOwnerStaleGeneration}
				continue
			}
			if err := request.ctx.Err(); err != nil {
				request.result <- pageRuntimeOwnerResult{err: err}
				continue
			}
			requestFinished := make(chan struct{})
			interruptWatcherReady := make(chan struct{})
			interruptFinished := make(chan struct{})
			go func() {
				defer close(interruptFinished)
				// Resolve every cancellation channel before publishing readiness.
				// The owner must not enter arbitrary JavaScript until this watcher
				// has reached its select; otherwise an immediate caller cancellation
				// can race watcher startup and leave a non-yielding script running
				// until its independent execution deadline.
				interruptCtxDone := request.interruptCtx.Done()
				requestCtxDone := request.ctx.Done()
				ownerCtxDone := ctx.Done()
				stopDone := o.stop
				close(interruptWatcherReady)
				select {
				case <-interruptCtxDone:
					// Observe caller cancellation directly instead of relying on
					// propagation through a derived execution-deadline context.
					runtime.Interrupt(request.interruptCtx.Err())
				case <-requestCtxDone:
					runtime.Interrupt(request.ctx.Err())
				case <-ownerCtxDone:
					runtime.Interrupt(ctx.Err())
				case <-stopDone:
					runtime.Interrupt(errPageRuntimeOwnerClosed)
				case <-requestFinished:
				}
			}()
			<-interruptWatcherReady
			var value any
			var err error
			callbackErr := o.invokeCallbackWhileExecuting(func() {
				value, err = request.run(runtime)
			})
			if callbackErr != nil {
				value, err = nil, callbackErr
			}
			close(requestFinished)
			<-interruptFinished
			runtime.ClearInterrupt()
			switch {
			case request.interruptCtx.Err() != nil:
				value, err = nil, request.interruptCtx.Err()
			case request.ctx.Err() != nil:
				value, err = nil, request.ctx.Err()
			case ctx.Err() != nil:
				value, err = nil, ctx.Err()
			}
			// The request callback is a top-level owner task. Publish the idle
			// state before waking the caller; otherwise a successful response can
			// race with the next loop iteration that normally clears this marker.
			o.executing.Store(false)
			request.result <- pageRuntimeOwnerResult{value: value, err: err}
		}
	}
}

// markClosing prevents queued or newly published host completions from
// mutating a Runtime after its Page has begun shutdown. It deliberately does
// not stop the owner: Frame teardown still controls the order in which Runtime
// owners are retired.
func (o *pageRuntimeOwner) markClosing() {
	if o == nil {
		return
	}
	// Serialize the barrier with completion publication so every completion
	// accepted before this point is guaranteed to be observed by the owner-side
	// discard path, and every later publication is rejected.
	o.completionMu.Lock()
	o.discardCompletions.Store(true)
	o.completionMu.Unlock()
}

// enqueueHostCompletion transfers a host-owned completion without blocking
// the producer. Explicit IDs must be stable and non-zero. The shared sequence
// tracks the highest successfully published explicit or generated ID so a
// later generated ID cannot collide with an explicit one. Data must not contain
// Runtime-bound values.
func (o *pageRuntimeOwner) enqueueHostCompletion(completion pageRuntimeHostCompletion) error {
	return o.enqueueHostCompletionInternal(completion, false)
}

// enqueueNextHostCompletion assigns the next ID while holding the same lock
// that publishes the completion. This keeps ID order identical to queue order
// even when concurrent producers are descheduled between ID allocation and
// enqueue.
func (o *pageRuntimeOwner) enqueueNextHostCompletion(completion pageRuntimeHostCompletion) error {
	return o.enqueueHostCompletionInternal(completion, true)
}

func (o *pageRuntimeOwner) enqueueHostCompletionInternal(completion pageRuntimeHostCompletion, assignID bool) error {
	if o == nil {
		return errPageRuntimeOwnerClosed
	}
	// Shutdown takes precedence over payload validation: once the owner is
	// gone, every attempted publication is rejected as closed, including a
	// completion that would otherwise fail its shape or generation checks.
	// Serialize validation, ID allocation, enqueue, and shutdown draining.
	o.completionMu.Lock()
	if o.discardCompletions.Load() || o.completionsClosed || isClosed(o.stop) || isClosed(o.done) || (o.ctx != nil && o.ctx.Err() != nil) {
		o.completionMu.Unlock()
		return errPageRuntimeOwnerClosed
	}
	if completion.generation == 0 || completion.kind == "" || completion.apply == nil || (!assignID && completion.id == 0) {
		o.completionMu.Unlock()
		return errPageRuntimeOwnerInvalidCompletion
	}
	if completion.generation != o.generation {
		o.completionMu.Unlock()
		return errPageRuntimeOwnerStaleGeneration
	}
	var nextSequence uint64
	sequence := o.completionSequence.Load()
	if assignID {
		if sequence == ^uint64(0) {
			o.completionMu.Unlock()
			return errPageRuntimeOwnerCompletionSequenceExhausted
		}
		nextSequence = sequence + 1
		completion.id = nextSequence
	}
	select {
	case o.completions <- completion:
		// Publish the sequence only after the queue accepts the completion.
		// A full queue must not consume an ID that was never published.
		// Explicit IDs also advance the shared high-water mark so a later
		// generated ID cannot collide with an earlier explicit publication.
		if assignID {
			o.completionSequence.Store(nextSequence)
		} else if completion.id > sequence {
			o.completionSequence.Store(completion.id)
		}
		o.completionMu.Unlock()
		return nil
	default:
		o.completionMu.Unlock()
		return errPageRuntimeOwnerCompletionQueueFull
	}
}

// closePendingHostCompletions prevents future producers and clears every
// completion that was queued but not applied before Runtime shutdown.
func (o *pageRuntimeOwner) closePendingHostCompletions() {
	if o == nil {
		return
	}
	// Stop accepting completions and detach the pending queue while holding
	// the mutex. Discard callbacks are host code: invoke them only after
	// releasing the lock so callbacks can safely re-enter owner APIs.
	o.completionMu.Lock()
	o.completionsClosed = true
	pending := make([]pageRuntimeHostCompletion, 0, len(o.completions))
	for {
		select {
		case completion := <-o.completions:
			pending = append(pending, completion)
		default:
			o.completionMu.Unlock()
			for _, completion := range pending {
				if completion.discard != nil {
					_ = o.invokeCallbackWhileExecuting(func() { completion.discard(errPageRuntimeOwnerClosed) })
				}
			}
			return
		}
	}
}

func (o *pageRuntimeOwner) notify() {
	if o == nil {
		return
	}
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

// do serializes one operation on the owner goroutine. The callback must export
// any Runtime-bound result before returning; callers must not retain Runtime,
// Value, Object, Promise, or DOM bridge references.
func (o *pageRuntimeOwner) do(ctx context.Context, run func(*headlessjs.Runtime) (any, error)) (any, error) {
	if o == nil {
		return nil, errPageRuntimeOwnerClosed
	}
	return o.doForGeneration(ctx, o.generation, run)
}

// doForGeneration rejects requests created for an older or newer Page realm.
func (o *pageRuntimeOwner) doForGeneration(ctx context.Context, generation uint64, run func(*headlessjs.Runtime) (any, error)) (any, error) {
	return o.doForGenerationWithInterruptContext(ctx, ctx, generation, run)
}

// doForGenerationWithInterruptContext separates the caller's cancellation
// signal from the bounded execution context. This lets an outer caller cancel
// an Eval immediately without depending on propagation through a derived
// per-script timeout context.
func (o *pageRuntimeOwner) doForGenerationWithInterruptContext(ctx, interruptCtx context.Context, generation uint64, run func(*headlessjs.Runtime) (any, error)) (any, error) {
	if o == nil {
		return nil, o.closedError()
	}
	if ctx == nil {
		return nil, errors.New("goheadless: page Runtime request context must not be nil")
	}
	if interruptCtx == nil {
		interruptCtx = ctx
	}
	if err := interruptCtx.Err(); err != nil {
		return nil, err
	}
	if run == nil {
		return nil, errors.New("goheadless: page Runtime request callback must not be nil")
	}
	if generation != o.generation {
		return nil, errPageRuntimeOwnerStaleGeneration
	}
	// Request cancellation has precedence over owner cancellation when
	// both are already observable before the request handoff.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Reject before entering the unbuffered request handoff when the owner
	// parent is already canceled; this avoids relying on shutdown scheduling
	// to release a caller queued behind an active Runtime callback.
	if o.ctx != nil {
		if err := o.ctx.Err(); err != nil {
			return nil, err
		}
	}
	request := pageRuntimeOwnerRequest{
		ctx:          ctx,
		interruptCtx: interruptCtx,
		generation:   generation,
		run:          run,
		result:       make(chan pageRuntimeOwnerResult, 1),
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-interruptCtx.Done():
		return nil, interruptCtx.Err()
	case <-o.ctx.Done():
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, o.ctx.Err()
	case <-o.stop:
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if o.ctx != nil {
			if err := o.ctx.Err(); err != nil {
				return nil, err
			}
		}
		return nil, o.closedError()
	case <-o.done:
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if o.ctx != nil {
			if err := o.ctx.Err(); err != nil {
				return nil, err
			}
		}
		return nil, o.closedError()
	case o.requests <- request:
	}
	select {
	case <-ctx.Done():
		// Once dispatched, wait for the owner to interrupt and finish the
		// callback before allowing callers to mutate owner-shared state.
		select {
		case result := <-request.result:
			return result.value, result.err
		case <-o.done:
			select {
			case result := <-request.result:
				return result.value, result.err
			default:
				return nil, o.closedError()
			}
		}
	case <-interruptCtx.Done():
		select {
		case result := <-request.result:
			return result.value, result.err
		case <-o.done:
			select {
			case result := <-request.result:
				return result.value, result.err
			default:
				return nil, o.closedError()
			}
		}
	case <-o.done:
		// The owner publishes the in-flight request result before closing done.
		select {
		case result := <-request.result:
			return result.value, result.err
		default:
			return nil, o.closedError()
		}
	case result := <-request.result:
		return result.value, result.err
	}
}

// requestClose stops accepting Runtime work without waiting for the owner
// goroutine. Page shutdown uses this to signal every child owner before it
// waits for any one of them, so a blocked sibling cannot keep another owner
// alive long enough to apply a queued host completion.
//go:noinline
func pageRuntimeOwnerCloseCaller() string {
	// This helper is called only by requestClose and close. Keep both methods
	// non-inlined and skip the exact Callers/helper/method frames rather than
	// guessing from function names: optimized and concurrent call sites must
	// retain their real external caller.
	pcs := make([]uintptr, 16)
	n := runtime.Callers(3, pcs)
	if n == 0 {
		return "unknown"
	}
	frame, _ := runtime.CallersFrames(pcs[:n]).Next()
	if frame.Function == "" {
		return "unknown"
	}
	return fmt.Sprintf("%s (%s:%d)", frame.Function, frame.File, frame.Line)
}

//go:noinline
func (o *pageRuntimeOwner) requestClose() {
	if o != nil {
		o.requestCloseFrom(pageRuntimeOwnerCloseCaller())
	}
}

func (o *pageRuntimeOwner) requestCloseFrom(caller string) {
	if o == nil {
		return
	}
	o.stopOnce.Do(func() {
		o.closeInfoMu.Lock()
		o.closeInfo = caller
		o.closeInfoMu.Unlock()
		close(o.stop)
	})
}

// close stops the owner and waits until its Runtime can no longer be accessed.
//go:noinline
func (o *pageRuntimeOwner) close() {
	if o == nil {
		return
	}
	o.requestCloseFrom(pageRuntimeOwnerCloseCaller())
	<-o.done
}

// closedError retains errors.Is compatibility while exposing the first
// explicit close caller for deterministic lifecycle diagnostics.
func (o *pageRuntimeOwner) closedError() error {
	if o == nil {
		return errPageRuntimeOwnerClosed
	}
	o.closeInfoMu.Lock()
	caller := o.closeInfo
	o.closeInfoMu.Unlock()
	if caller == "" {
		return errPageRuntimeOwnerClosed
	}
	return fmt.Errorf("%w (first close: %s)", errPageRuntimeOwnerClosed, caller)
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}
