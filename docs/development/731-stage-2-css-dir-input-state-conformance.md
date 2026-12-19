# Stage 731 — CSS `:dir(auto)` input-state conformance matrix

**Status: COMPLETE — Go Test/Vet and CSS fuzz passed**

## Context

The HTML Standard defines a specific set of input type states whose automatic directionality comes from the input value (Hidden, Text, Search, Telephone, URL, Email, Password, Submit Button, Reset Button, Button). Other input states use LTR for auto directionality. Existing selector fixtures cover several examples but do not provide a complete, focused matrix for both groups.

## Scope and acceptance criteria

- [x] Add a table-driven regression in root `css_test.go` covering every value-derived input state (`css_test.go`, test commit `c8a33c9d0c917dbb28687816f028a42dff441151`).
- [x] Cover non-value-derived states: checkbox, radio, file, image, number, range, color, date, month, week, time, and datetime-local.
- [x] Verify ASCII case-insensitive type matching, missing type default, and invalid type fallback to the Text state.
- [x] Verify empty and neutral-only values resolve to the implementation's LTR fallback.
- [x] No production mismatch was found; production code remains unchanged.
- [x] Go Test/Vet [50491042341](https://github.com/jilieryuyi/go-headless/actions/runs/50491042341) passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz [50491042363](https://github.com/jilieryuyi/go-headless/actions/runs/50491042363) completed successfully.

## Implementation plan

1. Archive this plan before changing tests.
2. Add a focused direct test of `cssFirstStrongDirection` using synthetic input nodes and value attributes.
3. Run exact-head Go Test/Vet and CSS fuzz; independently confirm Stage 730 fuzz status.
4. Update master plan, roadmap, and this record.

## Progress

- [x] Plan archived before implementation.
- [x] Add complete input-state matrix in root `css_test.go`.
- [x] Exact-test-commit Go Test/Vet and CSS fuzz both passed.


## CI

- [x] Go Test/Vet [50491042341](https://github.com/jilieryuyi/go-headless/actions/runs/50491042341) passed.
- [x] CSS fuzz [50491042363](https://github.com/jilieryuyi/go-headless/actions/runs/50491042363) passed.
