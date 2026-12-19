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
- [x] Add import ordering, block at-rule boundary, and namespace snapshot regressions in root `css_test.go` (`ed0520b`).
- [x] Existing parser prelude handling and per-rule binding copies satisfy these regression expectations; no implementation change was required.
- [ ] Record exact-head Go CI [50418880083](https://github.com/jilieryuyi/go-headless/actions/runs/50418880083), CSS fuzz [50418880132](https://github.com/jilieryuyi/go-headless/actions/runs/50418880132), full tests, and vet. Both workflows are queued; CI does not block Stage 402.

## Status

IMPLEMENTED; VALIDATION PENDING.
