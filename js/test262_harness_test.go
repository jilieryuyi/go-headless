package headlessjs

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoadTest262IncludesLoadsExplicitSources(t *testing.T) {
	files := fstest.MapFS{
		"test/harness/assert.js": {Data: []byte("var assert = true;")},
		"test/harness/helpers/compare.js": {Data: []byte("var compare = true;")},
		"test/harness/unrequested.js": {Data: []byte("throw new Error('must not load');")},
	}
	got, err := loadTest262Includes(files, "test/harness", []string{"assert.js", "helpers/compare.js", "assert.js"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"assert.js": "var assert = true;", "helpers/compare.js": "var compare = true;"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("includes = %#v, want %#v", got, want)
	}
}

func TestLoadTest262IncludesRejectsUnsafeNames(t *testing.T) {
	files := fstest.MapFS{"harness/assert.js": {Data: []byte("true;")}}
	for _, name := range []string{"", "../secret.js", "sub/../../secret.js", "/absolute.js", "C:/drive.js", "..", "a\\b.js", "./assert.js"} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadTest262Includes(files, "harness", []string{name}); err == nil {
				t.Fatalf("expected unsafe include %q to be rejected", name)
			}
		})
	}
}

func TestLoadTest262IncludesReportsMissingResource(t *testing.T) {
	files := fstest.MapFS{"harness/assert.js": {Data: []byte("true;")}}
	_, err := loadTest262Includes(files, "harness", []string{"missing.js"})
	if err == nil || !strings.Contains(err.Error(), "missing.js") {
		t.Fatalf("expected contextual missing-file error, got %v", err)
	}
}

func TestLoadTest262IncludesDoesNotReturnPartialSourcesOnReadError(t *testing.T) {
	files := fstest.MapFS{
		"harness/first.js": {Data: []byte("var first = true;")},
	}
	got, err := loadTest262Includes(files, "harness", []string{"first.js", "missing.js"})
	if err == nil || !strings.Contains(err.Error(), "missing.js") {
		t.Fatalf("expected contextual error for second include, got %v", err)
	}
	if got != nil {
		t.Fatalf("failed include load returned a partial map: %#v", got)
	}
}

func TestLoadTest262IncludesValidatesHarnessRoot(t *testing.T) {
	files := fstest.MapFS{"harness/assert.js": {Data: []byte("true;")}, "not-dir": {Data: []byte("file")}}
	for _, root := range []string{"", "../harness", "missing", "not-dir"} {
		if _, err := loadTest262Includes(files, root, []string{"assert.js"}); err == nil {
			t.Errorf("expected invalid harness root %q to fail", root)
		}
	}
}

func TestLoadTest262IncludesEmptyRequest(t *testing.T) {
	files := fstest.MapFS{"harness/assert.js": {Data: []byte("true;")}}
	got, err := loadTest262Includes(files, "harness", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("empty include request returned resources: %#v", got)
	}
}

func TestLoadTest262IncludesFeedsExecutor(t *testing.T) {
	files := fstest.MapFS{"test/harness/helper.js": {Data: []byte("var harnessValue = 42;")}}
	includes, err := loadTest262Includes(files, "test/harness", []string{"helper.js"})
	if err != nil {
		t.Fatal(err)
	}
	tc := readyTest262Case("language/with-include.js", "if (harnessValue !== 42) throw new Error('include missing');", test262Metadata{Includes: []string{"helper.js"}})
	got := executeTest262Case(tc, test262ExecutionOptions{Includes: includes})
	if got.Status != test262Passed {
		t.Fatalf("loaded include did not reach executor: %#v", got)
	}
}
