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
