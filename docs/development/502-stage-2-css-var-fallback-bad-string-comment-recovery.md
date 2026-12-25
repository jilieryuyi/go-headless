# Stage 502 supplement — CSS string/comment boundary recovery

This issue is incorporated into the canonical [Stage 502 record](502-stage-2-css-empty-custom-property-values.md).

- [x] Fixed `findCSSBlockEnd` to process escapes and quoted-string state before recognizing comments.
- [x] Added `TestCSSBlockEndPreservesCommentMarkersInsideStrings` beside `css.go` in root `css_test.go`.
- [x] Corrected the regression's closing-brace index expectation in commit `b9b392facb1b63225ae8dd7ddf8b4f0da68c55b9`.
- [ ] Exact-head Go/CSS Fuzz validation remains pending.
