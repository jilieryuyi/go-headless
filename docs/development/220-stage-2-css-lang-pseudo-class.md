# Stage 220 — CSS :lang() selector support

## Goal

Add language-aware matching for the CSS :lang() pseudo-class, including inherited language metadata and comma-separated language ranges.

## Plan and progress

- [x] Audit the existing pseudo-class normalization and matching pipeline.
- [x] Add root `css_test.go` coverage for exact/prefix matches, multiple ranges, ancestor inheritance, case insensitivity, and invalid arguments.
- [x] Normalize and validate `:lang()` arguments.
- [x] Match nearest applicable `lang` / `xml:lang` metadata on the element or its ancestors.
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


## Implementation update

- Added `:lang()` support to CSS pseudo-class normalization and matching.
- Supports ASCII case-insensitive exact and hyphen-delimited prefix matches, comma-separated ranges, and the standalone wildcard.
- Language metadata is inherited from the nearest ancestor with `lang` or `xml:lang`; an explicitly empty value stops inheritance.
- Added tests in root `css_test.go` covering inherited language, prefix boundaries, multiple ranges, wildcard matching, case handling, invalid arguments, quoted ranges, and `xml:lang`.
- Test commits: `d4c4406ac2f8072a352362b5eba079aef1dc8fa6`, `307788a30d43f89c721734f4e6a354a939615993`, and `99bb6535bbc832a1a597cdd56caf79247d0ce8bb`.
- Implementation commit: `1c5a4c1072a17ebf5ce8edd222a9bd276aa8be0c`.
- A later compatibility fix reverted only the unrelated top-level strict-selector-list change; `:lang()` implementation remains in the current tree.
- Intermediate implementation-head Go CI run [50285135375](https://github.com/jilieryuyi/go-headless/actions/runs/50285135375): Ubuntu tests/vet passed; Windows was still running and macOS queued at last check.
- Expanded-test-head Go run [50285439162](https://github.com/jilieryuyi/go-headless/actions/runs/50285439162) exposed that the HTML parser retains `xml:lang` as an unnamespaced `xml:lang` attribute; the matcher initially checked only a namespaced `xml` attribute.
- Corrected this by recognizing both namespaced `xml` / `lang` and unnamespaced `xml:lang` attribute representations (commit `5b807373c8d2fca9809e52df9c6841d9c7a4ee40`). Exact-fix runs [50285568552](https://github.com/jilieryuyi/go-headless/actions/runs/50285568552) and [50285568671](https://github.com/jilieryuyi/go-headless/actions/runs/50285568671) are queued.
