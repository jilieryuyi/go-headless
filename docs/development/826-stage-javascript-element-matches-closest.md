# Stage 826 — JavaScript Element matches and closest bridge

**Status: implementation and regression tests committed; verification pending**

## Context

The Go Element API already provides `Matches(selector)` and `Closest(selector)`, but the JavaScript Element bridge does not expose these selector helpers. Exposing them completes a useful part of the element-level selector workflow and allows page scripts to inspect an existing element or walk to its nearest matching ancestor.

## Scope

- Expose `Element.matches(selector)`, returning a JavaScript boolean.
- Expose `Element.closest(selector)`, returning the nearest matching bridged Element or null.
- Require the selector argument and throw TypeError when omitted.
- Preserve the existing Go selector subset and self-inclusive closest behavior.
- Add Page.Eval integration tests in root page_test.go.

## Acceptance criteria

- [ ] matches returns true/false for supported matching/non-matching selectors.
- [ ] closest checks the current element before ancestors and returns null when none match.
- [ ] Missing selector arguments throw TypeError.
- [ ] Returned closest element preserves bridge identity.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Verification and exact-head Actions state are recorded; CI remains non-blocking.

## Execution plan

1. Add the two methods to the JavaScript Element bridge with required-argument checks.
2. Add integration coverage for self match, ancestor match, no match, identity, and missing arguments.
3. Run focused/full/race tests and vet where available; inspect Actions independently.
4. Update stage, master plan, and roadmap.

## Progress log

- 2026-12-20: Confirmed `Element.Matches` and `Element.Closest` exist in document.go but are not currently exposed from javascript.go.


## Implementation checkpoint

- Regression tests: [ac64b5f](https://github.com/jilieryuyi/go-headless/commit/ac64b5f98c16ae70078a156c2afb75db127a7c00) in root page_test.go.
- JavaScript bridge implementation: [12403b6](https://github.com/jilieryuyi/go-headless/commit/12403b63ac932e19ff82b00f2073f56da9592373) in javascript.go.
- Tests cover missing arguments, self matching, non-matching selectors, closest ancestor lookup, and null when no ancestor matches.
- Focused/full/race tests and vet have not been run locally. Exact-head Actions result pending; CI remains non-blocking.
