# Stage 0 — Repository Audit

## Snapshot

- Repository: `jilieryuyi/go-headless` (public Go module).
- Working branch: `main`; repository default branch is also `main`.
- Audited HEAD: `7d80d6d4ac6736d72e4c607512a689e1e91178ea`.
- Go module: `github.com/jilieryuyi/go-headless`, Go 1.23, dependency `golang.org/x/net v0.38.0`.
- CI: Go 1.23, `CGO_ENABLED=0 go test ./...` and `go vet ./...` on Ubuntu, macOS, and Windows.
- Existing project guidance: `docs/architecture.md` and `docs/roadmap.md`.

## Existing source layout

The repository is currently a compact, single-package implementation:

- `browser.go`: browser construction, HTTP client defaults, viewport/output configuration.
- `page.go`: navigation, response metadata, document access, page layout entry point.
- `document.go`: HTML5 parsing, DOM traversal, simple query APIs, serialization.
- `css.go`: embedded stylesheet parsing, selector matching, cascade, inherited properties, inline declarations.
- `layout.go`: initial block-flow geometry, box-model sizing, percentage constraints, adjacent sibling margin collapsing.
- Tests are colocated: `page_test.go`, `css_test.go`, `layout_test.go`, and `render_options_test.go`.

## Confirmed capabilities and boundaries

- HTTP(S) navigation through Go's `net/http`.
- HTML5 parsing via `golang.org/x/net/html`.
- Basic document title/text/HTML inspection and tag, ID, class queries.
- A limited embedded/inline CSS subset with basic specificity, source order, `!important`, inheritance, descendant selectors, and a small shorthand expansion set.
- Initial block-flow geometry, px/percentage width handling, selected min/max constraints, box-sizing, and adjacent in-flow block-sibling vertical margin collapsing.
- No pixel painting, screenshot/image encoding, JavaScript runtime, inline formatting, flexbox, or grid implementation is claimed.

## Observations to carry into implementation

1. `layout.go` contains a stale API comment saying margin collapsing is not implemented, while the code and tests implement adjacent block-sibling collapsing. Update this when the next layout change touches the file.
2. `css.go` uses a deliberately small hand-written parser. Rule/block scanning is based on the next brace pair and does not yet provide a standards-grade tokenizer, nested at-rule handling, or robust error recovery. Preserve the intentionally limited contract and add focused regression tests before extending it.
3. Computed style recursively recomputes ancestor styles while resolving inheritance. This is a potential performance improvement, but should be measured before optimization.
4. `document.go` exposes lightweight element handles, not a complete engine-owned mutable DOM/Node API. Mutation semantics and broader selectors remain roadmap work.
5. Layout's adjacent sibling margin collapsing is implemented, but parent/child edge collapse, empty-block collapse, and BFC behavior remain explicitly unsupported.
6. The current roadmap already captures most major future milestones. Extend it rather than replacing it with a parallel plan.

## Verification status

This audit is based on repository metadata, the recursive `main` tree, and the source/test files fetched from GitHub. No local Go toolchain or Actions run was invoked during this audit, so no test or vet pass is asserted.

## Outcome

Stage 0 records the verified baseline and the working rules. The next code increment should be narrowly scoped and test-driven; do not begin pixel painting or a full CSS parser until the relevant intermediate APIs and invariants are specified.
