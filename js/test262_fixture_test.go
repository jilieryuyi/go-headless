package goja

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPinnedTest262FixturesDiscoverAndExecute(t *testing.T) {
	fixtureRoot := filepath.Join("test262", "fixtures")
	cases, err := discoverTest262Cases(os.DirFS(fixtureRoot), "test", test262ScheduleOptions{
		Capabilities: test262Capabilities{
			Features: map[string]bool{
				"Array.prototype.includes": true,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	wantIDs := []string{
		"built-ins/Array/prototype/includes/samevaluezero.js",
		"built-ins/Error/name.js",
	}
	gotIDs := make([]string, len(cases))
	for i := range cases {
		gotIDs[i] = cases[i].ID
	}
	if !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Fatalf("discovered fixture IDs = %#v, want %#v", gotIDs, wantIDs)
	}

	// Test262's standard runner makes assert.js available to ordinary tests
	// as baseline harness state, even when it is not listed in includes.
	// The current executor models that baseline through its explicit include
	// mechanism, so add the built-in include to each fixture's execution
	// metadata without modifying the pinned upstream source files.
	includes := map[string]string{}
	assertSource, ok := test262BuiltinInclude("assert.js")
	if !ok {
		t.Fatal("built-in assert.js include is unavailable")
	}
	includes["assert.js"] = assertSource

	for i := range cases {
		if cases[i].Status != test262Ready {
			t.Fatalf("fixture %q scheduled as %s: %v", cases[i].ID, cases[i].Status, cases[i].Reasons)
		}
		cases[i].Metadata.Includes = append(cases[i].Metadata.Includes, "assert.js")
	}
	summary, err := executeTest262Suite(cases, test262ExecutionOptions{Includes: includes})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Counts[test262Passed] != len(wantIDs) {
		t.Fatalf("pinned fixtures did not all pass: %#v; results=%#v", summary.Counts, summary.Results)
	}
	for _, result := range summary.Results {
		if result.Status != test262Passed {
			t.Errorf("fixture %q: %s: %s", result.ID, result.Status, result.Reason)
		}
	}
}

func TestPinnedTest262FixtureSourcesRetainUpstreamFrontmatter(t *testing.T) {
	root := os.DirFS(filepath.Join("test262", "fixtures"))
	for _, name := range []string{
		"test/built-ins/Array/prototype/includes/samevaluezero.js",
		"test/built-ins/Error/name.js",
	} {
		source, err := fs.ReadFile(root, name)
		if err != nil {
			t.Fatal(err)
		}
		if len(source) == 0 || !containsTest262LicenseHeader(string(source)) {
			t.Errorf("fixture %q is missing its upstream license header", name)
		}
		if _, _, err := parseTest262Frontmatter(string(source)); err != nil {
			t.Errorf("fixture %q has invalid frontmatter: %v", name, err)
		}
	}
}

func containsTest262LicenseHeader(source string) bool {
	return len(source) >= 10 && (source[:10] == "// Copyrig" || hasTest262Copyright(source))
}

func hasTest262Copyright(source string) bool {
	for _, line := range splitTest262Lines(source) {
		if len(line) >= 12 && line[:12] == "// Copyright" {
			return true
		}
	}
	return false
}

func splitTest262Lines(source string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(source); i++ {
		if source[i] == '\n' {
			lines = append(lines, source[start:i])
			start = i + 1
		}
	}
	return append(lines, source[start:])
}
