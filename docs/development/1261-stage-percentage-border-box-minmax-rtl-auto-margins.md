# Stage 1261 — percentage border-box min/max and RTL auto margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover percentage `min-width` overriding a smaller percentage `max-width` on a border-box with horizontal padding and borders.
- [x] Verify the 50% border-box minimum (400px) wins over the 25% maximum (200px), producing 376px content width and 200px auto margins in an 800px containing block.
- [x] Cover paired auto margins under RTL when a 120% width creates negative free space; the left auto margin absorbs -160px and the right is zero.
- [x] Cover a single left auto margin with a fixed 10px right margin under the same RTL overflow; left margin resolves to -170px.
- [x] Keep all cases in `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.


**Follow-up fix:** Corrected the initial document/body tree assertion in `TestLayoutPercentageBorderBoxMinOverMaxAndRTLAutoMargins`. The fixture contains two sibling top-level block containers (`.parent` and `.rtl-parent`), so `body.Children` must contain two entries; the previous assertion incorrectly expected one. No layout production code change. The reported failure occurred before any geometry assertions.
