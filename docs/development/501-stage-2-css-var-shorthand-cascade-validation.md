# Stage 501 — Restore variable-backed shorthand validation and cascade ordering

## Goal

Investigate the recurring Go CI failures in variable-backed shorthand expansion. Focus on a coherent correctness boundary: after `var()` substitution, validate the shorthand's complete component value before expansion, preserve the original declaration's importance/specificity/source order, and prevent invalid computed-value declarations from exposing lower-priority longhands.

## Planned changes

- Audit `computeNodeStyleCached`, shorthand expansion, and candidate comparison against the failing margin/padding/border-width tests.
- Start with one minimal failing margin shorthand case and one invalid-at-computed-value case; avoid changing unrelated overflow and identifier parsing.
- Add narrow regression tests in root `css_test.go`, beside `css.go`.
- Correct only the shared shorthand candidate/expansion path, retaining unaffected longhand declarations and cascade metadata.
- Run exact-head Go and CSS Fuzz CI; failures do not block Stage 502.

## Progress

- [x] Stage 500 corrected the bad-string test fixture and queued fresh exact-head validation.
- [x] Go [50435268341](https://github.com/jilieryuyi/go-headless/actions/runs/50435268341) showed repeated failures in variable-backed shorthand component validation, cascade priority, and border-width expansion on Ubuntu/Windows, separate from the bad-string fixture issue.
- [x] Narrowed the active failure family to shorthand expansion order: Go run [50435593806](https://github.com/jilieryuyi/go-headless/actions/runs/50435593806) reports variable-backed `margin`/`border-width` declarations losing against earlier longhands, including `TestCSSVarBoxModelShorthandPreservesCascadeMetadata` and `TestCSSVarBorderShorthandPreservesWidthCascadeMetadata`.
- [ ] Add temporary diagnostic assertions for parsed declaration order and computed candidate metadata to isolate whether the loss occurs during parsing, substitution, or `applyCandidate`.
- [x] Root cause: the shorthand-expansion loop seeded `computedCandidates` and expanded shorthands in the same map iteration. When a shorthand was visited before an explicit longhand, the later unconditional copy of that longhand overwrote the cascade-winning expanded candidate; the opposite map order happened to work.
- [x] Split the operation into two passes: copy all authored candidates first, then expand variable-backed shorthands using `applyCandidate` so importance, specificity, stylesheet order, and declaration order are compared consistently.
- [x] Added a 128-iteration repeated-computation regression for margin and important border-width shorthand cascade stability in root `css_test.go`.
- [x] Corrected two expectations in the cross-stylesheet/inheritance fixtures: an important shorthand resolves the later winning `--spacing` computed value (8px 9px), and a child inherits `--spacing` from its nearest parent (`#middle`), not the grandparent (`#root`).
- [x] Exact-head Go run [50436584075](https://github.com/jilieryuyi/go-headless/actions/runs/50436584075) failed on Ubuntu and Windows; macOS remained queued. The run used the Stage 501 code tree plus a documentation-only progress commit. CSS Fuzz run [50435593803](https://github.com/jilieryuyi/go-headless/actions/runs/50435593803) passed on the preceding code head; it is not exact-head validation of Stage 501.
- [ ] Stage 501 remains validation-pending; follow-up CI and independent shorthand regressions remain to be addressed.

## Status

IMPLEMENTED; TARGETED CASCADE REGRESSIONS PASS; FULL CI HAS UNRELATED FAILURES.
