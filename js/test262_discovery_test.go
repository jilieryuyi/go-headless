package headlessjs

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDiscoverTest262CasesDeterministicAndExcludesHarness(t *testing.T) {
	files := fstest.MapFS{
		"test/z-last.js": {Data: []byte("/*---\n---*/\ntrue;")},
		"test/a/nested.js": {Data: []byte("/*---\nfeatures: [Promise]\n---*/\ntrue;")},
		"test/harness/assert.js": {Data: []byte("throw new Error('not a test');")},
		"test/README.md": {Data: []byte("not JavaScript")},
	}
	got, err := discoverTest262Cases(files, "test", test262ScheduleOptions{Capabilities: test262Capabilities{Features: map[string]bool{"Promise": true}}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a/nested.js", "z-last.js"}
	ids := make([]string, len(got))
	for i := range got {
		ids[i] = got[i].ID
	}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("case IDs = %v, want %v", ids, want)
	}
	if got[0].Status != test262Ready || got[1].Status != test262Ready {
		t.Fatalf("discovery should only schedule supported cases: %#v", got)
	}
}

func TestDiscoverTest262CasesPreservesUnsupportedClassification(t *testing.T) {
	files := fstest.MapFS{"test/temporal.js": {Data: []byte("/*---\nfeatures: [Temporal]\n---*/\ntrue;")}}
	got, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Status != test262Unsupported {
		t.Fatalf("unexpected discovery result: %#v", got)
	}
}

func TestDiscoverTest262CasesRejectsMalformedFrontmatter(t *testing.T) {
	files := fstest.MapFS{"test/bad.js": {Data: []byte("/*---\nfeatures: [broken\n---*/\ntrue;")}}
	_, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "bad.js") {
		t.Fatalf("expected contextual metadata error, got %v", err)
	}
}

func TestDiscoverTest262CasesValidatesRoot(t *testing.T) {
	files := fstest.MapFS{"test/file.js": {Data: []byte("true;")}}
	for _, root := range []string{"", "../test", "./test", "test/../test", "test//nested", "/test", "test/file.js", "missing"} {
		if _, err := discoverTest262Cases(files, root, test262ScheduleOptions{}); err == nil {
			t.Errorf("expected invalid root %q to fail", root)
		}
	}
	// io/fs paths always use slash separators on every platform. A Windows
	// backslash is an ordinary filename character, not a path separator.
	if _, err := discoverTest262Cases(files, `test\\nested`, test262ScheduleOptions{}); err == nil ||
		!strings.Contains(err.Error(), "stat Test262 test root") {
		t.Errorf("backslash-containing root must be treated as one fs path component, got %v", err)
	}
}


func TestDiscoverTest262CasesRootDotReturnsRelativeIDs(t *testing.T) {
	files := fstest.MapFS{
		"z.js":                 {Data: []byte("/*---\n---*/\ntrue;")},
		"nested/a.js":          {Data: []byte("/*---\n---*/\ntrue;")},
		"harness/assert.js":    {Data: []byte("throw new Error('harness is not a test');")},
		"README.md":            {Data: []byte("not JavaScript")},
	}
	got, err := discoverTest262Cases(files, ".", test262ScheduleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"nested/a.js", "z.js"}
	ids := make([]string, len(got))
	for i := range got {
		ids[i] = got[i].ID
	}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("root-dot discovery IDs = %v, want relative sorted IDs %v", ids, want)
	}
}


func TestDiscoverTest262CasesRejectsSymlinkedJavaScript(t *testing.T) {
	files := fstest.MapFS{
		"test/linked.js": {Mode: fs.ModeSymlink, Data: []byte("../outside.js")},
	}
	_, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "must not be a symlink") {
		t.Fatalf("expected symlinked Test262 input to be rejected, got %v", err)
	}
}

func TestDiscoverTest262CasesRejectsSymlinkedRoot(t *testing.T) {
	files := fstest.MapFS{
		"test":           {Mode: fs.ModeSymlink, Data: []byte("actual")},
		"actual/case.js": {Data: []byte("/*---\n---*/\ntrue;")},
	}
	_, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "contains symlink component") {
		t.Fatalf("expected symlinked Test262 root to be rejected, got %v", err)
	}
}

