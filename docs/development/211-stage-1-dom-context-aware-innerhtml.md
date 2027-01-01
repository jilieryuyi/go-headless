# Stage 211 — Context-aware Element innerHTML

## Goal

Expose fragment-level HTML inspection and replacement on `Element`, complementing the existing outer-element `HTML()` and text-only `SetTextContent()` APIs.

## Plan and progress

- [x] Inspect the current `Element` API and confirm `HTML()` serializes the element itself.
- [x] Confirm the project already depends on `golang.org/x/net/html`, which provides context-aware `ParseFragment`.
- [x] Add colocated tests in root `document_test.go` for fragment serialization, context-sensitive parsing, replacement semantics, and invalid receivers.
- [x] Implement `InnerHTML()` and `SetInnerHTML(string)` using the element as the HTML fragment parsing context.
- [x] Ensure parsing completes before existing children are mutated.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## Compatibility and safety

- `HTML()` remains the outerHTML-like serializer; its behavior is unchanged.
- `InnerHTML()` serializes only child nodes.
- `SetInnerHTML()` parses markup in the receiving element's context, then replaces only that element's children.
- Existing `SetTextContent()` remains the safe text-only mutation API.
- Keep DOM tests in root `document_test.go`.
- CI failures or queue delays do not block later development, but validation remains explicitly pending.


## Implementation update

- Added `Element.InnerHTML() (string, error)`, serializing only child nodes.
- Added `Element.SetInnerHTML(string) error`, using `x/net/html.ParseFragment` with the receiving element as context, parsing before replacing old children.
- Preserved existing `Element.HTML()` outer-element serialization.
- Added tests for child-only serialization, HTML entity handling, parsed markup, sibling isolation, empty replacement, table-context `tbody` insertion, and invalid receivers.
- Test commits: `2b7cce21593eb8d5294726a7d9dad5805ff591bb`, `b5b0b497ce05886703f010317c3c01c49b340cb3`.
- Implementation commit: `0e1969757f2cedc3126a0e50f51ecb5beb9cfad9`.
- Initial Go CI run [50280975966](https://github.com/jilieryuyi/go-headless/actions/runs/50280975966) failed on both Ubuntu and Windows because the test used an unsupported child-combinator query in this DOM API. The implementation itself was not identified as the failure; the assertion was corrected to use a supported descendant query and direct child-node check in commit `ae4abe291fe4428ed442ce8a13fbb4a50791b555`.
- Exact corrected-head Go CI run [50281152600](https://github.com/jilieryuyi/go-headless/actions/runs/50281152600): Ubuntu and Windows tests/vet passed; macOS remains queued at the latest refresh.
