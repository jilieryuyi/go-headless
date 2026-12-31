package goheadless

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

// PageLifecycleState describes the observable high-level state of a Page.
type PageLifecycleState uint8

const (
	// PageLifecycleCreated means the Page has not committed a document yet.
	PageLifecycleCreated PageLifecycleState = iota
	// PageLifecycleNavigating means a document navigation is in progress.
	PageLifecycleNavigating
	// PageLifecycleReady means a document has committed and completed loading.
	PageLifecycleReady
	// PageLifecycleClosing means Page shutdown has started.
	PageLifecycleClosing
	// PageLifecycleClosed means Page shutdown has completed.
	PageLifecycleClosed
)

func (s PageLifecycleState) String() string {
	switch s {
	case PageLifecycleCreated:
		return "created"
	case PageLifecycleNavigating:
		return "navigating"
	case PageLifecycleReady:
		return "ready"
	case PageLifecycleClosing:
		return "closing"
	case PageLifecycleClosed:
		return "closed"
	default:
		return "unknown"
	}
}

// PageLifecycleEventType identifies a Page lifecycle notification.
type PageLifecycleEventType string

const (
	PageLifecycleNavigationStarted    PageLifecycleEventType = "navigation-started"
	PageLifecycleDOMContentLoaded     PageLifecycleEventType = "dom-content-loaded"
	PageLifecycleLoadCompleted        PageLifecycleEventType = "load-completed"
	PageLifecycleNavigationFailed     PageLifecycleEventType = "navigation-failed"
	PageLifecycleNavigationCanceled   PageLifecycleEventType = "navigation-canceled"
	PageLifecycleNavigationSuperseded PageLifecycleEventType = "navigation-superseded"
	PageLifecyclePageClosing          PageLifecycleEventType = "page-closing"
	PageLifecyclePageClosed           PageLifecycleEventType = "page-closed"
)

// PageLifecycleEvent is an immutable snapshot delivered to lifecycle observers.
// Err contains formatted error text rather than a mutable error value.
type PageLifecycleEvent struct {
	Type         PageLifecycleEventType
	NavigationID uint64
	URL          string
	Err          string
	State        PageLifecycleState
}

type pageLifecycleObserver struct {
	id       uint64
	callback func(PageLifecycleEvent)
	active   atomic.Bool
}

type pageLifecycleDispatch struct {
	event     PageLifecycleEvent
	observers []*pageLifecycleObserver
}

type pageLifecycleController struct {
	mu                  sync.RWMutex
	state               PageLifecycleState
	stableState         PageLifecycleState
	activeNavigation    uint64
	navigationEvents    map[uint64]uint8
	pageClosingEmitted  bool
	pageClosedEmitted   bool
	nextObserverID      uint64
	observers           []*pageLifecycleObserver
	dispatching         bool
	pendingDispatches   []pageLifecycleDispatch
	pendingDispatchHead int
	activeCallbacks     atomic.Int32
}

const (
	pageLifecycleStarted uint8 = 1 << iota
	pageLifecycleDOMReady
	pageLifecycleNavigationTerminal
)

// Context returns the lifetime context owned by this Page. It is stable for
// the Page's lifetime and is canceled as soon as Close begins shutdown. Use it
// to bind caller-owned background work (including custom resource fetches) to
// Page teardown. The returned context must not be canceled by callers.
func (p *Page) Context() context.Context {
	if p == nil {
		return nil
	}
	return p.lifetimeCtx
}

// newTaskContext combines an operation's caller context with the owning Page's
// lifetime. The returned cancel function also unregisters the Page cancellation
// callback, so completed operations do not retain their context until Page.Close.
func (p *Page) newTaskContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	if p == nil || p.lifetimeCtx == nil {
		return ctx, cancel
	}
	// Avoid returning a briefly live task context when Page.Close has already
	// canceled the lifetime before this operation installs its AfterFunc hook.
	if err := p.lifetimeCtx.Err(); err != nil {
		cancel()
		return ctx, cancel
	}
	stopPageCancellation := context.AfterFunc(p.lifetimeCtx, cancel)
	var once sync.Once
	return ctx, func() {
		once.Do(func() {
			stopPageCancellation()
			cancel()
		})
	}
}

