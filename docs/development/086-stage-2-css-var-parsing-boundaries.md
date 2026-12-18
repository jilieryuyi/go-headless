# Stage 086 — CSS var() parsing boundaries and robustness

## Goal

Harden the Stage 085 variable substitution scanner against false positives in quoted text, escaped sequences, and similarly named functions.

## Changes

- Do not evaluate var() text inside quoted strings.
- Preserve escaped characters and do not treat escaped var() text as a function call.
- Require a function-name boundary before matching var().
- Continue to support nested functions and fallback arguments containing quoted commas.
- Keep CSS tests together in root `css_test.go`.

## Verification

Stage 085 CI exposed a syntax error that has been corrected in a follow-up commit. The exact-head workflow is the acceptance gate. Stage 085's invalid-variable test expectation was corrected to match unset behavior for inherited properties. Stage 086 remains pending until tests and vet pass on Ubuntu, macOS, and Windows.

## Scope

This stage does not claim full CSS Syntax tokenization, comment normalization, or complete escape decoding.
