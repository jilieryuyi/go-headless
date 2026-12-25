# Stage 244 — CSS required select implicit default selection

## Goal

Model the static default selectedness of a single-select control when no option has an explicit `selected` attribute, so required validity does not incorrectly treat an ordinary first option as unselected.

## Plan and progress

- [x] Audit the static HTML select default-selection rule and its interaction with required placeholder options, disabled options/optgroups, `multiple`, and display size.
- [x] When no option has an explicit selected attribute, apply bounded default-selection behavior only to a single-line single-select and choose the first eligible option.
- [x] Preserve placeholder-label invalidity when the implicitly selected first option is the empty first option.
- [x] Add colocated root `css_test.go` regressions for ordinary first option, empty placeholder, disabled first option, multiple, and size-greater-than-one cases.
- [x] Ubuntu and Windows full tests/vet passed in run `50294177453`.
- [x] All bounded CSS fuzz stages passed in run `50294177479`.
- [ ] macOS remains queued.

## Scope

- Static markup only; no dynamic form-control state or script-driven selectedness.
- Keep tests beside CSS implementation in root `css_test.go`.
- Avoid changing behavior for explicit selected attributes.

## Progress log

- Planned after auditing `isCSSStaticallyValidControl`: required select validity previously counted only options carrying an explicit `selected` attribute. A single-select with no such attribute therefore failed even when the browser's default option selection supplies a value.
- Initial CI exposed a legacy regression fixture that relied on the old incorrect behavior (`<select required><option>Choose</option></select>` expected invalid). Updated it to explicitly select an empty placeholder option, preserving the intended invalid case.

## Commits

- Plan: `7f0c59b73e899581bd530e2c4f42a90a5470fa2e`.
- Implementation: `7f0187554888c7bbfd6cb10c17c946afcfaf2630`.
- Tests: `3d7dc4bea643461c839c34183efca16ae73e4dea`; corrected legacy invalid-select fixture: `9af0fd0725b5b50dbc3da43ba149f3b3d7b13b64`.
- Verification: initial run `50294025203` exposed the legacy test's missing explicit placeholder selection; updated the fixture to match implicit default-selection semantics. Corrected-head run `50294177453`: Ubuntu and Windows full tests/vet passed; macOS remains queued. CSS fuzz run `50294177479`: relative-selector fuzz passed; remaining bounded fuzz stages are running.
