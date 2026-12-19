# Stage 727 — CSS :dir(auto) URL input-state regression coverage

**Status: PLANNED**

## Context

Stages 720–726 established the bounded HTML directionality implementation, including input-state handling, HTML/foreign namespace boundaries, subtree exclusions, and first-strong traversal. The existing regression matrix covers several text-entry states but does not explicitly pin the HTML URL input state. This stage closes that test gap without broadening the supported CSS/HTML compatibility claim.

## Scope and acceptance criteria

- [ ] Verify an HTML `input type=url dir=auto` resolves from the first strong character in its `value`.
- [ ] Verify neutral-only URL values fall back to LTR.
- [ ] Verify type keyword matching is ASCII case-insensitive.
- [ ] Verify missing/invalid `dir` on URL input inherits normally (unlike the Telephone-state LTR exception).
- [ ] Keep all CSS tests in root `css_test.go`; only change `css.go` if a reproduced defect requires it.
- [ ] Record exact-head Go Test/Vet and bounded CSS fuzz outcomes; CI failures or delays do not block subsequent increments.

## Implementation plan

1. Add an isolated URL input-state regression test using the existing document parser and directionality resolver.
2. Run the focused test, then `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` locally when execution is available.
3. Record the test commit and inspect the exact-head cross-platform Go Test/Vet and CSS fuzz workflows.
4. Update the master plan and roadmap with progress and any CI failure details.

## Progress

- [x] Stage plan archived before implementation.
- [ ] Add colocated URL input directionality regression cases.
- [ ] Verify exact-head CI and update this record.