// LifecycleState returns the current high-level Page lifecycle state.
func (p *Page) LifecycleState() PageLifecycleState {
	if p == nil {
		return PageLifecycleClosed
	}
	p.lifecycle.mu.RLock()
	state := p.lifecycle.state
	p.lifecycle.mu.RUnlock()
	return state
}

// OnLifecycleEvent registers a Page lifecycle observer and returns an
// idempotent function that unregisters it. The outermost event emitter drains
// queued notifications before returning; a reentrant or concurrent emitter may
// return after enqueueing while the active dispatcher delivers its event. Callbacks
// run without Page or registry locks held, and each callback is panic-isolated.
func (p *Page) OnLifecycleEvent(callback func(PageLifecycleEvent)) func() {
	unregister, _ := p.addLifecycleObserver(callback)
	return unregister
}

// addLifecycleObserver reports whether the observer was accepted. Keeping the
// acceptance result lets wait APIs distinguish a closed Page from a live Page
// whose next event has not arrived yet.
func (p *Page) addLifecycleObserver(callback func(PageLifecycleEvent)) (func(), bool) {
	unregister, _, accepted := p.addLifecycleObserverWithState(callback, false)
	return unregister, accepted
}

// addLifecycleObserverWithState can atomically reject registrations once Page
// shutdown has begun. It returns the observed state even when registration is
// rejected, allowing wait APIs to report why the requested event is impossible.
func (p *Page) addLifecycleObserverWithState(callback func(PageLifecycleEvent), rejectClosing bool) (func(), PageLifecycleState, bool) {
	if p == nil || callback == nil {
		return func() {}, PageLifecycleClosed, false
	}
	p.lifecycle.mu.Lock()
	state := p.lifecycle.state
	if state == PageLifecycleClosed || (rejectClosing && state >= PageLifecycleClosing) {
		p.lifecycle.mu.Unlock()
		return func() {}, state, false
	}
	p.lifecycle.nextObserverID++
	id := p.lifecycle.nextObserverID
	observer := &pageLifecycleObserver{id: id, callback: callback}
	observer.active.Store(true)
	p.lifecycle.observers = append(p.lifecycle.observers, observer)
	p.lifecycle.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			observer.active.Store(false)
			p.lifecycle.mu.Lock()
			for i := range p.lifecycle.observers {
				if p.lifecycle.observers[i].id == id {
					p.lifecycle.observers = append(p.lifecycle.observers[:i], p.lifecycle.observers[i+1:]...)
					break
				}
			}
			p.lifecycle.mu.Unlock()
		})
	}, state, true
}

// OnLifecycleEventContext registers a lifecycle observer until ctx is canceled.
// The returned function unregisters the observer immediately and is safe to call
// more than once. A nil Page, context, or callback produces a no-op unregister
// function. Cancellation unregisters asynchronously through context.AfterFunc.
func (p *Page) OnLifecycleEventContext(ctx context.Context, callback func(PageLifecycleEvent)) func() {
	if p == nil || ctx == nil || callback == nil || ctx.Err() != nil {
		return func() {}
	}
	unsubscribe := p.OnLifecycleEvent(callback)
	stop := context.AfterFunc(ctx, unsubscribe)
	var once sync.Once
	unregister := func() {
		once.Do(func() {
			stop()
			unsubscribe()
		})
	}
	// Close the small race where the context is canceled between the initial
	// check and installing the AfterFunc callback.
	if ctx.Err() != nil {
		unregister()
	}
	return unregister
}

// beginPageLifecycleClosing publishes the shutdown barrier before Page
// teardown starts. The PageClosing notification itself is delivered after
// teardown so observers cannot deadlock Close by re-entering Close.
func (p *Page) beginPageLifecycleClosing() {
	if p == nil {
		return
	}
	p.lifecycle.mu.Lock()
	if p.lifecycle.state < PageLifecycleClosing {
		p.lifecycle.state = PageLifecycleClosing
	}
	p.lifecycle.mu.Unlock()
}

