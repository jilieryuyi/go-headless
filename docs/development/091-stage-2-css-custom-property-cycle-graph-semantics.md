# Stage 091 — CSS custom-property cycle graph semantics

## Goal

Detect custom-property dependency cycles before resolving fallback values. A fallback inside a custom-property declaration must not make a cyclic dependency graph valid; a fallback at the use site may still recover from a guaranteed-invalid custom property.

## Findings

The previous recursive resolver detected cycles while expanding a value and allowed a fallback to recover immediately. That is suitable for a missing reference at a use site, but it does not implement CSS custom-property cycle detection: references inside fallback arguments also contribute graph edges, and every property participating in a cycle becomes invalid at computed-value time.

## Changes

- Build a dependency graph from each computed custom property's `var()` references.
- Include references nested inside fallback arguments.
- Ignore quoted strings and escaped text while extracting references.
- Use depth-first traversal to mark every member of a cycle, including self-cycles.
- Remove cyclic custom properties before expanding remaining custom properties and ordinary declarations, allowing call-site fallback to recover from the invalid reference.
- Add integrated and helper-level regressions for mutual cycles, self-cycles, fallback-only edges, downstream references, independent fallback chains, and quoted/escaped scanner boundaries.
- Keep all CSS tests in root `css_test.go`.

## Verification

- Initial CI runs [50208795433](https://github.com/jilieryuyi/go-headless/actions/runs/50208795433) and [50208801782](https://github.com/jilieryuyi/go-headless/actions/runs/50208801782) caught invalid backslash rune literals in the scanner; the scanner literals were corrected before acceptance.\n- Stage 091 `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows in [Actions run 50208844030](https://github.com/jilieryuyi/go-headless/actions/runs/50208844030) for the exact implementation-and-test head.

## Scope

This stage implements cycle graph handling for the supported `var()` syntax. It does not claim complete CSS Syntax tokenization or the full custom-properties specification.
