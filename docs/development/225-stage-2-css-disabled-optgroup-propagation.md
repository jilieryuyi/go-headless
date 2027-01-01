# Stage 225 — CSS disabled optgroup propagation

## Goal

Model the HTML disabled state of options inherited from a disabled optgroup.

## Plan and progress

- [x] Audit existing direct `:enabled` / `:disabled` matching and Stage 224 fieldset inheritance.
- [x] Add colocated tests for disabled optgroups, inherited option state, explicit option disabled attributes, and ordinary select-level options.
- [x] Match options as disabled when their parent optgroup has a disabled attribute.
- [x] Preserve direct option and optgroup disabled attributes.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Scope and semantics

- A disabled optgroup disables its option descendants for `:disabled` matching.
- An option with its own `disabled` attribute remains disabled regardless of its optgroup.
- A disabled select does not independently change each option's own disabled state; the select itself matches `:disabled`.
- Fieldset inheritance remains scoped to the supported form controls handled in Stage 224.
- CSS tests remain colocated in root `css_test.go`.

## Verification

- Implementation and test commits: pending.
- CI: pending; failures and queue delays do not block independent work.

## Implementation update

- Implementation commit: [`795257dbcfa967aad8b05a10a58e07f5f346d712`](https://github.com/jilieryuyi/go-headless/commit/795257dbcfa967aad8b05a10a58e07f5f346d712).
- Regression-test commit: [`c21f9f6ee8211e0aaf055488b0fba6d789b61301`](https://github.com/jilieryuyi/go-headless/commit/c21f9f6ee8211e0aaf055488b0fba6d789b61301).
- Roadmap and master-plan commits: `d291cae4dea3be4a607f555aa13d216c7138718b`, `26a4988a05e28992ab4cbdb7bc8ff7ec61ce5cfa`.
- Actions run `50287053875` (Go) was queued; fuzz run `50287053788` was in progress at the latest check.
- No completed test/vet result yet; Stage 225 remains validation-pending.

## CI progress update

- Go workflow run [`50287053875`](https://github.com/jilieryuyi/go-headless/actions/runs/50287053875): Ubuntu tests/vet passed; Windows job was still in progress; macOS remained queued at the latest check.
- CSS fuzz workflow run [`50287053788`](https://github.com/jilieryuyi/go-headless/actions/runs/50287053788) was still in progress.
- Follow-up test naming clarification: commit `adead21990c0ac4a766d18da42e20c76fc1d2b0a` renames the test element ID to make clear that a present `disabled="false"` boolean attribute still means disabled.
- Stage remains validation-pending until exact-head tests/vet and cross-platform CI finish.

## Latest verification check

- Exact follow-up test-head Go run [`50287168723`](https://github.com/jilieryuyi/go-headless/actions/runs/50287168723): Ubuntu and Windows tests/vet passed; macOS remained queued.
- CSS fuzz run `50287168635` was in progress.
- Stage 225 remains validation-pending until macOS and fuzz checks complete.
