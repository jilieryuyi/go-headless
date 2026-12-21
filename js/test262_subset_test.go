package headlessjs

import "testing"

// These locally authored probes are aligned with the selected ECMAScript
// feature areas. They are not verbatim upstream Test262 test files.
func TestConformanceSmokeSubset(t *testing.T) {
	tests := []struct {
		id      string
		feature string
		source  string
	}{
		{
			id: "language/expressions/strict-equality/basic",
			feature: "language/expressions/strict-equality",
			source: `1 === 1 && 1 !== "1" && null === null`,
		},
		{
			id: "language/statements/lexical-declaration/basic",
			feature: "let-const",
			source: `let value = 40; { const increment = 2; value + increment; }`,
		},
		{
			id: "language/expressions/arrow-function/basic",
			feature: "arrow-function",
			source: `const add = (a, b) => a + b; add(20, 22) === 42`,
		},
		{
			id: "language/expressions/template-literal/basic",
			feature: "template",
			source: "`answer: ${6 * 7}` === \"answer: 42\"",
		},
		{
			id: "built-ins/Array/prototype/map/basic",
			feature: "Array.prototype.map",
			source: `[1, 2, 3].map(x => x * 2).join(",") === "2,4,6"`,
		},
		{
			id: "built-ins/Object/defineProperty/basic",
			feature: "Object.defineProperty",
			source: `(() => { const o = {}; Object.defineProperty(o, "x", {value: 42, writable: false}); return o.x === 42 && !Object.keys(o).includes("x"); })()`,
		},
		{
			id: "built-ins/Symbol/basic",
			feature: "Symbol",
			source: `(() => { const s = Symbol("key"); const o = {}; o[s] = 42; return o[s] === 42 && typeof s === "symbol"; })()`,
		},
		{
			id: "built-ins/Promise/resolve-then",
			feature: "Promise",
			source: `globalThis.__conformancePromiseResult = 0; Promise.resolve(42).then(v => { __conformancePromiseResult = v; }); true`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			runtime := New()
			value, err := runtime.RunString(tc.source)
			if err != nil {
				t.Fatalf("feature %s: execution failed: %v", tc.feature, err)
			}
			if tc.feature == "Promise" {
				value, err = runtime.RunString("__conformancePromiseResult === 42")
				if err != nil {
					t.Fatalf("feature %s: read checkpoint result: %v", tc.feature, err)
				}
			}
			if !value.ToBoolean() {
				t.Fatalf("feature %s: conformance probe %q returned %v, want true", tc.feature, tc.id, value)
			}
		})
	}
}
