# Stage 220 — CSS :lang() selector support

## Goal

Add language-aware matching for the CSS :lang() pseudo-class, including inherited language metadata and comma-separated language ranges.

## Plan and progress

- [x] Audit the existing pseudo-class normalization and matching pipeline.
- [ ] Add root `css_test.go` coverage for exact/prefix matches, multiple ranges, ancestor inheritance, case insensitivity, and invalid arguments.
- [ ] Normalize and validate `:lang()` arguments.
- [ ] Match nearest applicable `lang` / `xml:lang` metadata on the element or its ancestors.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## Matching contract

- Language comparisons are ASCII case-insensitive.
- A range matches an exact language tag or a hyphen-delimited subtag prefix (for example, `en` matches `en-US`, but not `eng`).
- A standalone `*` matches any non-empty language tag.
- Multiple comma-separated ranges are an OR list.
- Language metadata inherits from the nearest ancestor with `lang` or `xml:lang`; an explicitly empty value stops inheritance and does not match.
- Invalid or empty ranges invalidate the pseudo-class.
- Tests remain in root `css_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
