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
| 3. Layout correctness | Address documented block-flow gaps, beginning with parent/child and empty-block margin collapsing and BFC boundaries | Geometry fixtures cover positive, negative, and mixed margins; unsupported cases documented |
| 4. Paint pipeline | Display list, raster backend, paint primitives, then image encoding and screenshot API | Deterministic image fixtures; CGO-disabled tests pass |
| 5. Runtime/platform | Evaluate JavaScript and browser-platform work only after static rendering foundations | Explicit engine boundary, per-page isolation, resource/security limits, compatibility tests |

## Current progress

- Stage 0 (repository audit and plan): recorded in `001-project-audit.md` and `002-stage-0-baseline.md`.
- Stage 1 (DOM foundation): in progress; basic attribute mutation, text-content replacement, and element serialization are implemented. Dependency checksum, module-graph, and layout compile repairs are committed. The root-child indexing and used-right-margin test corrections are committed. The latest selector commit passed Linux and Windows tests plus vet; macOS remains queued in GitHub Actions. Quoted attribute values are parsed without confusing quoted delimiters. Same-element compound selectors, selector lists, descendant, child, adjacent-sibling, and general-sibling combinators are implemented with regression coverage. CSS selector tokenization preserves escaped separators and whitespace while decoding escaped tag, ID, and class identifiers. A CSS block scanner now tracks nested braces and quoted strings and skips nested at-rules. A fuzz target now exercises arbitrary selector input for panic safety and deterministic match counts.

- Stage 2 (CSS correctness): initial block scanning, nested at-rule skipping, property-name validation, declaration tokenization/recovery, CSS escapes, structural value validation, and supported descendant/child/sibling selector combinators are implemented. Escaped tag/ID/class identifiers are supported; the latest increment hardens reversible punctuation-marker handling when a DOM identifier contains the marker rune literally. Exact-commit CI is pending verification; no pass is claimed.


## Immediate next increment

The latest CSS selector increment makes escaped punctuation markers reversible when DOM identifiers contain the marker rune literally. Regression coverage is consolidated in `css_test.go`. The implementation and test commits are on `main`; verify the exact test commit through GitHub Actions before treating the increment as complete.

Latest selector increment adds regression coverage for escaped type names, escaped commas, malformed selector-list branches, and cascade specificity. The implementation remains deliberately limited to the supported type/ID/class selector grammar and existing combinators.

Next bounded CSS work:
1. Audit selector specificity with multi-part compounds, escaped identifiers, and selector-list cascade ordering; fix only demonstrated defects.
2. Add explicit parser recovery tests for empty list members, invalid combinator sequences, and malformed escapes.
3. Keep attribute selectors, pseudo selectors, namespaces, media queries, property-specific value grammars, and full CSS Syntax recovery explicitly unsupported until separately scoped and tested.

The repository remains a partial static-rendering foundation; do not claim complete browser or standards compatibility.

## Verification policy

For each code stage, run the narrow package tests first, then:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

The repository CI runs these checks on Linux, macOS, and Windows. Never mark a change verified until the checks for its exact commit have completed successfully.
