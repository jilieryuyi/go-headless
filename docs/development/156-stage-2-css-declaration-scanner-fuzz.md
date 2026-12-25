# Stage 156 — CSS declaration scanner Fuzz and recovery boundaries

## Goal

Strengthen malformed inline-style declaration handling with bounded fuzzing. Ensure arbitrary and malformed declaration input never panics, repeated parsing is deterministic, and representative malformed components do not hide later valid declarations.

## Planned work

- [x] Add `FuzzCSSDeclarationScannerDeterminism` to root `css_test.go`.
- [x] Seed nested functions, brackets/braces, escaped delimiters, quoted semicolons/colons, comments, invalid UTF-8, and unterminated constructs.
- [x] Assert deterministic `ParseInlineStyle` output and skip inputs larger than 8 KiB without imposing unsupported CSS grammar assumptions.
- [ ] Add focused recovery regression tests only if fuzzing or audit reveals a reproducible defect.
- [x] Add a separate 30-second declaration-scanner Fuzz step to `.github/workflows/css-has-fuzz.yml`.
- [x] All four CSS Fuzz targets completed successfully for 30 seconds: [run 50253365931](https://github.com/jilieryuyi/go-headless/actions/runs/50253365931).
- [ ] Complete cross-platform Go tests/vet.
- [ ] Keep all CSS declaration tests together in root `css_test.go`; update the total plan and roadmap as work progresses.

## Progress

Plan created before implementation. Added deterministic `ParseInlineStyle` repeated-call comparison; no production-code change is made because no reproducible defect has been established yet.

## Validation

- [ ] New Go and CSS Fuzz workflows are queued: [Go run 50253326485](https://github.com/jilieryuyi/go-headless/actions/runs/50253326485), [CSS Fuzz run 50253360629](https://github.com/jilieryuyi/go-headless/actions/runs/50253360629).
- [x] Confirmed all four Fuzz targets actually executed and passed, including `FuzzCSSDeclarationScannerDeterminism`: [run 50253365931](https://github.com/jilieryuyi/go-headless/actions/runs/50253365931).
- [ ] Confirm cross-platform tests/vet pass for current branch.
