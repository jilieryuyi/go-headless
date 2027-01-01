# Stage 985 — Inert script and template resource filtering

## Goal

Close an execution-safety gap before connecting parser sessions to navigation: scripts inside HTML template contents and script elements in foreign namespaces must not be treated as executable HTML scripts.

## Implementation

- Added shared HTML script classification helpers based on the HTML namespace and template ancestry.
- Resource discovery now skips template subtrees entirely, so inert template descendants do not trigger stylesheet, image, or script fetches.
- Resource discovery excludes SVG/MathML foreign-content script elements from HTML script records and script resource requests.
- The existing whole-document script execution path now uses the same classification helper, preventing template-contained or foreign-content scripts from being passed to the JavaScript executor.
- Kept normal HTML scripts, including scripts outside templates, on the existing execution path. This does not yet implement parser-time scheduling or change async/defer behavior.

## Regression coverage

All tests remain in page_pipeline_test.go.

- Resource discovery includes only active HTML script resources, excluding template-contained resources and SVG scripts.
- A template-contained style element does not contribute CSS declarations to elements outside the template.
- Script execution invokes the configured executor only for an active HTML script, not template or SVG scripts.

## Compatibility and remaining scope

- Template descendants are inert as part of the containing document. If a future API explicitly instantiates/clones template content into a live document, that new document lifecycle must independently discover its resources.
- Foreign namespace scripts are not HTML classic scripts; SVG-specific scripting behavior is not implemented by this page engine.
- type=module remains unsupported by the current executor. The parser-session scheduler must classify it explicitly rather than accidentally treating it as classic.
- This stage does not yet change the current whole-document navigation pipeline. It prepares a consistent script filter that the future incremental scheduler can reuse.

## Acceptance criteria

- [x] Exclude template descendants from document resource discovery.
- [x] Exclude foreign-namespace script nodes from HTML script resource discovery.
- [x] Exclude template-contained and foreign-namespace scripts from the existing JavaScript execution pass.
- [x] Exclude template-contained style elements from navigation style preparation and CSS cascade collection.
- [x] Add colocated resource-discovery and execution regression tests.
- [x] Add explicit parser-session script kind/scheduling metadata for classic/module/unsupported and async/defer cases (Stage 986).
- [ ] Build resource checkpoints for preceding stylesheets and parser-blocking external scripts.
- [ ] Integrate parser sessions into candidate navigation without weakening byte budgets, cancellation, or commit isolation.
- [ ] Validate with focused/full tests, vet, race, CGO-disabled checks, and Linux/macOS/Windows CI.

## Validation status

Changes are committed directly to main. Exact-head Actions run [50731252357](https://github.com/jilieryuyi/go-headless/actions/runs/50731252357) is queued; no test result is claimed.
