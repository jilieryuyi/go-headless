# Stage 727 — CSS :dir(auto) URL input-state regression coverage

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

## Context

Stages 720–726 established the bounded HTML directionality implementation, including input-state handling, HTML/foreign namespace boundaries, subtree exclusions, and first-strong traversal. The existing regression matrix covers several text-entry states but does not explicitly pin the HTML URL input state. This stage closes that test gap without broadening the supported CSS/HTML compatibility claim.

## Scope and acceptance criteria

- [x] Verify an HTML `input type=url dir=auto` resolves from the first strong character in its `value`.
- [x] Verify neutral-only URL values fall back to LTR.
- [x] Verify type keyword matching is ASCII case-insensitive.
- [x] Verify missing/invalid `dir` on URL input inherits normally (unlike the Telephone-state LTR exception).
- [x] Keep all CSS tests in root `css_test.go`; no production change was required.
- [x] Go Test/Vet run [50489959397](https://github.com/jilieryuyi/go-headless/actions/runs/50489959397) passed on Ubuntu, macOS, and Windows.
- [ ] Bounded CSS fuzz run [50489959458](https://github.com/jilieryuyi/go-headless/actions/runs/50489959458) remains in progress.

## Implementation plan

1. Add an isolated URL input-state regression test using the existing document parser and directionality resolver.
2. Run the focused test, then `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` locally when execution is available.
3. Record the test commit and inspect the exact-head cross-platform Go Test/Vet and CSS fuzz workflows.
4. Update the master plan and roadmap with progress and any CI failure details.

## Progress

- [x] Stage plan archived before implementation.
- [x] Add colocated URL input directionality regression cases in `css_test.go` (commit `1458e4758198f5cc1832ac13bff157efda5e3009`).
- [x] Verify exact-head Go Test/Vet passed on all three platforms.
- [ ] Verify bounded CSS fuzz completion.


## Validation
- [ ] Exact-head Go Test/Vet on Ubuntu, macOS, and Windows.
- [ ] Bounded CSS fuzz.
