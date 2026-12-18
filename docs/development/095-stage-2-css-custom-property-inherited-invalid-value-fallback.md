# Stage 095 — Preserve inherited custom properties when local values are invalid

## Goal

Correct computed-value handling for inherited CSS custom properties when a local declaration is invalid because of a dependency cycle or an unresolved `var()` reference.

## Findings

Custom properties inherit by default. The computed-value-time invalidation of a local custom-property declaration behaves like `unset`: the element uses its inherited custom-property value when one exists. The previous implementation removed a cyclic or unresolved local property from the computed map, losing the inherited value and incorrectly making descendants see it as missing.

## Changes

- Snapshot inherited custom-property values before applying local declarations.
- When cycle detection invalidates a local custom property, restore its inherited value when available.
- Apply the same inherited fallback when variable substitution fails for a non-cyclic local custom property.
- Keep a property absent when it has no inherited value and its local declaration is invalid.
- Add regressions for self-cycles, mutual cycles, missing references, descendant inheritance, and the no-inherited-value case.
- Keep all CSS tests in root `css_test.go`.

## Verification

- Stage 095 exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows are pending.

## Scope

This stage changes only invalid local custom-property fallback to the inherited computed value. It does not change cycle detection or use-site fallback parsing.
