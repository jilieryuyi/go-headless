# Stage 271 — Separate readonly-capable and placeholder-capable input types

## Goal

Separate the HTML input types that support `readonly` from the narrower set that can show placeholders. The current shared helper excludes date/time and number states for placeholder purposes, but is also used by `:read-write` and constraint-validation candidate detection, causing those independent semantics to be conflated.

## Plan and progress

- [x] Audit the shared helper and identify the cross-feature applicability bug.
- [ ] Add a dedicated readonly-capable input-type predicate: text, search, tel, url, email, password, date, month, week, time, datetime-local, and number.
- [ ] Preserve the HTML Text-state fallback for omitted, empty, and unrecognized type values.
- [ ] Use the new predicate for `:read-write` / `:read-only` and readonly constraint-validation barring.
- [ ] Keep placeholder-shown on its existing narrower set (text/search/tel/url/email/password and fallback).
- [ ] Add colocated tests in `css_editability_test.go` and `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Added `isCSSInputReadonlyApplicable`, separate from the narrower placeholder-capable type helper.
- [x] Included text/search/tel/url/email/password/date/month/week/time/datetime-local/number; excluded hidden/range/color/checkbox/radio/file/submit/image/reset/button.
- [x] Preserved omitted/empty/unknown input type fallback to the Text state.
- [x] Updated `:read-write` / `:read-only` matching and readonly constraint-validation candidate detection.
- [x] Kept `:placeholder-shown` behavior on its existing narrower type set.
- [x] Added colocated coverage in `css_editability_test.go` and `css_validity_container_test.go`.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [0820600e355f234154b94ec801fa62fd98d56503](https://github.com/jilieryuyi/go-headless/commit/0820600e355f234154b94ec801fa62fd98d56503).
Editability test commit: [036b2daff3e8f6364f8ffa7ace28a8513564f54b](https://github.com/jilieryuyi/go-headless/commit/036b2daff3e8f6364f8ffa7ace28a8513564f54b).
Validity test commit: [048cbd6c95436217250faa8a4c91971d48514429](https://github.com/jilieryuyi/go-headless/commit/048cbd6c95436217250faa8a4c91971d48514429).

## Standards references

- [HTML Standard — readonly and read-write states](https://html.spec.whatwg.org/multipage/semantics-other.html).
- [MDN — readonly attribute supported input types](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/readonly).

## CI diagnosis and correction

The first exact-head Go run [50303447971](https://github.com/jilieryuyi/go-headless/actions/runs/50303447971) exposed an older `css_test.go` expectation that classified `type=number` as read-only. The HTML Standard lists number among input types to which `readonly` applies, so the new matcher behavior is correct and the legacy regression expectation was stale. Updated the existing test to expect `#number:read-write` when no readonly attribute is present.

- [x] Update the legacy `css_test.go` assertion to reflect readonly applicability for number inputs.
- [ ] Re-run focused/full tests, vet, and exact-head cross-platform CI.

Correction commit: [4081100fd55992217dd34a96407fea14d10b1eaa](https://github.com/jilieryuyi/go-headless/commit/4081100fd55992217dd34a96407fea14d10b1eaa).

## CI update

- [x] Exact-head run [50303616167](https://github.com/jilieryuyi/go-headless/actions/runs/50303616167): Ubuntu and Windows full tests and vet passed.
- [ ] macOS was queued at last check.

## Standards correction

Stage 277 clarifies a distinction in Stage 271: the readonly-capable type predicate remains correct for `:read-only` / `:read-write`, but constraint-validation barring is unconditional for any input carrying the `readonly` attribute, even when that attribute does not apply to the input type. See [HTML Standard readonly rule](https://html.spec.whatwg.org/multipage/input.html#attr-input-readonly).
