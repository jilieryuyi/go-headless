# Stage 641 — CSS :lang() through functional selectors

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal

Exercise inherited HTML language metadata and explicit XML language metadata through functional selector branches and the computed-style cascade.

## Plan and implementation

- [x] Add `TestCSSLangFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover inherited `lang`, explicit empty `lang`, regional language matching, and `xml:lang`.
- [x] Cover `:lang()` inside `:is()`, `:where()`, and `:not()`.
- [x] Assert match sets, functional pseudo specificity, serialization round-trip, and computed styles.
- [ ] Run focused CSS tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` for the exact corrected head.
- [ ] Inspect CSS relative-selector fuzz CI; record failures without blocking subsequent work.

## Files

- `css_test.go` — colocated CSS regression coverage.
- `docs/development/641-stage-2-css-lang-functional-selectors.md` — this stage record.
- `docs/development/000-development-plan.md` — cumulative plan and progress.
- `docs/roadmap.md` — milestone progress.

## Implementation commits

- Initial test commit: `528f64b745cfbe21e36a61a49ce415192807ae7e`.
- Corrected default background expectation: `72f848eff9992de15579d0166387817923369aa3`.
- No production change; the existing language matcher and functional selector engine are covered end-to-end.

## Validation

Pending exact-head Go and fuzz checks. Do not mark validated until checks for the exact relevant code head complete successfully.


## Validation update

- Corrected implementation commit `72f848ef`: Ubuntu `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed in Actions run `50460740045`.
- macOS/Windows Go matrix and CSS relative-selector fuzz were still running at last check.


## Latest validation status

- [x] Corrected commit `72f848ef`: `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed on Ubuntu and macOS.
- [x] Windows `go test ./...` and `go vet ./...` steps passed; job cleanup was in progress at last check.
- [ ] CSS relative-selector fuzz run `50460740109` remained in progress.
