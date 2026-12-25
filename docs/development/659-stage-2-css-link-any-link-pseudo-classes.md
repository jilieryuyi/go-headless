# Stage 659 — CSS :link and :any-link static hyperlink applicability

## Plan
- Add static-markup support for the hyperlink pseudo-classes `:link` and `:any-link`.
- Match HTML `a`, `area`, and `link` elements only when an unnamespaced `href` attribute is present; an empty but present href remains a hyperlink.
- Exclude non-link elements, missing href attributes, and SVG/MathML lookalikes from this HTML-only stage.
- Since the renderer has no browsing-history state, document and test that static hyperlinks are treated as unvisited; `:link` and `:any-link` therefore share the same static match set.
- Cover functional selector composition, specificity, serialization round-trip, and computed-style cascade.
- Keep tests in root `css_test.go`; only change production code after focused tests establish the desired behavior.

## Acceptance criteria
- HTML anchors, areas, and link elements with href match both pseudo-classes.
- Missing href does not match; empty href does.
- Namespace lookalikes and unrelated elements do not match.
- `:is()`, `:where()`, `:not()`, specificity, serialization, and cascade are correct.
- Exact-head Go test/vet and bounded CSS fuzz outcomes are recorded; CI failures do not stop other work.

## Progress
- [x] Record plan before implementation.
- [x] Add focused tests in root `css_test.go`.
- [x] Implement parser and matcher support in `css.go`.
- [x] Update master plan and roadmap.
- [ ] Verify CI and archive results.


## CI checkpoint
- [x] Go test/vet passed on Ubuntu and macOS in run `50465128848`.
- [ ] Windows Go test is still running.
- [ ] Bounded CSS fuzz run `50465128876` is in progress.


## Go test/vet result
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run `50465128848`).
- [ ] Bounded CSS fuzz run `50465128876` remains in progress.


## Final validation
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run `50465128848`).
- [x] All five bounded CSS fuzz steps passed (run `50465128876`).
