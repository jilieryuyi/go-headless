# Stage 1 DOM same-element compound selectors

## Scope

Add compound selectors that test multiple simple conditions on the same element. Supported pieces are tag names, `#id`, `.class`, `[attr]`, and `[attr=value]`. Examples include `input[type=text]`, `.card.active`, and `div#target.card[data-state=ready]`.

## Explicit non-goals

- Descendant, child, adjacent-sibling, and general-sibling combinators.
- Selector lists, pseudo-classes, pseudo-elements, namespaces, and CSS escapes.
- Full CSS Selectors conformance.

Unsupported or malformed syntax returns no matches, consistent with the current API contract.

## Implementation and tests

- Parse same-element selector components and combine their predicates with logical AND.
- Keep implementation in `document.go`.
- Keep regression tests in `document_test.go`, beside the implementation.
- Cover tag/attribute, class/class, ID/class, and multi-component matching plus unsupported combinators.

## Verification

The preceding attribute-selector commits are still awaiting a completed cross-platform GitHub Actions run. This increment requires its own fresh CI run; no test-pass claim is made before it completes.
