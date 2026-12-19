# Stage 608 — Triage CSS selector CI regressions

**Status: IN PROGRESS; PARSER FIX AND TEST-FIXTURE REPAIRS COMMITTED; VALIDATION PENDING**

## Trigger
Stage 604 Go workflow [50454054212](https://github.com/jilieryuyi/go-headless/actions/runs/50454054212) failed on Ubuntu and Windows during `Test without CGO`; macOS remained queued at inspection. The CSS relative-selector Fuzz workflow [50454054255](https://github.com/jilieryuyi/go-headless/actions/runs/50454054255) completed successfully.

## Initial failure clusters
- `:has()` relative-selector matching and forgiving/unforgiving branch handling.
- CSS comments at attribute-selector and functional-pseudo token boundaries.
- Namespace-qualified attribute matching and escaped attribute names/values.
- Invalid UTF-8 and escaped control-character attribute value handling.

These failures are observed on the Stage 604 test-only commit, before Stages 605–607. Do not attribute them to later changes without exact-head evidence.

## Plan
- [x] Retrieved Windows failure logs and grouped the failures; confirmed malformed UTF-8 quoted attribute values were accepted by normalization because decoding occurred only during matching.
- [x] Reproduced the malformed UTF-8 acceptance with the existing `TestCSSAttributeInvalidUTF8Handling` failure and added `TestCSSAttributeSelectorRejectsInvalidUTF8DuringNormalization` in root `css_test.go`.
- [x] Fixed `normalizeCSSAttributeSelector` to validate quoted values with `decodeCSSString` and unquoted values with `decodeCSSIdentifier` before normalization.
- [x] Added colocated regression coverage; all CSS tests remain in root `css_test.go`.
- [ ] Re-run focused tests, full `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` where execution is available.
- [x] Found that multiple `:has()` regression fixtures manually set `Parent`/`FirstChild` without maintaining `LastChild`; replaced eight remaining single-child fixture pairs with `AppendChild` (commit `042c6ca`). A prior commit `f927718` had already corrected two more fixtures.
- [ ] Go run [50454822879](https://github.com/jilieryuyi/go-headless/actions/runs/50454822879) and CSS Fuzz run [50454822878](https://github.com/jilieryuyi/go-headless/actions/runs/50454822878) for fixture corrections are queued. The UTF-8 fix run [50454597397](https://github.com/jilieryuyi/go-headless/actions/runs/50454597397) remains queued and Fuzz [50454597377](https://github.com/jilieryuyi/go-headless/actions/runs/50454597377) was in progress at last inspection.
- [ ] Remaining comment/namespace/escaped-control-value failures require exact-head re-evaluation after fixture corrections. Continue triage without blocking Stage 609.

## Constraints
- Continue directly on `main`.
- Keep plan/progress archived and update aggregate plan and roadmap.
- Do not mark validation complete without exact-head passing evidence.
