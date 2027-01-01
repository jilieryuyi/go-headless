# Stage 570 — Script parser lifecycle boundary

**Status: STATE MODEL AND UNIT TESTS COMMITTED; INCREMENTAL PARSING NOT YET CONNECTED**

## Work

- [x] Add explicit parsing, paused-for-parser-blocking-script, completed, and failed states.
- [x] Permit pause only for parser-blocking classic scripts.
- [x] Permit resume only from the paused state and completion only from parsing.
- [x] Keep lifecycle transition tests in the existing `page_pipeline_test.go`.
- [ ] Connect this state machine to a streaming/tokenizer-driven HTML parser.
- [ ] Ensure a blocking external script is fetched and executed before parsing resumes.
- [ ] Define cancellation and parser failure propagation for superseded navigations.
- [ ] Run focused/full tests, race, vet, and cross-platform CI.

## Behavior boundary

This is an explicit lifecycle contract only. The current navigation still uses a fully constructed HTML DOM before script discovery, so scripts can currently observe later markup. The new state model does not change that behavior and must not be described as browser-accurate parser blocking. The next step is to replace whole-document parsing with incremental token consumption and invoke these transitions at script tokens.
