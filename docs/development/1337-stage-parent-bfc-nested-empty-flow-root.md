# Stage 1337 — contain nested empty flow-root descendant margins inside a parent BFC

## Status

Regression coverage committed on `main`; local validation is pending.

## Purpose

Stages 1335–1336 cover empty ordinary children and nested empty-block chains directly inside a parent BFC. This stage adds a nested BFC boundary between the parent and the empty descendant. Changing the descendant margin must affect the nested flow-root's contained height and the parent's internal flow, but must not change the parent's external sibling margin gaps.

## Coverage

`TestLayoutParentBFCContainsNestedEmptyFlowRootDescendantMargins` builds:

- a parent BFC established by `overflow: hidden`;
- an ordinary preceding child;
- a nested empty `display: flow-root` child;
- an empty ordinary descendant inside that nested flow-root;
- an ordinary following child.

The descendant has a fixed -5px bottom margin. Its top margin varies from +20px to +50px, so its collapsed signed strut changes from +15px to +45px.

The test verifies:

- the nested flow-root content height changes from 15px to 45px;
- the parent BFC content height and the following in-flow child position each change by exactly 30px;
- the parent, preceding child, and nested flow-root top positions remain unchanged;
- the gap before the parent and the gap after the parent remain unchanged, proving that the descendant margin stays within the nested/parent BFC flow.

The regression is appended to the existing `layout_test.go`; no production code or new test file is introduced.

## Validation

- [x] Regression coverage committed.
- [x] Development plan updated.
- [ ] Run Stage 1329–1337 focused tests and adjacent nested-BFC/margin-strut regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual results.
- CI results are intentionally ignored per project instruction.
