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
- [ ] Implement and test the narrow correction.
- [ ] Record exact-head CI outcomes.

## Status

IN PROGRESS; DIAGNOSTICS SHOW MARGIN SHORTHAND RESOLVES CORRECTLY IN THE LATEST RUN, BORDER-WIDTH CASCADE STILL NEEDS ISOLATION.
