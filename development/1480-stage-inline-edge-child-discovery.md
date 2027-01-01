# Stage 1480 — inline edge boundaries in in-flow child discovery

- [x] Add table-driven regression coverage for leading and trailing inline content.
- [x] Verify whitespace does not block first/last block-child discovery.
- [x] Verify inline content before a later block does not prevent that later block from being recognized as the last block child.
- [x] Keep tests in the existing `layout_test.go`; do not add a test file.
- [ ] Run focused and full local Go tests.
- CI results are intentionally ignored.

**Validation:** implementation and documentation committed; local test execution remains pending. Production layout code is unchanged.