// beginLifecycleCallback accounts for one observer invocation across the Page
// and its immutable lifecycle owners. The returned completion function captures
// the same owners so entry and exit cannot drift if ownership fields are changed
// by a future lifecycle refactor.
func (p *Page) beginLifecycleCallback() func() {
	browser := p.browser
	browserContext := p.browserContext
	p.lifecycle.activeCallbacks.Add(1)
	if browser != nil {
		browser.activeLifecycleCallbacks.Add(1)
	}
	if browserContext != nil {
		browserContext.activeLifecycleCallbacks.Add(1)
	}
	return func() {
		p.lifecycle.activeCallbacks.Add(-1)
		if browser != nil {
			browser.activeLifecycleCallbacks.Add(-1)
		}
		if browserContext != nil {
			browserContext.activeLifecycleCallbacks.Add(-1)
		}
	}
}

func (p *Page) emitPageLifecycleEvent(event PageLifecycleEvent) {
	if p == nil {
		return
	}
	p.lifecycle.mu.Lock()
	if p.lifecycle.navigationEvents == nil {
		p.lifecycle.navigationEvents = make(map[uint64]uint8)
	}
	switch event.Type {
	case PageLifecycleNavigationStarted:
		if event.NavigationID < p.lifecycle.activeNavigation || p.lifecycle.state >= PageLifecycleClosing {
			p.lifecycle.mu.Unlock()
			return
		}
		flags := p.lifecycle.navigationEvents[event.NavigationID]
		if flags&pageLifecycleStarted != 0 {
			p.lifecycle.mu.Unlock()
			return
		}
		// Keep only the active and immediately preceding in-flight record;
		// completed older records cannot produce valid milestones anymore.
		for id, oldFlags := range p.lifecycle.navigationEvents {
			if id+1 < event.NavigationID && oldFlags&pageLifecycleNavigationTerminal != 0 {
				delete(p.lifecycle.navigationEvents, id)
			}
		}
		p.lifecycle.navigationEvents[event.NavigationID] = flags | pageLifecycleStarted
		p.lifecycle.activeNavigation = event.NavigationID
		p.lifecycle.state = PageLifecycleNavigating
	case PageLifecycleDOMContentLoaded:
		flags := p.lifecycle.navigationEvents[event.NavigationID]
		if p.lifecycle.state >= PageLifecycleClosing ||
			event.NavigationID != p.lifecycle.activeNavigation ||
			flags&pageLifecycleStarted == 0 ||
			flags&pageLifecycleDOMReady != 0 ||
			flags&pageLifecycleNavigationTerminal != 0 {
			p.lifecycle.mu.Unlock()
			return
		}
		p.lifecycle.navigationEvents[event.NavigationID] = flags | pageLifecycleDOMReady
	case PageLifecycleLoadCompleted:
		flags := p.lifecycle.navigationEvents[event.NavigationID]
		if p.lifecycle.state >= PageLifecycleClosing ||
			event.NavigationID != p.lifecycle.activeNavigation ||
			flags&pageLifecycleStarted == 0 ||
			flags&pageLifecycleDOMReady == 0 ||
			flags&pageLifecycleNavigationTerminal != 0 {
			p.lifecycle.mu.Unlock()
			return
		}
		p.lifecycle.navigationEvents[event.NavigationID] = flags | pageLifecycleNavigationTerminal
		if p.lifecycle.state < PageLifecycleClosing {
			p.lifecycle.state = PageLifecycleReady
			p.lifecycle.stableState = PageLifecycleReady
		}
	case PageLifecycleNavigationFailed, PageLifecycleNavigationCanceled, PageLifecycleNavigationSuperseded:
		// A navigation may finish unwinding after Page.Close has already
		// published PageClosed. Preserve terminal cancellation during Closing,
		// but never deliver navigation notifications after the terminal state.
		if p.lifecycle.state == PageLifecycleClosed {
			p.lifecycle.mu.Unlock()
			return
		}
		flags := p.lifecycle.navigationEvents[event.NavigationID]
		if flags&pageLifecycleStarted == 0 || flags&pageLifecycleNavigationTerminal != 0 {
			p.lifecycle.mu.Unlock()
			return
		}
		p.lifecycle.navigationEvents[event.NavigationID] = flags | pageLifecycleNavigationTerminal
		if event.NavigationID == p.lifecycle.activeNavigation && p.lifecycle.state == PageLifecycleNavigating {
			p.lifecycle.state = p.lifecycle.stableState
		}
	case PageLifecyclePageClosing:
		if p.lifecycle.pageClosingEmitted {
			p.lifecycle.mu.Unlock()
			return
		}
		p.lifecycle.pageClosingEmitted = true
		if p.lifecycle.state < PageLifecycleClosing {
			p.lifecycle.state = PageLifecycleClosing
		}
	case PageLifecyclePageClosed:
		if p.lifecycle.pageClosedEmitted {
			p.lifecycle.mu.Unlock()
			return
		}
		p.lifecycle.pageClosedEmitted = true
		p.lifecycle.state = PageLifecycleClosed
	}
	event.State = p.lifecycle.state
	dispatch := pageLifecycleDispatch{
		event:     event,
		observers: append([]*pageLifecycleObserver(nil), p.lifecycle.observers...),
	}
	p.lifecycle.pendingDispatches = append(p.lifecycle.pendingDispatches, dispatch)
	if p.lifecycle.dispatching {
		// Reentrant and concurrent lifecycle emissions are queued behind the
		// event currently being delivered. This preserves observer order
		// without holding lifecycle locks while user callbacks execute.
		p.lifecycle.mu.Unlock()
		return
	}
	p.lifecycle.dispatching = true
	// The first dispatch is already in the queue. Remove it before delivery;
	// otherwise it would be delivered once from the local variable and again
	// when the queue is drained after the observer fan-out.
	dispatch = p.lifecycle.pendingDispatches[p.lifecycle.pendingDispatchHead]
	p.lifecycle.pendingDispatches[p.lifecycle.pendingDispatchHead] = pageLifecycleDispatch{}
	p.lifecycle.pendingDispatchHead++
	p.lifecycle.mu.Unlock()

	for {
		for _, observer := range dispatch.observers {
			if !observer.active.Load() {
				continue
			}
			func() {
				finishCallback := p.beginLifecycleCallback()
				defer func() {
					finishCallback()
					_ = recover()
				}()
				observer.callback(dispatch.event)
			}()
		}
		if dispatch.event.Type == PageLifecyclePageClosed {
			// The PageClosed record may have been queued behind another active
			// dispatcher. Publish Done from the dispatcher, not the emitter, so
			// the completion barrier cannot overtake terminal observer delivery.
			p.navigation.mu.Lock()
			if done := p.closeDone; done != nil {
				close(done)
			}
			p.navigation.mu.Unlock()
		}
		p.lifecycle.mu.Lock()
		if p.lifecycle.pendingDispatchHead >= len(p.lifecycle.pendingDispatches) {
			p.lifecycle.pendingDispatches = nil
			p.lifecycle.pendingDispatchHead = 0
			p.lifecycle.dispatching = false
			p.lifecycle.mu.Unlock()
			return
		}
		dispatch = p.lifecycle.pendingDispatches[p.lifecycle.pendingDispatchHead]
		p.lifecycle.pendingDispatches[p.lifecycle.pendingDispatchHead] = pageLifecycleDispatch{}
		p.lifecycle.pendingDispatchHead++
		// Advance the queue head in O(1). Compact only after a substantial
		// consumed prefix so bursts of reentrant events do not repeatedly copy
		// the remaining dispatch queue.
		if p.lifecycle.pendingDispatchHead >= 64 &&
			p.lifecycle.pendingDispatchHead*2 >= len(p.lifecycle.pendingDispatches) {
			remaining := copy(p.lifecycle.pendingDispatches, p.lifecycle.pendingDispatches[p.lifecycle.pendingDispatchHead:])
			clear(p.lifecycle.pendingDispatches[remaining:])
			p.lifecycle.pendingDispatches = p.lifecycle.pendingDispatches[:remaining]
			p.lifecycle.pendingDispatchHead = 0
		}
		p.lifecycle.mu.Unlock()
	}
}

