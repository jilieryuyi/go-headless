# Stage 192 — CSS declaration parser structural invariants and malformed-input fuzzing

## Goal

Strengthen declaration-parser fuzz coverage beyond repeatability: every emitted declaration must have a valid property identifier and a structurally valid, non-empty value. Exercise malformed nesting, dangling escapes, comments, strings, and invalid UTF-8 through the same parser path.

## Plan and progress

- [x] Audit the existing declaration fuzz target; it checks repeatability but not invariants of emitted declarations.
- [x] Add a dedicated declaration-structure fuzz target with bounded inputs and malformed-input seeds.
- [x] Assert deterministic output, valid emitted property names, non-empty values, and structurally valid values.
- [x] Add table-driven regression cases for malformed delimiters and dangling escapes that must not be emitted.
- [ ] Verify focused tests, full CGO-disabled tests/vet, three-platform CI, and bounded CSS fuzz; record exact-head results.

## Implementation

- Added `FuzzCSSDeclarationStructuralInvariants` in root `css_test.go`. It caps inputs at 8192 bytes, exercises malformed delimiter/escape/comment/string/UTF-8 seeds, verifies repeatability, and checks every emitted declaration has a valid property identifier and a non-empty structurally valid value.
- Added table-driven malformed-value rejection and valid-value acceptance coverage.
- Kept all CSS tests in the root `css_test.go` alongside the CSS implementation.

## Verification

- Fuzz and regression tests commit: `bf8bf02bb3e5cd8f86a27312a358082fae1c2c49`.
- Corrected positive custom-property fixture commit / current code-test head: `893bbc85e6f61c69394659b4878c29c87ce394cc`.
- Earlier run [50270131443](https://github.com/jilieryuyi/go-headless/actions/runs/50270131443) (before the fixture correction) was queued; bounded CSS Fuzz [50270131341](https://github.com/jilieryuyi/go-headless/actions/runs/50270131341) was running. Exact-head CI is pending.
- Stage 191 exact code/test head `d1bcb410aaef9e60a002f1862a22c3a3ae4425db`: Ubuntu and Windows passed; macOS queued; Fuzz remained in progress at latest check.
- Local Go tests/vet were not run in this GitHub-only editing session.
