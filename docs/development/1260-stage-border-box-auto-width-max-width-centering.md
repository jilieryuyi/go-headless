# Stage 1260 — border-box auto-width max-width centering

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover an auto-width border-box BFC with `max-width: 50%` and paired auto margins.
- [x] Verify the 400px border-box maximum is converted to 376px content width after 24px horizontal edges.
- [x] Assert the remaining 400px is distributed equally as 200px auto margins.
- [x] Assert content X=212px and preserve the 10px padding / 2px border on each side.
- [x] Reuse the existing `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.
