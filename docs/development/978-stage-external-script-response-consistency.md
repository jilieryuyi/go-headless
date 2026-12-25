# Stage 978 — External script response and candidate-state consistency

## Findings

The external script fetch path appended a returned `ResourceResponse` to `candidate.loadedResources` before checking its HTTP status. A 4xx/5xx response therefore polluted the candidate's successful loaded-resource collection even though script execution stopped.

Also, `ScriptRecord.SourceURL` retained the initially resolved request URL, even when the fetcher followed redirects and returned a different final URL.

## Implementation

- Move candidate resource registration until after HTTP status validation.
- Preserve request notifications for completed HTTP responses, including non-success statuses, while keeping failed responses out of the successful candidate resource collection.
- Use the fetcher's final URL for the external script's `ScriptRecord.SourceURL`; retain the original request URL in the resource request metadata.
- Preserve wrapped fetch errors so callers can still use `errors.Is` for cancellation.

## Regression coverage

Tests remain colocated in `page_pipeline_test.go`: redirected final URL recording, HTTP 404 candidate-state isolation, and cancellation propagation without resource/script records.

## Status

Implementation and regressions committed. Focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI remain pending.
