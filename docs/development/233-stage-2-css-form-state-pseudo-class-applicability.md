# Stage 233 — CSS form-state pseudo-class applicability

## Goal

Tighten :checked, :default, :required, and :optional to their supported form-control types.

## Plan and progress

- [x] Audit pseudo-class element/type applicability.
- [x] Restrict input :checked to checkbox and radio controls.
- [x] Restrict :required/:optional to input types that support the required attribute, plus select and textarea.
- [x] Add colocated css_test.go coverage for mixed-case attributes, unsupported input types, unknown types, and composition.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- Empty or unknown input type values use the text fallback for this static matcher.
- This is static attribute-based matching; it does not model live checkedness, selectedness, form ownership, or browser state mutation.
- All CSS tests remain in root css_test.go.

## Commits

- Implementation: 25d7afade5fa047ae73115e33fb5eb3c902dd61a
- Tests: dea5bf6122b6dce1bd71d6fb72b1e3bbcac263c3

## Verification

- CI: pending initial lookup.
- No local test execution is claimed.

## CI status update

Initial workflow lookup:
- Implementation commit Go/Fuzz workflows: queried; see workflow run state in GitHub Actions for commit `25d7afade5fa047ae73115e33fb5eb3c902dd61a`.
- Test commit Go/Fuzz workflows: queried; see workflow run state in GitHub Actions for commit `dea5bf6122b6dce1bd71d6fb72b1e3bbcac263c3`.
- Validation remains pending until jobs complete; no local test execution is claimed.
