# Stage 815 — External script HTTP error and document commit boundaries

**Status: planned**

## Context

fetchScript buffers the external script response, dispatches OnRequest, and then rejects non-2xx status codes. This ordering means observers should see error responses, but the candidate document must not commit and OnLoad must not fire when an external script fails.

## Scope

- Test that OnRequest observes a non-2xx external script response and can read its independent body snapshot.
- Test that Navigate returns a contextual script-load error for the non-2xx response.
- Test that the previously committed document remains current and OnLoad is not emitted for the failed candidate.
- Keep Page regressions in root page_test.go; make production changes only if these guarantees are broken.

## Acceptance criteria

- [ ] OnRequest sees external script error status and body before script-load failure is returned.
- [ ] Failed external script source is not executed.
- [ ] Previously committed document remains current and OnLoad count does not increase.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after auditing fetchScript's response notification and status validation order.