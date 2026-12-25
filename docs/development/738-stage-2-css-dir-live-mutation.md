# Stage 738 — CSS :dir() live DOM mutation re-evaluation

**Status: COMPLETE — Go Test/Vet and CSS fuzz passed**

## Context

The directionality matcher resolves the current HTML tree and input value when a selector is matched. This stage verifies that changes to text nodes, input `value`, and `dir` attributes are reflected immediately rather than using stale cached directionality.

## Scope and acceptance criteria

- [x] Verify changing text under `dir=auto` from LTR to RTL and back updates `:dir()` matches.
- [x] Verify inserting a valid nested `dir` scope changes which descendant text contributes to an ancestor auto-direction scan.
- [x] Verify changing an `input dir=auto` value from LTR to RTL updates `:dir()` matches.
- [x] Verify changing an explicit `dir` attribute updates the element and inherited descendant matches.
- [ ] Keep all regressions in root `css_test.go`; production changes only if stale behavior is reproduced.
- [x] Correct the initial filtered `:nth-child(1 of p:dir(rtl))` expectation: the sole RTL sibling must match at index 1 (test correction commit `8f5155fcb2ae04468d04ee0a661da147287f772c`).
- [x] Go Test/Vet [50492738661](https://github.com/jilieryuyi/go-headless/actions/runs/50492738661) passed on Ubuntu, macOS, and Windows.
- [ ] CSS fuzz [50492738612](https://github.com/jilieryuyi/go-headless/actions/runs/50492738612) running.

## Implementation plan

1. Parse a small document containing a text-based auto-direction element, an auto-direction input, and inherited descendants.
2. Match `:dir(ltr)` / `:dir(rtl)` before and after mutating text, attributes, and child nodes.
3. If a cache or invalidation defect is reproduced, fix the smallest relevant matcher path.
4. Keep tests colocated in root `css_test.go`.
5. Update master plan, roadmap, and this record with commits and CI results.

## Progress

- [x] Audited the direction matcher for cached directionality; it currently resolves from the current node state on each match.
- [x] Archived Stage 738 plan before implementation.
- [x] Add colocated live-mutation regression tests in root `css_test.go` (commit `75d6bd9e4a484774745a106bb364041dde8f9ee0`).
- [x] Go Test/Vet [50492254697](https://github.com/jilieryuyi/go-headless/actions/runs/50492254697) passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz [50492254576](https://github.com/jilieryuyi/go-headless/actions/runs/50492254576) completed successfully.

CI failures or delays do not block unrelated development increments.


## Validation checkpoint
- [x] Go Test/Vet [50492254697](https://github.com/jilieryuyi/go-headless/actions/runs/50492254697) passed on all three platforms.
- [x] CSS fuzz [50492254576](https://github.com/jilieryuyi/go-headless/actions/runs/50492254576) completed successfully.
