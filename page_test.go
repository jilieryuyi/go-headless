}

func TestIframeContentWindowTracksJavaScriptRemoveAndReinsert(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><iframe id="child"></iframe></body></html>`))
	}))
	defer server.Close()
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	if err := page.Navigate(context.Background(), server.URL); err != nil { t.Fatal(err) }

	value, err := page.Eval(context.Background(), `(() => {
		globalThis.savedFrameElement = document.getElementById("child");
		globalThis.savedFrameWindow = savedFrameElement.contentWindow;
		return JSON.stringify([savedFrameWindow.closed, savedFrameWindow.url]);
	})()`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != `[false,"about:blank"]` {
		t.Fatalf("initial iframe proxy = %s, want [false,about:blank]", got)
	}

	originalFrames := page.MainFrame().Children()
	if len(originalFrames) != 1 {
		t.Fatalf("initial Frame tree has %d children, want one", len(originalFrames))
	}
	retiredFrame := originalFrames[0]
	retiredProxy := retiredFrame.WindowProxy()
	if retiredProxy == nil || retiredProxy.Closed() {
		t.Fatal("initial child Frame has no live Go WindowProxy")
	}
	value, err = page.Eval(context.Background(), `(() => {
		document.body.removeChild(savedFrameElement);
		return JSON.stringify([savedFrameWindow.closed, document.getElementById("child") === null]);
	})()`)
	if err != nil { t.Fatal(err) }
	if got := fmt.Sprint(value); got != `[true,true]` {
		t.Fatalf("removed iframe proxy state = %s, want [true,true]", got)
	}
	if children := page.MainFrame().Children(); len(children) != 0 {
		t.Fatalf("Frame tree after iframe removal has %d children, want 0", len(children))
	}
	if !retiredFrame.IsDetached() || retiredFrame.Parent() != nil || retiredFrame.Element() == nil {
		t.Fatal("removed iframe Frame did not retain its owner element while clearing attachment")
	}
	if !retiredProxy.Closed() || retiredFrame.WindowProxy() != nil {
		t.Fatal("removed iframe retained or recreated its retired Go WindowProxy")
	}
	if _, err := page.Eval(context.Background(), `document.body.appendChild(savedFrameElement); true`); err != nil {
		t.Fatalf("reinsert saved iframe element: %v", err)
	}
	reinserted := page.MainFrame().Children()
	if len(reinserted) != 1 {
		t.Fatalf("Frame tree after iframe reinsertion has %d children, want one", len(reinserted))
	}
	if reinserted[0] == retiredFrame || reinserted[0].IsDetached() || reinserted[0].Parent() != page.MainFrame() {
		t.Fatal("reinserted iframe reused its retired Frame handle or remained detached")
	}
	if reinserted[0].Element() == nil {
		t.Fatal("reinserted iframe Frame lost its owner element")
	}
	if reinserted[0].Element() != retiredFrame.Element() {
		t.Fatal("reinserted iframe Frame did not retain the original canonical owner Element wrapper")
	}
	reinsertedProxy := reinserted[0].WindowProxy()
	if reinsertedProxy == nil || reinsertedProxy == retiredProxy || reinsertedProxy.Closed() {
		t.Fatal("reinserted iframe did not receive a fresh live Go WindowProxy")
	}
	if _, err := page.Eval(context.Background(), `document.body.removeChild(savedFrameElement); true`); err != nil {
		t.Fatalf("remove reinserted iframe element: %v", err)
	}
	previousFrame := reinserted[0]
	if !previousFrame.IsDetached() || !reinsertedProxy.Closed() || previousFrame.WindowProxy() != nil {
		t.Fatal("removed iframe Frame retained its Go WindowProxy before repeated reinsertion")
	}
	previousProxy := reinsertedProxy
	seenProxies := []interface{}{retiredProxy, reinsertedProxy}

	for generation := 0; generation < 3; generation++ {
		if _, err := page.Eval(context.Background(), `document.body.appendChild(savedFrameElement); true`); err != nil {
			t.Fatalf("reinsert iframe element for generation %d: %v", generation+1, err)
		}
		value, err = page.Eval(context.Background(), `(() => {
			const previous = savedFrameWindow;
			const next = savedFrameElement.contentWindow;
			savedFrameWindow = next;
			return JSON.stringify([
				next !== previous,
				next.closed === false,
				next.url === "about:blank",
				previous.closed === true
			]);
		})()`)
		if err != nil {
			t.Fatalf("inspect iframe WindowProxy generation %d: %v", generation+1, err)
		}
		if got := fmt.Sprint(value); got != `[true,true,true,true]` {
			t.Fatalf("iframe WindowProxy generation %d = %s, want four true values", generation+1, got)
		}

		children := page.MainFrame().Children()
		if len(children) != 1 {
			t.Fatalf("Frame tree in generation %d has %d children, want one", generation+1, len(children))
		}
		currentFrame := children[0]
		if currentFrame == previousFrame || currentFrame.IsDetached() || currentFrame.Parent() != page.MainFrame() {
			t.Fatalf("Frame generation %d reused or detached the previous Frame handle", generation+1)
		}
		currentFrameProxy := currentFrame.WindowProxy()
		if currentFrameProxy == nil || currentFrameProxy == previousProxy || currentFrameProxy.Closed() {
			t.Fatalf("Frame generation %d did not receive a fresh live Go WindowProxy", generation+1)
		}
		for priorGeneration, priorProxy := range seenProxies {
			if currentFrameProxy == priorProxy {
				t.Fatalf("Frame generation %d reused Go WindowProxy from prior generation %d", generation+1, priorGeneration)
			}
		}
		if currentFrame.Element() != retiredFrame.Element() {
			t.Fatalf("Frame generation %d did not retain the original canonical owner Element wrapper", generation+1)
		}

		if _, err := page.Eval(context.Background(), `document.body.removeChild(savedFrameElement); true`); err != nil {
			t.Fatalf("remove iframe element after generation %d: %v", generation+1, err)
		}
		value, err = page.Eval(context.Background(), `savedFrameWindow.closed`)
		if err != nil {
			t.Fatalf("inspect closed WindowProxy generation %d: %v", generation+1, err)
		}
		if got := fmt.Sprint(value); got != "true" {
			t.Fatalf("WindowProxy generation %d closed = %s, want true", generation+1, got)
		}
		if !currentFrame.IsDetached() || currentFrame.Parent() != nil {
			t.Fatalf("Frame generation %d remained attached after owner removal", generation+1)
		}
		if currentFrame.WindowProxy() != nil || !currentFrameProxy.Closed() {
			t.Fatalf("Frame generation %d retained or recreated its Go WindowProxy after removal", generation+1)
		}
		if children := page.MainFrame().Children(); len(children) != 0 {
			t.Fatalf("Frame tree after generation %d removal has %d children, want 0", generation+1, len(children))
		}
		previousFrame = currentFrame
		previousProxy = currentFrameProxy
		seenProxies = append(seenProxies, currentFrameProxy)
	}
}


func TestRemovingAncestorIframeRetiresDescendantWindowProxyGenerations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/main":
			_, _ = io.WriteString(w, `<html><body><iframe id="outer"></iframe></body></html>`)
		case "/child":
			_, _ = io.WriteString(w, `<html><body><iframe id="middle"></iframe></body></html>`)
		case "/grandchild":
			_, _ = io.WriteString(w, `<html><body><iframe id="inner"></iframe></body></html>`)
		case "/great-grandchild":
			_, _ = io.WriteString(w, `<html><body>deepest frame</body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Navigate(context.Background(), server.URL+"/main"); err != nil {
		t.Fatalf("main navigation: %v", err)
	}
	children := page.MainFrame().Children()
	if len(children) != 1 {
		t.Fatalf("main Frame children = %d, want one", len(children))
	}
	child := children[0]
	if err := child.Navigate(context.Background(), server.URL+"/child"); err != nil {
		t.Fatalf("child navigation: %v", err)
	}
	grandchildren := child.Children()
	if len(grandchildren) != 1 {
		t.Fatalf("child Frame children = %d, want one", len(grandchildren))
	}
	grandchild := grandchildren[0]
	if err := grandchild.Navigate(context.Background(), server.URL+"/grandchild"); err != nil {
		t.Fatalf("grandchild navigation: %v", err)
	}
	greatGrandchildren := grandchild.Children()
	if len(greatGrandchildren) != 1 {
		t.Fatalf("grandchild Frame children = %d, want one", len(greatGrandchildren))
	}
	greatGrandchild := greatGrandchildren[0]
	if err := greatGrandchild.Navigate(context.Background(), server.URL+"/great-grandchild"); err != nil {
		t.Fatalf("great-grandchild navigation: %v", err)
	}

	frames := []*Frame{child, grandchild, greatGrandchild}
	proxies := make([]*WindowProxy, len(frames))
	documents := make([]*Document, len(frames))
	for i, frame := range frames {
		proxies[i] = frame.WindowProxy()
		documents[i] = frame.Document()
		if proxies[i] == nil || proxies[i].Closed() {
			t.Fatalf("Frame depth %d has no live WindowProxy before ancestor removal", i+1)
		}
		if documents[i] == nil {
			t.Fatalf("Frame depth %d has no committed Document before ancestor removal", i+1)
		}
	}

	body := page.Document().QuerySelector("body")
	if body == nil {
		t.Fatal("main Document has no body")
	}
	if err := body.RemoveChild(child.Element()); err != nil {
		t.Fatalf("remove outer iframe owner: %v", err)
	}
	if children := page.MainFrame().Children(); len(children) != 0 {
		t.Fatalf("main Frame children after ancestor removal = %d, want zero", len(children))
	}
	for i, frame := range frames {
		if !frame.IsDetached() || frame.Parent() != nil {
			t.Errorf("Frame depth %d remained attached after ancestor iframe removal", i+1)
		}
		if frame.WindowProxy() != nil {
			t.Errorf("detached Frame depth %d still exposes a Go WindowProxy", i+1)
		}
		if !proxies[i].Closed() {
			t.Errorf("retained Go WindowProxy at Frame depth %d remained open after ancestor removal", i+1)
		}
		if frame.Document() != documents[i] {
			t.Errorf("detaching ancestor changed the committed Document snapshot at Frame depth %d", i+1)
		}
	}
}

func TestIframeMoveWithinDocumentPreservesFrameGeneration(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="left"><iframe id="moving"></iframe></div><div id="right"></div></body></html>`)
	}))
	defer server.Close()
	browser, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)