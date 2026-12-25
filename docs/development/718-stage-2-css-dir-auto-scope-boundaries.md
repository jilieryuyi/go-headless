# Stage 718 — CSS :dir() automatic-directionality scope boundaries

**Status: IMPLEMENTED — Go test/vet passed on all platforms; bounded CSS fuzz pending**

## Context

Stage 717 added bounded `:dir(ltr|rtl)` matching and first-strong handling for `dir=auto`. A source audit found two HTML directionality boundaries that the first implementation did not model: nested directionality scopes must not contribute text to an ancestor's first-strong scan, and `bdi` has automatic directionality when its `dir` attribute is missing or invalid.

The HTML Standard defines directionality for `dir=auto` and `bdi`; see [WHATWG HTML — The dir attribute](https://html.spec.whatwg.org/multipage/dom.html#the-dir-attribute).

## Scope and acceptance criteria

- [x] Exclude descendant `bdi` elements from an ancestor's `dir=auto` first-strong scan.
- [x] Exclude descendants with a valid `dir=ltr`, `dir=rtl`, or `dir=auto` state from that scan.
- [x] Do not treat invalid nested `dir` values as directionality boundaries.
- [x] Treat missing or invalid `dir` on an HTML `bdi` element as automatic directionality.
- [x] Keep script, style, and textarea descendants out of the ancestor scan.
- [x] Keep CSS regression tests beside the CSS module in root `css_test.go`.
- [x] Verify exact-head Go test/vet on Ubuntu, macOS, and Windows (run [50487749199](https://github.com/jilieryuyi/go-headless/actions/runs/50487749199)).
- [x] Verify the bounded CSS relative-selector Fuzz workflow independently (run [50487749178](https://github.com/jilieryuyi/go-headless/actions/runs/50487749178), all five fuzz steps passed).

## Implementation

- Updated `cssFirstStrongDirection` to distinguish the element being resolved from nested descendants and skip nested directionality scopes.
- Updated `cssResolvedDirection` so an HTML `bdi` with no valid `dir` state resolves from its own first strong text rather than inheriting.
- Added colocated cases for nested explicit/auto/invalid direction, nested `bdi`, and `bdi` with missing/invalid `dir`.
- No test files were moved; all CSS tests remain in root `css_test.go`.

## Progress

- [x] Plan archived before implementation.
- [x] Production change committed: `724ca2766311b1b5641be9b4de811e361bc1c01b`.
- [x] Regression tests committed: `d05c9668940e646813f205db2aceb34a2f1c422f`.
- [x] Exact-head Go Test/Vet passed on all three platforms in run [50487749199](https://github.com/jilieryuyi/go-headless/actions/runs/50487749199).
- [x] CSS fuzz run [50487749178](https://github.com/jilieryuyi/go-headless/actions/runs/50487749178) passed all five fuzz steps; development continued independently.


## Standards correction recorded in Stage 722

The original foreign-content directionality assumptions in this stage were superseded after auditing the current WHATWG HTML Living Standard. The HTML `dir` attribute is defined only for HTML-namespace elements. Literal `dir` or `Dir` attributes on SVG/MathML/other foreign elements do not set directionality and do not form `dir=auto` scan boundaries; their text remains eligible for an ancestor HTML auto-directionality scan.

Corrected production behavior and tests:
- [Stage 722 plan and implementation](722-stage-2-css-dir-foreign-namespace-inheritance.md)
- Production: `2edf97d380e701d76a8c0eb706afd3e2ac10dd78`
- Tests: `2019956085364dfb84b954757b2091ca5ae1abcd`
