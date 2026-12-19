# Stage 511 — Verify namespace context in :has() sibling-relative selectors

## Goal

Extend the Stage 510 namespace regression coverage from child-relative selectors to adjacent- and general-sibling relative selectors. Confirm namespace bindings remain intact through nested functional selector lists and do not cross-match sibling elements from another namespace.

## Scope and decisions

- Add focused tests beside `css.go` in root `css_test.go`.
- Cover `:has(+ math|rect)` and `:has(~ svg|circle)`.
- Cover a nested `:is()` selector list in a general-sibling relative selector.
- Include negative cases where the sibling has the right local name but the wrong namespace.
- Keep this increment test-first; modify production matching only if tests expose a defect.
- Track exact-head Go CI and CSS Fuzz independently; CI failures never block Stage 512.

## Verification

- Run focused and full Go tests plus vet when local execution is available.
- Record Ubuntu, Windows, macOS and CSS Fuzz outcomes for the exact test commit.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add colocated namespace-aware sibling-relative :has() tests in root `css_test.go`, covering adjacent/general siblings and nested `:is()`.
- [x] Strengthen the negative case in follow-up commit `1be5f7e755005af6ba22b16c6b2bf0e0aff738f8`: wrong-namespace same-name sibling is now immediately adjacent to its own subject, so the negative assertion exercises the intended boundary.
- [ ] Run focused/full tests and vet where available.
- [x] Trigger exact-head Go [50439703298](https://github.com/jilieryuyi/go-headless/actions/runs/50439703298) and CSS Fuzz [50439703288](https://github.com/jilieryuyi/go-headless/actions/runs/50439703288) for test commit `497b79454f7e0767a38913ae6467c494751f45ee`; Original run: Go Ubuntu/Windows passed, macOS queued; CSS Fuzz in progress at last check. The corrected negative test triggered follow-up Go [50439828242](https://github.com/jilieryuyi/go-headless/actions/runs/50439828242) (queued) and CSS Fuzz [50439828227](https://github.com/jilieryuyi/go-headless/actions/runs/50439828227) (in progress). Final outcomes pending.
