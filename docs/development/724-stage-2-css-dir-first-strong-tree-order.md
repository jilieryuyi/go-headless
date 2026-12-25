# Stage 724 — CSS :dir() first-strong traversal and bidi formatting controls

**Status: COMPLETE — Go Test/Vet and CSS fuzz passed**

## Context

The directionality resolver now follows HTML's input-state and foreign-namespace rules. The remaining high-value regression area is the first-strong traversal itself: it must use tree order across text nodes, skip neutral-only text nodes, and stop at the first strong bidi character rather than choosing a later opposing character. Bidi formatting/isolation controls are not strong L/R/AL characters and must not mask the first actual strong character.

Reference: [WHATWG HTML — text node directionality and contained text auto directionality](https://html.spec.whatwg.org/multipage/dom.html#the-dir-attribute).

## Scope and acceptance criteria

- [ ] Verify first strong LTR wins over a later RTL character in the same text node.
- [ ] Verify first strong RTL wins over a later LTR character in the same text node.
- [ ] Verify neutral-only text nodes do not stop traversal before a later strong text node.
- [ ] Verify traversal follows descendant tree order and stops at the first text node with a strong character.
- [ ] Verify bidi formatting/isolation controls preceding strong text do not become a false direction result.
- [ ] Preserve existing exclusions for nested `bdi`, valid HTML `dir` scopes, script/style/textarea.
- [ ] Keep CSS regression tests in root `css_test.go`; production changes only for reproduced failures.
- [ ] Track exact-head Go Test/Vet and bounded CSS fuzz independently.

## Implementation plan

1. Add compact `dir=auto` fixtures covering competing strong characters, neutral-only nodes, and bidi controls.
2. Assert `:dir(ltr)` / `:dir(rtl)` outcomes directly and through existing selector matching.
3. If tests expose a traversal defect, make the smallest correction in `cssFirstStrongInText` or `cssFirstStrongDirection`.
4. Keep tests colocated in root `css_test.go`.
5. Update master plan, roadmap, and this record with commits and CI outcomes.

## Progress

- [x] Audited current first-strong helper and HTML text-node directionality algorithm.
- [x] Archived Stage 724 plan before implementation.
- [x] Add first-strong ordering, neutral-node traversal, and bidi-control regressions in root `css_test.go` (commit `f4aeb515c8d2ac432943c48b92df19c1088ddfca`).
- [x] No production change was required; current first-strong traversal already follows the tested tree-order behavior.
- [x] Go Test/Vet run `50489079467` passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz run `50489079461` passed all five bounded fuzz steps.

CI failures or delays do not block unrelated development increments.


## Validation
- [x] Exact-head Go Test/Vet on Ubuntu, macOS, and Windows in run `50489079467`.
- [x] Bounded CSS fuzz in run `50489079461` passed all five steps.


## Validation checkpoint
- [x] Go Test/Vet [50489079467](https://github.com/jilieryuyi/go-headless/actions/runs/50489079467) passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz [50489079461](https://github.com/jilieryuyi/go-headless/actions/runs/50489079461) completed successfully.
