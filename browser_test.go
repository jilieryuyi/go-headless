package goheadless

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// TestBrowserContextPageConcurrentCloseConverges exercises the shared shutdown
// boundary when callers close the same Page, BrowserContext, and Browser at
// the same time. Every Close call must return only after the corresponding
// lifecycle has reached its terminal state.
func TestBrowserContextPageConcurrentCloseConverges(t *testing.T) {
	const iterations = 25
	for iteration := 0; iteration < iterations; iteration++ {
		browser, err := New()
		if err != nil {
			t.Fatalf("iteration %d: New: %v", iteration, err)
		}
		browserContext, err := browser.NewContext()
		if err != nil {
			t.Fatalf("iteration %d: NewContext: %v", iteration, err)
		}
		page, err := browserContext.NewPage()
		if err != nil {
			t.Fatalf("iteration %d: NewPage: %v", iteration, err)
		}

		start := make(chan struct{})
		errs := make(chan error, 6)
		var callers sync.WaitGroup
		for _, closeFn := range []func() error{
			page.Close, page.Close,
			browserContext.Close, browserContext.Close,
			browser.Close, browser.Close,
		} {
			callers.Add(1)
			go func(closeFn func() error) {
				defer callers.Done()
				<-start
				errs <- closeFn()
			}(closeFn)
		}
		close(start)

		finished := make(chan struct{})
		go func() {
			callers.Wait()
			close(finished)
		}()
		select {
		case <-finished:
		case <-time.After(5 * time.Second):
			t.Fatalf("iteration %d: concurrent Close calls did not converge", iteration)
		}
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("iteration %d: concurrent Close: %v", iteration, err)
			}
		}

		page.navigation.mu.Lock()
		pageClosed := page.closed
		pageDone := page.closeDone
		page.navigation.mu.Unlock()
		if !pageClosed || pageDone == nil {
			t.Fatalf("iteration %d: Page did not publish closed state", iteration)
		}
		select {
		case <-pageDone:
		default:
			t.Fatalf("iteration %d: Page close completion was not published", iteration)
		}

		browserContext.mu.Lock()
		contextClosed := browserContext.closed
		contextDone := browserContext.closeDone
		contextPages := len(browserContext.pages)
		browserContext.mu.Unlock()
		if !contextClosed || contextDone == nil || contextPages != 0 {
			t.Fatalf("iteration %d: invalid Context terminal state: closed=%v done=%v pages=%d", iteration, contextClosed, contextDone != nil, contextPages)
		}
		select {
		case <-contextDone:
		default:
			t.Fatalf("iteration %d: Context close completion was not published", iteration)
		}

		browser.mu.Lock()
		browserClosed := browser.closed
		browserDone := browser.closeDone
		browserPages := len(browser.pages)
		browserContexts := len(browser.contexts)
		browser.mu.Unlock()
		if !browserClosed || browserDone == nil || browserPages != 0 || browserContexts != 0 {
			t.Fatalf("iteration %d: invalid Browser terminal state: closed=%v done=%v pages=%d contexts=%d", iteration, browserClosed, browserDone != nil, browserPages, browserContexts)
		}
		select {
		case <-browserDone:
		default:
			t.Fatalf("iteration %d: Browser close completion was not published", iteration)
		}
	}
}

// TestBrowserContextCloseSerializesConcurrentPageCreation verifies that a
// context close either observes each successfully created page or prevents
// that page from being created. No page may remain live after Close returns.
func TestBrowserContextCloseSerializesConcurrentPageCreation(t *testing.T) {
	const (
		iterations = 50
		creators   = 8
	)
	for iteration := 0; iteration < iterations; iteration++ {
		browser, err := New()
		if err != nil {
			t.Fatalf("iteration %d: New: %v", iteration, err)
		}
		browserContext, err := browser.NewContext()
		if err != nil {
			t.Fatalf("iteration %d: NewContext: %v", iteration, err)
		}

		start := make(chan struct{})
		var callers sync.WaitGroup
		var pagesMu sync.Mutex
		pages := make([]*Page, 0, creators)
		errs := make(chan error, creators)
		for i := 0; i < creators; i++ {
			callers.Add(1)
			go func() {
				defer callers.Done()
				<-start
				page, createErr := browserContext.NewPage()
				if createErr != nil {
					errs <- createErr
					return
				}
				pagesMu.Lock()
				pages = append(pages, page)
				pagesMu.Unlock()
			}()
		}

		closeDone := make(chan error, 1)
		callers.Add(1)
		go func() {
			defer callers.Done()
			<-start
			closeDone <- browserContext.Close()
		}()
		close(start)

		finished := make(chan struct{})
		go func() {
			callers.Wait()
			close(finished)
		}()
		select {
		case <-finished:
		case <-time.After(5 * time.Second):
			t.Fatalf("iteration %d: concurrent page creation and context close did not converge", iteration)
		}
		close(errs)
		for createErr := range errs {
			if createErr == nil {
				t.Fatalf("iteration %d: received nil page creation error", iteration)
			}
		}
		if closeErr := <-closeDone; closeErr != nil {
			t.Fatalf("iteration %d: BrowserContext.Close: %v", iteration, closeErr)
		}

		pagesMu.Lock()
		createdPages := append([]*Page(nil), pages...)
		pagesMu.Unlock()
		for pageIndex, page := range createdPages {
			page.navigation.mu.Lock()
			closed := page.closed
			done := page.closeDone
			page.navigation.mu.Unlock()
			if !closed || done == nil {
				t.Fatalf("iteration %d page %d: created page remained open after context close", iteration, pageIndex)
			}
			select {
			case <-done:
			default:
				t.Fatalf("iteration %d page %d: page close completion was not published", iteration, pageIndex)
			}
		}
		if got := browserContext.PageCount(); got != 0 {
			t.Fatalf("iteration %d: context retained %d pages after close", iteration, got)
		}
		if err := browser.Close(); err != nil {
			t.Fatalf("iteration %d: Browser.Close: %v", iteration, err)
		}
	}
}

