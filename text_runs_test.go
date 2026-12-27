package goheadless

import (
	"strings"
	"testing"
)

func TestDocumentTextRunsPreserveTextAndComputedInheritedStyle(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
<html><head><style>
body { font-family: sans-serif; font-size: 18px; color: navy; white-space: pre-wrap; }
strong { font-weight: 700; }
.hidden { display: none; }
.invisible { visibility: hidden; }
.force-visible { visibility: visible; }
</style></head><body> first <strong>second</strong><span class="hidden">hidden</span><script>not rendered</script><style>.x { color:red }</style><span class="invisible">not shown <b class="force-visible">shown again</b></span> last
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	runs := doc.TextRuns()
	if len(runs) != 4 {
		t.Fatalf("text runs = %#v, want four visible DOM text nodes", runs)
	}
	if runs[0].Text != " first " || runs[1].Text != "second" || runs[2].Text != "shown again" || runs[3].Text != " last\n" {
		t.Fatalf("text runs did not preserve DOM text verbatim: %#v", runs)
	}
	for _, run := range runs {
		if run.Style.FontFamily != "sans-serif" || run.Style.FontSize != "18px" || run.Style.Color != "navy" || run.Style.WhiteSpace != "pre-wrap" {
			t.Fatalf("inherited text style missing from run %#v", run)
		}
	}
	if runs[1].Style.FontWeight != "700" {
		t.Fatalf("strong font weight = %q, want 700", runs[1].Style.FontWeight)
	}
	if runs[2].Style.Visibility != "visible" {
		t.Fatalf("visibility override = %q, want visible", runs[2].Style.Visibility)
	}
	seenNodeIDs := make(map[int]bool, len(runs))
	for _, run := range runs {
		if run.SourceNodeID <= 0 || seenNodeIDs[run.SourceNodeID] {
			t.Fatalf("source node identity is missing or duplicated: %#v", runs)
		}
		seenNodeIDs[run.SourceNodeID] = true
	}
}

func TestDocumentTextRunsEmptyForInvalidDocument(t *testing.T) {
	var doc *Document
	if got := doc.TextRuns(); got != nil {
		t.Fatalf("TextRuns on nil document = %#v, want nil", got)
	}
}

func TestDocumentTextRunsIncludesVisibleBRAsHardBreak(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
<html><head><style>.hidden { display: none; }</style></head>
<body>before<br>middle<br class="hidden">after</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	runs := doc.TextRuns()
	if len(runs) != 4 {
		t.Fatalf("text runs = %#v, want text, br, text, text", runs)
	}
	if runs[0].Text != "before" || !runs[1].HardBreak || runs[1].Text != "" ||
		runs[2].Text != "middle" || runs[3].Text != "after" {
		t.Fatalf("unexpected text/break sequence: %#v", runs)
	}
}


func TestDocumentTextRunsOmitsWhitespaceOutsideBody(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<!doctype html>\n<html>\n<head></head>\n<body>content<br>next</body>\n</html>"))
	if err != nil { t.Fatal(err) }
	runs := doc.TextRuns()
	if len(runs) != 3 || runs[0].Text != "content" || !runs[1].HardBreak || runs[2].Text != "next" {
		t.Fatalf("TextRuns included non-rendered html-level whitespace: %#v", runs)
	}
}


func TestDocumentTextRunsOnlyTraversesBodyContent(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<!doctype html>\n<html>\n<head></head>\n<body>body text</body>\n</html>"))
	if err != nil { t.Fatal(err) }
	runs := doc.TextRuns()
	if len(runs) != 1 || runs[0].Text != "body text" {
		t.Fatalf("TextRuns = %#v, want only body text", runs)
	}
}


func TestDocumentTextRunsExposeSourceNodeIdentityAndTrimOffset(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body>\nhello\n</body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	runs := doc.TextRuns()
	if len(runs) != 1 || runs[0].Text != "hello" {
		t.Fatalf("text runs = %#v, want trimmed hello text", runs)
	}
	if runs[0].SourceNodeID <= 0 || runs[0].SourceStartByte != 1 {
		t.Fatalf("source identity/offset = %d/%d, want positive node ID and byte offset 1",
			runs[0].SourceNodeID, runs[0].SourceStartByte)
	}
}
