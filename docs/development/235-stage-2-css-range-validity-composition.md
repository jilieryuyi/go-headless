# Stage 235 — CSS range validity composition

## Goal

Make the supported static form-validity matcher treat an applicable numeric input outside its range as invalid, including when :out-of-range and :invalid are composed.

## Plan and progress

- [x] Inspect Stage 234 implementation and exact-head CI failures.
- [x] Identify the reproducible failure: :out-of-range:invalid does not currently compose for a numeric input outside its declared bounds.
- [x] Update :valid / :invalid matching to account for the existing range applicability helper.
- [x] Reuse the existing colocated css_test.go composition regression; no duplicate test file was introduced.
- [x] Confirm the original range-composition failure no longer appears in subsequent full-suite CI logs.
- [ ] Complete exact-head cross-platform CI; the implementation commit's run 50289233933 was blocked by separate test-fixture failures, while descendant run 50289453012 passed Ubuntu tests/vet.

## Scope and limitations

- This stage reuses the existing bounded numeric :in-range / :out-of-range evaluator.
- It does not implement the full HTML constraint-validation algorithm, step mismatch, pattern, length, or all input-type grammars.
- Existing unrelated CI failures in :checked tests are tracked separately and must not block this increment.

## Baseline evidence

- Stage 234 test commit: ce0b2a4a2bb95a126d5fee4ddc2d471f05876c05.
- Go workflow run: https://github.com/jilieryuyi/go-headless/actions/runs/50288967706.
- Ubuntu and Windows failed with three assertions: two :checked regressions and one :out-of-range:invalid composition regression. macOS was queued at inspection.
- No local execution is claimed.

## Commits

- Plan/record: 8f89d0bdef2cec2c8e01b73af4e7cad8180985f4.
- Implementation: 1c489aff17c591dc63eeff149fd5a90b3e860577.
- Verification update: range-composition assertion resolved; Ubuntu full tests/vet passed on descendant commit 85dc645b012ee11c005cf054f05c410962ed296b in run 50289453012. Windows in progress; macOS queued.
