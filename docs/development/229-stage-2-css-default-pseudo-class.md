# Stage 229 — CSS :default pseudo-class

## Goal

Add static matching for default checked controls, selected options, and a form's default submit button.

## Plan and progress

- [x] Audit existing checked-state matching and selector normalization.
- [x] Add root css_test.go coverage for checked checkbox/radio, selected option, first submit button, and negative cases.
- [x] Implement :default for checkbox/radio with checked attribute and option with selected attribute.
- [x] Identify the first submit-capable button/input in an ancestor form as that form's default submit button.
- [x] Add composition tests with :required, :enabled, :disabled, and :not().
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- Submit button association is limited to ancestor form ownership; explicit form= ownership and controls outside the form subtree are not modeled.
- For options, explicit selected attributes are modeled; implicit selectedness when a single-select has no selected option is not inferred.
- For checkbox/radio, default checkedness is based on the checked content attribute, not runtime checkedness.
- All CSS tests remain in root css_test.go.

## Verification

- Implementation, tests, and CI: pending. CI queue/failure does not block independent work.

## Implementation and CI update

- Implementation commit: [`b3bdaf63261c03d1a783c0de3631a9ec21b8c34c`](https://github.com/jilieryuyi/go-headless/commit/b3bdaf63261c03d1a783c0de3631a9ec21b8c34c).
- Regression tests: [`83d59bf7a005751fb5a8777b3c5ede235297981a`](https://github.com/jilieryuyi/go-headless/commit/83d59bf7a005751fb5a8777b3c5ede235297981a).
- Roadmap update: `976a60ff8bc5943817d49e7fef2512d386b058de`; master-plan update: `018710ecda47491e0101012f464909bd0c791416`.
- Go workflow [run `50287966339`](https://github.com/jilieryuyi/go-headless/actions/runs/50287966339) was queued when checked; CSS fuzz [run `50287966262`](https://github.com/jilieryuyi/go-headless/actions/runs/50287966262) was in progress.
- Exact test-head Go workflow [run `50287975209`](https://github.com/jilieryuyi/go-headless/actions/runs/50287975209) was queued; fuzz [run `50287975210`](https://github.com/jilieryuyi/go-headless/actions/runs/50287975210) was in progress.
- Latest plan-head did not report a separate workflow run at lookup time. No local test execution is claimed. Stage 229 remains validation-pending.
