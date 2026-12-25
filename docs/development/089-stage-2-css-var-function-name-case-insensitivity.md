# Stage 089 — Case-insensitive CSS var() function names

## Goal

Ensure computed-value substitution recognizes the CSS `var()` function regardless of ASCII letter casing, including when the reference is missing and should invalidate the declaration or activate its fallback.

## Findings

The low-level resolver already recognized `var(` with `strings.EqualFold`, but computed-style evaluation only invoked it when the raw value contained the lowercase substring `var(`. As a result, declarations using `VAR()`, `Var()`, or mixed casing bypassed substitution entirely.

## Changes

- Run the bounded variable resolver for every supported ordinary declaration value instead of using a case-sensitive substring precheck.
- Preserve the existing resolver behavior for values without variable references.
- Add an integrated computed-style regression covering uppercase, title-case, mixed-case, fallback, and unresolved references.
- Keep all CSS tests together in root `css_test.go`.

## Verification

- Stage 088 exact-head CI passed `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows in [Actions run 50208206206](https://github.com/jilieryuyi/go-headless/actions/runs/50208206206).
- Stage 089 exact-head CI passed `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows in [Actions run 50208422559](https://github.com/jilieryuyi/go-headless/actions/runs/50208422559).

## Scope

This fixes function-name recognition within the existing bounded CSS value resolver. It does not imply full CSS Values grammar or complete custom-property conformance.
