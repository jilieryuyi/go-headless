package goja

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

	// Ordinary Test262 scripts receive the baseline assert.js from the
	// executor. Keep the pinned upstream metadata and source unchanged.
	for i := range cases {
		if cases[i].Status != test262Ready {
			t.Fatalf("fixture %q scheduled as %s: %v", cases[i].ID, cases[i].Status, cases[i].Reasons)
		}
	}
	summary, err := executeTest262Suite(cases, test262ExecutionOptions{})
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
		if len(source) == 0 || !strings.Contains(string(source), "// Copyright") {
			t.Errorf("fixture %q is missing its upstream license header", name)
		}
		if _, _, err := parseTest262Frontmatter(string(source)); err != nil {
			t.Errorf("fixture %q has invalid frontmatter: %v", name, err)
		}
	}
}

