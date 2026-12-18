# Stage 239 — CSS readonly input type fallback in validity

## Goal

Apply the HTML Text state fallback consistently when deciding whether readonly inputs are barred from constraint validation, including empty and unrecognized type values.

## Plan and progress

- [x] Inspect constraint-validation candidate detection and existing readonly regression coverage.
- [x] Identify duplicated input type parsing that leaves empty/unknown values outside the readonly Text-state rule.
- [x] Reuse cssInputType and the Stage 238 text-entry type helper in candidate detection.
- [x] Add colocated css_test.go composition coverage for readonly required inputs with empty and unknown type values.
- [x] Ubuntu and Windows full tests and vet passed in run 50290249586.
- [ ] macOS remains queued; bounded CSS fuzz workflow run 50290249643 is still in progress.

## Scope

- Static HTML input type and readonly attributes only.
- Keep :required applicability independent from barred constraint-validation state.
- Keep tests in root css_test.go; do not duplicate CSS test files.
- CI failures are feedback, not a reason to stop the next increment.

## Commits

- Plan: 414f4ee668d88ba358ff13680e8ad91c44196350.
- Implementation: c2388e488d54255cfaf00c2f1cb9febb260db787
- Tests: e509c89a5d947b5b65c3a8f0b5ffecd15018583e.
- Verification: pending.
