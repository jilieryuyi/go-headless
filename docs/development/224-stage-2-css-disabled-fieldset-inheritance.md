# Stage 224 — CSS disabled fieldset inheritance

## Goal

Implement disabled-state propagation from an ancestor `fieldset[disabled]`, including the first direct `legend` child exception.

## Plan and progress

- [x] Audit the Stage 223 direct-attribute matcher and identify supported controls affected by disabled fieldsets.
- [x] Add colocated `css_test.go` coverage for descendants, nested descendants, nested content in the first legend, later legends, and controls outside the fieldset.
- [x] Implement ancestor fieldset disabled-state propagation.
- [x] Exempt descendants of the first direct legend element child.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Scope

- Inherited fieldset disabledness is applied to button, input, select, and textarea controls.
- The fieldset's own `disabled` attribute remains handled directly.
- Option/optgroup inheritance and propagation are tracked separately in Stage 225.
- All CSS regression tests remain in root `css_test.go`.

## Verification

- Implementation and test commits: pending.
- CI: pending. CI delays or failures do not block the next independent stage.

## Implementation update

- Implementation commit: [`aef909470770fb4a2481ce640ad5dd3b5af32e58`](https://github.com/jilieryuyi/go-headless/commit/aef909470770fb4a2481ce640ad5dd3b5af32e58).
- Regression-test commit: [`f5d0af3a5177101332b30ae400ad5cda614895db`](https://github.com/jilieryuyi/go-headless/commit/f5d0af3a5177101332b30ae400ad5cda614895db).
- Roadmap and master-plan commits: `122ac3ceff09a333188da9466c12e25751080a97`, `a7d929114fbf7199331926d94560d0650fb9ffe2`.
- Exact-head automated validation: pending; no test or vet result has been claimed.

## Implementation update

- Implementation commit: [`aef909470770fb4a2481ce640ad5dd3b5af32e58`](https://github.com/jilieryuyi/go-headless/commit/aef909470770fb4a2481ce640ad5dd3b5af32e58).
- Regression-test commit: [`f5d0af3a5177101332b30ae400ad5cda614895db`](https://github.com/jilieryuyi/go-headless/commit/f5d0af3a5177101332b30ae400ad5cda614895db).
- Roadmap and master-plan commits: `122ac3ceff09a333188da9466c12e25751080a97`, `a7d929114fbf7199331926d94560d0650fb9ffe2`.
- Actions run `50286934952` (Go) was queued at the latest check; fuzz run `50286934942` was in progress. No completed test/vet result yet.

## CI progress update

- Go workflow run [`50286934952`](https://github.com/jilieryuyi/go-headless/actions/runs/50286934952): Ubuntu tests/vet passed; Windows tests/vet passed; macOS remained queued at the latest check.
- CSS fuzz workflow run `50286934942` was in progress at the latest check.
- Stage remains validation-pending until macOS and the relevant fuzz workflow finish.

## Latest verification check

- Exact implementation/test-head Go run `50286944849`: Ubuntu and Windows tests/vet passed; macOS remained queued.
- CSS fuzz run `50286944755` was still in progress at the time of checking.
- Stage 224 remains validation-pending until macOS and fuzz checks complete.
