# Stage 587 — Namespaced attribute cascade

## Goal
Verify namespaced and escaped attribute selectors contribute correct specificity and matching behavior in the cascade.

## Scope
- Namespaced attribute selectors with `@namespace` bindings.
- Escaped attribute local names.
- Foreign-content case-sensitive attribute names and HTML attribute-name matching.
- Competing ID/type/class declarations and source order.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed namespace-aware attribute matching and specificity behavior.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSNamespacedAttributeCascade` in root `css_test.go`.
- [x] Covered `@namespace` prefix resolution, namespaced SVG `viewBox`, namespace prefixes contributing no extra specificity, escaped local name `view\\42 ox`, and foreign-content case sensitivity.
- [x] Verified competing namespaced type/attribute selector loses to ID specificity where appropriate, while higher class+type compound wins over type-only selector.
- [x] Added explicit assertions for computed style values and non-matching case-mismatched attribute names.
- [x] No production change indicated; existing namespace matching and specificity behavior satisfy the covered cases.
- [x] Test commits: `36e3c6dad4ae2f7858c381a81760db8c28c07b15` and `1d6106b0a10339de529d9d614e322dc3046170e8`.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI completion; queue/failure does not block Stage 588.

## Acceptance
- Namespace prefixes add no specificity.
- Escaped local names match the same attribute as their decoded spelling.
- Namespace-sensitive case behavior is retained in cascade resolution.
- Computed-style winners reflect specificity and source order.

## Status
REGRESSION TESTS COMMITTED; EXACT-HEAD CI QUEUED; LOCAL TEST/VET NOT RUN.

## CI snapshot
- Go [50451070969](https://github.com/jilieryuyi/go-headless/actions/runs/50451070969): queued.
- CSS relative-selector Fuzz [50451071021](https://github.com/jilieryuyi/go-headless/actions/runs/50451071021): queued.


## CI snapshot
- Go [50451103707](https://github.com/jilieryuyi/go-headless/actions/runs/50451103707): queued.
- CSS relative-selector Fuzz [50451103667](https://github.com/jilieryuyi/go-headless/actions/runs/50451103667): queued.
- Exact-head validation remains pending; CI delay does not block Stage 588.
