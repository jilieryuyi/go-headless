# Stage 199 — CSS selector-list escaped identifier separators

## Goal

Preserve escaped punctuation inside CSS type, class, and ID identifiers when selectors are serialized and parsed again. Identifier punctuation must never be reinterpreted as selector-list or compound-selector syntax.

## Plan and progress

- [x] Create an incremental follow-up from the Stage 198 CI failure.
- [ ] Audit escaped punctuation handling for type, class, and ID identifiers, plus selector-list boundaries.
- [ ] Add colocated regression and Fuzz seeds in root css_test.go.
- [ ] Fix only defects demonstrated by regression/Fuzz evidence in css.go.
- [ ] Run focused tests, full CGO_ENABLED=0 go test ./..., go vet ./..., three-platform CI, and bounded selector Fuzz.
- [ ] Record exact-head results; do not mark acceptance before all required checks complete.

## Baseline evidence

Stage 198 run [50272907009](https://github.com/jilieryuyi/go-headless/actions/runs/50272907009) failed on Ubuntu and Windows with the same fixed-point failure for a CSS escaped-comma selector: serialization emitted a literal comma inside the type identifier. This establishes a concrete selector-list boundary defect and motivates this stage.

## Constraints

- Keep selector tests together in root css_test.go.
- Keep implementation in the existing CSS module.
- CI failures are recorded and corrected but do not stop subsequent development.
- Stage 199 remains open until exact-head verification is recorded.
