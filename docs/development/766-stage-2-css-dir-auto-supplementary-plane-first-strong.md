# Stage 766 — CSS `:dir(auto)` supplementary-plane first-strong characters

**Status: IMPLEMENTED — verification pending**

## Context
Stage 765 covers neutral Unicode prefixes and BMP RTL/LTR characters. This increment verifies that first-strong direction detection correctly handles strong characters outside the Basic Multilingual Plane, including supplementary-plane RTL and LTR scripts, and remains correct across live text mutations.

## Acceptance criteria
- [x] Verify neutral prefixes followed by a supplementary-plane RTL letter produce RTL.
- [x] Verify a supplementary-plane LTR letter before a later supplementary-plane RTL letter produces LTR.
- [x] Verify a supplementary-plane RTL letter before a later supplementary-plane LTR letter produces RTL.
- [x] Mutate one text node between neutral-only, supplementary RTL-first, and supplementary LTR-first content; verify live direction changes.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after each mutation.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add focused supplementary-plane Unicode first-strong and live mutation coverage.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add supplementary-plane first-strong regression in test commit `66a071acbc80711d815e060413cef31bb3b1d321`.
- [ ] Go Test/Vet [50499801568](https://github.com/jilieryuyi/go-headless/actions/runs/50499801568) queued; CSS fuzz [50499801638](https://github.com/jilieryuyi/go-headless/actions/runs/50499801638) queued.
