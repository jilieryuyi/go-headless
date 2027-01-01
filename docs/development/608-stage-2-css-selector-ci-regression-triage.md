# Stage 608 — Triage CSS selector CI regressions

**Status: IMPLEMENTED; UBUNTU/WINDOWS PASSED; MACOS/FUZZ PENDING**

## Trigger
Stage 604 Go workflow [50454054212](https://github.com/jilieryuyi/go-headless/actions/runs/50454054212) failed on Ubuntu and Windows during `Test without CGO`; macOS remained queued at inspection. The CSS relative-selector Fuzz workflow [50454054255](https://github.com/jilieryuyi/go-headless/actions/runs/50454054255) completed successfully.

## Initial failure clusters
- `:has()` relative-selector matching and forgiving/unforgiving branch handling.
- CSS comments at attribute-selector and functional-pseudo token boundaries.
- Namespace-qualified attribute matching and escaped attribute names/values.
- Invalid UTF-8 and escaped control-character attribute value handling.

These failures are observed on the Stage 604 test-only commit, before Stages 605–607. Do not attribute them to later changes without exact-head evidence.

## Plan
- [x] Retrieved Windows failure logs and grouped the failures; confirmed malformed UTF-8 quoted attribute values were accepted by normalization because decoding occurred only during matching.
- [x] Reproduced the malformed UTF-8 acceptance with the existing `TestCSSAttributeInvalidUTF8Handling` failure and added `TestCSSAttributeSelectorRejectsInvalidUTF8DuringNormalization` in root `css_test.go`.
- [x] Fixed `normalizeCSSAttributeSelector` to validate quoted values with `decodeCSSString` and unquoted values with `decodeCSSIdentifier` before normalization.
- [x] Added colocated regression coverage; all CSS tests remain in root `css_test.go`.
- [ ] Re-run focused tests, full `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` where execution is available.
- [x] Corrected CSS test fixtures that manually set `Parent`/`FirstChild` without maintaining complete child/sibling links; converted eight single-child pairs, two helper builders, two nested child fixtures, and mixed-sibling scenario groups to `AppendChild` and isolated trees (commits `042c6ca`, `d301322`, `1d6534d`, `c215e7a`, `e943e85`, `076ba69`; earlier repair `f927718`).
- [ ] Go run [50454822879](https://github.com/jilieryuyi/go-headless/actions/runs/50454822879) and CSS Fuzz run [50454822878](https://github.com/jilieryuyi/go-headless/actions/runs/50454822878) for fixture corrections are queued. The UTF-8 fix run [50454597397](https://github.com/jilieryuyi/go-headless/actions/runs/50454597397) remains queued and Fuzz [50454597377](https://github.com/jilieryuyi/go-headless/actions/runs/50454597377) was in progress at last inspection.
- [x] Corrected `:has()` relative selector-list parsing to reject any invalid or comment-only branch; nested `:has()` remains rejected. This follows unforgiving relative-selector-list semantics (commit `5e6666b`).
- [x] Fixed mixed `+ ... ~ ...` traversal classification to detect general-sibling combinators anywhere in a relative chain (commit `14b164b`); isolated mixed-sibling test fixtures to prevent unrelated scenarios sharing later siblings.
- [x] Corrected test-only escape literals and computed-style defaults in the Stage 605–607 tests; corrected the specificity expectation for `section:nth-last-child(odd of :has(> #target))` and removed the forbidden nested-`:has()` specificity case.
- [x] Exact-head Go run [50455667373](https://github.com/jilieryuyi/go-headless/actions/runs/50455667373): Ubuntu and Windows passed; macOS remained queued at last inspection. CSS Fuzz run [50455667447](https://github.com/jilieryuyi/go-headless/actions/runs/50455667447) remained in progress.
- [x] Resolved namespace URI token boundaries, escaped/plain namespace prefix alias identity, escaped punctuation serialization, and the previously failing escaped attribute delimiter and escaped class identifier paths. Stage 611 adds a direct end-to-end regression for the complete punctuation marker set.
- [ ] Final exact-head Go/CSS Fuzz and macOS validation remain pending; continue Stage 612 without blocking on queue delays.

## Constraints
- Continue directly on `main`.
- Keep plan/progress archived and update aggregate plan and roadmap.
- Do not mark validation complete without exact-head passing evidence.


## Follow-up fixture triage
- Replaced incomplete manually linked child fixtures with `AppendChild` so :has() traversal sees consistent `FirstChild`/`LastChild`/sibling links (commits `f927718f528ac832e6e343809faa544368aa0156`, `042c6ca`, and subsequent cleanup).
- Corrected test-only namespace URI mismatch in `TestCSSNamespacedAttributeCascade` and corrected the `|=` operator fixture from `urn:example` to the standards-conforming `urn-example`.
- Removed computed-style absence assertions that conflated initial CSS values with matched declarations; direct selector match assertions remain.
- Corrected raw CSS test fixtures that accidentally contained doubled backslashes where one CSS escape was intended.
- Latest fixture cleanup commit: `2bbfb1a06ac0c144ced29046565767f5b732821b`.
- Exact-head Go [50455101167](https://github.com/jilieryuyi/go-headless/actions/runs/50455101167) and CSS Fuzz [50455101145](https://github.com/jilieryuyi/go-headless/actions/runs/50455101145): queued.
- Local Go tests/vet remain unavailable in this environment. Keep the remaining namespace/comment/value cases open until exact-head CI results are available.
