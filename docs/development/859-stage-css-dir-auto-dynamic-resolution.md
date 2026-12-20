# Stage 859 — Correct dynamic :dir(auto) resolution for controls and editable subtrees

**Status: plan archived; implementation in progress**

## Context

After the Go 1.23 root-package compile fixes, Ubuntu Actions run [50689429797](https://github.com/jilieryuyi/go-headless/actions/runs/50689429797) reached the root test suite and exposed failures in recently added CSS :dir(auto) regressions. Input direction is not recalculated after value/type mutation, contenteditable subtree direction does not follow its current editable ancestor, and a reparenting fixture panics because it calls AppendChild on an already attached node.

## Goals and acceptance criteria

- [x] Archive this plan before changing CSS behavior or tests.
- [ ] Inspect the :dir(auto) direction resolver, form-control mutation hooks, contenteditable inheritance, and node reparenting APIs.
- [ ] Fix input auto-direction to derive from the current relevant value/type state, not stale cached direction.
- [ ] Fix contenteditable auto-direction to follow the current editable ancestor and subtree text after mutations/reparenting.
- [ ] Correct the reparenting fixture to detach the node before attaching it to another parent, without weakening assertions.
- [ ] Keep CSS tests in root css_test.go beside the CSS implementation.
- [ ] Add focused regressions for dynamic input value/type, nested editable ancestry, and reparenting.
- [ ] Update the master plan and roadmap with exact Actions evidence.
- [ ] Verify focused and full CGO-disabled tests/vet on the exact head; CI failures do not block subsequent work.

## Constraints

- Do not weaken :dir matching or substitute a static direction snapshot for dynamic auto resolution.
- Do not change the HTML parser's DOM ownership invariants to permit attaching an already-parented node.
- Do not claim full CSS Selectors conformance based on this bounded fix.

## Progress

- Base HEAD: `8c7640c6711354e88573f553ceb03d50d9216da6`.
- Actions run [50689429797](https://github.com/jilieryuyi/go-headless/actions/runs/50689429797): Ubuntu `go test ./...` reached root tests and failed `TestCSSDirAutoLiveInputValueAndTypeMutation`, `TestCSSDirAutoLiveContentEditableSubtreeMutation`, and `TestCSSDirAutoNestedContentEditableReparenting`; the JS package and subpackages passed. Windows/macOS were still in progress when inspected.
- Stage 857 compile compatibility work is included in this run's checkout and no longer blocks root test execution.
