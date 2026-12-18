# Stage 274 — HTML floating-point syntax for numeric validity

## Goal

Use HTML's floating-point token grammar for static number/range validity rather than accepting every spelling supported by Go's `strconv.ParseFloat`. HTML numeric tokens are decimal forms with an optional exponent; they do not include `NaN`, `Inf`, hexadecimal floating-point syntax, or a leading plus sign.

## Plan and progress

- [x] Audit `strconv.ParseFloat` call sites in numeric validity and identify broader-than-HTML accepted spellings.
- [ ] Implement a shared parser for HTML floating-point tokens, including HTML ASCII-whitespace handling and finite-result checks.
- [ ] Use it for number/range values and min/max bounds in `isCSSInputInRange`.
- [ ] Preserve exact `big.Rat` step mismatch calculations; reject invalid tokens as values/bases rather than coercing them.
- [ ] Add colocated tests in `css_validity_container_test.go` and `css_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards reference

- [HTML Standard — valid floating-point number](https://html.spec.whatwg.org/multipage/common-microsyntaxes.html#valid-floating-point-number).
- [HTML Standard — Range state](https://html.spec.whatwg.org/multipage/input.html#range-state-(type=range)).

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Added `parseCSSHTMLFloatingPointRat` with HTML decimal/exponent token validation and exact rational output.
- [x] Added finite float conversion for range comparisons; overflow to infinity is rejected.
- [x] Replaced broad Go float parsing for number/range `:in-range` values and bounds.
- [x] Applied the same HTML grammar to number/range step values, min bases, and step bases while preserving exact rational arithmetic.
- [x] Added colocated tests for decimals, exponent notation, ASCII whitespace, leading plus, NaN/Inf, hex floats, malformed exponents, and invalid step tokens.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commits: [de7b6d56dfad8ba23bd246a20f07730aae850dc9](https://github.com/jilieryuyi/go-headless/commit/de7b6d56dfad8ba23bd246a20f07730aae850dc9), [f81802ca0754aa2d8115489bb06209a227bd0165](https://github.com/jilieryuyi/go-headless/commit/f81802ca0754aa2d8115489bb06209a227bd0165).
Test commits: [3ab88a8b233a4bd566e3b3fc1a1508c340095e78](https://github.com/jilieryuyi/go-headless/commit/3ab88a8b233a4bd566e3b3fc1a1508c340095e78), [8aa9489e68ee00d983729ed8b9e0d3cc598ade7c](https://github.com/jilieryuyi/go-headless/commit/8aa9489e68ee00d983729ed8b9e0d3cc598ade7c).

## CI update

- [x] Exact-head run [50304865428](https://github.com/jilieryuyi/go-headless/actions/runs/50304865428): Ubuntu and Windows full tests and vet passed.
- [ ] macOS remained queued at last check.

## CI update

- [x] Exact-head run [50304865428](https://github.com/jilieryuyi/go-headless/actions/runs/50304865428): Ubuntu and Windows full tests and vet passed.
- [ ] macOS remained queued at last check.
