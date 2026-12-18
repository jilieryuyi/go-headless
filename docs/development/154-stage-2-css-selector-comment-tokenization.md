# Stage 154 — CSS selector comment tokenization boundaries

## Goal

Ensure CSS comments are removed as comments, not converted into whitespace. Only authored whitespace may create a descendant combinator. Preserve quoted comment-like text and recover from an unterminated trailing comment.

## Planned work

- [ ] Remove comments without synthesizing whitespace between adjacent selector tokens.
- [ ] Preserve explicit whitespace around comments as descendant combinator whitespace.
- [ ] Cover comments inside compound selectors, around combinators, and inside forgiving/strict functional selector lists.
- [ ] Preserve comment-like text inside quoted attribute values.
- [ ] Verify unterminated trailing comments consume the remainder while preserving a valid selector prefix.
- [ ] Keep all selector regressions colocated in root `css_test.go`.
- [ ] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Progress

- [x] Added regression coverage in root `css_test.go`; exact-head CI exposed that the comment stripper inserted a space and broke compound selectors.
- [ ] Fix the production comment-stripping behavior and validate on all supported CI platforms.

## Validation

Initial CI failure: Go run [50251734146](https://github.com/jilieryuyi/go-headless/actions/runs/50251734146), Ubuntu test output identified the selector-comment regression. Bounded custom-property cycle graph Fuzz passed in run [50251734174](https://github.com/jilieryuyi/go-headless/actions/runs/50251734174).
