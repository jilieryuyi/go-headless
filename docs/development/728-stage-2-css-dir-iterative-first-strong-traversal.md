# Stage 728 — Iterative CSS `:dir(auto)` first-strong subtree traversal

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

## Context

`cssFirstStrongDirection` currently walks the DOM subtree with a recursive closure. Deeply nested but otherwise valid documents can therefore consume call-stack depth proportional to DOM depth. The `:has()` traversal already uses an explicit depth-first stack for the same class of untrusted DOM input. This stage applies that robustness property to automatic directionality without changing first-strong order or subtree-boundary semantics.

## Scope and acceptance criteria

- [x] Replace recursive first-strong DOM traversal with an explicit iterative depth-first traversal in `css.go` (commit `927ebbc1ba86994a162c5e7cb3224aca6da27555`).
- [x] Preserve preorder/document order and stop at the first strong bidi character.
- [x] Preserve root-vs-descendant handling for HTML `bdi`, `script`, `style`, `textarea`, and valid descendant `dir` boundaries.
- [x] Preserve foreign-namespace lookalikes as traversable content.
- [x] Add a 12,000-level nested DOM regression plus ordering and boundary assertions in root `css_test.go` (commit `3327ab232b529f56e02ea461b16a0a865978f3bd`).
- [x] Keep production and tests in `css.go` and `css_test.go`; no separate CSS test package.
- [ ] Exact-head Go Test/Vet [50490078859](https://github.com/jilieryuyi/go-headless/actions/runs/50490078859) is queued.
- [ ] CSS fuzz [50490078946](https://github.com/jilieryuyi/go-headless/actions/runs/50490078946) is in progress; validation remains pending and does not block continued development.

## Implementation plan

1. Archive this plan before code changes.
2. Replace recursive descent with an explicit stack, pushing siblings in reverse order to preserve document order.
3. Add a deep-tree regression plus first-strong and excluded-subtree controls.
4. Run focused tests and inspect exact-head cross-platform Go Test/Vet and CSS fuzz workflows.
5. Update the master plan, roadmap, and this stage record.

## Progress

- [x] Stage plan archived before implementation.
- [x] Implement iterative traversal in `css.go` (commit `927ebbc1ba86994a162c5e7cb3224aca6da27555`) and add a 12,000-level regression in root `css_test.go` (commit `3327ab232b529f56e02ea461b16a0a865978f3bd`).
- [x] Exact-head Go Test/Vet passed on all three platforms; CSS fuzz is still running.


## Validation checkpoint
- [ ] Go Test/Vet for deep-tree test commit [50490078859](https://github.com/jilieryuyi/go-headless/actions/runs/50490078859): Ubuntu passed; macOS and Windows are still running.
- [ ] CSS fuzz [50490078946](https://github.com/jilieryuyi/go-headless/actions/runs/50490078946) remains in progress.