// ErrPageLifecycleClosed is returned when a lifecycle wait cannot be satisfied
// because the Page has already reached its terminal PageClosed state.
var ErrPageLifecycleClosed = errors.New("goheadless: Page lifecycle is closed")

// ErrPageLifecycleClosing is returned when a navigation-event wait is started
// after shutdown begins, because no further navigation events can be emitted.
var ErrPageLifecycleClosing = errors.New("goheadless: Page lifecycle is closing")

// ErrInvalidPageLifecycleEvent is returned when a wait is requested for an
// unknown lifecycle event type.
var ErrInvalidPageLifecycleEvent = errors.New("goheadless: invalid Page lifecycle event type")

// ErrNilPageLifecycleContext is returned when a lifecycle wait is given a nil context.
var ErrNilPageLifecycleContext = errors.New("goheadless: lifecycle wait context must not be nil")

// WaitForLifecycleEvent waits for the next matching lifecycle event. Waiting is
// future-oriented: events emitted before the call are not replayed. The wait is
// canceled when ctx is canceled, and returns ErrPageLifecycleClosed if PageClosed
// occurs before the requested event. Navigation waits started after shutdown
// begins return ErrPageLifecycleClosing because those events are no longer possible.
// A nil context is rejected.
func (p *Page) WaitForLifecycleEvent(ctx context.Context, eventType PageLifecycleEventType) (PageLifecycleEvent, error) {
	if p == nil {
		return PageLifecycleEvent{}, ErrPageLifecycleClosed
	}
	if ctx == nil {
		return PageLifecycleEvent{}, ErrNilPageLifecycleContext
	}
	switch eventType {
	case PageLifecycleNavigationStarted,
		PageLifecycleDOMContentLoaded,
		PageLifecycleLoadCompleted,
		PageLifecycleNavigationFailed,
		PageLifecycleNavigationCanceled,
		PageLifecycleNavigationSuperseded,
		PageLifecyclePageClosing,
		PageLifecyclePageClosed:
	default:
		return PageLifecycleEvent{}, ErrInvalidPageLifecycleEvent
	}
	if err := ctx.Err(); err != nil {
		return PageLifecycleEvent{}, err
	}
	type waitResult struct {
		event PageLifecycleEvent
		err   error
	}
	result := make(chan waitResult, 1)
	var completed atomic.Bool
	waitsForNavigation := eventType != PageLifecyclePageClosing && eventType != PageLifecyclePageClosed
	unregister, observedState, accepted := p.addLifecycleObserverWithState(func(event PageLifecycleEvent) {
		if completed.Load() {
			return
		}
		var outcome waitResult
		if event.Type == eventType {
			outcome.event = event
		} else if event.Type == PageLifecyclePageClosed {
			outcome.err = ErrPageLifecycleClosed
		} else {
			return
		}
		// Claim the one-shot completion before publishing the outcome. This
		// also makes concurrent terminal notifications deterministic: only the
		// first matching event can complete this wait.
		if !completed.CompareAndSwap(false, true) {
			return
		}
		// The wait may already have selected another simultaneous terminal
		// outcome. Never let a stale notification block the lifecycle dispatcher.
		select {
		case result <- outcome:
		default:
		}
	}, waitsForNavigation)
	if !accepted {
		if observedState >= PageLifecycleClosing && observedState < PageLifecycleClosed {
			return PageLifecycleEvent{}, ErrPageLifecycleClosing
		}
		return PageLifecycleEvent{}, ErrPageLifecycleClosed
	}
	stop := context.AfterFunc(ctx, unregister)
	defer func() {
		stop()
		unregister()
	}()
	select {
	case outcome := <-result:
		return outcome.event, outcome.err
	case <-ctx.Done():
		// The event callback claims completion before publishing to the buffered
		// result channel. If it won that claim, wait for its guaranteed send
		// rather than allowing select's random choice to replace the event with
		// a simultaneously ready context cancellation.
		if completed.CompareAndSwap(false, true) {
			return PageLifecycleEvent{}, ctx.Err()
		}
		outcome := <-result
		return outcome.event, outcome.err
	}
}
