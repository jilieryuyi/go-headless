# Stage 720 — CSS :dir() form-control auto direction

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

## Context

The directionality resolver already reads the `value` attribute for `input dir=auto` and excludes nested textarea content from an ancestor's first-strong scan. A focused audit shows the root textarea itself is currently excluded from scanning too, even though a textarea with `dir=auto` derives its own directionality from its text value. This stage closes that distinction and expands regression coverage for form-control directionality.

## Scope and acceptance criteria

- [x] Resolve `textarea dir=auto` from its own text content.
- [x] Continue excluding nested textarea content from an ancestor `dir=auto` first-strong scan.
- [x] Resolve `input dir=auto` from its `value` attribute, not surrounding text nodes; restrict value-based directionality to text/search/tel/url/email states and invalid/missing type defaults.
- [x] Cover first-strong RTL/LTR, neutral-only fallback, and input type-state boundaries in root `css_test.go`.
- [ ] Keep all CSS tests in root `css_test.go`; production changes require a reproduced defect.
- [ ] Track exact-head Go Test/Vet and bounded CSS fuzz independently; CI failures do not block further work.

## Implementation plan

1. Audit `cssFirstStrongDirection` root-vs-descendant handling for input and textarea.
2. Add colocated tests for input value, textarea text, nested textarea exclusion, and neutral-only fallback.
3. Make the smallest production correction demonstrated by the new tests.
4. Verify matching through `:dir()`, functional composition, and computed style.
5. Update master plan, roadmap, and this stage record with commit and CI outcomes.

## Progress

- [x] Audited existing input value handling and nested textarea exclusion.
- [x] Archived Stage 720 plan before implementation.
- [x] Added input/textarea form-control directionality regressions to root `css_test.go` (commit `3e7bcc8f7adff4db5253c9f0e7ca3215ca3f696b`), including nested textarea exclusion and input type-state coverage.
- [x] Corrected root textarea scanning and input type-state handling in `css.go`.
- [x] Go Test/Vet run `50488260326` passed on Ubuntu, macOS, and Windows for the latest implementation/test head `96b3df5dc2e7117d9fdc96f6c81439258a3da958`.
- [ ] CSS fuzz run `50488260340` remains in progress.


## Implementation commits

- Production: `56592a824ec4d892a55f05965ad091f77b2239f8`, `69e19eb2e66374298d654c298be1126fb12072e5`.
- Regression tests: `3e7bcc8f7adff4db5253c9f0e7ca3215ca3f696b`.
- [x] Go Test/Vet run [50488093618](https://github.com/jilieryuyi/go-headless/actions/runs/50488093618) passed on Ubuntu, macOS, and Windows for the initial Stage 720 regression set.
- [ ] Follow-up nested-textarea regression commit `27c0b7654b524139abf52549357234acd4beef33` awaits its own CI run.
- [ ] Bounded CSS fuzz run [50488093620](https://github.com/jilieryuyi/go-headless/actions/runs/50488093620) remains in progress.

- Follow-up type-token correction: `16fb18b9453c5f14d8120982e601154804919f70`; whitespace-invalid regression: `96b3df5dc2e7117d9fdc96f6c81439258a3da958`.


## Latest validation checkpoint

- [x] The intermediate follow-up test commit `27c0b7654b524139abf52549357234acd4beef33` passed Go Test/Vet on Ubuntu, macOS, and Windows in run [50488193726](https://github.com/jilieryuyi/go-headless/actions/runs/50488193726).
- [x] Latest implementation/test head `96b3df5dc2e7117d9fdc96f6c81439258a3da958` Go Test/Vet run [50488260326](https://github.com/jilieryuyi/go-headless/actions/runs/50488260326) passed on all three platforms.
- [ ] Latest CSS fuzz run [50488260340](https://github.com/jilieryuyi/go-headless/actions/runs/50488260340) is in progress.


## Standards correction recorded in Stage 721

A follow-up audit against the current WHATWG HTML directionality algorithm found that the initial Stage 720 input-state classification was incomplete. The initial implementation incorrectly treated Hidden, Password, Submit Button, Reset Button, and Button states as non-auto-directionality states, and did not implement the special LTR directionality of an input in the Telephone state when `dir` is missing or invalid.

These behaviors are corrected in Stage 721:
- [Stage 721 plan and implementation](721-stage-2-css-dir-input-state-conformance.md)
- Production correction: `c141ba903633e99ec0f6c879d39298559b819d5c`
- Regression coverage: `ae0ecc6836a5686a3ec83c80e42094b902378761`, `3f2f8f0799dc6de9c6ea967610ab39938f36982f`, `732d2129e39f25d068df550794cddda423cb9de2`

Stage 720's original input-state acceptance criteria are superseded by Stage 721's spec-aligned criteria. Its textarea and nested-textarea fixes remain applicable.


## Validation closure (pre-Stage-721 head)

- [x] Go Test/Vet [50488260326](https://github.com/jilieryuyi/go-headless/actions/runs/50488260326) passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz [50488260340](https://github.com/jilieryuyi/go-headless/actions/runs/50488260340) completed successfully.
- [!] The original input type classification is superseded by the standards correction in [Stage 721](721-stage-2-css-dir-input-state-conformance.md).
