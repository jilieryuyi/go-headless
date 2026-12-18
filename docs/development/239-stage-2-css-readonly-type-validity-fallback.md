# Stage 239 — CSS readonly input type fallback in validity

## Goal

Apply the HTML Text state fallback consistently when deciding whether readonly inputs are barred from constraint validation, including empty and unrecognized type values.

## Plan and progress

- [x] Inspect constraint-validation candidate detection and existing readonly regression coverage.
- [x] Identify duplicated input type parsing that leaves empty/unknown values outside the readonly Text-state rule.
- [ ] Reuse cssInputType and the Stage 238 text-entry type helper in candidate detection.
- [ ] Add colocated css_test.go composition coverage for readonly required inputs with empty and unknown type values.
- [ ] Run focused/full tests and vet; record exact-head cross-platform CI.

## Scope

- Static HTML input type and readonly attributes only.
- Keep :required applicability independent from barred constraint-validation state.
- Keep tests in root css_test.go; do not duplicate CSS test files.
- CI failures are feedback, not a reason to stop the next increment.

## Commits

- Plan: pending.
- Implementation/tests: pending.
- Verification: pending.
