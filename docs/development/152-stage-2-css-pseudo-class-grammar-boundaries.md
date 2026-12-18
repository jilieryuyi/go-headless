# Stage 152 — CSS pseudo-class grammar and name-boundary audit

## Goal

Audit supported pseudo-class names and functional pseudo-class grammar at case, delimiter, and unsupported-selector boundaries. Verify pseudo-class name case normalization, argument requirements, nested delimiters, and consistent rejection of unsupported pseudo-classes/pseudo-elements.

## Planned work

- [ ] Verify supported pseudo-class names are ASCII case-insensitive while their argument parsing remains correct.
- [ ] Verify functional pseudo-classes require balanced delimiters and reject empty or trailing-garbage arguments according to each function's strict/forgiving rules.
- [ ] Verify unsupported pseudo-classes and pseudo-elements are rejected consistently in top-level selectors and nested functional selector lists.
- [ ] Verify simple pseudo-classes reject unexpected function arguments and functional pseudo-classes reject missing parentheses.
- [ ] Cover mixed-case An+B keywords and coefficients where supported.
- [ ] Keep all CSS selector regressions and Fuzz seeds in root `css_test.go`.
- [ ] Change production code only for reproducible parser/matcher defects.
- [ ] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Constraints

- Keep tests colocated in root `css_test.go`.
- Preserve the current supported pseudo-class subset and documented forgiving/unforgiving selector-list behavior.
- Record discoveries, corrections, commits, and validation results in this file, the top-level development plan, and roadmap.
