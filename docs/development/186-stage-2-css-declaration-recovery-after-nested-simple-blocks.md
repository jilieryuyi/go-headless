# Stage 186 — CSS declaration recovery after nested simple blocks

## Goal

Make malformed declaration recovery respect curly simple-block boundaries while still recovering at the first declaration boundary after a nested block closes.

## Plan

- Audit the declaration splitter's semicolon recovery path and the Stage 185 compatibility correction.
- Do not treat semicolons inside an open curly component value as declaration boundaries.
- Re-enable bounded recovery once the curly component closes and only an unmatched parenthesis/bracket remains.
- Keep all regression cases in the root `css_test.go`.
- Run focused tests, full CGO-disabled tests/vet, and inspect exact-head Linux/macOS/Windows CI plus bounded CSS fuzz.

## Progress

- [x] Add a guard that prevents semicolon recovery while the current component stack contains an open curly simple block.
- [x] Add regression coverage for unclosed parentheses, unclosed brackets, crossed delimiters, and recovery after a nested curly block closes.
- [x] Add a balanced-curly negative control to preserve semicolons inside valid component values.
- [ ] Verify exact-head Go tests/vet on Ubuntu, macOS, and Windows.
- [ ] Verify bounded CSS fuzz for the exact code head.
- [ ] Record and correct any CI-discovered failures; queued/failed jobs do not stop subsequent work.

## Implementation

- Updated `splitCSS` so malformed-component recovery is not attempted while a curly simple block is open.
- Added `hasCSSBlockComponent` to make that boundary rule explicit and local.
- All related tests remain together in root `css_test.go`; no per-feature test file was introduced.

## Verification

Pending exact-head GitHub Actions results. Do not treat this stage as accepted until all three platform test/vet jobs and the bounded fuzz workflow complete successfully.
