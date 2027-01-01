# Stage 174 — CSS function boundary delimiter pairing

## Goal

Use a typed delimiter stack while finding the end of a CSS function. CSS simple-block parsing closes only the innermost matching block; a different closing token inside a block is ordinary component-value content and must not close an outer block.

## Audit findings

- Stage 173 extended the shared `findCSSFunctionEnd` scanner to track parentheses, square brackets, and curly braces.
- It currently uses independent counters. This protects a closing parenthesis while any bracket/brace depth is nonzero, but does not ensure that a closer matches the most recently opened block.
- Independent counters do not model innermost block ownership explicitly. A typed stack makes it clear that `)` inside `[...]` cannot close the outer `var()`, while preserving CSS token behavior for mismatched closers.
- Both CSS variable substitution and custom-property dependency extraction share this scanner, so a single stack-based correction protects both.

## Plan

1. Add root `css_test.go` regressions for valid mixed nesting, right parentheses inside square/curly blocks, strings, and escaped delimiters.
2. Replace independent counters with a typed delimiter stack in `findCSSFunctionEnd`; only a closer matching the top stack entry may pop it.
3. Preserve quote and CSS escape handling.
4. Run Go tests/vet and bounded CSS Fuzz on the exact production head; CI remains non-blocking.

## Progress

- [x] Audited Stage 173 scanner and identified missing delimiter-type pairing.
- [x] Added root `css_test.go` coverage for valid mixed nesting, crossed parenthesis/bracket and bracket/brace delimiters, mismatched closers, quoted delimiters, escaped delimiters, and `var()` substitution rejection.
- [x] Replaced independent counters with a typed delimiter stack in `findCSSFunctionEnd`; both variable substitution and dependency extraction use this shared scanner (production commit `5419d48a`).
- [ ] Initial test fixtures were corrected after the pre-fix run exposed incorrect expected offsets and malformed test inputs. Latest regression test commit `fec6cfde`: Windows/Ubuntu tests running, macOS queued; bounded CSS Fuzz queued. Exact production head validation pending.


## Follow-up verification update

- [x] Rechecked Stage 174 Go workflow run [50261739272](https://github.com/jilieryuyi/go-headless/actions/runs/50261739272): Ubuntu and Windows test/vet jobs passed; macOS remained queued at the latest observation.
- [x] Continued development without waiting for the queued macOS job, in accordance with the repository CI policy.
- [ ] Stage 174 remains open until macOS exact-head validation is available.
- Follow-up scanner edge-case work is tracked separately as [Stage 175](175-stage-2-css-function-string-newline-boundaries.md).
