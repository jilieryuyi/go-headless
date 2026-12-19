# Stage 565 — `:has()` comment token boundaries

## Goal
Ensure text resembling a nested `:has()` pseudo-class inside CSS comments is ignored when checking the contents of an outer `:has()` argument.

## Scope
- Comments inside a relative selector argument may contain arbitrary pseudo-like text and must not trigger nested-`:has()` rejection.
- Comments adjacent to attribute-selector names/operators are removed as CSS comments, not treated as selector tokens.
- The resulting valid relative selector still parses and matches its intended element.
- Keep CSS tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed `containsCSSHasPseudo`, `tokenizeCSSSelector`, and attribute-selector normalization comment handling.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSHasDetectionIgnoresCommentContents` in root `css_test.go` for pseudo-like comments in relative-selector arguments and attribute-token adjacency.
- [x] The attribute-selector case exposed a defect: comments were passed directly into `parseCSSAttributeSelector` and caused rejection.
- [x] Fixed `normalizeCSSAttributeSelector` to call `removeCSSComments` before parsing, preserving quoted strings and escapes.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 566.

## Acceptance
- A comment containing `:has(` does not invalidate the containing `:has()` selector.
- Comment removal adjacent to attribute-selector tokens preserves the intended selector.
- The selector matches the expected DOM node.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449309436](https://github.com/jilieryuyi/go-headless/actions/runs/50449309436): queued.
- CSS relative-selector Fuzz [50449309482](https://github.com/jilieryuyi/go-headless/actions/runs/50449309482): in progress.
- Exact-head validation remains pending; CI delay does not block Stage 566.
