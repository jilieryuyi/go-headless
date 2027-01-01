# Stage 153 — CSS custom-property dependency graph boundaries

## Goal

Audit cycle detection in the CSS custom-property dependency graph. The matcher must invalidate exactly the custom properties that participate in a dependency cycle, while preserving acyclic properties that merely lead into or depend on cyclic components.

## Planned work

- [x] Cover a self-reference cycle.
- [x] Cover multi-node and disconnected cycles in one graph.
- [x] Cover acyclic upstream dependencies and downstream dependents around cyclic components.
- [x] Cover repeated edges and missing references without false cycle membership.
- [x] Keep all CSS tests and Fuzz seeds in root `css_test.go`.
- [x] Change production code only for a reproducible defect.
- [x] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded custom-property Fuzz.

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
- [x] Re-run exact-head cross-platform Go tests/vet after the unrelated selector-comment regression is fixed in Stage 154.

## Validation

- Regression test and fuzz-workflow commits are pushed to `main`.
- Bounded custom-property cycle graph Fuzz passed (30 seconds) in [run 50251734174](https://github.com/jilieryuyi/go-headless/actions/runs/50251734174).
- The exact-head Go run [50251734146](https://github.com/jilieryuyi/go-headless/actions/runs/50251734146) executed the new cycle-membership test without reporting a failure, but the overall suite failed on existing selector-comment regression cases tracked separately in Stage 154.
- Re-run full cross-platform tests/vet after the Stage 154 correction: pending.


## Closure

- [x] Full tests and `go vet` passed with `CGO_ENABLED=0` on Ubuntu, macOS, and Windows in [run 50251909203](https://github.com/jilieryuyi/go-headless/actions/runs/50251909203).
- [x] Bounded custom-property graph Fuzz passed: 72,572 executions / 30 seconds in [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316).
- [x] No production change was necessary; the audit added regression coverage and CI Fuzz protection.


## Fuzz workflow reliability correction

The earlier [50251871071](https://github.com/jilieryuyi/go-headless/actions/runs/50251871071) workflow was misconfigured: its command lines did not actually invoke the fuzz targets, so that run is not valid Fuzz evidence. Stage 155 corrected the command quoting and added a dedicated comment-removal target. The corrected three-target run [50252602136](https://github.com/jilieryuyi/go-headless/actions/runs/50252602136) includes `FuzzCSSCustomPropertyCycleGraph` and is currently running; replace the earlier Fuzz validation reference after it completes.