// TestBrowserCloseSerializesConcurrentContextCreation verifies that a context
// created before Browser.Close is included in shutdown, while later creations
// are rejected. Every successful context must be fully closed on return.
func TestBrowserCloseSerializesConcurrentContextCreation(t *testing.T) {
	const (
		iterations = 50
		creators   = 8
	)
	for iteration := 0; iteration < iterations; iteration++ {
		browser, err := New()
		if err != nil {
			t.Fatalf("iteration %d: New: %v", iteration, err)
		}

		start := make(chan struct{})
		var callers sync.WaitGroup
		var contextsMu sync.Mutex
		contexts := make([]*BrowserContext, 0, creators)
		errs := make(chan error, creators)
		for i := 0; i < creators; i++ {
			callers.Add(1)
			go func() {
				defer callers.Done()
				<-start
				browserContext, createErr := browser.NewContext()
				if createErr != nil {
					errs <- createErr
					return
				}
				contextsMu.Lock()
				contexts = append(contexts, browserContext)
				contextsMu.Unlock()
			}()
		}

		closeDone := make(chan error, 1)
		callers.Add(1)
		go func() {
			defer callers.Done()
			<-start
			closeDone <- browser.Close()
		}()
		close(start)

		finished := make(chan struct{})
		go func() {
			callers.Wait()
			close(finished)
		}()
		select {
		case <-finished:
		case <-time.After(5 * time.Second):
			t.Fatalf("iteration %d: concurrent context creation and browser close did not converge", iteration)
		}
		close(errs)
		for createErr := range errs {
			if createErr == nil {
				t.Fatalf("iteration %d: received nil context creation error", iteration)
			}
		}
		if closeErr := <-closeDone; closeErr != nil {
			t.Fatalf("iteration %d: Browser.Close: %v", iteration, closeErr)
		}

		contextsMu.Lock()
		createdContexts := append([]*BrowserContext(nil), contexts...)
		contextsMu.Unlock()
		for contextIndex, browserContext := range createdContexts {
			browserContext.mu.Lock()
			closed := browserContext.closed
			done := browserContext.closeDone
			retainedPages := len(browserContext.pages)
			browserContext.mu.Unlock()
			if !closed || done == nil || retainedPages != 0 {
				t.Fatalf("iteration %d context %d: invalid terminal state: closed=%v done=%v pages=%d", iteration, contextIndex, closed, done != nil, retainedPages)
			}
			select {
			case <-done:
			default:
				t.Fatalf("iteration %d context %d: context close completion was not published", iteration, contextIndex)
			}
		}
	}
}

// TestBrowserCloseSerializesConcurrentDefaultPageCreation verifies the
// Browser.NewPage convenience path cannot publish a live page after shutdown.
func TestBrowserCloseSerializesConcurrentDefaultPageCreation(t *testing.T) {
	const (
		iterations = 50
		creators   = 8
	)
	for iteration := 0; iteration < iterations; iteration++ {
		browser, err := New()
		if err != nil {
			t.Fatalf("iteration %d: New: %v", iteration, err)
		}

		start := make(chan struct{})
		var callers sync.WaitGroup
		var pagesMu sync.Mutex
		pages := make([]*Page, 0, creators)
		errs := make(chan error, creators)
		for i := 0; i < creators; i++ {
			callers.Add(1)
			go func() {
				defer callers.Done()
				<-start
				page, createErr := browser.NewPage()
				if createErr != nil {
					errs <- createErr
					return
				}
				pagesMu.Lock()
				pages = append(pages, page)
				pagesMu.Unlock()
			}()
		}

		closeDone := make(chan error, 1)
		callers.Add(1)
		go func() {
			defer callers.Done()
			<-start
			closeDone <- browser.Close()
		}()
		close(start)

		finished := make(chan struct{})
		go func() {
			callers.Wait()
			close(finished)
		}()
		select {
		case <-finished:
		case <-time.After(5 * time.Second):
			t.Fatalf("iteration %d: concurrent default page creation and browser close did not converge", iteration)
		}
		close(errs)
		for createErr := range errs {
			if createErr == nil {
				t.Fatalf("iteration %d: received nil page creation error", iteration)
			}
		}
		if closeErr := <-closeDone; closeErr != nil {
			t.Fatalf("iteration %d: Browser.Close: %v", iteration, closeErr)
		}

		pagesMu.Lock()
		createdPages := append([]*Page(nil), pages...)
		pagesMu.Unlock()
		for pageIndex, page := range createdPages {
			page.navigation.mu.Lock()
			closed := page.closed
			done := page.closeDone
			page.navigation.mu.Unlock()
			if !closed || done == nil {
				t.Fatalf("iteration %d page %d: invalid terminal state: closed=%v done=%v", iteration, pageIndex, closed, done != nil)
			}
			select {
			case <-done:
			default:
				t.Fatalf("iteration %d page %d: page close completion was not published", iteration, pageIndex)
			}
		}
		browser.mu.Lock()
		retainedPages := len(browser.pages)
		retainedContexts := len(browser.contexts)
		browser.mu.Unlock()
		if retainedPages != 0 || retainedContexts != 0 {
			t.Fatalf("iteration %d: Browser retained pages=%d contexts=%d after close", iteration, retainedPages, retainedContexts)
		}
	}
}

