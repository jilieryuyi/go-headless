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
