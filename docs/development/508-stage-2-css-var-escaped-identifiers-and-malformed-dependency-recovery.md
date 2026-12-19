# Stage 508 — Verify escaped var() identifiers and malformed-token dependency recovery

## Goal

Finish the remaining CSS custom-property failures after the parser, shorthand, namespace, and comment-removal work. Verify escaped function/property identifiers and make malformed-declaration expectations consistent with CSS inheritance and dependency evaluation.

## Planned changes

- Ensure escaped `var()` function names and escaped custom-property identifiers are tested with a custom property available in the element's inheritance chain.
- Verify malformed custom-property declarations are discarded at parse time and do not create dependency edges or false cycles.
- Keep all CSS tests in root `css_test.go`, beside `css.go`.
- Record exact-head Go/CSS Fuzz outcomes; CI failures do not block Stage 509.

## Progress

- [x] Go [50438923251](https://github.com/jilieryuyi/go-headless/actions/runs/50438923251) shows only the escaped-var scope fixture and malformed-var inherited-value expectation remain in the custom-property group.
- [x] Added `:root { --tone: teal; }` to the escaped identifier fixture so the consumer sibling inherits the custom property from a common ancestor.
- [x] Corrected the malformed child declaration expectation: the unbalanced `var(--missing;` declaration is rejected, so the child's dependent value resolves through the inherited parent `--broken: teal`, not the fallback.
- [x] Ubuntu Go [50439259612](https://github.com/jilieryuyi/go-headless/actions/runs/50439259612) passed `go test ./...` and `go vet ./...` with `CGO_ENABLED=0`.
- [ ] Windows Go remains in progress, macOS is queued, and CSS Fuzz [50439259609](https://github.com/jilieryuyi/go-headless/actions/runs/50439259609) is in progress.

## Status

IMPLEMENTED; CI VALIDATION PENDING.
