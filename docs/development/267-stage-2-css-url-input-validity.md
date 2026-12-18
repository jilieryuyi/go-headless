# Stage 267 — URL input type static validity

## Goal

Replace the weak `type=url` substring check with structured absolute-URL validation. Preserve opaque and custom-scheme URLs while rejecting malformed input and incomplete network URLs.

## Plan and progress

- [x] Audit the existing `strings.Contains(value, "://")` check and identify malformed values it accepts.
- [ ] Parse absolute URLs and validate network-scheme hosts.
- [ ] Reject whitespace and malformed percent escapes.
- [ ] Add colocated control/form aggregate tests in `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.
