# Stage 998 — Inline classic-script parser semantics

## Goal

Keep the incremental script-token discovery primitive consistent with the DOM-based scheduler for inline classic scripts carrying async/defer attributes.

## Finding

The DOM-based script collector already normalizes inline classic scripts to parser-blocking execution. The tokenizer-based discovery path previously retained async/defer scheduling from the element attributes even when the script had no `src`. This could queue inline scripts instead of executing them at their parser insertion point.

## Implementation

- Normalize inline classic scripts to parser-blocking at the closing script token, after the complete text body and `src` state are known.
- Keep external classic scripts with async/defer attributes in their respective queues.
- Add colocated tokenizer and parser-coordinator tests for inline async, inline defer, and external async scripts.
- Refresh scheduler comments to distinguish deterministic phase ordering from live async completion ordering.

## Validation

- [x] Tokenizer normalizes inline async/defer scripts.
- [x] Parser coordinator executes inline scripts at parser-blocking points.
- [x] External async scripts remain queued for the navigation scheduler.
- [x] Tests remain in the shared page-pipeline test file.
- [ ] Focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