func TestDiscoverTest262CasesRejectsSymlinkedRootAncestor(t *testing.T) {
	files := fstest.MapFS{
		"alias":              {Mode: fs.ModeSymlink, Data: []byte("actual")},
		"actual/test/case.js": {Data: []byte("/*---\n---*/\ntrue;")},
	}
	_, err := discoverTest262Cases(files, "alias/test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "contains symlink component") {
		t.Fatalf("expected symlinked Test262 root ancestor to be rejected, got %v", err)
	}
}

func TestDiscoverTest262CasesRejectsSymlinkedDirectory(t *testing.T) {
	files := fstest.MapFS{
		"test/linked-dir":   {Mode: fs.ModeSymlink, Data: []byte("../outside")},
		"outside/escape.js": {Data: []byte("/*---\n---*/\ntrue;")},
	}
	_, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "must not be a symlink") {
		t.Fatalf("expected symlinked Test262 directory to be rejected, got %v", err)
	}
}

func TestDiscoverTest262CasesNestedRootReturnsRelativeIDs(t *testing.T) {
	files := fstest.MapFS{
		"vendor/test262/test/z.js":              {Data: []byte("/*---\n---*/\ntrue;")},
		"vendor/test262/test/a/nested.js":       {Data: []byte("/*---\n---*/\ntrue;")},
		"vendor/test262/test/harness/assert.js": {Data: []byte("throw new Error('harness is not a test');")},
	}
	got, err := discoverTest262Cases(files, "vendor/test262/test", test262ScheduleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a/nested.js", "z.js"}
	ids := make([]string, len(got))
	for i := range got {
		ids[i] = got[i].ID
	}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("nested-root discovery IDs = %v, want relative sorted IDs %v", ids, want)
	}
}

func TestDiscoverTest262CasesDoesNotReturnPartialResultsOnMalformedCase(t *testing.T) {
	files := fstest.MapFS{
		"test/a-valid.js": {Data: []byte("/*---\n---*/\ntrue;")},
		"test/z-invalid.js": {Data: []byte("/*---\nfeatures: [broken\n---*/\ntrue;")},
	}
	got, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "z-invalid.js") {
		t.Fatalf("expected contextual error for malformed later case, got %v", err)
	}
	if got != nil {
		t.Fatalf("discovery must not return a partial case list after an error: %#v", got)
	}
}

type test262DiscoveryReadErrorFS struct {
	fstest.MapFS
	failPath string
}

func (f test262DiscoveryReadErrorFS) Open(name string) (fs.File, error) {
	if name == f.failPath {
		return nil, errors.New("injected read failure")
	}
	return f.MapFS.Open(name)
}

// MapFS also implements fs.ReadFileFS; override it so fs.ReadFile does not
// bypass the injected Open failure through the embedded MapFS.
func (f test262DiscoveryReadErrorFS) ReadFile(name string) ([]byte, error) {
	if name == f.failPath {
		return nil, errors.New("injected read failure")
	}
	return fs.ReadFile(f.MapFS, name)
}

func TestDiscoverTest262CasesReturnsContextualReadErrorWithoutPartialResults(t *testing.T) {
	files := test262DiscoveryReadErrorFS{
		MapFS: fstest.MapFS{
			"test/a-valid.js": {Data: []byte("/*---\n---*/\ntrue;")},
			"test/z-unreadable.js": {Data: []byte("/*---\n---*/\ntrue;")},
		},
		failPath: "test/z-unreadable.js",
	}
	got, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "read Test262 case \"z-unreadable.js\"") ||
		!strings.Contains(err.Error(), "injected read failure") {
		t.Fatalf("expected contextual injected read error, got %v", err)
	}
	if got != nil {
		t.Fatalf("discovery must discard partial results after a read error: %#v", got)
	}
}

type test262DiscoveryWalkErrorFS struct {
	fstest.MapFS
	failDir string
}

func (f test262DiscoveryWalkErrorFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == f.failDir {
		return nil, errors.New("injected directory read failure")
	}
	return f.MapFS.ReadDir(name)
}

