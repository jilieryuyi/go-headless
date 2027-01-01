# Stage 592 — HTML enumerated attribute values

## Goal
Verify HTML attribute selector value matching for enumerated attributes whose values are ASCII case-insensitive by HTML definition, independently of the selector `i` and `s` flags.

## Scope
- Representative enumerated attributes such as `dir`, `draggable`, `contenteditable`, `spellcheck`, and `translate`.
- Ordinary case-sensitive HTML attribute values as negative controls.
- Explicit `s` and `i` flag interactions.
- SVG/MathML controls to ensure HTML-only behavior does not leak into foreign content.
- Computed-style cascade and unchanged specificity.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Plan archived in `docs/development/000-development-plan.md` before implementation.
- [x] Added `TestCSSHTMLEnumeratedAttributeValueCaseMatching` in root `css_test.go` for `dir`, `contenteditable`, `draggable`, `spellcheck`, and `translate`.
- [x] Covered explicit `i`/`s`, ordinary case-sensitive values, and SVG controls; asserted computed-style results.
- [x] Regression tests demonstrated that implicit HTML enumerated-value matching was missing.
- [x] Updated attribute value comparison to apply ASCII-insensitive matching for selected HTML enumerated attributes unless `s` is specified; production commit: `9e6bd7a0f5d027465fa4e147ebf1823623bce399`.
- [x] Also fixed wildcard namespace matching to continue scanning duplicate-local-name attributes after a value mismatch; production commit: `a5bb398d114cc364fe6988239ee956140e0d3062`.
- [ ] Record exact-head Go/CSS Fuzz CI and local focused/full Go tests plus vet when available. CI failures or queue delays do not block Stage 593.

## Acceptance
- HTML enumerated attribute values follow their defined ASCII case-insensitive matching behavior when no flag is supplied.
- Explicit `s` forces case-sensitive value comparison; explicit `i` remains ASCII-insensitive.
- Ordinary attribute values and foreign-content nodes do not inherit HTML enumerated-value behavior.
- Selector specificity remains unchanged and computed-style cascade uses the same matching result.

## Status
REGRESSION TESTS AND PRODUCTION FIXES COMMITTED; CI/LOCAL TEST VALIDATION PENDING.


## CI snapshot
- Production head with the Stage 592 implementation and the Stage 590 wildcard scan fix: `a5bb398d114cc364fe6988239ee956140e0d3062`.
- Go [50451636623](https://github.com/jilieryuyi/go-headless/actions/runs/50451636623): queued.
- CSS relative-selector Fuzz [50451636639](https://github.com/jilieryuyi/go-headless/actions/runs/50451636639): in progress.
- Local Go test/vet not run in this environment; CI queue/failure does not block continued work.
