# Stage 153 — CSS selector comment and lexical-tokenization audit

## Goal

Audit CSS comments inside selector source and their interaction with tokenization, combinators, compound selectors, attribute strings, and functional pseudo-class arguments. Comments are lexical trivia and must not accidentally become identifier characters or split quoted content.

## Planned work

- [ ] Verify comments are removed without introducing whitespace, including comments between a type selector and class/ID/attribute/pseudo components.
- [ ] Verify actual whitespace adjacent to comments still produces descendant combinators.
- [ ] Verify comments adjacent to child/adjacent/general-sibling combinators do not alter combinator identity.
- [ ] Verify comment markers inside quoted attribute values are preserved as string content.
- [ ] Verify comments inside nested functional selector arguments and selector lists are handled consistently.
- [ ] Verify unterminated comments and malformed comment boundaries are rejected safely.
- [ ] Keep all CSS selector regressions and Fuzz seeds in root `css_test.go`.
- [ ] Change production code only for reproducible parser/tokenizer/matcher defects.
- [ ] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Constraints

- Keep tests colocated in root `css_test.go`.
- Preserve CSS lexical behavior: comments are removed; only actual whitespace creates descendant combinators.
- Preserve quoted attribute string contents and nested functional selector parsing.
- Record discoveries, corrections, commits, and validation results in this file, the top-level development plan, and roadmap.


## Stage-number reconciliation

This selector-comment work was consolidated into the canonical **Stage 154 — CSS selector comment tokenization boundaries** track after Stage 153 was assigned to the CSS custom-property dependency-graph audit. Continue using [Stage 154 record](154-stage-2-css-selector-comment-tokenization.md) for the selector-comment implementation, tests, and validation. This file is retained as an audit trail and is not a separately numbered stage.
