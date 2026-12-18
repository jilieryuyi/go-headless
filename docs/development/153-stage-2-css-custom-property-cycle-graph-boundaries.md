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
- [x] Added a graph fixture covering a self-cycle, two disconnected multi-node cycles, acyclic paths entering/leaving cyclic components, and an unrelated fallback property. All regression tests remain in root `css_test.go`.
- [x] Extended the CSS fuzz workflow to run `FuzzCSSCustomPropertyCycleGraph` for a bounded 30-second session after the existing `:has()` fuzz job.
- [ ] Validate the exact final head on Ubuntu, macOS, and Windows; run both bounded fuzz targets.

## Validation

- Regression test and fuzz-workflow commits are pushed to `main`.
- Exact-head cross-platform Go test/vet and both bounded fuzz jobs: pending.
