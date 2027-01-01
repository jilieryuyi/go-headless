# Stage 1259 — border-box min-width overflow and auto margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover a border-box `min-width: 120%` constraint with paired auto margins.
- [x] Cover a negative fixed left margin combined with an auto right margin.
- [x] Verify conversion from 960px border-box minimum to 936px content width after 24px horizontal padding/borders.
- [x] Assert used margins, content origin, and preserved border/padding edges.
- [x] Keep related tests in the existing `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.
