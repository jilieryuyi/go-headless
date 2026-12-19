# Stage 737 — CSS `:dir()` default-`auto` behavior for `bdi`

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

## Context

HTML `bdi` elements default to automatic directionality even when the `dir` attribute is omitted. Existing CSS directionality fixtures cover non-empty Hebrew content and inherited descendant behavior, but do not explicitly cover empty or neutral-only `bdi` content inside an RTL ancestor. The HTML directionality algorithm falls back to LTR when automatic directionality finds no strong character.

## Scope and acceptance criteria

- [x] Add selector integration fixtures for empty and neutral-only `bdi` elements nested under an RTL ancestor.
- [x] Verify both match `:dir(ltr)` and do not match `:dir(rtl)`.
- [x] Add mixed-script and neutral-prefix cases to lock down first-strong behavior for the default-`auto` `bdi` state.
- [x] Keep all regressions in root `css_test.go`; no production mismatch was reproduced.
- [ ] Track Go Test/Vet and CSS fuzz independently; do not block later work on CI delays or failures.

## Implementation plan

1. Archive this plan before modifying tests.
2. Extend the existing CSS directionality integration fixture and selector expectation table.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [x] Add default-`auto` `bdi` fallback and ordering cases in root `css_test.go` (test commit `dde09013da91a767c9547f1a3f856aa0a600f084`).
- [x] Go Test/Vet [50491978586](https://github.com/jilieryuyi/go-headless/actions/runs/50491978586) passed on Ubuntu, macOS, and Windows.
- [ ] CSS fuzz [50491978574](https://github.com/jilieryuyi/go-headless/actions/runs/50491978574) remains in progress.


## CI

- [ ] Go Test/Vet [50491978586](https://github.com/jilieryuyi/go-headless/actions/runs/50491978586) running.
- [ ] CSS fuzz [50491978574](https://github.com/jilieryuyi/go-headless/actions/runs/50491978574) running.


## Validation checkpoint
- [ ] Go Test/Vet [50491978586](https://github.com/jilieryuyi/go-headless/actions/runs/50491978586): Ubuntu passed; macOS and Windows are still running.
- [ ] CSS fuzz [50491978574](https://github.com/jilieryuyi/go-headless/actions/runs/50491978574) is still running.