func TestDiscoverTest262CasesReturnsContextualWalkErrorWithoutPartialResults(t *testing.T) {
	files := test262DiscoveryWalkErrorFS{
		MapFS: fstest.MapFS{
			"test/a-valid.js":       {Data: []byte("/*---\n---*/\ntrue;")},
			"test/broken/case.js":   {Data: []byte("/*---\n---*/\ntrue;")},
		},
		failDir: "test/broken",
	}
	got, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "walk Test262 path \"test/broken\"") ||
		!strings.Contains(err.Error(), "injected directory read failure") {
		t.Fatalf("expected contextual injected walk error, got %v", err)
	}
	if got != nil {
		t.Fatalf("discovery must discard partial results after a walk error: %#v", got)
	}
}

func TestDiscoverTest262CasesFailsClosedWhenRootSymlinkCheckCannotReadParent(t *testing.T) {
	files := test262DiscoveryWalkErrorFS{
		MapFS: fstest.MapFS{
			"test/case.js": {Data: []byte("/*---\n---*/\ntrue;")},
		},
		failDir: ".",
	}
	got, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
	if err == nil || !strings.Contains(err.Error(), "read Test262 test root parent \".\"") ||
		!strings.Contains(err.Error(), "injected directory read failure") {
		t.Fatalf("expected root component validation read error, got %v", err)
	}
	if got != nil {
		t.Fatalf("discovery must not proceed when root components cannot be verified: %#v", got)
	}
}

func BenchmarkDiscoverTest262CasesLargeSuite(b *testing.B) {
	const caseCount = 2000
	files := make(fstest.MapFS, caseCount)
	for i := 0; i < caseCount; i++ {
		name := fmt.Sprintf("test/group-%02d/case-%04d.js", i%20, i)
		files[name] = &fstest.MapFile{Data: []byte("/*---\n---*/\ntrue;")}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cases, err := discoverTest262Cases(files, "test", test262ScheduleOptions{})
		if err != nil {
			b.Fatal(err)
		}
		if len(cases) != caseCount {
			b.Fatalf("discovered %d cases, want %d", len(cases), caseCount)
		}
	}
}


func TestDiscoverAndExecuteTest262SuiteEndToEnd(t *testing.T) {
	files := fstest.MapFS{
		"test/a-pass.js":        {Data: []byte("/*---\nincludes: [helper.js]\n---*/\nif (test262Helper !== 42) throw new Error('harness include missing');")},
		"test/b-skip.js":        {Data: []byte("/*---\nfeatures: [Promise]\n---*/\ntrue;")},
		"test/c-unsupported.js": {Data: []byte("/*---\nfeatures: [Temporal]\n---*/\ntrue;")},
		"test/d-fail.js":        {Data: []byte("/*---\n---*/\nthrow new Error('expected failure');")},
		"test/harness/helper.js": {Data: []byte("var test262Helper = 42;")},
	}
	discovered, err := discoverTest262Cases(files, "test", test262ScheduleOptions{
		Capabilities: test262Capabilities{Includes: map[string]bool{"helper.js": true}},
		SkipIDs:      map[string]string{"b-skip.js": "known integration exclusion"},
	})
	if err != nil {
		t.Fatal(err)
	}
	includes, err := loadTest262Includes(files, "test/harness", []string{"helper.js"})
	if err != nil {
		t.Fatal(err)
	}
	summary, err := executeTest262Suite(discovered, test262ExecutionOptions{Includes: includes})
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{"a-pass.js", "b-skip.js", "c-unsupported.js", "d-fail.js"}
	if len(summary.Results) != len(wantIDs) {
		t.Fatalf("got %d results, want %d: %#v", len(summary.Results), len(wantIDs), summary.Results)
	}
	for i, want := range wantIDs {
		if summary.Results[i].ID != want {
			t.Fatalf("result[%d].ID = %q, want %q", i, summary.Results[i].ID, want)
		}
	}
	wantCounts := map[test262CaseStatus]int{
		test262Passed: 1, test262Skipped: 1, test262Unsupported: 1, test262Failed: 1,
	}
	if !reflect.DeepEqual(summary.Counts, wantCounts) {
		t.Fatalf("end-to-end status counts = %#v, want %#v", summary.Counts, wantCounts)
	}
}
