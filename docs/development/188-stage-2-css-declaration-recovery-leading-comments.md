# Stage 188 — CSS declaration recovery after leading comments

## Goal

Ensure malformed declaration recovery recognizes a valid declaration when CSS comments precede its property name.

## Plan and progress

- [x] Audit the Stage 186/187 declaration recovery path and identify the leading-comment lookahead gap.
- [x] Make declaration-start lookahead skip leading CSS whitespace and complete comments before checking the property separator.
- [x] Add direct lookahead and end-to-end split regressions in root `css_test.go`.
- [x] Extend the declaration-scanner fuzz corpus with leading-comment recovery and malformed-comment controls.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Record exact-head Ubuntu/macOS/Windows CI and bounded CSS fuzz outcomes; failures or queued jobs do not block subsequent stages.

## Implementation

- Updated `looksLikeCSSDeclaration` to ignore leading CSS whitespace and complete comments before checking the next property name.
- Added direct helper tests, an end-to-end malformed-component recovery test, and deterministic fuzz seeds for comment-prefixed recovery and unterminated-comment control cases.
- Kept all module tests in root `css_test.go`.

## Verification

- Exact code/test head: `69c43dbaec9e2ced9fe4519ca79327a29a5deae4`.
- Go Actions run [50268573232](https://github.com/jilieryuyi/go-headless/actions/runs/50268573232): Ubuntu and Windows passed; macOS remains queued.
- Bounded CSS fuzz run [50268573179](https://github.com/jilieryuyi/go-headless/actions/runs/50268573179): still in progress at the latest check.
- Local test execution is not available in this GitHub-only editing session. Keep exact-head platform and fuzz verification open until Actions completes.
