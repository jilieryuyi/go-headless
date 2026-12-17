# Development Plan

## Working agreement

- Target repository: `jilieryuyi/go-headless`.
- Work directly on `main`, as requested; do not create a feature branch.
- Keep each module's tests beside its implementation (Go `*_test.go` files in the same package directory).
- Before each code increment, inspect the current `main` head and the exact files being changed.
- Prefer small, reviewable increments. Do not overwrite concurrent changes or force-update refs.
- Every stage gets a development record under `docs/development/` describing scope, decisions, changed files, and verification.
- Update `docs/roadmap.md` when milestone status or acceptance criteria change.
- Never describe a partial subset as full browser or standards compatibility.

## Stages

| Stage | Scope | Exit criteria |
| --- | --- | --- |
| 0. Repository audit and plan | Record baseline, architecture, constraints, and prioritized work | Audit and this plan committed; no unverified capability claims |
| 1. DOM foundation | Define engine-owned node/attribute access and safe mutation semantics, then selectors/serialization gaps | API behavior documented; focused tests colocated; existing tests and CI pass |
| 2. CSS correctness | Improve parser recovery/tokenization and selector/cascade behavior in bounded increments | Regression tests cover accepted syntax and malformed input; unsupported syntax is explicit |
| 3. Layout correctness | Address documented block-flow gaps, beginning with empty-block and parent/child margin collapsing and BFC boundaries | Geometry fixtures cover positive, negative, and mixed margins; unsupported cases documented |
| 4. Paint pipeline | Display list, raster backend, paint primitives, then image encoding and screenshot API | Deterministic image fixtures; CGO-disabled tests pass |
| 5. Runtime/platform | Evaluate JavaScript and browser-platform work only after static rendering foundations | Explicit engine boundary, per-page isolation, resource/security limits, compatibility tests |

## Current progress

- Stage 0 (repository audit and plan): recorded in `001-project-audit.md` and `002-stage-0-baseline.md`.
- Stage 1 (DOM foundation): in progress; basic attribute mutation, text-content replacement, and element serialization are implemented. Dependency checksum, module-graph, and layout compile repairs are committed. The root-child indexing and used-right-margin test corrections are committed. Quoted attribute values are parsed without confusing quoted delimiters. Same-element compound selectors, selector lists, descendant, child, adjacent-sibling, and general-sibling combinators are implemented with regression coverage. CSS selector tokenization preserves escaped separators and whitespace while decoding escaped tag, ID, and class identifiers. A CSS block scanner tracks nested braces and quoted strings and skips nested at-rules. A fuzz target exercises arbitrary selector input for panic safety and deterministic match counts.

- Stage 2 (CSS correctness): the current supported subset includes block scanning and nested at-rule skipping, property-name validation, declaration tokenization and bounded recovery, CSS escape decoding, structural declaration-value validation, supported selector combinators, escaped selector identifiers, and specificity/cascade regression coverage. Form-feed recovery for malformed strings is covered at declaration and stylesheet levels. The exact form-feed recovery head `2357d63d6bd7d61908997c80ea309d4d5983ab1e` passed `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows in Actions run [50094346185](https://github.com/jilieryuyi/go-headless/actions/runs/50094346185). This closes Stage 033 verification; it does not imply full CSS Syntax or Selectors conformance.

- Stage 3 (Layout correctness): initial block sizing, percentage constraints, and adjacent in-flow sibling margin collapsing are implemented. Next work begins with empty-block margin collapsing, using geometry regression fixtures in `layout_test.go`. Parent/child edge collapsing and BFC boundaries remain separate cases.

## Immediate next increment

Stage 034 records successful exact-commit cross-platform verification for Stage 033. The next code increment is Stage 3:

1. Inspect and specify the supported empty-block collapse case before changing `layout.go`.
2. Add positive, negative, and mixed-margin fixtures for an empty block between adjacent in-flow siblings; keep all layout tests together in `layout_test.go`.
3. Verify how the collapsed margin strut affects the next sibling's Y coordinate and the parent's content height.
4. Keep parent/child edge collapsing and explicit BFC boundaries out of scope until separately implemented and tested.

The repository remains a partial static-rendering foundation; do not claim complete browser or standards compatibility.

## Verification policy

For each code stage, run the narrow package tests first, then:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

The repository CI runs these checks on Linux, macOS, and Windows. Never mark a change verified until the checks for its exact commit have completed successfully.

### Stage 033 — CSS form-feed string recovery

- [x] Treat form feed as an unescaped newline when recovering malformed strings in comment and stylesheet block scanners.
- [x] Add declaration-level and stylesheet-level regression tests in `css_test.go`.
- [x] Extend declaration splitting recovery to form feed after the first CI run exposed the missing boundary; strengthen the stylesheet regression fixture.
- [x] Verify the exact follow-up commit on Ubuntu, macOS, and Windows in Actions run [50094346185](https://github.com/jilieryuyi/go-headless/actions/runs/50094346185).

### Stage 034 — Stage 2 CI acceptance and Stage 3 handoff

- [x] Confirm exact-commit tests and vet pass on all three CI operating systems.
- [x] Record the verification result and next bounded layout increment.
- [ ] Implement empty-block margin collapsing with colocated geometry tests.
