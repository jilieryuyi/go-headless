# Stage 743 — CSS `:dir()` nested `bdi` attribute mutation isolation

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz running**

## Context

Stage 742 covers text-node mutations across nested `bdi` boundaries. This stage complements it by changing the nested `bdi`'s own `dir` attribute between missing, explicit `ltr`, and explicit `rtl` states, then restoring automatic directionality. The ancestor's first-strong scan must continue to exclude the nested `bdi` regardless of its local direction state.

## Scope and acceptance criteria

- [ ] Start with a neutral-only outer `bdi` and an RTL nested `bdi`; verify outer LTR fallback and inner RTL.
- [ ] Mutate nested `dir` to explicit `ltr` and `rtl`; verify only the nested element's own `:dir()` result changes.
- [ ] Remove the nested `dir` attribute and verify automatic first-strong directionality resumes.
- [ ] Change nested text to LTR and verify the ancestor's neutral-only fallback remains LTR.
- [ ] Keep tests in root `css_test.go`; change `css.go` only if a test reproduces a mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop subsequent work.

## Implementation plan

1. Archive this plan before modifying tests.
2. Add a focused nested-`bdi` attribute-mutation regression next to the existing live-mutation tests.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [x] Add nested-`bdi` attribute-mutation regression in root `css_test.go` (test commit `4a02de8f387c63d8d6d8e7925eabfcc3aa58c0e1`).
- [ ] Record exact-head CI outcomes.


## CI

- [x] Go Test/Vet [50493966546](https://github.com/jilieryuyi/go-headless/actions/runs/50493966546) passed.
- [ ] CSS fuzz [50493966566](https://github.com/jilieryuyi/go-headless/actions/runs/50493966566) running.
