# Stage 146 — CSS attribute-selector boundary audit

## Goal

Audit and harden the supported CSS attribute-selector parser boundaries used by ordinary selectors and `:has()` relative selectors. Preserve the current explicitly partial compatibility scope.

## Planned work

- [x] Inspect attribute-selector tokenization and matching implementation before changing behavior.
- [x] Add root `css_test.go` table-driven coverage for empty quoted/unquoted values and each supported attribute operator.
- [x] Cover case-sensitivity flags and invalid/duplicate/trailing flag tokens; assert the documented supported behavior rather than assuming unsupported syntax.
- [x] Cover escaped closing brackets, escaped quotes, and delimiter-looking bytes inside quoted values.
- [x] Cover malformed/unclosed brackets and invalid operator/value combinations; verify invalid selectors are rejected without panic.
- [x] Extend/verify the existing CSS selector Fuzz seed corpus for escaped attribute names, escaped values, comment-like content, and malformed delimiters.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`; verify exact-head cross-platform CI and bounded Fuzz before marking complete.

## Implementation constraints

- Keep all CSS selector and `:has()` tests in the root `css_test.go` beside the root CSS implementation.
- Do not change production parsing unless a regression test demonstrates a concrete defect.
- Do not broaden the public compatibility claim beyond the cases actually implemented and tested.

## Implementation

The source audit confirmed that the current parser supports presence, exact, whitespace-token, language-prefix, prefix, suffix, and substring operators; optional `i`/`s` flags; quoted strings and CSS escapes. Empty values are accepted for equality but intentionally do not match `^=`, `$=`, or `*=`. Unsupported/malformed suffixes are rejected.

Added colocated table-driven coverage to root `css_test.go` for all of the above, including malformed operators/flags, escaped attribute-name delimiters, escaped quotes, and comment-like text inside quoted values. No production code changed: the audit and regression cases did not yet demonstrate a production defect.

## Verification

- Push commit: `277e19c94d96e1aac6e4ebb3b2a6f59f24004065`.
- Go CI run [50245086413](https://github.com/jilieryuyi/go-headless/actions/runs/50245086413): queued at record time.
- Bounded CSS relative-selector Fuzz run [50245086501](https://github.com/jilieryuyi/go-headless/actions/runs/50245086501): queued at record time.
- Local test/vet commands are not available through the repository connector; do not mark verification complete until Actions reports the result.

## Progress

<badge color="warning">IMPLEMENTED — VERIFICATION PENDING</badge> Parser audit and colocated regression tests are committed. CI and Fuzz remain pending.


## CI feedback and correction

The first CI attempt on the initial test commit exposed test expectation issues (not production parser failures): empty unquoted values and unquoted values containing whitespace are rejected during selector parsing, while whitespace after the attribute operator is valid CSS syntax. The tests were corrected in follow-up commit `bb68ae58b1d1384517a4dcd92e0f0f3f8a1864fa`. The escaped attribute-name fixture was also corrected to use a single CSS escape introducer.

The first run [50245086413](https://github.com/jilieryuyi/go-headless/actions/runs/50245086413) therefore failed on the initial test commit `277e19c`. It is not evidence of a production regression. The corrected head still requires fresh exact-head CI; the prior bounded Fuzz run [50245086501](https://github.com/jilieryuyi/go-headless/actions/runs/50245086501) was still running at the last check and targets the earlier test commit.


## Latest correction and verification

A second CI pass isolated one remaining fixture typo: the CSS hexadecimal escape was authored with two backslashes rather than one. Corrected in commit `4ea2d2542e28f6aa42eca026bd15d22bf582f1d3`. Exact-head verification is now running:
- Go cross-platform test/vet: [run 50245277378](https://github.com/jilieryuyi/go-headless/actions/runs/50245277378).
- Bounded relative-selector Fuzz: [run 50245277277](https://github.com/jilieryuyi/go-headless/actions/runs/50245277277).

Stage remains verification-pending until both workflows finish successfully.


## Production defect found and fixed

The escaped-name fixture exposed a real normalization/matching defect: a CSS hexadecimal escape decoding to `]` was emitted as a literal closing bracket in the normalized selector. The attribute-selector scanner then treated it as the end of the selector, and matching could not resolve the escaped attribute name.

Fixed in `css.go` commit `4662b8be0b23df599bb7ac943bacc818adcc9940`:
- Preserve decoded closing brackets as a CSS hexadecimal escape in normalized attribute names.
- Decode the normalized attribute name before comparing it with DOM attribute names.
- Keep the implementation scoped to attribute-name serialization and matching.

The regression remains colocated in root `css_test.go`. Exact-head test/vet and Fuzz verification for this production fix are still required. Previous test runs [50245277378](https://github.com/jilieryuyi/go-headless/actions/runs/50245277378) failed on the test that exposed this defect; they are not passing verification.


## Final implementation and verification update

The initial “no production code” assessment was superseded after CI exposed the escaped closing-bracket defect. The production fix is in `css.go` commit `4662b8be0b23df599bb7ac943bacc818adcc9940`, with the regression and related boundary cases in root `css_test.go`.

Exact-head Go CI [run 50245366559](https://github.com/jilieryuyi/go-headless/actions/runs/50245366559) completed successfully on Ubuntu, macOS, and Windows; each platform passed tests and vet. Bounded relative-selector Fuzz [run 50245366520](https://github.com/jilieryuyi/go-headless/actions/runs/50245366520) was still running at the last check. Stage status: **implementation complete; final Fuzz verification pending**.


## Closure

Bounded relative-selector Fuzz [run 50245366520](https://github.com/jilieryuyi/go-headless/actions/runs/50245366520) completed successfully. Together with cross-platform test/vet [run 50245366559](https://github.com/jilieryuyi/go-headless/actions/runs/50245366559), all Stage 146 exit checks are satisfied. Stage 146 is **complete**.