// TestBrowserContextCloseCanBeReenteredFromPageLifecycleObserver verifies a
// Page observer can safely call Close on the owning context during teardown.
func TestBrowserContextCloseCanBeReenteredFromPageLifecycleObserver(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	browserContext, err := browser.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	page, err := browserContext.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	reentrantResult := make(chan error, 1)
	page.OnLifecycleEvent(func(event PageLifecycleEvent) {
		if event.Type == PageLifecyclePageClosing {
			reentrantResult <- browserContext.Close()
		}
	})
	closed := make(chan error, 1)
	go func() { closed <- browserContext.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("outer BrowserContext.Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("BrowserContext.Close deadlocked in a reentrant Page lifecycle callback")
	}
	select {
	case err := <-reentrantResult:
		if err != nil {
			t.Fatalf("reentrant BrowserContext.Close: %v", err)
		}
	default:
		t.Fatal("PageClosing observer did not complete its reentrant Close call")
	}
	if err := browser.Close(); err != nil {
		t.Fatalf("Browser.Close: %v", err)
	}
}

// TestBrowserCloseCanBeReenteredFromPageLifecycleObserver verifies a Page
// observer can safely call Close on the owning Browser during teardown.
func TestBrowserCloseCanBeReenteredFromPageLifecycleObserver(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	reentrantResult := make(chan error, 1)
	page.OnLifecycleEvent(func(event PageLifecycleEvent) {
		if event.Type == PageLifecyclePageClosing {
			reentrantResult <- browser.Close()
		}
	})
	closed := make(chan error, 1)
	go func() { closed <- browser.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("outer Browser.Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Browser.Close deadlocked in a reentrant Page lifecycle callback")
	}
	select {
	case err := <-reentrantResult:
		if err != nil {
			t.Fatalf("reentrant Browser.Close: %v", err)
		}
	default:
		t.Fatal("PageClosing observer did not complete its reentrant Close call")
	}
}

// TestBrowserContextCloseCanReenterBrowserClose verifies Browser.Close does
// not wait on a context close that is currently dispatching a Page callback.
func TestBrowserContextCloseCanReenterBrowserClose(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	browserContext, err := browser.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	page, err := browserContext.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	reentrantResult := make(chan error, 1)
	page.OnLifecycleEvent(func(event PageLifecycleEvent) {
		if event.Type == PageLifecyclePageClosing {
			reentrantResult <- browser.Close()
		}
	})
	closed := make(chan error, 1)
	go func() { closed <- browserContext.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("outer BrowserContext.Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("BrowserContext.Close deadlocked when its Page observer re-entered Browser.Close")
	}
	select {
	case err := <-reentrantResult:
		if err != nil {
			t.Fatalf("reentrant Browser.Close: %v", err)
		}
	default:
		t.Fatal("PageClosing observer did not complete its reentrant Browser.Close call")
	}
	browserContext.mu.Lock()
	contextDone := browserContext.closeDone
	browserContext.mu.Unlock()
	select {
	case <-contextDone:
	default:
		t.Fatal("BrowserContext close completion was not published")
	}
	if err := browser.Close(); err != nil {
		t.Fatalf("repeated Browser.Close: %v", err)
	}
}

// TestLifecycleCallbackOwnerCountersBalanceOnReturnAndPanic verifies one
// observer invocation is reflected in each owning lifecycle counter and that
// the counters are released even when a later observer panics.
func TestLifecycleCallbackOwnerCountersBalanceOnReturnAndPanic(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	browserContext, err := browser.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	page, err := browserContext.NewPage()
	if err != nil {
		t.Fatal(err)
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })
	page.OnLifecycleEvent(func(event PageLifecycleEvent) {
		if event.Type == PageLifecyclePageClosing {
			close(entered)
			<-release
		}
	})
	page.OnLifecycleEvent(func(event PageLifecycleEvent) {
		if event.Type == PageLifecyclePageClosing {
			panic("isolated lifecycle observer panic")
		}
	})

	closed := make(chan error, 1)
	go func() { closed <- browserContext.Close() }()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("BrowserContext.Close did not enter the lifecycle observer")
	}
	if got := page.lifecycle.activeCallbacks.Load(); got != 1 {
		t.Fatalf("Page active lifecycle callbacks = %d, want 1", got)
	}
	if got := browserContext.activeLifecycleCallbacks.Load(); got != 1 {
		t.Fatalf("BrowserContext active lifecycle callbacks = %d, want 1", got)
	}
	if got := browser.activeLifecycleCallbacks.Load(); got != 1 {
		t.Fatalf("Browser active lifecycle callbacks = %d, want 1", got)
	}

	releaseOnce.Do(func() { close(release) })
	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("BrowserContext.Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("BrowserContext.Close did not finish after releasing the observer")
	}
	if got := page.lifecycle.activeCallbacks.Load(); got != 0 {
		t.Fatalf("Page active lifecycle callbacks after Close = %d, want 0", got)
	}
	if got := browserContext.activeLifecycleCallbacks.Load(); got != 0 {
		t.Fatalf("BrowserContext active lifecycle callbacks after Close = %d, want 0", got)
	}
	if got := browser.activeLifecycleCallbacks.Load(); got != 0 {
		t.Fatalf("Browser active lifecycle callbacks after Close = %d, want 0", got)
	}
	if err := browser.Close(); err != nil {
		t.Fatalf("Browser.Close: %v", err)
	}
}

