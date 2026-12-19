# Stage 401 — CSS namespace prelude and at-rule boundaries

## Goal

Exercise namespace binding around stylesheet prelude statements and block at-rules. This stage deliberately tests parser-level ordering and binding snapshots; it does not add network fetching or imported stylesheet loading.

## Planned changes

- Verify valid `@import` statements before `@namespace` preserve namespace declarations.
- Verify `@import` after namespace declarations closes the namespace prelude.
- Verify block at-rules such as `@media`, `@supports`, and `@layer` close the namespace prelude and are not treated as ordinary style rules.
- Verify selectors following ignored at-rule blocks do not accidentally inherit namespace bindings declared too late.
- Verify ordinary rules keep independent snapshots of the namespace declarations active at their position.
- Keep all CSS tests in root `css_test.go`.

## Progress

- [x] Audit `parseCSS` handling of `@import`, `@namespace`, and block at-rules.
- [ ] Add at-rule ordering and namespace snapshot regression tests.
- [ ] Fix any parser defect exposed by the tests.
- [ ] Record exact-head Go CI, CSS fuzz, full tests, and vet; CI does not block Stage 402.

## Status

IN PROGRESS.
