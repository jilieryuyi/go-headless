# Stage 1540 — promoted overflow:clip through-strut inside an ancestor BFC

- [x] Add a regression where an `overflow:clip` wrapper with an empty descendant is promoted through two nested `display:contents` wrappers inside an ancestor `display:flow-root`.
- [x] Assert the promoted layout box retains the exact source DOM node.
- [x] Assert the ancestor BFC keeps its own top/bottom margin edges (+11px, +13px) and does not absorb the nested clip's through-strut.
- [x] Assert the nested clip retains its independent mixed-sign through-strut (+30px, -20px).
- [x] Keep the regression in the existing `layout_test.go`; no new test file.
- [ ] Run the focused regression and full local Go test suite.
- CI results are intentionally ignored.

**Validation:** test source and stage documentation committed. Local execution has not been performed in this environment; do not treat the regression as validated until the local test command passes.

**Commit:** `ce235f48d4cc4a8b93fdab5b49c736cbe807d446` (test source).