// TestBrowserAndContextDoneChannelsPublishShutdownCompletion verifies the
// stable Done channels are available before Close and close only after each
// owner's synchronous teardown, including lifecycle observer callbacks.
// TestBrowserAndContextDoneWaitForQueuedPageClosedDispatch verifies owner
// completion is not published while a pre-existing lifecycle dispatcher still
// has the PageClosing/PageClosed notifications queued behind an active callback.
func TestBrowserAndContextDoneWaitForQueuedPageClosedDispatch(t *testing.T) {
	for _, ownerKind := range []string{"context", "browser"} {
		t.Run(ownerKind, func(t *testing.T) {
			browser, err := New()
			if err != nil {
				t.Fatal(err)
			}
			browserContext := browser.defaultContext
			page, err := browserContext.NewPage()
			if err != nil {
				t.Fatal(err)
				}
			pageDone := page.Done()
			contextDone := browserContext.Done()
			browserDone := browser.Done()
			entered := make(chan struct{})
			release := make(chan struct{})
			var releaseOnce sync.Once
			defer releaseOnce.Do(func() { close(release) })
			page.OnLifecycleEvent(func(event PageLifecycleEvent) {
				if event.Type == PageLifecycleNavigationStarted {
					close(entered)
					<-release
				}
			})
			dispatchDone := make(chan struct{})
			go func() {
				page.emitPageLifecycleEvent(PageLifecycleEvent{
					Type: PageLifecycleNavigationStarted, NavigationID: 1,
				})
				close(dispatchDone)
			}()
			select {
			case <-entered:
			case <-time.After(2 * time.Second):
				t.Fatal("lifecycle dispatcher did not enter the blocking observer")
			}

			closeDone := make(chan error, 1)
			if ownerKind == "context" {
				go func() { closeDone <- browserContext.Close() }()
			} else {
				go func() { closeDone <- browser.Close() }()
			}
			select {
			case err := <-closeDone:
				if err != nil {
					t.Fatalf("%s.Close: %v", ownerKind, err)
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("%s.Close blocked behind a queued lifecycle callback", ownerKind)
			}
			ownerDone := contextDone
			if ownerKind == "browser" {
				ownerDone = browserDone
			}
			select {
			case <-pageDone:
				t.Fatal("Page.Done closed before queued terminal lifecycle events were dispatched")
			default:
			}
			select {
			case <-ownerDone:
				t.Fatalf("%s.Done closed before Page.Done", ownerKind)
			default:
			}
			if ownerKind == "browser" {
				select {
				case <-contextDone:
					t.Fatal("BrowserContext.Done closed before Page.Done during Browser.Close")
				default:
				}
			}

			releaseOnce.Do(func() { close(release) })
			select {
			case <-dispatchDone:
			case <-time.After(2 * time.Second):
				t.Fatal("lifecycle dispatcher did not drain queued terminal events")
			}
			select {
			case <-pageDone:
			case <-time.After(2 * time.Second):
				t.Fatal("Page.Done was not published after terminal dispatch")
			}
			ownerDone := contextDone
			if ownerKind == "browser" {
				ownerDone = browserDone
			}
			select {
			case <-ownerDone:
			case <-time.After(2 * time.Second):
				t.Fatalf("%s.Done was not published after Page.Done", ownerKind)
			}
			if ownerKind == "context" {
				if err := browser.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestBrowserAndContextDoneChannelsPublishShutdownCompletion(t *testing.T) {
	t.Run("context", func(t *testing.T) {
		browser, err := New()
		if err != nil {
			t.Fatal(err)
		}
		browserContext, err := browser.NewContext()
		if err != nil {
			t.Fatal(err)
		}
		page, err := browserContext.NewPage()
		if err != nil {
			t.Fatal(err)
		}
		done := browserContext.Done()
		if done == nil {
			t.Fatal("BrowserContext.Done returned nil before Close")
		}
		callbackObservedOpen := false
		page.OnLifecycleEvent(func(event PageLifecycleEvent) {
			if event.Type == PageLifecyclePageClosing {
				select {
				case <-done:
					t.Error("BrowserContext.Done closed before PageClosing observer returned")
				default:
					callbackObservedOpen = true
				}
			}
		})
		if err := browserContext.Close(); err != nil {
			t.Fatal(err)
		}
		if !callbackObservedOpen {
			t.Fatal("PageClosing observer did not observe the context as still closing")
		}
		if browserContext.Done() != done {
			t.Fatal("BrowserContext.Done returned a different channel after Close")
		}
		select {
		case <-done:
		default:
			t.Fatal("BrowserContext.Done was not closed after Close returned")
		}
		if err := browser.Close(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("browser", func(t *testing.T) {
		browser, err := New()
		if err != nil {
			t.Fatal(err)
		}
		page, err := browser.NewPage()
		if err != nil {
			t.Fatal(err)
		}
		defaultContext := browser.defaultContext
		contextDone := defaultContext.Done()
		done := browser.Done()
		if done == nil || contextDone == nil {
			t.Fatal("Browser.Done or default BrowserContext.Done returned nil before Close")
		}
		callbackObservedOpen := false
		page.OnLifecycleEvent(func(event PageLifecycleEvent) {
			if event.Type == PageLifecyclePageClosing {
				select {
				case <-done:
					t.Error("Browser.Done closed before PageClosing observer returned")
				default:
					callbackObservedOpen = true
				}
			}
		})
		if err := browser.Close(); err != nil {
			t.Fatal(err)
		}
		if !callbackObservedOpen {
			t.Fatal("PageClosing observer did not observe the browser as still closing")
		}
		if browser.Done() != done {
			t.Fatal("Browser.Done returned a different channel after Close")
		}
		select {
		case <-done:
		default:
			t.Fatal("Browser.Done was not closed after Close returned")
		}
		if defaultContext.Done() != contextDone {
			t.Fatal("BrowserContext.Done changed when Browser.Close claimed the context")
		}
		select {
		case <-contextDone:
		default:
			t.Fatal("default BrowserContext.Done was not closed after Browser.Close returned")
		}
	})
}

// TestConcurrentRepeatedCloseUsesDoneAsCompletionBarrier verifies repeated
// Close calls are non-blocking while the first teardown is inside a synchronous
// lifecycle callback, and Done remains open until that teardown completes.
func TestConcurrentRepeatedCloseUsesDoneAsCompletionBarrier(t *testing.T) {
	t.Run("context", func(t *testing.T) {
		browser, err := New()
		if err != nil {
			t.Fatal(err)
		}
		browserContext, err := browser.NewContext()
		if err != nil {
			t.Fatal(err)
		}
		page, err := browserContext.NewPage()
		if err != nil {
			t.Fatal(err)
		}
		done := browserContext.Done()
		entered := make(chan struct{})
		release := make(chan struct{})
		var releaseOnce sync.Once
		defer releaseOnce.Do(func() { close(release) })
		page.OnLifecycleEvent(func(event PageLifecycleEvent) {
			if event.Type == PageLifecyclePageClosing {
				close(entered)
				<-release
			}
		})
		firstClose := make(chan error, 1)
		go func() { firstClose <- browserContext.Close() }()
		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("first BrowserContext.Close did not reach PageClosing")
		}
		repeatedClose := make(chan error, 1)
		go func() { repeatedClose <- browserContext.Close() }()
		select {
		case err := <-repeatedClose:
			if err != nil {
				t.Fatalf("repeated BrowserContext.Close: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("repeated BrowserContext.Close blocked during lifecycle callback")
		}
		select {
		case <-done:
			t.Fatal("BrowserContext.Done closed before the first Close completed")
		default:
		}
		releaseOnce.Do(func() { close(release) })
		select {
		case err := <-firstClose:
			if err != nil {
				t.Fatalf("first BrowserContext.Close: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("first BrowserContext.Close did not finish after callback release")
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("BrowserContext.Done did not close after teardown")
		}
		_ = browser.Close()
	})

	t.Run("browser", func(t *testing.T) {
		browser, err := New()
		if err != nil {
			t.Fatal(err)
		}
		page, err := browser.NewPage()
		if err != nil {
			t.Fatal(err)
		}
		done := browser.Done()
		entered := make(chan struct{})
		release := make(chan struct{})
		var releaseOnce sync.Once
		defer releaseOnce.Do(func() { close(release) })
		page.OnLifecycleEvent(func(event PageLifecycleEvent) {
			if event.Type == PageLifecyclePageClosing {
				close(entered)
				<-release
			}
		})
		firstClose := make(chan error, 1)
		go func() { firstClose <- browser.Close() }()
		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("first Browser.Close did not reach PageClosing")
		}
		repeatedClose := make(chan error, 1)
		go func() { repeatedClose <- browser.Close() }()
		select {
		case err := <-repeatedClose:
			if err != nil {
				t.Fatalf("repeated Browser.Close: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("repeated Browser.Close blocked during lifecycle callback")
		}
		select {
		case <-done:
			t.Fatal("Browser.Done closed before the first Close completed")
		default:
		}
		releaseOnce.Do(func() { close(release) })
		select {
		case err := <-firstClose:
			if err != nil {
				t.Fatalf("first Browser.Close: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("first Browser.Close did not finish after callback release")
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("Browser.Done did not close after teardown")
		}
	})
}

// TestPageDonePublishesAfterLifecycleObserversFinish verifies that Page.Done
// is stable before shutdown, that repeated Close is non-blocking from inside
// and outside lifecycle callbacks, and that completion follows observer dispatch.
func TestPageDonePublishesAfterLifecycleObserversFinish(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	done := page.Done()
	if done == nil || page.Done() != done {
		t.Fatal("Page.Done did not return a stable non-nil channel before shutdown")
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })
	var reentrantCloseErr error
	page.OnLifecycleEvent(func(event PageLifecycleEvent) {
		if event.Type != PageLifecyclePageClosing {
			return
		}
		if page.Done() != done {
			t.Error("Page.Done channel identity changed during shutdown")
		}
		reentrantCloseErr = page.Close()
		close(entered)
		<-release
	})

	firstClose := make(chan error, 1)
	go func() { firstClose <- page.Close() }()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("Page.Close did not reach the PageClosing observer")
	}
	if reentrantCloseErr != nil {
		t.Fatalf("reentrant Page.Close: %v", reentrantCloseErr)
	}
	select {
	case <-done:
		t.Fatal("Page.Done closed before the PageClosing observer returned")
	default:
	}

	repeatedClose := make(chan error, 1)
	go func() { repeatedClose <- page.Close() }()
	select {
	case err := <-repeatedClose:
		if err != nil {
			t.Fatalf("concurrent repeated Page.Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent repeated Page.Close blocked during lifecycle callback")
	}
	select {
	case <-done:
		t.Fatal("Page.Done closed while the first Close still owned teardown")
	default:
	}

	releaseOnce.Do(func() { close(release) })
	select {
	case err := <-firstClose:
		if err != nil {
			t.Fatalf("first Page.Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first Page.Close did not finish after observer release")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Page.Done did not close after lifecycle dispatch completed")
	}
	if page.Done() != done {
		t.Fatal("Page.Done channel identity changed after shutdown")
	}
	if err := browser.Close(); err != nil {
		t.Fatalf("Browser.Close: %v", err)
	}
}

// TestPageDoneWaitsForQueuedPageClosedDispatch verifies that Page.Close cannot
// publish completion while a different lifecycle dispatch still owns the queue.
func TestPageDoneWaitsForQueuedPageClosedDispatch(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	done := page.Done()
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(release) })
	closedEvent := make(chan struct{})
	var startedOnce sync.Once
	page.OnLifecycleEvent(func(event PageLifecycleEvent) {
		switch event.Type {
		case PageLifecycleNavigationStarted:
			startedOnce.Do(func() {
				close(started)
				<-release
			})
		case PageLifecyclePageClosed:
			close(closedEvent)
		}
	})

	dispatchReturned := make(chan struct{})
	go func() {
		page.emitPageLifecycleEvent(PageLifecycleEvent{
			Type:         PageLifecycleNavigationStarted,
			NavigationID: 1,
			URL:          "https://example.test/",
		})
		close(dispatchReturned)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("navigation lifecycle observer did not start")
	}

	closeReturned := make(chan error, 1)
	go func() { closeReturned <- page.Close() }()
	select {
	case err := <-closeReturned:
		if err != nil {
			t.Fatalf("Page.Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Page.Close blocked behind an unrelated active lifecycle observer")
	}
	select {
	case <-done:
		t.Fatal("Page.Done closed before the queued PageClosed event was dispatched")
	case <-closedEvent:
		t.Fatal("PageClosed observer ran before the active dispatch was released")
	default:
	}

	releaseOnce.Do(func() { close(release) })
	select {
	case <-dispatchReturned:
	case <-time.After(2 * time.Second):
		t.Fatal("active lifecycle dispatcher did not drain")
	}
	select {
	case <-closedEvent:
	case <-time.After(2 * time.Second):
		t.Fatal("queued PageClosed observer was not delivered")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Page.Done did not close after queued PageClosed dispatch")
	}
	if err := browser.Close(); err != nil {
		t.Fatalf("Browser.Close: %v", err)
	}
}

// TestPageLifecycleObserverContextCancellationUnregisters verifies that a
// context-bound observer receives events while active and is removed after
// cancellation, without requiring callers to manage a watcher goroutine.
func TestPageLifecycleObserverContextCancellationUnregisters(t *testing.T) {
	page := &Page{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	calls := 0
	unregister := page.OnLifecycleEventContext(ctx, func(PageLifecycleEvent) {
		calls++
	})
	page.emitPageLifecycleEvent(PageLifecycleEvent{
		Type:         PageLifecycleNavigationStarted,
		NavigationID: 1,
		URL:          "https://example.test/",
	})
	if calls != 1 {
		t.Fatalf("observer calls before cancellation = %d, want 1", calls)
	}

	cancel()
	deadline := time.Now().Add(time.Second)
	for {
		page.lifecycle.mu.RLock()
		remaining := len(page.lifecycle.observers)
		page.lifecycle.mu.RUnlock()
		if remaining == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("context cancellation did not unregister lifecycle observer")
		}
		time.Sleep(time.Millisecond)
	}
	unregister()
	unregister()

	page.emitPageLifecycleEvent(PageLifecycleEvent{
		Type:         PageLifecycleDOMContentLoaded,
		NavigationID: 1,
		URL:          "https://example.test/",
	})
	if calls != 1 {
		t.Fatalf("observer calls after cancellation = %d, want 1", calls)
	}

	alreadyCanceled, cancelImmediately := context.WithCancel(context.Background())
	cancelImmediately()
	noop := page.OnLifecycleEventContext(alreadyCanceled, func(PageLifecycleEvent) {
		t.Fatal("observer registered with an already-canceled context")
	})
	noop()
	page.emitPageLifecycleEvent(PageLifecycleEvent{
		Type:         PageLifecycleLoadCompleted,
		NavigationID: 1,
		URL:          "https://example.test/",
	})
}

// TestPageLifecycleObserverRegistrationAfterClosedIsIgnored verifies that
// terminal Pages do not retain observers that can never receive another event.
func TestPageLifecycleObserverRegistrationAfterClosedIsIgnored(t *testing.T) {
	page := &Page{}
	page.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecyclePageClosed})

	calls := 0
	unregister := page.OnLifecycleEvent(func(PageLifecycleEvent) {
		calls++
	})
	unregister()
	unregister()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	contextUnregister := page.OnLifecycleEventContext(ctx, func(PageLifecycleEvent) {
		calls++
	})
	contextUnregister()

	page.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleNavigationStarted, NavigationID: 1})
	page.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecyclePageClosing})
	page.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecyclePageClosed})

	page.lifecycle.mu.RLock()
	observerCount := len(page.lifecycle.observers)
	page.lifecycle.mu.RUnlock()
	if observerCount != 0 {
		t.Fatalf("closed Page retained %d lifecycle observers, want 0", observerCount)
	}
	if calls != 0 {
		t.Fatalf("post-close lifecycle observer calls = %d, want 0", calls)
	}
}

// TestPageLifecycleObserverUnregisterSuppressesQueuedCallbacks verifies that
// unregistering an observer suppresses callbacks already captured by a dispatch
// snapshot when their invocation has not started yet.
func TestPageLifecycleObserverUnregisterSuppressesQueuedCallbacks(t *testing.T) {
	page := &Page{}
	calls := 0
	var unregisterSecond func()
	page.OnLifecycleEvent(func(event PageLifecycleEvent) {
		if event.Type == PageLifecycleNavigationStarted {
			unregisterSecond()
		}
	})
	unregisterSecond = page.OnLifecycleEvent(func(PageLifecycleEvent) {
		calls++
	})

	page.emitPageLifecycleEvent(PageLifecycleEvent{
		Type:         PageLifecycleNavigationStarted,
		NavigationID: 1,
	})
	page.emitPageLifecycleEvent(PageLifecycleEvent{
		Type:         PageLifecycleDOMContentLoaded,
		NavigationID: 1,
	})

	if calls != 0 {
		t.Fatalf("unregistered observer callbacks = %d, want 0", calls)
	}
	page.lifecycle.mu.RLock()
	observerCount := len(page.lifecycle.observers)
	page.lifecycle.mu.RUnlock()
	if observerCount != 1 {
		t.Fatalf("remaining lifecycle observers = %d, want 1", observerCount)
	}
}

// TestPageWaitForLifecycleEventHandlesDeliveryCancellationAndClose verifies
// matching event delivery, context cancellation, and terminal Page closure.
func TestPageWaitForLifecycleEventHandlesDeliveryCancellationAndClose(t *testing.T) {
	waitForObserver := func(page *Page) {
		t.Helper()
		deadline := time.Now().Add(time.Second)
		for time.Now().Before(deadline) {
			page.lifecycle.mu.RLock()
			count := len(page.lifecycle.observers)
			page.lifecycle.mu.RUnlock()
			if count != 0 {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("lifecycle wait did not register an observer")
	}

	t.Run("matching event", func(t *testing.T) {
		page := &Page{}
		type outcome struct {
			event PageLifecycleEvent
			err   error
		}
		done := make(chan outcome, 1)
		go func() {
			event, err := page.WaitForLifecycleEvent(context.Background(), PageLifecycleDOMContentLoaded)
			done <- outcome{event: event, err: err}
		}()
		waitForObserver(page)
		page.emitPageLifecycleEvent(PageLifecycleEvent{
			Type:         PageLifecycleNavigationStarted,
			NavigationID: 7,
		})
		page.emitPageLifecycleEvent(PageLifecycleEvent{
			Type:         PageLifecycleDOMContentLoaded,
			NavigationID: 7,
			URL:          "https://example.test/wait",
		})
		select {
		case got := <-done:
			if got.err != nil {
				t.Fatalf("WaitForLifecycleEvent error = %v", got.err)
			}
			if got.event.Type != PageLifecycleDOMContentLoaded || got.event.NavigationID != 7 {
				t.Fatalf("WaitForLifecycleEvent event = %+v", got.event)
			}
		case <-time.After(time.Second):
			t.Fatal("WaitForLifecycleEvent did not return after matching event")
		}
		page.lifecycle.mu.RLock()
		remaining := len(page.lifecycle.observers)
		page.lifecycle.mu.RUnlock()
		if remaining != 0 {
			t.Fatalf("observers after successful wait = %d, want 0", remaining)
		}
	})

	t.Run("context cancellation", func(t *testing.T) {
		page := &Page{}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			_, err := page.WaitForLifecycleEvent(ctx, PageLifecycleLoadCompleted)
			done <- err
		}()
		waitForObserver(page)
		cancel()
		select {
		case err := <-done:
			if err != context.Canceled {
				t.Fatalf("WaitForLifecycleEvent error = %v, want context.Canceled", err)
			}
		case <-time.After(time.Second):
			t.Fatal("WaitForLifecycleEvent did not return after context cancellation")
		}
	})

	t.Run("PageClosed", func(t *testing.T) {
		page := &Page{}
		done := make(chan error, 1)
		go func() {
			_, err := page.WaitForLifecycleEvent(context.Background(), PageLifecycleLoadCompleted)
			done <- err
		}()
		waitForObserver(page)
		page.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecyclePageClosed})
		select {
		case err := <-done:
			if err != ErrPageLifecycleClosed {
				t.Fatalf("WaitForLifecycleEvent error = %v, want ErrPageLifecycleClosed", err)
			}
		case <-time.After(time.Second):
			t.Fatal("WaitForLifecycleEvent did not return after PageClosed")
		}
	})

	t.Run("first matching event wins", func(t *testing.T) {
		page := &Page{}
		type outcome struct {
			event PageLifecycleEvent
			err   error
		}
		done := make(chan outcome, 1)
		go func() {
			event, err := page.WaitForLifecycleEvent(context.Background(), PageLifecycleNavigationStarted)
			done <- outcome{event: event, err: err}
		}()
		waitForObserver(page)
		page.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleNavigationStarted, NavigationID: 10})
		page.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecycleNavigationStarted, NavigationID: 11})
		select {
		case got := <-done:
			if got.err != nil {
				t.Fatalf("WaitForLifecycleEvent error = %v", got.err)
			}
			if got.event.NavigationID != 10 {
				t.Fatalf("WaitForLifecycleEvent returned navigation %d, want first navigation 10", got.event.NavigationID)
			}
		case <-time.After(time.Second):
			t.Fatal("WaitForLifecycleEvent did not return after the first matching event")
		}
	})
}

func TestPageWaitForLifecycleEventRejectsInvalidInputs(t *testing.T) {
	var nilPage *Page
	if _, err := nilPage.WaitForLifecycleEvent(context.Background(), PageLifecycleLoadCompleted); !errors.Is(err, ErrPageLifecycleClosed) {
		t.Fatalf("nil Page error = %v, want ErrPageLifecycleClosed", err)
	}

	page := &Page{}
	if _, err := page.WaitForLifecycleEvent(nil, PageLifecycleLoadCompleted); !errors.Is(err, ErrNilPageLifecycleContext) {
		t.Fatalf("nil context error = %v, want ErrNilPageLifecycleContext", err)
	}
	if _, err := page.WaitForLifecycleEvent(context.Background(), PageLifecycleEventType("not-a-lifecycle-event")); !errors.Is(err, ErrInvalidPageLifecycleEvent) {
		t.Fatalf("invalid event error = %v, want ErrInvalidPageLifecycleEvent", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := page.WaitForLifecycleEvent(ctx, PageLifecycleLoadCompleted); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context error = %v, want context.Canceled", err)
	}
	page.lifecycle.mu.RLock()
	observers := len(page.lifecycle.observers)
	page.lifecycle.mu.RUnlock()
	if observers != 0 {
		t.Fatalf("observers after rejected inputs = %d, want 0", observers)
	}
}

// TestPageWaitForLifecycleEventRejectsNavigationWaitAfterClosing verifies
// shutdown atomically prevents impossible navigation waits while still
// allowing callers to subscribe to the pending PageClosing notification.
func TestPageWaitForLifecycleEventRejectsNavigationWaitAfterClosing(t *testing.T) {
	page := &Page{}
	page.beginPageLifecycleClosing()

	page.lifecycle.mu.RLock()
	observersBefore := len(page.lifecycle.observers)
	page.lifecycle.mu.RUnlock()
	if _, err := page.WaitForLifecycleEvent(context.Background(), PageLifecycleNavigationStarted); !errors.Is(err, ErrPageLifecycleClosing) {
		t.Fatalf("navigation wait after closing error = %v, want ErrPageLifecycleClosing", err)
	}
	page.lifecycle.mu.RLock()
	observersAfter := len(page.lifecycle.observers)
	page.lifecycle.mu.RUnlock()
	if observersAfter != observersBefore {
		t.Fatalf("navigation wait retained observer during shutdown: before=%d after=%d", observersBefore, observersAfter)
	}

	waitResult := make(chan error, 1)
	go func() {
		_, err := page.WaitForLifecycleEvent(context.Background(), PageLifecyclePageClosing)
		waitResult <- err
	}()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		page.lifecycle.mu.RLock()
		count := len(page.lifecycle.observers)
		page.lifecycle.mu.RUnlock()
		if count != 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	page.lifecycle.mu.RLock()
	observerCount := len(page.lifecycle.observers)
	page.lifecycle.mu.RUnlock()
	if observerCount == 0 {
		t.Fatal("PageClosing wait did not register an observer")
	}
	page.emitPageLifecycleEvent(PageLifecycleEvent{Type: PageLifecyclePageClosing})
	select {
	case err := <-waitResult:
		if err != nil {
			t.Fatalf("PageClosing wait error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("PageClosing wait did not receive the pending shutdown event")
	}
}

// TestPageContextIsCanceledWhenPageCloses verifies caller-owned background work
// can share the Page lifetime without depending on a navigation being active.
// TestPageTaskContextIsCanceledWhenPageCloses verifies navigation and frame
// work can combine caller cancellation with the owning Page lifetime.
func TestPageTaskContextIsCanceledWhenPageCloses(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	taskCtx, cancelTask := page.newTaskContext(context.Background())
	defer cancelTask()
	if err := taskCtx.Err(); err != nil {
		t.Fatalf("Page task context canceled before Close: %v", err)
	}
	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close: %v", err)
	}
	select {
	case <-taskCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("Page.Close did not cancel the Page-owned task context")
	}
	if !errors.Is(taskCtx.Err(), context.Canceled) {
		t.Fatalf("Page task context error = %v, want context.Canceled", taskCtx.Err())
	}
	if err := browser.Close(); err != nil {
		t.Fatalf("Browser.Close: %v", err)
	}
}

func TestPageContextIsCanceledWhenPageCloses(t *testing.T) {
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	pageCtx := page.Context()
	if pageCtx == nil {
		t.Fatal("Page.Context returned nil")
	}
	if page.Context() != pageCtx {
		t.Fatal("Page.Context returned a different context on repeated calls")
	}
	if err := pageCtx.Err(); err != nil {
		t.Fatalf("Page context canceled before Close: %v", err)
	}

	if err := page.Close(); err != nil {
		t.Fatalf("Page.Close: %v", err)
	}
	if err := pageCtx.Err(); !errors.Is(err, context.Canceled) {
		t.Fatalf("Page context error after Close = %v, want context.Canceled", err)
	}
	if err := browser.Close(); err != nil {
		t.Fatalf("Browser.Close: %v", err)
	}
}
