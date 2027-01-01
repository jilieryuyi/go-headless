# Stage 055 — Correct layout regression fixtures for display:none and overflow cascade

## Goal

Resolve the full-suite CI blockers reported by the Stage 054 exact-head workflow by making the layout fixtures express the CSS scenarios their names and expectations describe. This is a test-fixture correction, not a claim that the earlier run demonstrated a production layout defect.

## Findings

The failed run reported three groups:

1. The display:none/BFC table supplied an empty `hiddenChild` style for three cases, while asserting that the child was omitted. An empty rule does not hide the child.
2. The one-axis `overflow-x: unset` case expected the other axis to remain hidden, but the hidden shorthand was assigned to the ancestor. Overflow is non-inherited; the shorthand must be on the same target element.
3. The important-visible-longhand case set only `overflow-x` to visible-important and then set both axes to hidden with a later normal shorthand. The computed visible/hidden pair resolves the visible axis to auto, so it still establishes a BFC. To isolate important precedence, both axes must be set to visible-important.

## Changes

- `layout_test.go`: default the auxiliary child style to `display: none; overflow: hidden; margin-top: 90px;` for all table rows that do not provide an override.
- `layout_test.go`: move the hidden overflow shorthand into the same target declaration block as the one-axis unset.
- `layout_test.go`: protect both visible axes with `!important` when testing a later normal shorthand.
- `docs/development/000-development-plan.md` and `docs/roadmap.md`: record the fixture corrections and exact-head CI gate.

## Verification

- Baseline: `ef217b8be0e6d82db257e837e32388e0a02366d9`.
- Prior exact-head workflow: [50186779417](https://github.com/jilieryuyi/go-headless/actions/runs/50186779417). Ubuntu and Windows tests failed; macOS was queued. The Ubuntu log showed the three fixture mismatches described above. Vet was skipped because tests failed.
- This stage is not accepted until the new commit's Ubuntu, macOS, and Windows `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` jobs all pass.
