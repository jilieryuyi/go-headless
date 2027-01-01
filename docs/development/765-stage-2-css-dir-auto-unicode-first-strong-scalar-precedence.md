# Stage 765 — CSS `:dir(auto)` Unicode first-strong scalar precedence

**Status: IMPLEMENTED — verification pending**

## Context
Dynamic subtree and boundary behavior is covered through Stage 764. This increment verifies the Unicode first-strong classification used by `dir=auto`: digits, punctuation, combining marks, emoji, and other neutral characters must not prematurely determine direction, while the first strong LTR/RTL scalar does.

## Acceptance criteria
- [x] Verify leading ASCII digits, punctuation, whitespace, and emoji do not override a later RTL strong character.
- [x] Verify Arabic-Indic digits and combining marks do not override a later RTL strong character.
- [x] Verify a later LTR strong character takes precedence when it occurs before any RTL strong character.
- [x] Verify RTL strong text wins when it occurs before later LTR text, even with neutral Unicode prefixes.
- [x] Mutate the text node between neutral-only, RTL-first, and LTR-first sequences and verify live direction updates.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after each mutation.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add focused Unicode first-strong classification and live mutation coverage.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add Unicode first-strong regression in test commit `ba5a60d56d08e2735a4d4280f541cafa4ec47714`.
- [ ] Go Test/Vet [50499534102](https://github.com/jilieryuyi/go-headless/actions/runs/50499534102) queued; CSS fuzz [50499534090](https://github.com/jilieryuyi/go-headless/actions/runs/50499534090) queued.
