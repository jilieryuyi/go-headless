package headlessjs

import "testing"

func TestExecuteTest262DefaultScriptModeRemainsSloppy(t *testing.T) {
	tc := readyTest262Case(
		"language/strict/default-script-mode.js",
		`function plainCallThis() { return this; } if (plainCallThis() !== globalThis) throw new Error("default Test262 script mode became strict");`,
		test262Metadata{},
	)
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("script without strictness flags must retain sloppy mode: %#v", got)
	}
}

func TestExecuteTest262SourceStrictDirectiveIsPreserved(t *testing.T) {
	tc := readyTest262Case(
		"language/strict/source-directive.js",
		`"use strict"; function plainCallThis() { return this; } if (plainCallThis() !== undefined) throw new Error("source strict directive was ignored");`,
		test262Metadata{},
	)
	got := executeTest262Case(tc, test262ExecutionOptions{})
	if got.Status != test262Passed {
		t.Fatalf("source-level use strict directive must remain effective: %#v", got)
	}
}
