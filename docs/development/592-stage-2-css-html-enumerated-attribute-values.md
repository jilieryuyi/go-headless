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
- [ ] Add colocated tests for implicit HTML enumerated-value matching and explicit flags.
- [ ] Correct production behavior only if regression tests demonstrate a defect.
- [ ] Record exact-head Go/CSS Fuzz CI and local focused/full Go tests plus vet when available. CI failures or queue delays do not block Stage 593.

## Acceptance
- HTML enumerated attribute values follow their defined ASCII case-insensitive matching behavior when no flag is supplied.
- Explicit `s` forces case-sensitive value comparison; explicit `i` remains ASCII-insensitive.
- Ordinary attribute values and foreign-content nodes do not inherit HTML enumerated-value behavior.
- Selector specificity remains unchanged and computed-style cascade uses the same matching result.

## Status
PLANNED.
