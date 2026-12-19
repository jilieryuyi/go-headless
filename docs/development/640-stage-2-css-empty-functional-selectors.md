# Stage 640 — CSS :empty through functional selectors

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal

Lock down the supported `:empty` semantics through the selector parser, matcher, serializer, and computed-style cascade. Comments do not make an element non-empty, while any text node (including whitespace-only text) does.

## Plan and implementation

- [x] Add `TestCSSEmptyPseudoClassFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover elements with no children, comment-only children, whitespace text, non-empty text, and element children.
- [x] Exercise direct `:empty`, `:where(:empty)`, `:is(:empty)`, and `:not(:empty)` matching through a stylesheet.
- [x] Assert selector serialization round-trip and specificity stability for direct and functional forms.
- [x] Assert computed-style results for matching and non-matching elements.
- [ ] Run focused CSS tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` for the exact implementation head.
- [ ] Inspect Go and CSS relative-selector fuzz Actions results; record failures without blocking the next planned increment.

## Files

- `css_test.go` — colocated CSS regression coverage.
- `docs/development/640-stage-2-css-empty-functional-selectors.md` — this stage record.
- `docs/development/000-development-plan.md` — cumulative plan and progress.
- `docs/roadmap.md` — current milestone status.

## Implementation commit

- Test commit: `f429a50a8514fd92958e1c46570c3b5b540b5ecf`.
- No production change was made: the current matcher already implements the intended empty-element child-node boundary; this increment adds end-to-end regression protection.

## Validation

Pending exact-head local/CI checks. Do not treat implementation as validated until checks for the exact relevant commit complete successfully.
