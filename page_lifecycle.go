package goheadless

import (
	"sync"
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
	case PageLifecycleCreated: return "created"
	case PageLifecycleNavigating: return "navigating"
	case PageLifecycleReady: return "ready"
	case PageLifecycleClosing: return "closing"
	case PageLifecycleClosed: return "closed"
	default: return "unknown"
	}
}

// PageLifecycleEventType identifies a Page lifecycle notification.
type PageLifecycleEventType string

const (
	PageLifecycleNavigationStarted PageLifecycleEventType = "navigation-started"
	PageLifecycleDOMContentLoaded PageLifecycleEventType = "dom-content-loaded"
	PageLifecycleLoadCompleted PageLifecycleEventType = "load-completed"
	PageLifecycleNavigationFailed PageLifecycleEventType = "navigation-failed"
	PageLifecycleNavigationCanceled PageLifecycleEventType = "navigation-canceled"
	PageLifecycleNavigationSuperseded PageLifecycleEventType = "navigation-superseded"
	PageLifecyclePageClosing PageLifecycleEventType = "page-closing"
	PageLifecyclePageClosed PageLifecycleEventType = "page-closed"
)

// PageLifecycleEvent is an immutable snapshot delivered to lifecycle observers.
// Err contains formatted error text rather than a mutable error value.
type PageLifecycleEvent struct {
	Type PageLifecycleEventType
	NavigationID uint64
	URL string
	Err string
	State PageLifecycleState
}

type pageLifecycleObserver struct {
	id uint64
	callback func(PageLifecycleEvent)
}

type pageLifecycleController struct {
	mu sync.RWMutex
	state PageLifecycleState
	stableState PageLifecycleState
	activeNavigation uint64
	nextObserverID uint64
	observers []pageLifecycleObserver
}

// LifecycleState returns the current high-level Page lifecycle state.
func (p *Page) LifecycleState() PageLifecycleState {
	if p == nil { return PageLifecycleClosed }
	p.lifecycle.mu.RLock()
	state := p.lifecycle.state
	p.lifecycle.mu.RUnlock()
	return state
}

// OnLifecycleEvent registers a Page lifecycle observer and returns an
// idempotent function that unregisters it. Callbacks run synchronously without
// Page or registry locks held. Each callback is panic-isolated.
func (p *Page) OnLifecycleEvent(callback func(PageLifecycleEvent)) func() {
	if p == nil || callback == nil { return func() {} }
	p.lifecycle.mu.Lock()
	p.lifecycle.nextObserverID++
	id := p.lifecycle.nextObserverID
	p.lifecycle.observers = append(p.lifecycle.observers, pageLifecycleObserver{id: id, callback: callback})
	p.lifecycle.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			p.lifecycle.mu.Lock()
			for i := range p.lifecycle.observers {
				if p.lifecycle.observers[i].id == id {
					p.lifecycle.observers = append(p.lifecycle.observers[:i], p.lifecycle.observers[i+1:]...)
					break
				}
			}
			p.lifecycle.mu.Unlock()
		})
	}
}

func (p *Page) emitPageLifecycleEvent(event PageLifecycleEvent) {
	if p == nil { return }
	p.lifecycle.mu.Lock()
	switch event.Type {
	case PageLifecycleNavigationStarted:
		if event.NavigationID >= p.lifecycle.activeNavigation && p.lifecycle.state < PageLifecycleClosing {
			p.lifecycle.activeNavigation = event.NavigationID
			p.lifecycle.state = PageLifecycleNavigating
		}
	case PageLifecycleDOMContentLoaded:
		// DOM readiness is an intermediate milestone; the Page remains
		// navigating until the load-completed event is delivered.
		if event.NavigationID != p.lifecycle.activeNavigation {
			p.lifecycle.mu.Unlock()
			return
		}
	case PageLifecycleLoadCompleted:
		if event.NavigationID == p.lifecycle.activeNavigation && p.lifecycle.state < PageLifecycleClosing {
			p.lifecycle.state = PageLifecycleReady
			p.lifecycle.stableState = PageLifecycleReady
		} else if event.NavigationID != p.lifecycle.activeNavigation {
			p.lifecycle.mu.Unlock()
			return
		}
	case PageLifecycleNavigationFailed, PageLifecycleNavigationCanceled, PageLifecycleNavigationSuperseded:
		if event.NavigationID == p.lifecycle.activeNavigation && p.lifecycle.state == PageLifecycleNavigating {
			p.lifecycle.state = p.lifecycle.stableState
		}
	case PageLifecyclePageClosing:
		if p.lifecycle.state < PageLifecycleClosing { p.lifecycle.state = PageLifecycleClosing }
	case PageLifecyclePageClosed:
		p.lifecycle.state = PageLifecycleClosed
	}
	event.State = p.lifecycle.state
	observers := append([]pageLifecycleObserver(nil), p.lifecycle.observers...)
	p.lifecycle.mu.Unlock()
	for _, observer := range observers {
		func() {
			defer func() { _ = recover() }()
			observer.callback(event)
		}()
	}
}
