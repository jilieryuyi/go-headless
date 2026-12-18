# Stage 188 — CSS declaration recovery after leading comments

## Goal

Ensure malformed declaration recovery recognizes a valid declaration when CSS comments precede its property name.

## Plan and progress

- [x] Audit the Stage 186/187 declaration recovery path and identify the leading-comment lookahead gap.
- [ ] Make declaration-start lookahead skip leading CSS whitespace and complete comments before checking the property separator.
- [ ] Add direct lookahead and end-to-end split regressions in root `css_test.go`.
- [ ] Extend the declaration-scanner fuzz corpus with leading-comment recovery and malformed-comment controls.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Record exact-head Ubuntu/macOS/Windows CI and bounded CSS fuzz outcomes; failures or queued jobs do not block subsequent stages.

## Implementation

Pending.

## Verification

Pending exact-head local and GitHub Actions verification. Keep the stage open until all evidence is recorded.
