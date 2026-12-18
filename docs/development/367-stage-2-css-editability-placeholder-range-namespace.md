# Stage 367 — HTML namespace applicability for editability, placeholder, and range pseudo-classes

## Goal

Prevent foreign SVG / MathML elements with HTML form-control local names from inheriting native HTML `:read-write`, `:placeholder-shown`, `:in-range`, and `:out-of-range` behavior. Preserve the generic CSS UI read-only behavior for non-editable foreign elements and preserve real HTML controls at integration points.

## Planned changes

- Make native input/textarea editability handling namespace-aware without changing contenteditable semantics for ordinary elements.
- Restrict `:placeholder-shown` to HTML input/textarea elements.
- Require an HTML-namespace input for numeric range pseudo-class applicability.
- Add regressions beside the existing editability tests and constraint-validity/range tests; keep tests grouped with their modules.

## Progress

- [x] Refresh `main`, inspect current pseudo-class branches, helper predicates, and colocated tests.
- [x] Identify missing namespace guards in native editability, placeholder, and range matching.
- [ ] Add narrowly scoped guards in `css.go`.
- [ ] Add SVG / MathML lookalike regressions and HTML integration-point positive controls in the corresponding test files.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Verify exact-head CI on Ubuntu, Windows, and macOS; CI does not block Stage 368.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; IMPLEMENTATION NOT YET COMMITTED.
