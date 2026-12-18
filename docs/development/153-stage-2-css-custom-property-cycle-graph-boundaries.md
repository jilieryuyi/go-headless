# Stage 153 — CSS custom-property dependency graph boundaries

## Goal

Audit cycle detection in the CSS custom-property dependency graph. The matcher must invalidate exactly the custom properties that participate in a dependency cycle, while preserving acyclic properties that merely lead into or depend on cyclic components.

## Planned work

- [ ] Cover a self-reference cycle.
- [ ] Cover multi-node and disconnected cycles in one graph.
- [ ] Cover acyclic upstream dependencies and downstream dependents around cyclic components.
- [ ] Cover repeated edges and missing references without false cycle membership.
- [ ] Keep all CSS tests and Fuzz seeds in root `css_test.go`.
- [ ] Change production code only for a reproducible defect.
- [ ] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded custom-property Fuzz.

## Constraints

- Preserve existing custom-property inheritance and invalid-at-computed-value fallback behavior.
- Do not invalidate a property merely because its dependency graph can reach a cycle; only nodes on a directed cycle are cycle members.
- Keep tests colocated in root `css_test.go`.
- Record discoveries, corrections, commits, and exact-head validation in this file, `docs/development/000-development-plan.md`, and `docs/roadmap.md`.

## Progress

### Planning

- [x] Reviewed the main-branch plan through Stage 152 and the latest selector audit record.
- [x] Confirmed existing CSS tests are colocated in root `css_test.go`.
- [x] Added Stage 153 to the top-level development plan and Roadmap.
- [ ] Implement and validate the graph-boundary regression coverage.

## Validation

Pending implementation and exact-head CI.
