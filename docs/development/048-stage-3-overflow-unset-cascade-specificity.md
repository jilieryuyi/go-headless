# Stage 048 — Overflow unset and cascade specificity

## Goal

Complete the CSS-wide keyword behavior needed by overflow's non-inherited axis properties and protect the CSS cascade precedence that determines BFC establishment.

## Implementation

- Updated `computeNodeStyle` to resolve `unset` according to the property's inheritance classification.
- For inherited properties, `unset` retains the already inherited parent value, matching `inherit`.
- For non-inherited properties such as `overflow-x` and `overflow-y`, `unset` removes the candidate value so the initial value applies. The overflow BFC predicate consequently sees the initial `visible` value.
- Existing shorthand expansion means `overflow: unset` resets both axes, while axis-level `unset` resets only the selected axis.

## Regression coverage

Added `TestLayoutOverflowUnsetAndCascadeSpecificity` to `layout_test.go`.

Cases cover:

- `overflow: unset` resetting a parent's `hidden` value.
- `overflow: inherit` copying the parent's BFC-triggering value.
- Both axes independently set to `unset`.
- One axis set to `unset` while the other remains hidden.
- `unset` when the parent has `overflow: clip`.
- Type-plus-class specificity beating a later class selector.
- ID specificity beating a later class selector.
- An important class declaration beating a higher-specificity normal ID declaration.

The cases assert actual parent/child layout positions and content heights to distinguish BFC containment from margin collapse. All layout tests remain in `layout_test.go`.

## Files

- `css.go`
- `layout_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head CI passes on Ubuntu, macOS, and Windows.

No local Go test or vet execution is claimed.
