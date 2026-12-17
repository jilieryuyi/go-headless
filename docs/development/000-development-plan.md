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

- Stage 2 (CSS correctness): initial block scanning, nested at-rule skipping, CSS property-name validation, and deterministic parser fuzz coverage are implemented. The latest increment tightened property-name validation to accept underscore/non-ASCII identifier starts and vendor prefixes, reject malformed leading hyphens/digits, and safely reject invalid UTF-8. CI for the latest increment is pending; no pass is claimed.


## Immediate next increment

Run CSS tests and fuzz seed corpus for the declaration tokenizer increment. Delimiter splitting now tracks strings, escapes, comments, parentheses, brackets, and braces; declaration-colon detection uses the same component-value boundaries. Malformed declaration recovery now resumes after unclosed component values when a semicolon is followed by a plausible property declaration, and after invalid quoted strings at an unescaped newline. Regression coverage is in css_test.go. Declaration parsing now removes comments before tokenization, preserving quoted comment markers and treating unterminated comments as consuming the remaining source. Regression tests are in css_test.go. CSS property identifiers now decode simple and hexadecimal escapes (up to six hex digits with optional whitespace termination) before validation and normalization. Escaped separators remain within the identifier token; decoded non-name characters are rejected. Regression tests are in css_test.go. Declaration scanners now consume complete CSS escapes (hexadecimal escapes with optional whitespace terminators and escaped CRLF continuations) instead of skipping only one byte. Quoted value contents remain intact through comment normalization, and escaped line continuations no longer trigger malformed-string recovery. Regression coverage is in css_test.go. Declaration values now receive bounded structural validation for quoted strings, escapes, and correctly nested component delimiters; malformed values are rejected while valid functions, data URLs, and escaped string continuations remain accepted. Regression coverage remains in css_test.go. The child combinator (`>`) matches direct element parents; adjacent (`+`) and general (`~`) sibling combinators now walk previous element siblings while skipping text nodes. Whitespace continues to represent descendant matching. Malformed repeated or dangling combinators are rejected. Regression coverage is in css_test.go. Next, verify exact-commit cross-platform CI and continue selector/cascade correctness. Escaped attribute identifiers, media-query evaluation, property-specific value grammars, and complete CSS Syntax recovery remain unsupported. DOM child/sibling combinators and selector lists also remain explicitly unsupported. Do not start a large standards implementation without a bounded acceptance test.

## Verification policy

For each code stage, run the narrow package tests first, then:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

The repository CI runs these checks on Linux, macOS, and Windows. Never mark a change verified until the checks for its exact commit have completed successfully.
