# Stage 266 — Multiple-value email constraint validation

## Goal

Model the static `type=email multiple` constraint: each comma-separated address must be non-empty and individually valid, with surrounding ASCII whitespace ignored for each address.

## Plan and progress

- [x] Audit the current email check; it validates a single string and does not split `multiple` values.
- [ ] Parse comma-separated values when `multiple` is present.
- [ ] Reject empty members and malformed addresses while retaining single-value behavior.
- [ ] Add colocated control and aggregate form tests in `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.
