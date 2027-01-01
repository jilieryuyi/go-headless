# Stage 977 — Remaining-budget-aware external script loading

## Problem

External classic scripts were fetched with the per-script limit, while the document-wide source limit was checked only after the response had been downloaded. A page that had already consumed most of its inline script allowance could therefore download more script data than the execution plan could accept.

## Implementation

- `executeDocumentScripts` computes the remaining aggregate source allowance before requesting an external script.
- Added `fetchScriptForCandidateWithLimit`; the actual fetch limit is the minimum of the per-script limit, remaining aggregate script allowance, and configured per-resource limit.
- Kept `fetchScriptForCandidate` as a compatibility wrapper using the full aggregate script allowance.
- A zero or negative remaining allowance is rejected before invoking the resource fetcher.
- Existing post-fetch accounting remains as defense in depth for custom fetchers that violate the requested maximum.

## Regression coverage

- `TestExecuteDocumentScriptsCapsExternalFetchByRemainingSourceBudget` uses 15 MiB of inline script source and verifies the external fetcher receives a 1 MiB maximum.
- `TestExecuteDocumentScriptsSkipsExternalFetchWhenAggregateBudgetIsExhausted` verifies no network fetch occurs after inline scripts consume the entire aggregate allowance.
- Tests remain in `page_pipeline_test.go`.

## Status

Implementation and regression committed. Zero-remaining-budget no-fetch coverage and focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI remain pending.
