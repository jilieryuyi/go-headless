# Stage 608 — Triage CSS selector CI regressions

**Status: PLANNED**

## Trigger
Stage 604 Go workflow [50454054212](https://github.com/jilieryuyi/go-headless/actions/runs/50454054212) failed on Ubuntu and Windows during `Test without CGO`; macOS remained queued at inspection. The CSS relative-selector Fuzz workflow [50454054255](https://github.com/jilieryuyi/go-headless/actions/runs/50454054255) completed successfully.

## Initial failure clusters
- `:has()` relative-selector matching and forgiving/unforgiving branch handling.
- CSS comments at attribute-selector and functional-pseudo token boundaries.
- Namespace-qualified attribute matching and escaped attribute names/values.
- Invalid UTF-8 and escaped control-character attribute value handling.

These failures are observed on the Stage 604 test-only commit, before Stages 605–607. Do not attribute them to later changes without exact-head evidence.

## Plan
- [ ] Compare the failing test fixtures with the current selector/comment tokenization implementation and identify the earliest shared regression.
- [ ] Reproduce a single narrow failure in a colocated `css_test.go` test before changing production code.
- [ ] Fix the smallest demonstrated parser/matcher defect; preserve unrelated valid selector branches and fail-closed behavior.
- [ ] Add regression coverage in root `css_test.go` and keep the module tests together.
- [ ] Re-run focused tests, full `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` where execution is available.
- [ ] Inspect exact-head Go matrix and CSS Fuzz CI. CI failures/queue delays must not block Stage 609.

## Constraints
- Continue directly on `main`.
- Keep plan/progress archived and update aggregate plan and roadmap.
- Do not mark validation complete without exact-head passing evidence.
