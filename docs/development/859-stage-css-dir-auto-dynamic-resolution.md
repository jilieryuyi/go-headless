# Stage 859 — Correct dynamic :dir(auto) resolution for controls and editable subtrees

**Status: implementation and regression fixture repair committed; exact-head verification pending**

## Context

After the Go 1.23 root-package compile fixes, Ubuntu Actions run [50689429797](https://github.com/jilieryuyi/go-headless/actions/runs/50689429797) reached the root test suite and exposed failures in recently added CSS :dir(auto) regressions. Input direction is not recalculated after value/type mutation, contenteditable subtree direction does not follow its current editable ancestor, and a reparenting fixture panics because it calls AppendChild on an already attached node.

## Goals and acceptance criteria

- [x] Archive this plan before changing CSS behavior or tests.
- [x] Inspect the :dir(auto) direction resolver, form-control mutation hooks, contenteditable inheritance, and node reparenting APIs.
- [x] Fix input auto-direction to derive from the current relevant value/type state when `dir` is missing, while preserving LTR telephone-state behavior.
- [x] Fix nested editable `dir=auto` descendants so their text contributes to the same editing host's auto-direction scan.
- [x] Correct the reparenting fixture to detach the node before attaching it to another parent, without weakening assertions.
- [x] Keep CSS tests in root `css_test.go` beside the CSS implementation.
- [x] Retain and correct focused regressions for dynamic input value/type, nested editable ancestry, and reparenting.
- [x] Update the master plan and roadmap; exact-head Actions evidence remains pending.
- [ ] Verify focused and full CGO-disabled tests/vet on the exact head; CI failures do not block subsequent work.

## Constraints

- Do not weaken :dir matching or substitute a static direction snapshot for dynamic auto resolution.
- Do not change the HTML parser's DOM ownership invariants to permit attaching an already-parented node.
- Do not claim full CSS Selectors conformance based on this bounded fix.

## Progress

- Base HEAD: `8c7640c6711354e88573f553ceb03d50d9216da6`.
- Actions run [50689429797](https://github.com/jilieryuyi/go-headless/actions/runs/50689429797): Ubuntu `go test ./...` reached root tests and failed `TestCSSDirAutoLiveInputValueAndTypeMutation`, `TestCSSDirAutoLiveContentEditableSubtreeMutation`, and `TestCSSDirAutoNestedContentEditableReparenting`; the JS package and subpackages passed. Windows/macOS were still in progress when inspected.
- Stage 857 compile compatibility work is included in this run's checkout and no longer blocks root test execution.
- Implementation commits: `76c09394ba9e75578d34b26b2d13f91b3f3d686e` (live direction resolution), `55958ef935b90b903e3362e9b9271f9938b39f7c` (detach before reparenting in the fixture), `d1f13d1f5d300f14ec4eceb0a1e64357e2ababec` (limit the nested-editable exception to actual editable descendants), and `17779d9f421889eba60358c3f9f1abdd5decf708` (cover ordinary `dir=auto` descendants as scan boundaries), `4edb7af3894ab68724e2702f30a7e3c0c7131bdb` (preserve URL input inheritance and editable-host scanning), and `719f36f1c3a183e9161b76cad24df18a878fe363` (detach sibling nodes before reordering), `b1c7d6575a56ae2c2c0ea31c2c1e9eca7f6db211` (detach the directionality candidate before moving it under a scan-boundary node).
- Follow-up Actions runs [50689664107](https://github.com/jilieryuyi/go-headless/actions/runs/50689664107) and [50689670462](https://github.com/jilieryuyi/go-headless/actions/runs/50689670462) cover the first implementation/test-fix heads. Run [50689749745](https://github.com/jilieryuyi/go-headless/actions/runs/50689749745) exposed additional directionality edge cases: URL inputs without dir must inherit, contenteditable hosts still contribute text to ancestor auto direction, and a sibling-reorder fixture also needed explicit detachment. These were corrected in the latest commits; Run [50689867633](https://github.com/jilieryuyi/go-headless/actions/runs/50689867633) on the earlier `17779d9` head confirmed the URL inheritance and contenteditable ancestor-scan regressions and still found one attached-node panic in the second reparenting step. The URL and editable fixes were committed in `4edb7af`/`719f36f`; the final fixture detachment was committed in `b1c7d65`. Exact-head Actions [50690166912](https://github.com/jilieryuyi/go-headless/actions/runs/50690166912) and [50690166911](https://github.com/jilieryuyi/go-headless/actions/runs/50690166911) are queued.


- New exact-head run [50690166911](https://github.com/jilieryuyi/go-headless/actions/runs/50690166911) exposed one older cross-depth directionality regression fixture: a nested dir=auto element under an explicit dir=ltr wrapper correctly inherits LTR, but the test expected RTL; the fixture also reparented the wrapper without detaching it. Corrected both assertions and explicit detach/reinsert in commit 5c5bae8e8a07d631d85a0b3dfe8e5f7efd5b6e7b. New exact-head CI pending.

- Follow-up run [50690399342](https://github.com/jilieryuyi/go-headless/actions/runs/50690399342) found another attached-node fixture in TestCSSDirAutoLiveCommentAndNonElementBoundaries. The RTL text candidate is now detached from the outer node before it is appended under the nested boundary, in commit a488ab51bba3a536ef9c2153d280fe0721d0650c. Exact-head test/vet pending.

- Actions run [50690684165](https://github.com/jilieryuyi/go-headless/actions/runs/50690684165) passed the JS package but found two more CSS fixture defects: the comment-boundary case expected a later RTL candidate to win despite an earlier LTR candidate, and the element-replacement case reparented an attached node. Corrected candidate ordering assertions and detach-before-reparent operations in `c261fdf79f0e22c680277b0e15a64845dcc7dd07`. Exact-head full test/vet pending.

- Follow-up run [50690812266](https://github.com/jilieryuyi/go-headless/actions/runs/50690812266) reached another older CSS regression, TestCSSDirAutoLiveSpecialElementScanExclusions. It moved text and special elements between parents without detaching them first. Corrected bdi text movement and script/style/textarea reordering in `d87226a7cdce65cfb922403ad069b67ef4e3ec06`. Exact-head verification pending.

- The same CI run pinpointed a second ownership transition in the special-element test: after moving the bdi text node into the outer host, the fixture needed to detach it from that host before restoring it under a replacement bdi. Fixed in `44e08e27169ea8fc8e5d947a93f60305243e368a`. Exact-head verification pending.


- Exact-head Actions run [50691091492](https://github.com/jilieryuyi/go-headless/actions/runs/50691091492) is still in progress on commit `44e08e27169ea8fc8e5d947a93f60305243e368a`; Ubuntu, macOS, and Windows test steps had started, with vet steps not yet reached at last inspection. This is pending evidence, not a pass or failure.


- Exact-head run [50691091492](https://github.com/jilieryuyi/go-headless/actions/runs/50691091492) completed with failure on Ubuntu, macOS, and Windows. All three root-package runs failed before vet: (1) `TestPageLoadsExternalScriptsThroughOnRequest` observed an empty URL.Path for the root URL rather than `/`; (2) `TestPageJavaScriptExecutionHonorsContextCancellation` incorrectly expected a nil Document although NewPage installs an initial empty Document; (3) `TestPageOnLoadNavigationStopsStaleCallbackBatch` deadlocked by re-entering the same sync.Once from synchronous OnLoad dispatch and hit the 10-minute test timeout. No CSS-specific failing test appeared in the logs, and the JS/subpackages passed, but the full repository suite did not pass. These root navigation issues are handled under Stage 865; Stage 859 remains pending full-suite verification.
