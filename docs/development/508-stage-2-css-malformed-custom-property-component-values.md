# Stage 508 — Preserve malformed custom-property component values until computed-value time

## Goal

Keep malformed var() component values in custom-property declarations long enough for computed-value processing to invalidate them and allow a use-site fallback to recover.

## Root cause

The declaration-value validator rejected every unclosed simple block before custom-property computation. For a child declaration such as --broken: var(--missing;, this dropped the declaration during parsing, allowing the inherited parent --broken value to leak through. The dependent var(--broken, lime) therefore resolved from the inherited value instead of using its fallback.

## Changes

- Permit custom-property values to retain unclosed simple blocks at parse time.
- Continue rejecting mismatched closing delimiters immediately.
- Keep ordinary-property component-value validation strict.
- Reuse the existing TestCSSMalformedVarTokensDoNotCreateDependencyCycles regression in root css_test.go beside css.go.

## Validation

- Exact-head Go run [50438827418](https://github.com/jilieryuyi/go-headless/actions/runs/50438827418) reported the malformed-var fallback regression on Ubuntu/Windows, alongside escaped-var and comment-removal failures.
- Stage 508 triggers fresh exact-head Go CI. CSS Fuzz and all supported platform jobs are tracked independently.
- Local Go execution is not available through the connected GitHub interface; CI results will be recorded when returned.

## Status

IMPLEMENTED; CI VALIDATION PENDING. CI failures do not block Stage 509.
