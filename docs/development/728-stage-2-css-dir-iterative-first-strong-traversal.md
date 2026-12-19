# Stage 728 — Iterative CSS `:dir(auto)` first-strong subtree traversal

**Status: PLANNED**

## Context

`cssFirstStrongDirection` currently walks the DOM subtree with a recursive closure. Deeply nested but otherwise valid documents can therefore consume call-stack depth proportional to DOM depth. The `:has()` traversal already uses an explicit depth-first stack for the same class of untrusted DOM input. This stage applies that robustness property to automatic directionality without changing first-strong order or subtree-boundary semantics.

## Scope and acceptance criteria

- [ ] Replace recursive first-strong DOM traversal with an explicit iterative depth-first traversal.
- [ ] Preserve preorder/document order and stop at the first strong bidi character.
- [ ] Preserve root-vs-descendant handling for HTML `bdi`, `script`, `style`, `textarea`, and valid descendant `dir` boundaries.
- [ ] Preserve foreign-namespace lookalikes as traversable content.
- [ ] Add a deeply nested DOM regression (at least 12,000 nested elements) and ordering/boundary assertions in root `css_test.go`.
- [ ] Keep production and tests in `css.go` and `css_test.go`; no separate CSS test package.
- [ ] Record exact-head Go Test/Vet and CSS fuzz outcomes; CI delays/failures do not block later increments.

## Implementation plan

1. Archive this plan before code changes.
2. Replace recursive descent with an explicit stack, pushing siblings in reverse order to preserve document order.
3. Add a deep-tree regression plus first-strong and excluded-subtree controls.
4. Run focused tests and inspect exact-head cross-platform Go Test/Vet and CSS fuzz workflows.
5. Update the master plan, roadmap, and this stage record.

## Progress

- [x] Stage plan archived before implementation.
- [ ] Implement iterative traversal and colocated regression tests.
- [ ] Verify exact-head CI and update acceptance status.
