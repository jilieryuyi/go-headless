# Stage 235 — CSS range validity composition

## Goal

Make the supported static form-validity matcher treat an applicable numeric input outside its range as invalid, including when :out-of-range and :invalid are composed.

## Plan and progress

- [x] Inspect Stage 234 implementation and exact-head CI failures.
- [x] Identify the reproducible failure: :out-of-range:invalid does not currently compose for a numeric input outside its declared bounds.
- [ ] Update :valid / :invalid matching to account for the existing range applicability helper.
- [ ] Keep regression coverage in root css_test.go alongside the CSS module.
- [ ] Run focused and full Go tests/vet; record exact-head CI per platform.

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

- Plan/record: pending.
- Implementation: pending.
- Verification update: pending.
