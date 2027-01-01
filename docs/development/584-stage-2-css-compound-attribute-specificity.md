# Stage 584 — Compound attribute specificity

## Goal
Verify attribute selector specificity adds correctly to other components in a compound selector, including namespaced and escaped attribute names.

## Scope
- ID + class + type + attribute combinations.
- Named namespace and escaped attribute local names.
- Matching flags do not add extra specificity.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed specificity addition across IDs, classes, type selectors, and attributes.
- [x] Added `TestCSSCompoundAttributeSelectorSpecificity` to root `css_test.go`.
- [x] Covered type + attribute, class + attribute, ID + attribute, namespaced type/attribute, escaped attribute names, and `i`/`s` flags.
- [x] Asserted each attribute contributes one class-level component; namespace prefixes and flags add none.
- [x] No production change indicated; no regression demonstrated.
- [x] Test commit: `d97233b197d792c776c8b4217d5c887f48d4fc8f`.
- [x] Supplemental nested functional pseudo-class specificity round-trip tests committed as `0838d0c8f877b2f9e3bc0024b3fc6df48b4c8e59`.
- [ ] Inspect exact-head Go/CSS Fuzz CI when available; run local focused/full Go tests and vet when an execution environment is available. CI queue/failure does not block Stage 585.

## Acceptance
- Specificity components add exactly once for each ID/class/type/attribute.
- Namespace prefixes and matching flags add no extra components.
- Escaped attribute names preserve the same specificity as their decoded form.

## Status
TESTS COMMITTED; CI STATUS PENDING; LOCAL TEST/VET NOT RUN.


## CI snapshot
- Go [50450753810](https://github.com/jilieryuyi/go-headless/actions/runs/50450753810): queued.
- CSS relative-selector Fuzz [50450753880](https://github.com/jilieryuyi/go-headless/actions/runs/50450753880): queued.
- Exact-head validation remains pending; CI delay does not block Stage 585.
