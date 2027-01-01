# Stage 288 — Required select placeholder and default-selection boundaries

## Goal

Lock down static `:valid` / `:invalid` behavior for required select controls, especially the placeholder-label option definition and the interaction with default selection, explicit selectedness, display size, multiple selection, and optgroup nesting.

## Plan and progress

- [x] Audit `isCSSSelectPlaceholderOption`, `cssSelectOptions`, `isCSSSelectDisplaySizeOne`, and required-select validity evaluation.
- [x] Confirm there is no dedicated regression matrix for these select validity boundaries in `css_validity_container_test.go`.
- [x] Add colocated tests for direct first-child placeholder options versus options inside optgroups.
- [x] Cover implicit default selection and explicit selected-option precedence.
- [x] Cover `multiple` and `size` applicability so placeholder-label treatment is not over-applied.
- [x] Cover optgroup placeholder distinction and aggregate form validity.
- [x] Ubuntu and Windows full CGO-disabled tests and vet passed in corrective run [50310574716](https://github.com/jilieryuyi/go-headless/actions/runs/50310574716).
- [ ] macOS remains queued; stage is not fully cross-platform verified.

## Scope

Static parsed markup only. This stage does not model dynamic selectedness changes made by script or user interaction.

## Status

- Regression tests added to `css_validity_container_test.go`.
- Test commit: [6bfa7f868623df9cadfc694d9120cdee450cbde7](https://github.com/jilieryuyi/go-headless/commit/6bfa7f868623df9cadfc694d9120cdee450cbde7).
- Exact test commit run [50310388505](https://github.com/jilieryuyi/go-headless/actions/runs/50310388505) was created and is queued; no platform result is available yet.


## CI correction

- Initial run [50310388505](https://github.com/jilieryuyi/go-headless/actions/runs/50310388505) exposed an invalid test assumption: duplicate `selected` attributes on a single-select fixture are normalized by the HTML parser and are not a stable way to test competing selectedness.
- Removed that malformed fixture; retained valid explicit-selection and multiple-select cases.
- Corrective test commit: [8bba3100cf91c624eb6cc1feaf60007ce14c2c8c](https://github.com/jilieryuyi/go-headless/commit/8bba3100cf91c624eb6cc1feaf60007ce14c2c8c).
- Corrective run [50310574716](https://github.com/jilieryuyi/go-headless/actions/runs/50310574716): Ubuntu full tests/vet passed; Windows is running; macOS is queued.
