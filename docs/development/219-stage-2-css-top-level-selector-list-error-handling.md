# Stage 219 — Top-level CSS selector-list recovery

## Goal

Preserve the repository's established forgiving behavior for comma-separated top-level selector lists while ensuring malformed branches do not prevent valid branches from being used.

## Plan and progress

- [x] Audit selector-list parsing and existing compatibility tests.
- [x] Add root `css_test.go` coverage for invalid middle/trailing branches and valid-branch recovery.
- [x] Confirm stylesheet rule headers and top-level `findCSSMatch` queries both retain valid branches and skip invalid branches.
- [x] Preserve forgiving `:is()` / `:where()` behavior and existing unforgiving `:not()` / `:has()` behavior.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## Compatibility decision

- Existing project tests explicitly require recovery from malformed top-level selector-list members, including empty members and invalid combinator branches.
- An attempted switch to all-or-nothing parsing caused regressions in CSS selector matching and layout rule application; it was reverted rather than changing established behavior.
- The top-level parser therefore remains forgiving, consistent with this repository's current contract.
- New regression tests keep this recovery behavior explicit.
- Test commits: `4687b027abb8decbab27640cf11ecbf74e13b240` (initial strict-contract tests), `3b241f70106bee0f46e982295e971b505c1c9cfe` (corrected recovery tests).
- Compatibility fix commit: `466f97ce93a82acd4a9c8d30e83606529bf717dd`.
- Initial exact-head CI run `50284326485` failed due to conflicts with pre-existing forgiving-list compatibility tests; the strict behavior was reverted.
- An intermediate recovery-test run exposed only an incorrect test expectation for the number of valid branches; corrected in commit `cb335376de4bdc03dfdf1c8b3a1fc00c8af356be`.
- Corrected exact-head Go CI run [50284961124](https://github.com/jilieryuyi/go-headless/actions/runs/50284961124): Ubuntu and Windows tests/vet passed; macOS remains queued.
