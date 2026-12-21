# Stage 973 — Bounded incremental script source capture

## Goal

Keep incremental script token discovery within the same per-script source-size budget used by later script execution, and avoid storing text that cannot be executed for external script elements.

## Implementation

- While collecting inline classic script text, check each tokenizer text chunk against `maxScriptBytes` before appending it.
- Return a descriptive size-limit error as soon as the inline source exceeds the configured per-script limit.
- For script elements with a `src` attribute, do not accumulate tokenizer text as inline source.

## Regression coverage

- `TestScanHTMLScriptTokensEnforcesInlineScriptLimit` verifies oversized inline source is rejected.
- `TestScanHTMLScriptTokensDoesNotAccumulateExternalScriptBody` verifies large fallback text in an external script element is not retained or rejected as inline source.
- Tests remain in `page_pipeline_test.go`.

## Status

Implementation and colocated regressions committed. Focused/full tests, race, vet, CGO-disabled checks, and Linux/macOS/Windows CI remain pending.
