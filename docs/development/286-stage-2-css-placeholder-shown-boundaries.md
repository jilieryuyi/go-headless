# Stage 286 — Placeholder-shown type fallback and value boundaries

## Goal

Extend existing `:placeholder-shown` coverage without duplicating the baseline tests from earlier stages. Lock down input-type fallback and applicability, attribute-presence semantics, whitespace values, and independence from readonly/disabled state.

## Plan and progress

- [x] Audit the existing `:placeholder-shown` matcher and `isCSSInputTextEntryType` helper.
- [x] Confirm baseline empty/filled input, textarea, absent placeholder, and unsupported checkbox/number coverage already exists.
- [x] Add colocated boundary tests to `css_placeholder_test.go`.
- [x] Verify empty and unrecognized input type values fall back to the text state.
- [x] Verify date/time and other non-text-entry types do not match.
- [x] Verify empty placeholder attribute presence and whitespace in input/textarea values.
- [x] Verify readonly and disabled do not independently suppress `:placeholder-shown`.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Scope notes

Static parsed markup only. The tests do not attempt to model browser autofill, user editing, dirty-value flags, or script-mutated IDL values.

## Status

- Regression tests committed; CI validation pending.

Test commit: [30a79ce6f43f8d60e2e927b9640c51345f737d8a](https://github.com/jilieryuyi/go-headless/commit/30a79ce6f43f8d60e2e927b9640c51345f737d8a).

## CI update

- Exact final test commit: [30a79ce6f43f8d60e2e927b9640c51345f737d8a](https://github.com/jilieryuyi/go-headless/commit/30a79ce6f43f8d60e2e927b9640c51345f737d8a).
- Workflow run: [50309229888](https://github.com/jilieryuyi/go-headless/actions/runs/50309229888).
- Run was queued at the last check; platform jobs have not yet reported results.
