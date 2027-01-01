# Stage 285 — Aggregate validity and explicit form-owner isolation

## Goal

Verify that form-level `:valid` / `:invalid` aggregation follows each form-associated control's resolved form owner, not merely its DOM ancestor. Extend coverage beyond radio groups to ordinary required controls.

## Plan and progress

- [x] Audit aggregate validity traversal and `cssRadioFormOwner`.
- [x] Review existing form, fieldset, datalist, disabled, nested-fieldset, and external-radio-owner tests.
- [x] Add a colocated regression to `css_validity_container_test.go` for a descendant control explicitly owned by another form.
- [x] Verify that the ancestor form ignores the reassigned control and the explicit owner includes it.
- [x] Verify an ordinary external required control still contributes to its explicit owner.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Scope notes

This stage is limited to static parsed HTML form ownership and aggregate pseudo-class matching. It does not model script-driven reassociation or runtime validity state.

## Status

- Regression test committed; CI validation pending.

Test commit: [3019e26326c6c14137b536cbfe5a6b16c2e215e7](https://github.com/jilieryuyi/go-headless/commit/3019e26326c6c14137b536cbfe5a6b16c2e215e7).

## CI update

- Exact test commit: [3019e26326c6c14137b536cbfe5a6b16c2e215e7](https://github.com/jilieryuyi/go-headless/commit/3019e26326c6c14137b536cbfe5a6b16c2e215e7).
- Workflow run: [50308796301](https://github.com/jilieryuyi/go-headless/actions/runs/50308796301).
- Last checked: Ubuntu and Windows jobs in progress; macOS job queued. No platform result is claimed yet.

## CI update

- Exact test commit [3019e26326c6c14137b536cbfe5a6b16c2e215e7](https://github.com/jilieryuyi/go-headless/commit/3019e26326c6c14137b536cbfe5a6b16c2e215e7), run [50308796301](https://github.com/jilieryuyi/go-headless/actions/runs/50308796301): Ubuntu and Windows tests/vet passed; macOS remains queued.
