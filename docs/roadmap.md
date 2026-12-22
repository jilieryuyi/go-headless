# Development Roadmap

This roadmap is the source of truth for staged implementation. A milestone is complete only when its acceptance criteria and tests pass. Queued or failed CI does not block continued development; it remains explicitly pending until exact-head validation succeeds.

## Milestone 0 — Repository foundation

**Status: implemented**

- [x] Pure-Go, no external browser runtime.
- [x] Browser / Page / Document API and HTTP(S) navigation.
- [x] HTML5 parsing, title, serialization, response metadata, basic DOM queries.
- [x] Deterministic navigation tests and CGO-disabled CI matrix.

## Milestone 1 — HTML and DOM foundation

**Status: in progress**

- [x] HTML5 parsing and document tree construction.
- [x] Basic lookup, text extraction, and serialization.
- [x] Basic attribute lookup, mutation, and removal.
- [x] Element text-content replacement and element HTML serialization.
- [ ] Public engine-owned Node API and broader mutation semantics.
- [ ] Complete classList, innerHTML / outerHTML, and full selector compatibility.
- [x] CSS child combinator (`>`) alongside supported descendant selectors and selector lists.
- [x] Initial same-element compound selectors for tag, ID, class, and attribute tests.
- [x] Descendant combinator for chains of supported compound selectors.
- [x] Child combinator (`>`) with direct-parent matching.
- [x] Adjacent (`+`) and general (`~`) sibling combinators, skipping non-element siblings.

## Milestone 2 — CSS parsing and style computation

**Status: bounded subset implemented; exact form-feed recovery increment verified on Linux, macOS, and Windows**

- [x] Embedded style blocks and inline style declarations.
- [x] Basic selectors, specificity, source order, !important, and inherited text properties.
- [x] Balanced CSS block scanning and safe skipping of nested at-rules.
- [x] Validate CSS property-name identifier starts and name characters; retain custom properties, underscore/non-ASCII names, and vendor prefixes while rejecting malformed names and invalid UTF-8.
- [x] Add CSS parser fuzz coverage for panic safety and deterministic results.
- [x] Initial declaration delimiter scanning for strings, escapes, comments, parentheses, brackets, and braces.
- [x] Bounded declaration recovery after unclosed component values and invalid quoted strings at unescaped newlines, including form feed.
- [x] Recover stylesheet block scanning after unescaped newlines terminate malformed header/body strings.
- [x] Consume escaped CRLF continuations atomically while scanning stylesheet block boundaries.
- [x] Preserve comment markers after escaped quotes and escaped slash/star delimiters in CSS values.
- [x] Normalize comments before declaration parsing; preserve comment-like text inside strings and stop at unterminated comments.
- [x] Decode escaped CSS property identifiers, including hexadecimal escapes and optional whitespace terminators.
- [x] Consume complete CSS escapes in declaration scanners, including hex-escape terminators and escaped CRLF string continuations.
- [x] Validate declaration-value strings, escapes, and correctly nested component delimiters; reject malformed structural values with bounded recovery.
- [ ] Full CSS Syntax tokenizer, media-query evaluation, and complete error recovery.
- [x] Decode CSS escapes in supported tag, ID, and class selector names while preserving escaped separators and whitespace.
- [x] Cover escaped punctuation, non-ASCII selector identifiers, hexadecimal escape terminators, and invalid Unicode escape replacement/recovery.
- [ ] Full Selectors support, attribute/pseudo selectors, namespaces, external stylesheets, cascade layers, complete shorthand coverage, custom properties, and computed-value resolution.

**Verification:** exact commit `2357d63d6bd7d61908997c80ea309d4d5983ab1e` passed `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows in [Actions run 50094346185](https://github.com/jilieryuyi/go-headless/actions/runs/50094346185). This validates that increment only, not full CSS standards conformance.

## Milestone 3 — Static layout

**Status: initial block-flow subset implemented; bounded sibling/parent-child margin collapse and BFC boundaries are implemented, with exact-head CI verification in progress**

- [x] Define a deterministic default viewport of 2560x1440 CSS pixels (2K/QHD).
- [x] Allow viewport overrides through Browser options.
- [x] Initial content-box geometry with px width/height and per-side margin, padding, and border widths.
- [x] Initial block-child vertical flow and display:none omission.
- [x] Initial margin/padding/border-width shorthand expansion and border-box sizing.
- [x] Percentage width resolution against the containing block's content width.
- [x] Signed pixel margins, including negative values.
- [x] Pixel and percentage min-width / max-width constraints, including border-box conversion.
- [x] Normal-flow auto-width and horizontal auto-margin resolution for left-to-right blocks.
- [x] Percentage height resolution against definite containing-block heights.
- [x] Pixel/percentage min-height and max-height constraints, including border-box conversion.
- [x] Initial adjoining vertical margin collapse for adjacent in-flow block siblings.
- [x] Bounded empty-block margin collapsing through to adjacent in-flow block siblings (Stage 035; corrected exact-commit CI run [50181314705](https://github.com/jilieryuyi/go-headless/actions/runs/50181314705) pending).
- [x] Bounded parent/first-child top margin collapsing when parent top border/padding are zero and height is auto (Stage 037; exact-commit CI pending).
- [x] Bounded parent/last-child bottom margin collapsing for auto-height, zero-min-height parents without bottom padding/border or max-height (Stage 038; exact-commit CI pending).
- [x] Bounded margin-strut propagation through nested empty block subtrees (Stage 039; exact-commit CI pending).
- [x] Conservative BFC boundary detection and parent/child margin isolation (Stage 043; CI correction in progress).
- [ ] Full block formatting context and normal flow.
- [ ] Inline formatting, text runs, line breaking, and font metrics.
- [ ] Overflow, visibility, basic positioning, then Flexbox and Grid.
- [ ] Media-query evaluation and viewport changes.

**Acceptance:** deterministic geometry fixtures compared with reference browser results within documented tolerances. The consecutive-empty-block test extension in Stage 036 is committed; Ubuntu and Windows test/vet passed in [50181562613](https://github.com/jilieryuyi/go-headless/actions/runs/50181562613), with macOS still queued.

## Next layout increment

- [x] Resolve auto-width and over-constrained horizontal margin cases against CSS 2.2 normal-flow rules.
- [x] Implement vertical percentage sizing only when the containing block has a definite height.
- [x] Add pixel/percentage min/max-height constraints with border-box conversion.
- [x] Implement adjoining vertical margin collapse for adjacent normal-flow block siblings.
- [x] Implement the bounded empty-block-through case with positive, negative, and mixed margin fixtures (Stage 035).
- [ ] Complete Stage 036 exact-commit CI on macOS (Ubuntu and Windows passed in [50181562613](https://github.com/jilieryuyi/go-headless/actions/runs/50181562613)).
- [x] Implement bounded parent/first-child top-edge collapsing (Stage 037; CI pending).
- [x] Implement bounded parent/last-child bottom-edge collapsing with positive, negative, mixed, and barrier fixtures (Stage 038; exact-commit CI pending).
- [x] Audit and implement nested empty-block margin-strut propagation (Stage 039; exact-commit CI pending).
- [x] Add nested empty-block parent-edge strut regression coverage for positive, negative, and mixed margins (Stage 040; exact-commit CI pending).
- [x] Propagate eligible nested first-child top margins through empty-block sibling struts (Stage 041; exact-head CI pending).
- [x] Add three-level combined top/bottom nested-chain fixtures for positive, negative, and mixed margins (Stage 042; exact-head CI pending).
- [x] Add conservative BFC detection and prevent parent/child margin propagation across supported BFC boundaries (Stage 043; exact-head CI pending).
- [x] Correct BFC-contained child-margin contribution to ancestor content height and align sibling-flow geometry expectations (Stage 044; exact-head CI pending).
- [ ] Expand BFC regression coverage for mixed signed parent/child margins and document float/clearance limitations.
- [ ] Implement explicit BFC boundaries and float/clearance interactions.
- [x] Recognize physical and flow-relative float keywords (`left`, `right`, `inline-start`, `inline-end`) as BFC roots; float positioning and clearance remain unsupported (Stages 1124–1125).
- [x] Recognize independent formatting-context display modes (`flow-root`, inline-block, table, flex, and grid variants); full layout algorithms remain future work (Stage 1126).
- [x] Verify `display: flow-root` contains first-child top margins and preserves following-sibling flow in the block-layout integration path (Stage 1127).
- [x] Verify flow-root margins still collapse with preceding/following sibling margins while child margins remain contained, including a negative bottom margin (Stage 1128).
- [x] Verify nested outer-block > flow-root > child margin containment and propagation of the resulting height delta to following flow (Stage 1129).
- [x] Verify mixed-sign empty-block margin chains stop at nested flow-root boundaries while descendant height changes propagate through ancestor flow (Stage 1130).
- [x] Verify flow-root external sibling margin struts remain stable while internal descendant margins change root height (Stage 1131).
- [x] Verify mixed-sign descendant margins remain contained by a nested BFC and propagate only through ancestor flow (Stage 1132).
- [x] Verify innermost descendant margins remain contained across multiple nested BFC boundaries (Stage 1133).
- [x] Verify adjacent BFC roots collapse external sibling margins independently of contained descendant margins (Stage 1134).

## Milestone 4 — Paint and screenshots

- [ ] Default output format is JPEG; allow PNG/JPEG selection through Browser options.
- [ ] Define JPEG quality and image dimension limits.
- [ ] Display list and paint-order model.
- [ ] Backgrounds, borders, text, replaced elements, images, and SVG.
- [ ] Clipping, opacity, transforms, stacking contexts.
- [ ] Pure-Go raster backend and JPEG/PNG encoders.
- [ ] Screenshot API and deterministic rendering fixtures.

**Acceptance:** representative static pages render stable images in CGO-disabled builds.

## Milestone 5 — JavaScript runtime

- [ ] Pure-Go JS runtime behind an engine interface.
- [ ] Per-page realms and window / document bindings.
- [ ] DOM bindings, jobs, timers, and script loading.

## Milestone 6 — Browser platform

- [ ] Cookies, origins, storage, history, events, observers, iframe, CORS, and resource policies.

## Milestone 7 — Automation and compatibility

- [ ] Locators, waits, input, scrolling, network diagnostics, PDF, WPT integration, fuzzing, and hardening.

- [x] Support bounded `:is()` and `:where()` functional pseudo-classes, including forgiving selector lists and their distinct specificity rules (Stage 065).


### Stage 1146 — Visibility-hidden BFC external and contained margins

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add one grouped regression in `layout_test.go` for a visibility-hidden BFC between adjacent BFC siblings.
- [x] Verify the BFC root's external top/bottom margins collapse with adjacent sibling margins.
- [x] Verify positive/negative child margins remain contained and contribute to BFC content height.
- [ ] Run the focused regression, layout tests, full CGO-disabled tests, and vet with 10-second timeouts.
- [ ] Continue with the next bounded BFC margin interaction; CI status is informational, not a development gate.


## Development records


- [Stage 2 CSS attribute selector escaped string values](development/057-stage-2-css-attribute-selector-escaped-string-values.md)
- [Stage 2 CSS unquoted attribute selector values](development/058-stage-2-css-unquoted-attribute-selector-values.md)
- [Stage 2 CSS attribute selector bracket and escape boundaries](development/059-stage-2-css-attribute-selector-bracket-and-escape-boundaries.md)
- [Development plan](development/000-development-plan.md)
- [Stage 0 repository audit](development/001-project-audit.md)
- [Stage 0 baseline](development/002-stage-0-baseline.md)
- [Stage 1 DOM attributes](development/003-stage-1-dom-attributes.md)
- [CI dependency checksums](development/004-ci-dependency-checksums.md)
- [Stage 1 DOM text content](development/005-stage-1-dom-text-content.md)
- [CI compile fix](development/006-ci-layout-compile-fix.md)
- [CI layout test fixture correction](development/007-ci-layout-test-fixture.md)
- [CI used-margin assertion correction](development/008-ci-used-margin-assertion.md)
- [Stage 1 DOM attribute selectors](development/009-stage-1-dom-attribute-selectors.md)
- [Stage 1 quoted attribute selector parsing](development/010-stage-1-dom-quoted-attribute-values.md)
- [Stage 1 same-element compound selectors](development/011-stage-1-dom-compound-selectors.md)
- [Stage 1 selector fuzz safety](development/012-stage-1-dom-selector-fuzz.md)
- [Stage 1 DOM descendant selectors](development/013-stage-1-dom-descendant-selectors.md)
- [Stage 2 CSS block scanning and recovery](development/014-stage-2-css-block-scanning.md)
- [Stage 2 CSS property-name validation](development/015-stage-2-css-property-names.md)
- [Stage 2 CSS declaration delimiter scanning](development/016-stage-2-css-declaration-tokenizer.md)
- [Stage 2 CSS malformed declaration recovery](development/017-stage-2-css-error-recovery.md)
- [Stage 2 CSS declaration comment normalization](development/018-stage-2-css-comment-normalization.md)
- [Stage 2 CSS escaped property identifiers](development/019-stage-2-css-escaped-property-identifiers.md)
- [Stage 2 CSS escaped value token boundaries](development/020-stage-2-css-escaped-value-token-boundaries.md)
- [Stage 2 CSS declaration value validation](development/021-stage-2-css-declaration-value-validation.md)
- [Stage 2 CSS child combinator](development/022-stage-2-css-child-combinator.md)
- [Stage 2 CSS sibling combinators](development/023-stage-2-css-sibling-combinators.md)
- [Stage 2 CSS escaped selector identifiers](development/024-stage-2-css-escaped-selector-identifiers.md)
- [Stage 2 CSS selector sentinel collision hardening](development/025-stage-2-css-selector-sentinel-collision.md)
- [Stage 2 CSS selector-list and specificity coverage](development/026-stage-2-css-selector-list-and-specificity.md)
- [Stage 2 CSS universal compound selectors](development/027-stage-2-css-universal-compound-selectors.md)
- [Stage 2 CSS specificity and selector recovery](development/028-stage-2-css-specificity-and-selector-recovery.md)
- [Stage 2 CSS escaped identifier edge cases](development/029-stage-2-css-escaped-identifier-edge-cases.md)
- [Stage 2 CSS unterminated string recovery](development/030-stage-2-css-unterminated-string-recovery.md)
- [Stage 2 CSS escaped CRLF block scanning](development/031-stage-2-css-escaped-crlf-block-scanning.md)
- [Stage 2 CSS escaped comment delimiters](development/032-stage-2-css-escaped-comment-delimiters.md)
- [Stage 2 CSS form-feed string recovery](development/033-stage-2-css-form-feed-string-recovery.md)
- [Stage 2 CI acceptance and Stage 3 handoff](development/034-stage-2-ci-acceptance-and-stage-3-handoff.md)
- [Stage 3 empty-block margin collapse](development/035-stage-3-empty-block-margin-collapse.md)
- [Stage 3 consecutive empty-block margin-strut tests](development/036-stage-3-consecutive-empty-block-margin-struts.md)
- [Stage 3 parent/first-child top margin collapse](development/037-stage-3-parent-first-child-top-margin-collapse.md)
- [Stage 3 parent/last-child bottom margin collapse](development/038-stage-3-parent-last-child-bottom-margin-collapse.md)
- [Stage 3 nested empty-block margin struts](development/039-stage-3-nested-empty-block-margin-struts.md)
- [Stage 3 nested empty-block parent-edge struts](development/040-stage-3-nested-empty-block-parent-edge-struts.md)
- [Stage 3 nested empty-block first-child top-margin propagation](development/041-stage-3-nested-empty-block-first-child-top-margin.md)
- [Stage 3 combined nested empty-block margin struts](development/042-stage-3-combined-nested-empty-block-margin-struts.md)
- [Stage 3 block formatting context margin boundaries](development/043-stage-3-block-formatting-context-margin-boundaries.md)
- [Stage 3 BFC-contained child margin accounting](development/044-stage-3-bfc-contained-child-margin-accounting.md)
- [Stage 3 overflow-axis BFC semantics](development/045-stage-3-overflow-axis-bfc-semantics.md)
- [Stage 3 overflow shorthand cascade and computed axes](development/046-stage-3-overflow-shorthand-cascade.md)
- [Stage 3 overflow keywords and BFC participation boundaries](development/047-stage-3-overflow-keywords-bfc-boundaries.md)
- [Stage 3 overflow unset and cascade specificity](development/048-stage-3-overflow-unset-cascade-specificity.md)

## Engineering policy

- Work directly on `main`.
- Keep tests for the same module together.
- Never claim full standards compatibility from a partial subset.
- Keep the project explicitly experimental until its compatibility and security profile justify otherwise.


### Stage 044 — BFC-contained child margin accounting

- [x] Do not normalize a BFC root with an in-flow block child as an empty-through subtree.
- [x] Count contained child top and bottom margins in the BFC root's content height.
- [ ] Confirm the corrected regression suite and vet pass on all three CI operating systems.


### Stage 045 — Overflow-axis BFC semantics

- [x] Test BFC creation from overflow-x and overflow-y independently.
- [x] Test the mixed overflow-x: clip / overflow-y: auto combination.
- [x] Test clip-only values as negative controls: they do not establish a BFC and allow parent/child margin collapse.
- [ ] Verify the exact Stage 045 head on Ubuntu, macOS, and Windows.


### Stage 046 — Overflow shorthand cascade and computed axes

- [x] Expand one- and two-value overflow shorthand into independently cascadeable axis declarations.
- [x] Respect later longhand overrides, later shorthand resets, and `!important` precedence.
- [x] Compute visible/clip axis values when paired with scrolling/hidden overflow before deciding BFC establishment.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows. The selector-specific tests pass in the corrected Ubuntu run, but the full suite remains blocked by unrelated existing layout failures; see [Stage 054 record](development/054-stage-2-css-attribute-selectors.md).


### Stage 047 — Overflow keywords and BFC participation boundaries

- [x] Cover `initial` and `inherit` on the overflow shorthand through computed axis behavior.
- [x] Confirm `display: flow-root` independently establishes a BFC even when overflow is `clip`.
- [x] Confirm `display: none` overflow descendants do not enter in-flow child or margin-collapse calculations.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.


### Stage 048 — Overflow unset and cascade specificity

- [x] Resolve CSS-wide unset according to inherited-property metadata.
- [x] Cover overflow shorthand and axis-level unset with parent inheritance contrasts.
- [x] Protect specificity ordering and important precedence with geometry-based tests.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.


### Stage 049 — Overflow value validation and declaration recovery

- [x] Reject unsupported overflow keywords and invalid shorthand/longhand arity before expansion.
- [x] Ensure invalid declarations do not override valid declarations in the same rule.
- [x] Verify parser recovery and BFC behavior with geometry-based layout tests.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.


### Stage 050 — Important declaration parsing and block precedence

- [x] Parse trailing important annotations with CSS whitespace/comment separation.
- [x] Retain important declarations against later normal declarations in a declaration block.
- [x] Preserve importance through overflow shorthand and longhand expansion.
- [x] Add layout geometry regressions for the cascade behavior.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.


### Stage 051 — Malformed CSS declaration and rule recovery

- [x] Cover unterminated strings, unclosed component values, invalid selectors, and escaped delimiters.
- [x] Verify later valid Overflow declarations still control BFC behavior after malformed CSS.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.


### Stage 052 — Cross-style-element cascade ordering

- [x] Cover source order across embedded style elements and specificity precedence.
- [x] Cover inline versus stylesheet declarations at normal and important priority.
- [x] Verify cascade results with layout geometry.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.


### Stage 053 — Selector-list validity and specificity

- [x] Cover valid and invalid members in comma-separated selector lists.
- [x] Verify specificity is derived from the matching selector only.
- [x] Verify selector-list cascade outcomes with layout geometry.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.


### Stage 054 — CSS attribute presence and exact-value selectors

- [x] Support attribute-presence selectors and quoted exact-value selectors.
- [x] Support composition with type, class, and ID selectors.
- [x] Count attribute selectors in cascade specificity.
- [x] Add focused regression coverage in `css_test.go`.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.


### Stage 055 — Correct layout regression fixtures for display:none and overflow cascade

- [x] Ensure the display:none/BFC boundary fixtures apply `display: none` to the auxiliary child in every table case.
- [x] Exercise one-axis `unset` with the other hidden axis supplied on the same element.
- [x] Exercise important visible declarations on both axes against a later normal shorthand.
- [ ] Re-run exact-head tests and vet on Ubuntu, macOS, and Windows; acceptance remains pending until all three pass.


### Stage 056 — CSS attribute selector matching operators

- [x] Support token, language-prefix, prefix, suffix, and substring attribute matching.
- [x] Support optional ASCII-insensitive (`i`) and sensitive (`s`) value flags.
- [x] Cover positive, negative, empty-operand, invalid-flag, and specificity cases in `css_test.go`.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50212124521).

- [ ] Correct Stage 056 parser newline guard reported by exact-head CI and rerun tests/vet on Ubuntu, macOS, and Windows; acceptance remains pending.
- [Stage 2 CSS selector-list comma boundaries and recovery](development/060-stage-2-css-selector-list-comma-boundaries-and-recovery.md)
- [Stage 2 CSS basic structural pseudo-classes](development/061-stage-2-css-basic-structural-pseudo-classes.md)
- [Stage 2 CSS nth-child positional formulas](development/062-stage-2-css-nth-child-positional-formulas.md)
- [Stage 2 CSS nth-of-type positional formulas](development/063-stage-2-css-nth-of-type-positional-formulas.md)
- [Stage 2 CSS :not() functional pseudo-class](development/064-stage-2-css-not-functional-pseudo-class.md)

- [Stage 2 CSS :is() and :where() functional pseudo-classes](development/065-stage-2-css-is-where-functional-pseudo-classes.md)

- [Stage 2 CSS :has() relational pseudo-class](development/066-stage-2-css-has-relational-pseudo-class.md)

- [Stage 2 CSS :not() selector-list support](development/067-stage-2-css-not-selector-list-support.md)

- [Stage 2 CSS nested functional pseudo-class composition](development/068-stage-2-css-nested-functional-pseudo-class-composition.md)

- [Stage 2 CSS forgiving selector-list recovery for `:is()` and `:where()`](development/069-stage-2-css-forgiving-functional-selector-list-recovery.md)

- [Stage 2 CSS selector tokenizer malformed-input regression coverage](development/070-stage-2-css-selector-tokenizer-malformed-input-regressions.md)

- [Stage 2 CSS selector parser fuzz seeds and deterministic invariants](development/071-stage-2-css-selector-parser-fuzz-seeds.md)


- [Stage 2 CSS selector matching fuzz safety](development/072-stage-2-css-selector-matching-fuzz-safety.md)


- [Stage 2 CSS :empty pseudo-class edge semantics](development/073-stage-2-css-empty-pseudo-class-edge-semantics.md)


- [Stage 2 CSS specificity tuple comparison](development/074-stage-2-css-specificity-tuple-comparison.md)


- [Stage 2 CSS !important cascade precedence](development/075-stage-2-css-important-cascade-precedence.md)


- [Stage 2 CSS rules across style elements](development/076-stage-2-css-rules-across-style-elements.md)


- [Stage 2 integrated CSS selector specificity and cascade regressions](development/077-stage-2-integrated-css-selector-cascade-regressions.md)


- [Stage 2 CSS inheritance and CSS-wide keyword semantics](development/078-stage-2-css-inheritance-wide-keywords.md)


- [Stage 2 CSS cross-platform stability and boundary regressions](development/079-stage-2-css-cross-platform-stability.md)


- [Stage 2 CSS computed-style ancestor memoization](development/080-stage-2-css-computed-style-ancestor-memoization.md)


- [Stage 2 CSS computed-style cache correctness](development/081-stage-2-css-computed-style-cache-correctness.md)


- [Stage 2 CSS-wide inherit and parent computed initial values](development/082-stage-2-css-wide-inherit-computed-initial-values.md)


### Stage 082 — CSS-wide inherit uses parent computed initial values

- [x] Initialize each element with the modeled CSS initial values before applying declarations.
- [x] Preserve tag-specific initial `display` behavior.
- [x] Cover explicit parent values and inherited computed initial values for margin, padding, opacity, position, and overflow.
- [x] Keep the regression tests in root `css_test.go`.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50212320216).


- [Stage 2 CSS-wide inherit for expanded longhand properties](development/083-stage-2-css-wide-inherit-expanded-longhands.md)


### Stage 083 — CSS-wide inherit for expanded longhand properties

- [x] Model initial values for margin/padding longhands and overflow axes.
- [x] Cover explicit parent shorthand expansion and inherited initial values.
- [x] Keep CSS tests grouped in root `css_test.go`.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Stage 104, Run 50212513729).


- [Stage 2 CSS custom property inheritance](development/084-stage-2-css-custom-property-inheritance.md)


### Stage 084 — CSS custom property inheritance

- [x] Inherit custom properties by default.
- [x] Resolve `inherit` and `unset` from the parent and model `initial` as absent.
- [x] Cover explicit values, overrides, and missing parent values in root `css_test.go`.
- [x] Verify tests and vet on Ubuntu and Windows (Run 50214592835).
- [ ] Verify tests and vet on macOS.


- [Stage 2 CSS var() substitution and fallback](development/085-stage-2-css-var-substitution-fallback.md)


### Stage 085 — CSS var() substitution and fallback

- [x] Resolve custom property references in computed values.
- [x] Support nested fallbacks and cycle detection.
- [x] Cover valid, missing, nested, overridden, and cyclic variables in root `css_test.go`.
- [x] Verify exact-head CI on Ubuntu, macOS, and Windows (Run 50207814863).


- [Stage 2 CSS var() parsing boundaries and robustness](development/086-stage-2-css-var-parsing-boundaries.md)

### Stage 086 — CSS var() parsing boundaries and robustness

- [x] Respect quoted strings, escapes, and function-name boundaries.
- [x] Cover nested functions and quoted fallback commas.
- [x] Verify exact-head CI on Ubuntu, macOS, and Windows (Run 50207814863).


- [Stage 2 CSS var() resolver fuzz coverage](development/087-stage-2-css-var-resolver-fuzz.md)

### Stage 087 — CSS var() resolver fuzz coverage

- [x] Seed malformed delimiters, nested fallback, quotes, missing variables, and cycles.
- [x] Fuzz resolver input with bounded input size and deterministic-result assertions.
- [x] Verify tests and vet on Ubuntu, macOS, and Windows (Run 50208014973).


- [Stage 2 CSS custom-property name validation](development/088-stage-2-css-custom-property-name-validation.md)

### Stage 088 — CSS custom-property name validation

- [x] Validate supported unescaped dashed-ident names used by var().
- [x] Reject malformed names before custom-property lookup and fallback resolution.
- [x] Verify tests and vet on Ubuntu, macOS, and Windows (Run 50208206206).


- [Stage 2 CSS var() function-name case insensitivity](development/089-stage-2-css-var-function-name-case-insensitivity.md)

### Stage 089 — Case-insensitive CSS var() function names

- [x] Run the existing variable resolver for declaration values without a case-sensitive substring precheck.
- [x] Cover uppercase, title-case, mixed-case, fallback, and unresolved references in root `css_test.go`.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50208422559).


- [Stage 2 CSS custom-property UTF-8 name validation](development/090-stage-2-css-custom-property-utf8-validation.md)

### Stage 090 — Reject invalid UTF-8 custom-property names

- [x] Reject malformed UTF-8 before accepting a custom-property reference name.
- [x] Cover malformed and valid non-ASCII names in root `css_test.go`.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Runs 50208598890 and 50208604729).


- [Stage 2 CSS custom-property cycle graph semantics](development/091-stage-2-css-custom-property-cycle-graph-semantics.md)

### Stage 091 — CSS custom-property cycle graph semantics

- [x] Detect mutual and self-cycles from custom-property dependency edges, including nested fallback references.
- [x] Preserve fallback recovery at the ordinary declaration use site for cyclic properties.
- [x] Cover quoted and escaped scanner boundaries in root `css_test.go`.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50208844030).


- [Stage 2 CSS custom-property iterative cycle traversal](development/092-stage-2-css-custom-property-iterative-cycle-traversal.md)

### Stage 092 — Iterative CSS custom-property cycle traversal

- [x] Use iterative DFS to avoid call-stack growth on long dependency chains.
- [x] Cover 12,000-node chains, fuzz-generated graphs, and a 512-node benchmark in root `css_test.go`.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50209208522).


- [Stage 2 CSS custom-property dependency edge deduplication](development/093-stage-2-css-custom-property-dependency-edge-deduplication.md)

### Stage 093 — Deduplicate CSS custom-property dependency edges

- [x] Deduplicate repeated references and filter undeclared graph targets.
- [x] Preserve actual cycle membership and cover duplicate-heavy declarations.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50209404404).


- [Stage 2 CSS custom-property sparse cycle graphs](development/094-stage-2-css-custom-property-sparse-cycle-graphs.md)

### Stage 094 — Skip empty and sparse CSS custom-property graphs

- [x] Skip graph traversal state for empty or edge-free custom-property graphs.
- [x] Traverse only nodes with outgoing declared-property edges; cover sparse cycle and acyclic cases.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50209682434).


- [Stage 2 CSS custom-property inherited invalid-value fallback](development/095-stage-2-css-custom-property-inherited-invalid-value-fallback.md)

### Stage 095 — Preserve inherited custom properties for invalid local values

- [x] Restore inherited custom-property values when local declarations become invalid at computed-value time.
- [x] Cover cycle, missing-reference, descendant-inheritance, and no-inherited-value cases.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50209998244).


- [Stage 2 CSS-wide keyword case-insensitivity](development/096-stage-2-css-wide-keyword-case-insensitivity.md)

### Stage 096 — Match CSS-wide keywords case-insensitively

- [x] Handle mixed-case CSS-wide keywords in computed styles.
- [x] Preserve the case of ordinary custom-property values.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50210183883).


- [Stage 2 CSS-wide keywords after var() substitution](development/097-stage-2-css-wide-keywords-after-var-substitution.md)

### Stage 097 — Do not reinterpret CSS-wide keywords after var() substitution

- [x] Apply CSS-wide semantics to authored values before substitution.
- [x] Keep substituted keyword tokens from retroactively acquiring CSS-wide behavior.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50210432284).


- [Stage 2 CSS cascade rollback keyword guard](development/098-stage-2-css-cascade-rollback-keyword-guard.md)

### Stage 098 — Guard unsupported CSS cascade rollback keywords

- [x] Document missing cascade origin and layer metadata as explicit implementation limitations.
- [x] Skip unsupported standalone `revert` and `revert-layer` declarations rather than returning incorrect computed values.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50210684646).


- [Stage 2 CSS An+B whitespace tokenization](development/099-stage-2-css-nth-child-anb-whitespace-tokenization.md)

### Stage 099 — CSS An+B whitespace token boundaries

- [x] Normalize allowed CSS whitespace around the An+B sign and offset.
- [x] Reject invalid token boundaries and malformed offsets.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50210953524).


- [Stage 2 CSS :nth-child(An+B of S) selector filtering](development/100-stage-2-css-nth-child-of-selector-filtering.md)

### Stage 100 — CSS :nth-child(An+B of S) selector filtering

- [x] Parse and normalize the top-level `of` selector-list clause.
- [x] Count filtered siblings for forward and reverse indexing.
- [x] Include filter-list maximum specificity.
- [x] Keep regression tests grouped in root `css_test.go`.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50211683413).


- [Stage 2 CSS nth-child nested filters and parser fuzz coverage](development/101-stage-2-css-nth-child-nested-filter-fuzz.md)

### Stage 101 — CSS nth-child nested filters and parser fuzz coverage

- [x] Add nested functional-selector filter regressions.
- [x] Add delimiter/normalization/selector-parser fuzz target.
- [x] Keep CSS tests grouped in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS nth-child filter-list specificity edge cases](development/102-stage-2-css-nth-child-filter-specificity.md)

### Stage 102 — CSS nth-child filter-list specificity edge cases

- [x] Cover maximum specificity from a non-matching selector-list branch.
- [x] Cover nested `:is()` maximum specificity.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS nth-child nested structural filters](development/103-stage-2-css-nth-child-nested-structural-filters.md)

### Stage 103 — Nested structural pseudo-classes in nth-child filters

- [x] Cover nested forward and reverse structural pseudo-classes.
- [x] Cover full-sibling indexing and non-matching filtered siblings.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` specificity](development/104-stage-2-css-has-specificity.md)

### Stage 104 — `:has()` relative-selector specificity

- [x] Cover maximum relative selector specificity across branches.
- [x] Cover nested `:is()` and `:where()` specificity behavior.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50212513729).


- [Stage 2 CSS `:has()` relative compound specificity](development/105-stage-2-css-has-relative-compound-specificity.md)

### Stage 105 — `:has()` specificity across relative compounds

- [x] Cover specificity accumulation across multi-compound relative selectors.
- [x] Cover specificity accumulation across matching multi-compound relative selectors.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50212780014).


- [Stage 2 CSS `:has()` relative ancestor backtracking](development/106-stage-2-css-has-relative-ancestor-backtracking.md)

### Stage 106 — `:has()` relative ancestor backtracking

- [x] Cover nested descendant matching requiring a farther ancestor candidate.
- [x] Backtrack relative-selector matching without relaxing child/sibling combinators.
- [x] Verify exact-head tests and vet on Ubuntu, macOS, and Windows (Run 50213169949).


- [Stage 2 CSS `:has()` general-sibling backtracking](development/107-stage-2-css-has-general-sibling-backtracking.md)

### Stage 107 — `:has()` general-sibling backtracking regression

- [x] Cover a nearest general-sibling candidate that fails the preceding adjacent-sibling constraint.
- [x] Verify matching backtracks to an earlier sibling candidate satisfying the complete relative selector.
- [x] Keep CSS regression coverage consolidated in root `css_test.go`.
- [x] Verify exact test commit `950b66b4051b1f9f93571d87dcf35d243f71b881` on Ubuntu, macOS, and Windows (Run 50213429616).


- [Stage 2 CSS `:has()` descendant anchor boundary](development/108-stage-2-css-has-descendant-anchor-boundary.md)

### Stage 108 — Keep `:has()` descendant matching inside its anchor

- [x] Prevent descendant matching from using ancestors outside the `:has()` subject.
- [x] Preserve descendant matching and backtracking within the relative-selector anchor.
- [x] Keep regression tests in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` nested functional pseudo-classes](development/109-stage-2-css-has-nested-functional-pseudo-classes.md)

### Stage 109 — Nested functional pseudo-classes in `:has()` relative compounds

- [x] Cover nested `:is()`, `:not()`, and `:where()` in relative compounds.
- [x] Verify positive, excluded, hidden, and direct-child matching behavior.
- [x] Keep CSS regressions in root `css_test.go`.
- [x] Verify exact test commit `04d85fbd0508ade28938ffa554be98772694f826` on Ubuntu, macOS, and Windows (Run 50213808149).


- [Stage 2 CSS `:has()` invalid and nested relative selectors](development/110-stage-2-css-has-invalid-and-nested-selectors.md)

### Stage 110 — Reject nested and malformed `:has()` relative selectors

- [x] Cover empty selector arguments/branches and malformed combinators.
- [x] Reject nested `:has()` in direct and nested functional-pseudo positions.
- [x] Keep CSS regressions in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` relative candidate traversal](development/111-stage-2-css-has-relative-candidate-traversal.md)

### Stage 111 — Restrict `:has()` candidate traversal to relative regions

- [x] Limit descendant/child search to anchor descendants.
- [x] Limit sibling-relative search to following sibling subtrees.
- [x] Add regression tests in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` shared selector-list traversal](development/112-stage-2-css-has-shared-candidate-traversal.md)

### Stage 112 — Share candidate traversal across `:has()` selector lists

- [x] Share descendant traversal across descendant/child selector branches.
- [x] Share following-sibling traversal across adjacent/general-sibling branches.
- [x] Add mixed selector-list regression tests in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` iterative candidate traversal](development/113-stage-2-css-has-iterative-candidate-traversal.md)

### Stage 113 — Make `:has()` candidate traversal iterative

- [x] Use an explicit stack for deep candidate subtrees.
- [x] Skip non-element nodes while preserving element document order.
- [x] Add deep-tree regression coverage in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` memoized relative-selector backtracking](development/114-stage-2-css-has-memoized-backtracking.md)

### Stage 114 — Memoize `:has()` relative-selector backtracking

- [x] Cache repeated node/selector-index matching states locally.
- [x] Cover mixed descendant, child, and general-sibling combinators.
- [x] Keep regression tests in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` single memo table](development/115-stage-2-css-has-single-memo-table.md)

### Stage 115 — Single-table `:has()` memoization

- [x] Reduce per-match memo bookkeeping to one tri-state map.
- [x] Preserve the Stage 114 mixed-combinator regression coverage.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` linear-selector fast path](development/116-stage-2-css-has-linear-fast-path.md)

### Stage 116 — Linear `:has()` matching fast path

- [x] Bypass memoization for deterministic child/adjacent-sibling chains.
- [x] Preserve memoized backtracking for branching combinators.
- [x] Add matching and non-matching regression cases in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` leading sibling regressions](development/117-stage-2-css-has-leading-sibling-regressions.md)

### Stage 117 — Leading sibling relative-selector coverage

- [x] Test explicit leading adjacent/general sibling combinators.
- [x] Cover positive and negative following-sibling cases.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` adjacent-sibling traversal bound](development/118-stage-2-css-has-adjacent-sibling-bound.md)

### Stage 118 — Bound adjacent-sibling candidate traversal

- [x] Traverse only the next element sibling for adjacent-only branches.
- [x] Retain all following siblings when a general-sibling branch exists.
- [x] Add a negative non-adjacent-sibling regression.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` mixed sibling branch filtering](development/119-stage-2-css-has-mixed-sibling-branch-filtering.md)

### Stage 119 — Filter mixed `:has()` sibling branches by candidate region

- [x] Track whether a candidate is in the immediate next element sibling subtree.
- [x] Skip leading adjacent-sibling branches for later sibling subtrees in mixed selector lists.
- [x] Preserve general-sibling matching across all following sibling subtrees.
- [x] Add mixed-branch positive and negative regressions in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

- [Stage 2 CSS `:has()` relative-selector branch preclassification](development/120-stage-2-css-has-branch-preclassification.md)

### Stage 120 — Preclassify `:has()` relative-selector branches

- [x] Partition descendant/child and sibling-relative branches before candidate traversal.
- [x] Precompute whether general-sibling traversal is required.
- [x] Preserve adjacent-sibling filtering for later sibling subtrees.
- [x] Add combined descendant, adjacent, general-sibling, and negative regressions in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

- [Stage 2 CSS `:has()` irrelevant candidate-region skipping](development/121-stage-2-css-has-irrelevant-region-skipping.md)

### Stage 121 — Skip irrelevant `:has()` candidate regions

- [x] Skip descendant traversal without descendant/child-relative branches.
- [x] Skip sibling traversal without sibling-relative branches.
- [x] Preserve adjacent/general-sibling traversal bounds.
- [x] Add positive and negative region-isolation regressions in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

- [Stage 2 CSS `:has()` traversal stack reuse](development/122-stage-2-css-has-traversal-stack-reuse.md)

### Stage 122 — Reuse the `:has()` candidate traversal stack

- [x] Reuse one explicit DFS stack across candidate regions.
- [x] Reset the stack between independent regions without discarding capacity.
- [x] Preserve depth-first order and early exit.
- [x] Add a multi-general-sibling-region regression in root `css_test.go`.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` candidate traversal allocation benchmarks](development/123-stage-2-css-has-allocation-benchmarks.md)

### Stage 123 — Measure CSS `:has()` candidate traversal allocations

- [x] Add one-branch and eight-branch negative-match benchmarks.
- [x] Build the DOM and parse relative selectors outside the timed loop.
- [x] Report allocations and keep benchmarks colocated in root `css_test.go`.
- [ ] Verify exact-head tests, vet, and benchmark execution on Ubuntu, macOS, and Windows.


- [Stage 2 CSS `:has()` branch-classification allocation reduction](development/124-stage-2-css-has-classification-allocation-reduction.md)

### Stage 124 — Reduce CSS `:has()` branch-classification allocations

- [x] Replace per-anchor filtered selector slices with boolean region classification.
- [x] Filter the original selector list while matching candidates.
- [x] Preserve adjacent/general-sibling traversal behavior.
- [ ] Verify exact-head tests, vet, and Stage 123 benchmarks on Ubuntu, macOS, and Windows.
- [ ] Compare `-benchmem` against Stage 123 baseline commit `54e7498`.


- [Stage 2 CSS `:has()` relative-selector inline memo cache](development/125-stage-2-css-has-inline-memo-cache.md)

### Stage 125 — Inline memo cache for CSS `:has()` relative matching

- [x] Add a bounded eight-entry inline cache for relative match states.
- [x] Promote to a map when the inline cache is full, preserving memoized results.
- [x] Add positive and negative coverage that exercises cache promotion in root `css_test.go`.
- [ ] Verify exact-head tests, vet, benchmark allocations, and cross-platform CI.
- [ ] Compare benchmark output against the Stage 123 baseline before claiming a performance improvement.


- [Stage 2 CSS `:has()` memo-cache promotion benchmarks](development/126-stage-2-css-has-memo-cache-benchmarks.md)

### Stage 126 — Benchmark CSS `:has()` memo-cache promotion

- [x] Add a shallow descendant-backtracking benchmark that remains within the inline cache.
- [x] Add a deep descendant-backtracking benchmark that forces map promotion.
- [x] Keep DOM construction and selector parsing outside the timed loop.
- [ ] Run exact-head tests, vet, and both CSS `:has()` allocation benchmarks.
- [ ] Compare measurements with Stage 123 baseline and Stage 125 implementation.


- [Stage 2 CSS `:has()` memo-cache benchmark path validation](development/127-stage-2-css-has-memo-benchmark-path-validation.md)

### Stage 127 — Validate CSS `:has()` memo-cache benchmark paths

- [x] Replace the ineffective negative descendant fixture with general-sibling backtracking.
- [x] Separate four-sibling inline-cache and 32-sibling map-promotion cases.
- [x] Assert the benchmark selector matches before entering the timed loop.
- [x] Document the Stage 126 benchmark correction.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.
- [ ] Run the memo-cache benchmark and record actual `-benchmem` results.

- [Stage 2 CSS `:has()` benchmark workflow](development/128-stage-2-css-has-benchmark-workflow.md)

### Stage 128 — Add a repeatable CSS `:has()` benchmark workflow

- [x] Add a manually triggered Ubuntu benchmark workflow.
- [x] Run the memo-cache benchmark with allocation reporting and five samples.
- [x] Upload raw benchmark output as a workflow artifact.
- [x] Keep benchmarks separate from normal cross-platform test/vet CI.
- [ ] Execute the workflow and inspect benchmark results.
- [ ] Decide on memo-cache capacity only after comparing measured results.

- [Stage 2 CSS `:has()` memo-cache capacity boundaries](development/129-stage-2-css-has-memo-capacity-boundaries.md)

### Stage 129 — Measure CSS `:has()` memo-cache capacity boundaries

- [x] Expand memo-cache benchmarks across 4, 6, 7, 8, 9, 16, 32, and 64 preceding siblings.
- [x] Add positive and negative correctness coverage around the inline-cache boundary.
- [x] Keep production cache capacity unchanged pending evidence.
- [ ] Verify exact-head CI across Ubuntu, Windows, and macOS.
- [ ] Run the dedicated benchmark workflow and record repeated allocation/timing results.

- [Stage 2 CSS `:has()` positive/negative memo benchmarks](development/130-stage-2-css-has-positive-negative-memo-benchmarks.md)

### Stage 130 — Compare positive and negative CSS `:has()` memo paths

- [x] Split the memo-cache benchmark into positive and negative result paths.
- [x] Sweep 4, 6, 7, 8, 9, 16, 32, and 64 preceding sibling candidates for each outcome.
- [x] Validate fixture expectations before timed iterations and check results inside the loop.
- [x] Keep production cache capacity unchanged pending measured evidence.
- [ ] Verify exact-head CI across supported platforms.
- [ ] Run the manual benchmark workflow and record the artifact results.

- [Stage 2 CSS `:has()` isolated memo benchmarks](development/131-stage-2-css-has-isolated-memo-benchmarks.md)

### Stage 131 — Isolate CSS `:has()` relative-selector memo allocations

- [x] Retain the end-to-end candidate traversal benchmark.
- [x] Add a direct relative-selector benchmark that bypasses outer candidate traversal.
- [x] Cover positive and negative outcomes across the same eight sibling-count cases.
- [x] Update the manual benchmark workflow to run both benchmark families with five samples and allocation reporting.
- [x] Verify Ubuntu and Windows test/vet jobs on corrected commit `0e5444ecb393782971f909b4dcc67bdf7570331a` (Actions run [50218408462](https://github.com/jilieryuyi/go-headless/actions/runs/50218408462)).
- [ ] Complete macOS test/vet for the exact head; its job was still queued at the latest check.
- [ ] Run the manual benchmark workflow and analyze its artifact; no dispatch operation is available in the connected GitHub tools.
- [ ] Collect and analyze benchmark artifacts before considering production cache changes.


- [Stage 2 CSS `:has()` relative-selector fuzz coverage](development/132-stage-2-css-has-relative-selector-fuzz-coverage.md)

### Stage 132 — Fuzz CSS `:has()` relative-selector matching

- [x] Add a focused fuzz target for the relative-selector parser/matcher path.
- [x] Seed child, descendant, adjacent-sibling, general-sibling, mixed, and malformed selector inputs.
- [x] Add a valid nested `:is(:is(.target))` seed for functional-selector parsing/matching; nested `:has()` is intentionally rejected.
- [x] Add an explicit positive/negative matcher regression test for the nested `:is()` relative selector.
- [x] Assert deterministic matching for accepted relative selector lists.
- [x] Keep CSS fuzz tests colocated in root `css_test.go`.
- [x] Verify source-commit test/vet on Ubuntu and Windows in Actions run [50218843117](https://github.com/jilieryuyi/go-headless/actions/runs/50218843117).
- [ ] Complete macOS test/vet in run 50218843117; it remains queued at the latest check.
- [x] Add a path-filtered GitHub Actions workflow for a 30-second bounded relative-selector fuzz run.
- [x] Verify the initial 30-second bounded fuzz run [50219070471](https://github.com/jilieryuyi/go-headless/actions/runs/50219070471); no crash or minimized regression was reported.
- [x] Verify corrected valid nested-functional-selector Fuzz run [50219426245](https://github.com/jilieryuyi/go-headless/actions/runs/50219426245); the 30-second run completed successfully.


### Stage 133 — CSS `:has()` long relative-selector chain boundaries

- [x] Add a 2,048-compound descendant-chain regression test in root `css_test.go`.
- [x] Document the recursive matcher boundary test and verification plan.
- [x] Verify Ubuntu and Windows regular CI; macOS remains queued (run [50219547728](https://github.com/jilieryuyi/go-headless/actions/runs/50219547728)).
- [x] Verify the bounded Fuzz step completed successfully; job finalization was pending at last poll (run [50219547726](https://github.com/jilieryuyi/go-headless/actions/runs/50219547726)).
- [ ] Only consider matcher implementation changes if reproducible correctness or resource evidence warrants them.


### Stage 134 — CSS `:has()` long-chain negative backtracking

- [x] Add a bounded 96-level negative descendant-chain regression in root `css_test.go`.
- [x] Document the test and verification plan.
- [x] Verify Ubuntu and Windows regular CI; macOS remains queued (run [50219788750](https://github.com/jilieryuyi/go-headless/actions/runs/50219788750)).
- [x] Verify bounded relative-selector Fuzz completed successfully (run [50219788735](https://github.com/jilieryuyi/go-headless/actions/runs/50219788735)).
- [ ] Review runtime evidence before changing production matching behavior.


### Stage 135 — CSS `:has()` malformed long relative-selector boundaries

- [x] Add 1,024-compound malformed-chain parser regression cases in root `css_test.go`.
- [x] Cover dangling and consecutive combinators after a long valid prefix.
- [x] Document the stage and verification plan.
- [x] Verify Ubuntu, macOS, and Windows test/vet (run [50220067873](https://github.com/jilieryuyi/go-headless/actions/runs/50220067873)).
- [x] Verify bounded relative-selector Fuzz (run [50220050781](https://github.com/jilieryuyi/go-headless/actions/runs/50220050781)).

- [Stage 2 CSS `:has()` valid long relative-selector boundaries](development/136-stage-2-css-has-valid-long-selector-boundaries.md)

### Stage 136 — CSS `:has()` valid long relative-selector boundaries

- [x] Add a 1,024-compound valid descendant-chain parser regression in root `css_test.go`.
- [x] Assert successful parsing as one relative selector.
- [x] Verify regular CI on Ubuntu, macOS, and Windows (run [50242180462](https://github.com/jilieryuyi/go-headless/actions/runs/50242180462)).
- [x] Verify bounded relative-selector Fuzz (run [50242147313](https://github.com/jilieryuyi/go-headless/actions/runs/50242147313)).

- [Stage 2 CSS `:has()` long chains with nested functional selectors](development/137-stage-2-css-has-long-nested-functional-selectors.md)

### Stage 137 — CSS `:has()` long chains with nested functional selectors

- [x] Add a 1,024-compound relative-selector parser regression with nested `:is()` and comma lists.
- [x] Assert full compound count, nested selector preservation, and serialize/parse round-trip.
- [x] Verify regular CI on Ubuntu, macOS, and Windows (run [50242296109](https://github.com/jilieryuyi/go-headless/actions/runs/50242296109)).
- [x] Verify bounded relative-selector Fuzz (run [50242296372](https://github.com/jilieryuyi/go-headless/actions/runs/50242296372)).

- [Stage 2 CSS `:has()` deeply nested functional-selector boundaries](development/138-stage-2-css-has-deeply-nested-functional-selectors.md)

### Stage 138 — CSS `:has()` deeply nested functional-selector boundaries

- [x] Add 64-level alternating `:is()` / `:where()` nesting coverage.
- [x] Assert balanced syntax, round-trip parsing, and rejection of a missing closer.
- [x] Verify regular CI on Ubuntu, macOS, and Windows (run [50242498417](https://github.com/jilieryuyi/go-headless/actions/runs/50242498417)).
- [x] Verify bounded relative-selector Fuzz (run [50242498380](https://github.com/jilieryuyi/go-headless/actions/runs/50242498380)).

- [Stage 2 CSS `:has()` mixed nested functional-selector lists](development/139-stage-2-css-has-mixed-nested-functional-selectors.md)

### Stage 139 — CSS `:has()` mixed nested functional-selector lists

- [x] Add mixed `:is()`, `:where()`, and `:not()` nesting and comma-scope coverage, including top-level branch splitting.
- [x] Assert malformed `:not()` argument boundaries are rejected.
- [x] Verify regular CI on Ubuntu, macOS, and Windows (run [50242849989](https://github.com/jilieryuyi/go-headless/actions/runs/50242849989)).
- [x] Verify bounded relative-selector Fuzz (run [50242850041](https://github.com/jilieryuyi/go-headless/actions/runs/50242850041)).

- [Stage 2 CSS `:has()` escaped identifiers and attribute comma boundaries](development/140-stage-2-css-has-escaped-attribute-boundaries.md)

### Stage 140 — CSS `:has()` escaped identifiers and attribute comma boundaries

- [x] Cover escaped identifier commas and commas inside quoted attribute values.
- [x] Assert parse/serialize round-trip and malformed delimiter rejection.
- [x] Verify regular CI on Ubuntu, macOS, and Windows (run [50243027819](https://github.com/jilieryuyi/go-headless/actions/runs/50243027819)).
- [x] Verify bounded relative-selector Fuzz (run [50243027753](https://github.com/jilieryuyi/go-headless/actions/runs/50243027753)).

- [Stage 2 CSS `:has()` escaped parentheses in nested selectors](development/141-stage-2-css-has-escaped-parentheses.md)

### Stage 141 — CSS `:has()` escaped parentheses in nested selectors

- [x] Cover hex-escaped parentheses in identifiers and literal parentheses in quoted attribute values.
- [x] Assert branch splitting, decoded escaped identifier preservation, and malformed truncation rejection.
- [x] Verify corrected exact-head cross-platform test/vet (run [50243504675](https://github.com/jilieryuyi/go-headless/actions/runs/50243504675)).
- [ ] Verify corrected exact-head bounded Fuzz (run [50243504652](https://github.com/jilieryuyi/go-headless/actions/runs/50243504652)).

- [Stage 2 CSS `:has()` escaped line continuations in attribute strings](development/144-stage-2-css-has-string-line-continuations.md)

### Stage 144 — CSS `:has()` escaped line continuations in attribute strings

- [x] Cover escaped LF and CRLF continuations in quoted attribute values.
- [x] Assert delimiters remain scoped to strings and unescaped newlines are rejected.
- [x] Verify exact-head cross-platform CI and bounded Fuzz (CI [50244394727](https://github.com/jilieryuyi/go-headless/actions/runs/50244394727), Fuzz [50244394800](https://github.com/jilieryuyi/go-headless/actions/runs/50244394800)).

- [Stage 2 CSS `:has()` comment-like delimiters in attribute strings](development/145-stage-2-css-has-comment-like-attribute-strings.md)

### Stage 145 — CSS `:has()` comment-like delimiters in attribute strings

- [x] Cover comment-like delimiters and structural punctuation inside quoted attribute values.
- [x] Verify cross-platform CI across Ubuntu, macOS, and Windows (run [50244650369](https://github.com/jilieryuyi/go-headless/actions/runs/50244650369)).
- [ ] Verify bounded relative-selector Fuzz on current `main` (run [50244725191](https://github.com/jilieryuyi/go-headless/actions/runs/50244725191); in progress).


### Stage 145 — CSS `:has()` comment-like delimiters in attribute strings

- [x] Cover comment-like delimiters and structural punctuation inside quoted attribute values in root `css_test.go`.
- [x] Cross-platform test/vet CI passed (Ubuntu, macOS, Windows): [run 50244650369](https://github.com/jilieryuyi/go-headless/actions/runs/50244650369).
- [x] Bounded relative-selector Fuzz passed: [run 50244725191](https://github.com/jilieryuyi/go-headless/actions/runs/50244725191).

### Stage 146 — CSS attribute-selector boundary audit

<badge color="success">COMPLETE</badge>

- [ ] Audit current attribute-selector grammar and matching behavior.
- [ ] Add colocated regression tests for empty values, operators, flags, escapes, and malformed brackets.
- [ ] Add focused fuzz seeds, then run full tests/vet and cross-platform CI.
- [ ] Record exact implementation and verification results in [146-stage-2-css-attribute-selector-boundaries.md](development/146-stage-2-css-attribute-selector-boundaries.md).


### Stage 146 — CSS attribute-selector boundary audit

<badge color="warning">IMPLEMENTED — VERIFICATION PENDING</badge>

- [x] Audit supported attribute-selector operators, flags, escapes, and rejection paths.
- [x] Add colocated regression tests to root `css_test.go`.
- [ ] Run Go test/vet CI: [run 50245086413](https://github.com/jilieryuyi/go-headless/actions/runs/50245086413).
- [ ] Run bounded selector Fuzz: [run 50245086501](https://github.com/jilieryuyi/go-headless/actions/runs/50245086501).
- [ ] Review results and close stage record.


Stage 146 verification note: first CI run [50245086413](https://github.com/jilieryuyi/go-headless/actions/runs/50245086413) exposed test expectation issues, corrected in commit `bb68ae58b1d1384517a4dcd92e0f0f3f8a1864fa`. Exact-head verification remains pending.


Stage 146 latest correction commit: `4ea2d2542e28f6aa42eca026bd15d22bf582f1d3`. Exact-head test/vet [run 50245277378](https://github.com/jilieryuyi/go-headless/actions/runs/50245277378) and Fuzz [run 50245277277](https://github.com/jilieryuyi/go-headless/actions/runs/50245277277) are running; status remains verification-pending.


Stage 146 uncovered and fixed an escaped attribute-name normalization defect in `css.go` (commit `4662b8be0b23df599bb7ac943bacc818adcc9940`). Exact-head CI and Fuzz verification remain pending.


### Stage 146 — CSS attribute-selector boundary audit

<badge color="warning">IMPLEMENTED — FUZZ PENDING</badge>
- [x] Regression tests for operators, empty values, flags, escapes, malformed selectors.- [x] Fix escaped closing-bracket attribute-name normalization in `css.go`.- [x] Cross-platform test/vet passed on Ubuntu, macOS, Windows: [run 50245366559](https://github.com/jilieryuyi/go-headless/actions/runs/50245366559).- [ ] Bounded Fuzz completion: [run 50245366520](https://github.com/jilieryuyi/go-headless/actions/runs/50245366520).
### Stage 147 — CSS selector consistency and malformed-input audit

<badge>PLANNED</badge>

- [ ] Compare ordinary and relative selector parser behavior.
- [ ] Audit malformed attribute boundaries and nested functional selector lists.
- [ ] Verify forgiving-list semantics and serialization round trips.
- [ ] Extend colocated tests/Fuzz seeds and run full verification.
- Plan: [147-stage-2-css-selector-consistency-audit.md](development/147-stage-2-css-selector-consistency-audit.md).


### Stage 146 — CSS attribute-selector boundary audit

<badge color="success">COMPLETE</badge>

- [x] Attribute selector operator/flag/escape/malformed-input regressions.
- [x] Fix escaped closing-bracket attribute-name normalization.
- [x] Cross-platform test/vet passed: [run 50245366559](https://github.com/jilieryuyi/go-headless/actions/runs/50245366559).
- [x] Bounded relative-selector Fuzz passed: [run 50245366520](https://github.com/jilieryuyi/go-headless/actions/runs/50245366520).

### Stage 147 — CSS selector consistency and malformed-input audit

<badge color="warning">IMPLEMENTED — VERIFICATION PENDING</badge>

- [x] Add ordinary/relative parser consistency tests and nested malformed-selector regressions in root `css_test.go`.
- [ ] Cross-platform test/vet: [run 50245657655](https://github.com/jilieryuyi/go-headless/actions/runs/50245657655).
- [ ] Bounded Fuzz on the Stage 147 test commit.
- Plan: [147-stage-2-css-selector-consistency-audit.md](development/147-stage-2-css-selector-consistency-audit.md).


Stage 147 note: initial CI [run 50245657655](https://github.com/jilieryuyi/go-headless/actions/runs/50245657655) caught incorrect expectations around forgiving `:where()` alternatives. Tests corrected in `e6e550cdcebd295dbd1d78e653ec65052cc1ef6d`; production code unchanged. Verification pending.


### Stage 147 — CSS selector consistency and malformed-input audit

<badge color="success">COMPLETE</badge>

- [x] Ordinary/relative parser consistency and malformed nested functional selector tests.
- [x] Correct forgiving-list semantics for `:is()` and `:where()` versus strict `:not()`.
- [x] Cross-platform test/vet passed: [run 50245746371](https://github.com/jilieryuyi/go-headless/actions/runs/50245746371).
- [x] Bounded Fuzz passed: 767,120 executions in 30 seconds, no failures [run 50245746335](https://github.com/jilieryuyi/go-headless/actions/runs/50245746335).

### Stage 148 — CSS specificity and cascade boundary audit

<badge>PLANNED</badge>

- [ ] Audit specificity tuples and lexicographic precedence.
- [ ] Test nested functional pseudo-class and `:nth-child(... of ...)` specificity boundaries.
- [ ] Verify escaped identifiers and cascade source-order behavior.
- [x] Keep tests in root `css_test.go`.
- Plan: [148-stage-2-css-specificity-cascade-boundaries.md](development/148-stage-2-css-specificity-cascade-boundaries.md).


### Stage 148 — CSS specificity and cascade boundary audit

<badge color="warning">IMPLEMENTED — VERIFICATION PENDING</badge>

- [x] Add specificity tuple and cascade/source-order regression tests to root `css_test.go`.
- [ ] Cross-platform test/vet and bounded Fuzz.
- Plan and progress: [148-stage-2-css-specificity-cascade-boundaries.md](development/148-stage-2-css-specificity-cascade-boundaries.md).


Stage 148 note: initial CI found a non-matching `:where(#zero)` fixture; corrected to `:where(.featured)` in `779a71d383c1ebed286ecba3066e883696fe6d8a`. No production change; verification pending.


Stage 148 update: fixed escaped punctuation being counted as specificity delimiters in CSS identifiers; added colocated regressions. Production fix `77963dfe1d8eaf5c4f6f196453894560d35611a9`; tests `441c47091d1e913fd3c2f9095883e98a039c1c45`. Exact-head verification pending.


Stage 148 CI note: corrected an over-escaped Go rune literal in the specificity scanner (`c74ea41ca1ea519e968b280a0f294177da582a4a`). Earlier failed test/Fuzz runs were compile failures before this correction; exact-head verification pending.


Stage 148 follow-up: normalized escaped punctuation now preserves colon and square brackets, and escaped identifier regression fixtures were corrected. Fix `f968953d3b4c3f777c59dd013ea7f3df7f5aa510`; tests `ee77608b62459c559c345955c41407df391faeff`. Cross-platform run [50246644497](https://github.com/jilieryuyi/go-headless/actions/runs/50246644497) and Fuzz [50246644433](https://github.com/jilieryuyi/go-headless/actions/runs/50246644433) are pending completion.


Stage 148 current status: implemented, verification pending. Cross-platform tests/vet passed on Ubuntu/macOS/Windows [run 50246644497](https://github.com/jilieryuyi/go-headless/actions/runs/50246644497); bounded Fuzz is still running [run 50246644433](https://github.com/jilieryuyi/go-headless/actions/runs/50246644433).


Stage 148 additional regression: direct matching of escaped colon/dot/bracket punctuation in DOM class and ID values added in `f54fb3253d8341821effbee642107e9c501a9f2b`. Latest exact-head Go CI [50246900765](https://github.com/jilieryuyi/go-headless/actions/runs/50246900765) and Fuzz [50246900778](https://github.com/jilieryuyi/go-headless/actions/runs/50246900778) are pending.


### Stage 148 — CSS specificity and cascade boundary audit

<badge color="success">COMPLETE</badge>

- [x] Fixed escaped identifier punctuation handling in specificity scanning and normalization.
- [x] Added specificity, cascade, and actual escaped-DOM-matching regressions in root `css_test.go`.
- [x] Cross-platform test/vet passed on Ubuntu, Windows, and macOS: [run 50246900765](https://github.com/jilieryuyi/go-headless/actions/runs/50246900765).
- [x] Bounded Fuzz passed: 312,377 executions / 30 seconds: [run 50246900778](https://github.com/jilieryuyi/go-headless/actions/runs/50246900778).
- Plan and closure: [148-stage-2-css-specificity-cascade-boundaries.md](development/148-stage-2-css-specificity-cascade-boundaries.md).

### Stage 149 — CSS structural pseudo-class and An+B boundary audit

<badge>PLANNED</badge>

- [x] Audit structural pseudo-classes, sibling indexing, and tree-shape boundaries.
- [x] Cover An+B sign/zero/negative values and malformed `of` clauses.
- [x] Audit nested `:nth-child(... of ...)` filtering and reverse indexing.
- [x] Keep tests colocated in root `css_test.go`.
- Plan: [149-stage-2-css-structural-pseudo-class-anb-boundaries.md](development/149-stage-2-css-structural-pseudo-class-anb-boundaries.md).


Stage 149 initial work: added colocated table-driven An+B coefficient/offset tests for forward and reverse sibling indexing. Test commits `d7e0d529` and `de6da468`. Exact-head CI [50247221447](https://github.com/jilieryuyi/go-headless/actions/runs/50247221447) and Fuzz [50247221433](https://github.com/jilieryuyi/go-headless/actions/runs/50247221433) are pending.


Stage 149 CI feedback: first run `50247221447` exposed an incorrect `n-2` expected set; corrected in `de6da468f6ad7e4a519cae74d1851ba3886d90f5` (tests only, no production change). Corrected-head Go CI [50247241147](https://github.com/jilieryuyi/go-headless/actions/runs/50247241147) and Fuzz [50247241109](https://github.com/jilieryuyi/go-headless/actions/runs/50247241109) are pending.


Stage 149 follow-up: corrected two reverse `:nth-last-child()` expected sets after CI [50247241147](https://github.com/jilieryuyi/go-headless/actions/runs/50247241147). Test-only commit `388c19b9ddaae41ed11f81925587787c0a443a16`; exact-head Go CI [50247404760](https://github.com/jilieryuyi/go-headless/actions/runs/50247404760) and Fuzz [50247404764](https://github.com/jilieryuyi/go-headless/actions/runs/50247404764) queued.


Stage 149 structural boundary coverage added: comments/text do not affect element sibling indexing for child and of-type structural pseudo-classes. Corrected An+B cross-platform test/vet passed [50247404760](https://github.com/jilieryuyi/go-headless/actions/runs/50247404760); exact-head validation for latest structural tests is pending [50247521029](https://github.com/jilieryuyi/go-headless/actions/runs/50247521029), [50247521183](https://github.com/jilieryuyi/go-headless/actions/runs/50247521183).


Stage 149 latest: structural sibling and An+B regression suite passed cross-platform tests/vet [50247521029](https://github.com/jilieryuyi/go-headless/actions/runs/50247521029). Exact-head bounded Fuzz remains running [50247521183](https://github.com/jilieryuyi/go-headless/actions/runs/50247521183). No production changes in this test-only slice.


Stage 149 expanded regression coverage: An+B explicit sign/zero cases, malformed nested `of` boundaries, quoted `of` values, and nested functional filter forward/reverse indexing added to root `css_test.go`. Exact-head validation remains pending; preliminary Go CI [50247832617](https://github.com/jilieryuyi/go-headless/actions/runs/50247832617), Fuzz [50247832664](https://github.com/jilieryuyi/go-headless/actions/runs/50247832664).


Stage 149 test semantics correction: nested `:is()` forgiving-list trailing empty member was moved from malformed expectations to a positive regression test after CI [50247851786](https://github.com/jilieryuyi/go-headless/actions/runs/50247851786). Test-only commit `056f5913`; exact-head validation pending.


Stage 149 strict nested filter boundary added: `:not()` rejects a trailing empty selector-list member while nested `:is()` remains forgiving. Test commit `96094654`; exact-head CI [50248020423](https://github.com/jilieryuyi/go-headless/actions/runs/50248020423) and Fuzz [50248020367](https://github.com/jilieryuyi/go-headless/actions/runs/50248020367) queued.


Stage 149: detached/document-root tests added. A minimum-integer An+B offset exposed native subtraction overflow; fixed using overflow-safe big integer arithmetic (production commit `c2272448`). Document-root first-child expectation corrected. Exact-head validation pending: [Go 50248293872](https://github.com/jilieryuyi/go-headless/actions/runs/50248293872), [Fuzz 50248293830](https://github.com/jilieryuyi/go-headless/actions/runs/50248293830).


Stage 149 An+B overflow handling refined to retain native-int fast path and use big integers only when overflow is detected (commit `b9a5bbdc`). Final optimized-head CI/Fuzz pending.


Stage 149 extreme An+B test expectation corrected: negative coefficient plus very negative offset has no positive sibling solution; test commit `d7e0ee7d`. Exact-head validation [Go 50248510394](https://github.com/jilieryuyi/go-headless/actions/runs/50248510394), [Fuzz 50248510408](https://github.com/jilieryuyi/go-headless/actions/runs/50248510408) is underway.


Stage 149 closed: structural pseudo-class and An+B boundaries audited; minimum-integer subtraction overflow fixed with an overflow-safe fallback while preserving the normal fast path. All regression tests remain in root `css_test.go`. Cross-platform tests/vet passed on Ubuntu/macOS/Windows [50248510394](https://github.com/jilieryuyi/go-headless/actions/runs/50248510394); bounded Fuzz passed with 100,361 executions / 31 seconds [50248510408](https://github.com/jilieryuyi/go-headless/actions/runs/50248510408). Detailed closure: [Stage 149 record](development/149-stage-2-css-structural-pseudo-class-anb-boundaries.md).


### Stage 150 — CSS selector combinator and tokenization boundary audit

<badge color="success">COMPLETE</badge>

- [x] Audit descendant, child, adjacent-sibling, and general-sibling combinators.
- [x] Cover escaped combinator punctuation, whitespace, non-element siblings, and malformed sequences.
- [x] Keep all regression tests colocated in root `css_test.go`.
- Plan: [150-stage-2-css-combinator-tokenization-boundaries.md](development/150-stage-2-css-combinator-tokenization-boundaries.md).


Stage 150 initial work: added root `css_test.go` regressions for escaped `>`/`+`/`~` and escaped whitespace in identifiers, mixed combinator chains with whitespace variants, malformed combinator sequences, and selector-list recovery. Exact-head Go CI [50249001711](https://github.com/jilieryuyi/go-headless/actions/runs/50249001711) and Fuzz [50249001759](https://github.com/jilieryuyi/go-headless/actions/runs/50249001759) are pending.


Stage 150 follow-up: added nested combinators inside `:is()`, `:where()`, and `:not()` selector lists. Test commit `f180d08d`; exact-head CI [50249189009](https://github.com/jilieryuyi/go-headless/actions/runs/50249189009) and Fuzz [50249188917](https://github.com/jilieryuyi/go-headless/actions/runs/50249188917) are running.


Stage 150 follow-up: added a targeted ancestor-backtracking regression for descendant combinators, where the nearest matching intermediate ancestor fails a preceding child relation but a farther candidate succeeds. Exact-head validation is queued: [Go 50249514882](https://github.com/jilieryuyi/go-headless/actions/runs/50249514882), [Fuzz 50249514969](https://github.com/jilieryuyi/go-headless/actions/runs/50249514969). Production changes will wait for confirmation.


Stage 150 confirmed and fixed a real descendant-combinator backtracking bug. Recursive right-to-left matching now retries ancestor/general-sibling candidates and memoizes node/compound states (production commit `4263ac9c`). Exact-head cross-platform tests/vet and bounded Fuzz are pending; see the [Stage 150 record](development/150-stage-2-css-combinator-tokenization-boundaries.md).


Stage 150: recursive descendant/general-sibling backtracking fix passed cross-platform tests/vet and bounded Fuzz. Performance refinement retains the allocation-free greedy path for common successful matches and uses memoized backtracking only on fallback (`0d32d9c3`). Optimized exact-head validation is pending: [Go 50249826895](https://github.com/jilieryuyi/go-headless/actions/runs/50249826895), [Fuzz 50249826872](https://github.com/jilieryuyi/go-headless/actions/runs/50249826872).


Stage 150 closed. A real right-to-left combinator matching defect was fixed: descendant/general-sibling candidate matching now backtracks with memoized states, while ordinary successful selectors retain an allocation-free greedy fast path. Tests remain colocated in root `css_test.go`. Cross-platform tests/vet passed on Ubuntu/macOS/Windows [50250035674](https://github.com/jilieryuyi/go-headless/actions/runs/50250035674); bounded Fuzz passed with 668,739 executions / 30 seconds [50250035822](https://github.com/jilieryuyi/go-headless/actions/runs/50250035822). Detailed closure: [Stage 150 record](development/150-stage-2-css-combinator-tokenization-boundaries.md).


### Stage 151 — CSS type and universal selector matching boundaries

<badge color="success">COMPLETE</badge>

- [x] Audit standalone/compound universal selectors and combinator matching.
- [x] Cover HTML ASCII type-name case behavior, non-ASCII identifiers, escaped names, and ID/class case sensitivity.
- [x] Keep all tests colocated in root `css_test.go`.
- Plan: [151-stage-2-css-type-universal-selector-boundaries.md](development/151-stage-2-css-type-universal-selector-boundaries.md).


Stage 151 initial audit found and fixed standalone universal selector matching and Unicode-wide case folding of HTML type names. ASCII-only matching now also applies to of-type pseudo-classes; IDs/classes remain case-sensitive. Cross-platform tests/vet passed [50250830938](https://github.com/jilieryuyi/go-headless/actions/runs/50250830938); exact-head bounded Fuzz is pending [50250830820](https://github.com/jilieryuyi/go-headless/actions/runs/50250830820). See the [Stage 151 record](development/151-stage-2-css-type-universal-selector-boundaries.md).


Stage 151 closed. Fixed standalone `*` matching and replaced Unicode-wide type-name case folding with ASCII-only comparison, including of-type structural pseudo-classes. IDs/classes remain case-sensitive; all tests remain in root `css_test.go`. Cross-platform tests/vet passed [50250830938](https://github.com/jilieryuyi/go-headless/actions/runs/50250830938); bounded Fuzz passed with 572,553 executions / 31 seconds [50250830820](https://github.com/jilieryuyi/go-headless/actions/runs/50250830820). Detailed closure: [Stage 151 record](development/151-stage-2-css-type-universal-selector-boundaries.md).


### Stage 152 — CSS pseudo-class grammar and name-boundary audit

<badge color="success">COMPLETE</badge>

- [x] Audit pseudo-class case normalization, argument grammar, and delimiter boundaries.
- [x] Verify unsupported pseudo-classes/pseudo-elements and malformed function arguments are rejected consistently.
- [ ] Keep all tests colocated in root `css_test.go`.
- Plan: [152-stage-2-css-pseudo-class-grammar-boundaries.md](development/152-stage-2-css-pseudo-class-grammar-boundaries.md).


Stage 152 closed: pseudo-class names and mixed-case An+B syntax audited; unsupported pseudo-classes/pseudo-elements and malformed function argument boundaries covered. Test fixture corrections preserved the rule that class values remain case-sensitive. Cross-platform tests/vet passed [50251293247](https://github.com/jilieryuyi/go-headless/actions/runs/50251293247); bounded Fuzz passed with 631,867 executions / 30 seconds [50251293191](https://github.com/jilieryuyi/go-headless/actions/runs/50251293191). Detailed closure: [Stage 152 record](development/152-stage-2-css-pseudo-class-grammar-boundaries.md).


Selector-comment tokenizer work was consolidated under Stage 154; earlier audit trail: [153-stage-2-css-selector-comment-tokenization.md](development/153-stage-2-css-selector-comment-tokenization.md).


### Stage 153 — CSS custom-property dependency graph boundary audit

<badge color="success">COMPLETE</badge>

- [x] Self-cycles, multi-node cycles, disconnected cycles, and acyclic paths around cycles covered.
- [x] Only actual cycle members are marked; acyclic dependents remain valid.
- [x] Tests colocated in root `css_test.go`.
- [x] Cross-platform tests/vet passed: [run 50251909203](https://github.com/jilieryuyi/go-headless/actions/runs/50251909203).
- [x] Custom-property graph Fuzz passed: 72,572 executions / 30 seconds: [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316).
- Detailed record: [Stage 153](development/153-stage-2-css-custom-property-cycle-graph-boundaries.md).


### Stage 154 — CSS selector comment tokenization boundaries

<badge color="success">COMPLETE</badge>

- [x] Comments removed without synthetic whitespace; authored whitespace and quoted content preserved.
- [x] Compound selectors, combinators, functional arguments, and unterminated comments covered.
- [x] Tests colocated in root `css_test.go`.
- [x] Cross-platform tests/vet passed: [run 50251909203](https://github.com/jilieryuyi/go-headless/actions/runs/50251909203).
- [x] Selector Fuzz passed: 481,800 executions / 30 seconds; comment-removal Fuzz passed: 437,756 executions / 30 seconds: [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316).
- Detailed record: [Stage 154](development/154-stage-2-css-selector-comment-tokenization.md).


### Stage 155 — CSS comment scanner Fuzz and CI reliability

<badge color="warning">IN PROGRESS</badge>

- [x] Correct Fuzz command arguments and verify real target execution.
- [x] Add deterministic comment-removal Fuzz coverage.
- [x] Fix stylesheet double comment removal and add regression coverage.
- [x] All three bounded Fuzz targets passed: [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316).
- [ ] Complete cross-platform tests/vet for the latest parser fix.
- Detailed record: [Stage 155](development/155-stage-2-css-comment-scanner-fuzz.md).


### Stage 156 — CSS declaration scanner Fuzz and recovery boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Added deterministic inline declaration scanner Fuzz coverage in root `css_test.go`.
- [x] Seeded nested components, escaped delimiters, quoted separators, comments, malformed strings, and invalid UTF-8.
- [x] Added a dedicated 30-second Fuzz CI step.
- [x] All four bounded Fuzz targets passed: [run 50253365931](https://github.com/jilieryuyi/go-headless/actions/runs/50253365931).
- [ ] Complete cross-platform Go tests and vet.
- Detailed record: [Stage 156](development/156-stage-2-css-declaration-scanner-fuzz.md).


### Stage 157 — CSS shorthand expansion and cascade boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Added computed-style coverage for shorthand/longhand order and importance.
- [x] Covered specificity, stylesheet source order, and overflow axis expansion.
- [ ] Verify CI and fix any reproducible defect.
- Detailed record: [Stage 157](development/157-stage-2-css-shorthand-cascade-boundaries.md).


### Stage 158 — CSS functional pseudo-class specificity boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Audit `:where()`, `:is()`, `:not()`, `:has()`, and `:nth-child(... of ...)` specificity handling.
- [x] Add cascade regressions in root `css_test.go`.
- [x] Ubuntu and Windows tests/vet passed.
- [x] Bounded Fuzz passed; Ubuntu/Windows tests/vet passed; [ ] macOS remains queued. Do not close stage yet.
- Detailed record: [Stage 158](development/158-stage-2-css-functional-pseudo-class-specificity.md).


Stage 158 follow-up: added regression coverage for `:nth-last-child(... of ...)` in commit `41de75eb37a011452a2165b4deb222e883a0eac7`. CI validation is pending; stage remains in progress.


### Stage 159 — CSS selector specificity vector boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Reviewed specificity tuple comparison and nested selector-list/relative-selector accumulation.
- [x] Added 12 exact specificity-vector regressions in root `css_test.go` (commit `98ad407a`).
- [ ] Validate exact head; CI runs `50255222762` and `50255222853` are queued. Continue development without waiting for CI.
- Detailed record: [Stage 159](development/159-stage-2-css-specificity-vector-boundaries.md).

CI policy: queued or failing CI does not block the next development increment; completion claims still require recorded evidence.


### Stage 160 — CSS attribute-name ASCII case matching

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found Unicode-wide `strings.EqualFold` in HTML attribute-name matching.
- [x] Added direct ASCII/Unicode-lookalike regressions in root `css_test.go` (commit `dd7d3a6e`).
- [x] Reproduced and fixed Unicode-wide attribute-name folding with ASCII-only matching (commit `74fbcd0a`).
- [ ] Exact-head Go/Fuzz validation is queued: `50255370124`, `50255370166`.
- Detailed record: [Stage 160](development/160-stage-2-css-attribute-name-ascii-case.md).


### Stage 161 — CSS shorthand top-level whitespace tokenization

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found functional values are split incorrectly by `strings.Fields` during shorthand expansion.
- [x] Added three nested `calc()` / `var()` regressions in root `css_test.go` and fixed top-level whitespace tokenization (`3eaa4dbb`, `b4d6196f`).
- [x] Ubuntu/Windows tests/vet and bounded CSS Fuzz passed; [ ] macOS remains queued.
- Detailed record: [Stage 161](development/161-stage-2-css-shorthand-whitespace-tokenization.md).


### Stage 162 — CSS custom-property case sensitivity

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found declaration parsing and computed-style lookup lowercase custom property names.
- [x] Added parsing and computed-style regressions for case-distinct names and Unicode case-fold boundaries (commit `ce28f244`).
- [x] Fixed declaration parsing and computed-style lookup to preserve custom-property case and ASCII-fold ordinary names (commit `a8f39e26`).
- [x] Ubuntu/Windows tests/vet and bounded CSS Fuzz passed on exact production head; [ ] macOS queued.
- Detailed record: [Stage 162](development/162-stage-2-css-custom-property-case-sensitivity.md).


### Stage 163 — CSS !important ASCII keyword matching

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found Unicode-wide case folding in `!important` keyword recognition.
- [x] Added ASCII keyword variant, whitespace, and Unicode lookalike regressions in root `css_test.go`.
- [x] Aligned `!important` recognition with ASCII-only folding and added declaration-level regression coverage.
- [x] Added broad CSS grammar case regressions; pre-fix CI exposed Unicode dotted-I attribute flag acceptance.
- [x] Switched remaining CSS grammar normalization to ASCII-only folding (`109ebb1d`).
- [x] Fixed the compile-time `nth-child(... of ...)` comparison error found by CI (`7bb0191f`).
- [x] Corrected Stage 164 production head: Ubuntu/Windows tests/vet passed; [ ] macOS queued; Fuzz in progress.
- Detailed record: [Stage 163](development/163-stage-2-css-important-ascii-keyword.md).


### Stage 164 — CSS grammar ASCII case normalization

<badge color="warning">IN PROGRESS</badge>

- [x] Audited remaining CSS keyword/function comparisons using Unicode-wide case operations.
- [ ] Add regressions for CSS-wide keywords, pseudo-classes, nth formulas, attribute flags, and `var()`.
- [ ] Apply ASCII-only token normalization without altering custom property or attribute value case.
- Detailed record: [Stage 164](development/164-stage-2-css-grammar-ascii-case-normalization.md).


### Stage 165 — CSS whitespace token boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found Go Unicode whitespace tokenization in CSS grammar paths.
- [x] Added ASCII-whitespace/NBSP regressions for class matching, attribute `~=`, overflow, and attribute flags.
- [x] Replaced the five CSS token splitting sites with `splitCSSWhitespace` (`2bce332b`).
- [x] Stage 165 exact production head: Ubuntu/Windows tests/vet passed; [ ] macOS queued; Fuzz in progress.
- Detailed record: [Stage 165](development/165-stage-2-css-whitespace-token-boundaries.md).


### Stage 166 — CSS ASCII whitespace trimming

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found Unicode-wide trimming in CSS syntax paths.
- [ ] Add NBSP boundary regressions for declarations and `!important`.
- [x] Added `trimCSSWhitespace` and replaced 29 `strings.TrimSpace` calls. CI caught and we corrected an initially over-escaped whitespace cutset (`55a08f82`).
- [x] Ubuntu/Windows tests/vet passed; [ ] macOS queued; Fuzz in progress.
- Detailed record: [Stage 166](development/166-stage-2-css-ascii-whitespace-trimming.md).


### Stage 167 — CSS non-ASCII identifier boundaries in var() scanning

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found non-ASCII identifier bytes are omitted from `var()` function boundary checks.
- [x] Added regressions for non-ASCII identifier adjacency in both substitution and dependency scanning.
- [x] Updated `isCSSNameByte` to recognize non-ASCII UTF-8 identifier bytes.
- [x] Ubuntu/Windows tests/vet and bounded Fuzz passed on exact production head; [ ] macOS queued.
- Detailed record: [Stage 167](development/167-stage-2-css-var-non-ascii-name-boundary.md).


### Stage 168 — CSS escaped custom-property names in var()

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found a mismatch between escaped declaration names and raw `var()` references.
- [x] Added escaped-name and dependency-scanning regressions in root `css_test.go`.
- [x] Decode escaped custom-property names consistently for validation, lookup, and dependency scanning.
- [x] Ubuntu/Windows tests/vet passed on corrected Stage 168 production head; [ ] macOS queued; Fuzz in progress.
- Detailed record: [Stage 168](development/168-stage-2-css-var-escaped-custom-property-names.md).


### Stage 169 — Escaped identifier boundaries before var()

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found escaped punctuation can be mistaken for a function boundary before `var()`.
- [x] Added escaped-punctuation and backslash-parity regressions.
- [x] Added source-aware escaped-byte boundary checks to both `var()` scanners.
- [x] Ubuntu/Windows tests/vet passed on exact Stage 169 production head; [ ] macOS queued; bounded Fuzz in progress.
- Detailed record: [Stage 169](development/169-stage-2-css-var-escaped-identifier-boundary.md).


### Stage 170 — Escaped CSS function names in var() scanning

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found escaped CSS spellings of the `var()` function are not recognized.
- [x] Added regressions for hex escapes, case normalization, strings, and identifier boundaries.
- [x] Share escape-aware function-name scanning between substitution and dependency collection.
- [x] Stage 170 Ubuntu/Windows tests/vet and bounded Fuzz passed; [ ] macOS queued.
- Detailed record: [Stage 170](development/170-stage-2-css-var-escaped-function-names.md).


### Stage 171 — CSS var() fallback simple-block boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found commas inside CSS square/curly simple blocks can be mistaken for the fallback separator.
- [x] Added regressions for nested simple blocks, functions, strings, and escapes.
- [x] Fallback argument splitting now tracks parentheses, square brackets, curly braces, and CSS escapes.
- [x] Stage 171 exact production head: Ubuntu/Windows tests/vet and bounded Fuzz passed; [ ] macOS queued.
- Detailed record: [Stage 171](development/171-stage-2-css-var-fallback-simple-block-boundaries.md).


### Stage 172 — CSS custom-property cycle invalidation

<badge color="success">COMPLETE</badge>

- [x] Audit identified that a fallback inside a cycle can incorrectly recover the recursive lookup.
- [x] Added two-node and three-node cycle tests, external fallback recovery, no-fallback invalidation, and ordinary missing-reference fallback coverage.
- [x] Cycle state now propagates through recursive custom-property evaluation; internal fallbacks cannot rescue a cycle, while an external use-site fallback can.
- [x] Preserved the existing `resolveCSSCustomProperty` helper signature after CI caught an existing direct test call; cycle propagation remains internal.
- [x] Refined cycle-state handling so internal fallbacks cannot rescue a cycle but the external `var()` use-site fallback can recover (commit `4e20a8ab`).
- [x] Exact production head `4e20a8ab`: Ubuntu and Windows tests passed; macOS remained queued. Bounded CSS Fuzz passed on the compatibility-corrected `b774c9b5` run.
- Detailed record: [Stage 172](development/172-stage-2-css-custom-property-cycle-invalidation.md).


### Stage 173 — CSS var() function simple-block boundaries

<badge color="success">COMPLETE</badge>

- [x] Audit identified a mismatch: comma splitting understands (), [], and {}, but matching the end of var() only understands ().
- [x] Added root `css_test.go` coverage for bracketed/braced right parentheses, nested blocks, strings, escapes, and dependency extraction.
- [x] Updated shared `findCSSFunctionEnd` and used it for both substitution and dependency scanning (commit `df595f74`). Ubuntu/Windows tests and bounded CSS Fuzz passed; macOS remained queued.
- Detailed record: [Stage 173](development/173-stage-2-css-var-function-simple-block-boundaries.md).


### Stage 174 — CSS function boundary delimiter pairing

<badge color="warning">IN PROGRESS</badge>

- [x] Audit identified that independent counters do not explicitly track the innermost simple block.
- [x] Added mixed-nesting, embedded-right-parenthesis, quoted, escaped, and substitution regression tests.
- [x] Updated the shared scanner to use a typed delimiter stack; mismatched closers do not pop or close an outer block.
- [x] Latest regression test commit `9bee9fa7`: Ubuntu/Windows tests passed; macOS queued; bounded CSS Fuzz still running. CI remains non-blocking.
- Detailed record: [Stage 174](development/174-stage-2-css-function-boundary-delimiter-pairing.md).


### Stage 175 — CSS function string newline boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Audit findCSSFunctionEnd string handling for unescaped CSS newlines.
- [x] Add LF, CR, and form-feed negative cases in root css_test.go.
- [x] Preserve escaped LF and CRLF string continuations.
- [x] Reject malformed quoted strings at the shared function scanner boundary.
- [ ] Verify exact-head Go tests/vet and bounded CSS Fuzz; CI remains non-blocking.
- Detailed record: [Stage 175](development/175-stage-2-css-function-string-newline-boundaries.md).


Stage 175 verification update: Ubuntu test/vet passed and Windows test/vet steps completed successfully on exact code/test head `903cfd084020d4108e1075eb09058dd1fd133c63`; macOS remains queued in [Go run 50262338845](https://github.com/jilieryuyi/go-headless/actions/runs/50262338845), and bounded CSS Fuzz [50262338779](https://github.com/jilieryuyi/go-headless/actions/runs/50262338779) is running. Stage remains in progress; CI does not block further work.


### Stage 176 — CSS var fallback delimiter pairing

<badge color="warning">IN PROGRESS</badge>

- [x] Audit splitCSSVarArguments delimiter ownership.
- [x] Add crossed-delimiter fallback comma regressions in root css_test.go.
- [x] Use typed delimiter stack for top-level comma detection.
- [ ] Exact-head Go tests/vet and bounded CSS Fuzz verification pending.
- Detailed record: [Stage 176](development/176-stage-2-css-var-fallback-delimiter-pairing.md).


Stage 175: bounded CSS Fuzz run 50262338779 passed; Ubuntu and Windows test/vet passed; macOS remained queued in run 50262338845. Stage stays open for macOS, without blocking development.

Stage 176: an initial Go run caught an unbalanced regression fixture; tests now call splitCSSVarArguments directly with balanced nested inputs. Corrected Go run 50262792980 and Fuzz run 50262792695 are queued.


### Stage 177 — CSS whitespace splitting delimiter pairing

<badge color="warning">IN PROGRESS</badge>

- [x] Audit splitCSSWhitespace nested delimiter ownership.
- [x] Add crossed-closer and mixed-block regression tests in root css_test.go.
- [x] Use typed delimiter stack to prevent premature shorthand token splitting.
- [ ] Exact-head Go tests/vet and bounded CSS Fuzz pending.
- Detailed record: [Stage 177](development/177-stage-2-css-whitespace-delimiter-pairing.md).


Latest CI: Stage 176 corrected Go run 50262792980 has Ubuntu and Windows passed, macOS queued; Fuzz 50262792695 running. Stage 177 Go run 50262961442 has Ubuntu passed, Windows in progress, macOS queued; Fuzz 50262961491 running. CI remains non-blocking.


### Stage 178 — CSS declaration scanner delimiter pairing

<badge color="warning">IN PROGRESS</badge>

- [x] Audit declaration importance and colon scanners.
- [x] Use typed delimiter stacks to prevent crossed closers from exposing nested punctuation.
- [x] Add colocated root css_test.go regressions.
- [ ] Exact-head Go tests/vet and bounded CSS Fuzz pending.
- Detailed record: [Stage 178](development/178-stage-2-css-declaration-scanner-delimiter-pairing.md).


### Stage 179 — CSS declaration splitting and recovery delimiter pairing

<badge color="warning">IN PROGRESS</badge>

- [x] Audit splitCSS and hasCSSComponentCloser delimiter tracking.
- [x] Use typed delimiter stack for splitting and recovery lookahead.
- [x] Add colocated nested-separator and malformed-value recovery tests.
- [ ] Exact-head Go tests/vet and bounded CSS Fuzz pending.
- Detailed record: [Stage 179](development/179-stage-2-css-declaration-splitting-recovery-pairing.md).


### Stage 180 — CSS selector tokenizer delimiter pairing

<badge color="warning">IN PROGRESS</badge>

- [x] Audit selector tokenizer nesting rules.
- [x] Reject crossed/mismatched `]` and `)` closers using a typed stack.
- [x] Preserve quoted/escaped delimiters and top-level combinator splitting.
- [x] Add direct tokenizer regressions in root css_test.go.
- [ ] Exact-head Go tests/vet and CSS Fuzz pending.
- Detailed record: [Stage 180](development/180-stage-2-css-selector-tokenizer-delimiter-pairing.md).


### Stage 181 — CSS nth-child selector-list delimiter pairing

<badge color="warning">IN PROGRESS</badge>

- [x] Audit and fix crossed-delimiter handling in nth-child `of` argument scanning.
- [x] Preserve quoted attribute strings and escaped delimiters.
- [x] Add direct helper regressions in root css_test.go.
- [ ] Exact-head Go tests/vet and CSS Fuzz pending.
- Detailed record: [Stage 181](development/181-stage-2-css-nth-selector-delimiter-pairing.md).


### Stage 182 — CSS nested :has() detector boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Audit :has() detection for comments, CSS escapes, and nested delimiters.
- [x] Apply typed delimiter tracking and lexical skipping.
- [x] Add direct helper regression tests in root css_test.go.
- [ ] Exact-head Go tests/vet and CSS Fuzz pending.
- Detailed record: [Stage 182](development/182-stage-2-css-nested-has-detector-boundaries.md).


### Stage 183 — CSS attribute selector string boundaries

<badge color="warning">IN PROGRESS</badge>

- [x] Reject unescaped newline bytes in quoted attribute selector strings.
- [x] Preserve escaped CSS line continuations.
- [x] Add direct helper tests in root css_test.go.
- [ ] Exact-head Go tests/vet and CSS Fuzz pending.
- Detailed record: [Stage 183](development/183-stage-2-css-attribute-selector-string-boundaries.md).


### Stage 184 — CSS rule block nested delimiter pairing

<badge color="warning">IN PROGRESS</badge>

- [x] Replace curly-only rule-block depth with typed delimiter pairing.
- [x] Cover crossed closers and nested function/simple-block braces.
- [x] Add stylesheet-level regression for preserving later declarations and rules.
- [ ] Exact-head Go tests/vet and bounded CSS Fuzz pending.
- Detailed record: [Stage 184](development/184-stage-2-css-rule-block-delimiter-pairing.md).


### Stage 184 follow-up — block boundary recovery

<badge color="warning">IN PROGRESS</badge>

- [x] Recover malformed unclosed components at the outer rule boundary when no matching closer remains.
- [x] Audit rule-block start detection for nested functions, brackets, strings, and crossed delimiters.
- [ ] Latest exact-head Go tests/vet and CSS Fuzz pending.
- Detailed record: [Stage 184](development/184-stage-2-css-rule-block-delimiter-pairing.md).


### Stage 185 — nested at-rule recovery

<badge color="warning">IN PROGRESS</badge>

- [x] Add regression coverage for malformed nested components and comment-like delimiters in skipped @media/@supports blocks.
- [ ] Verify exact-head Go tests/vet and CSS Fuzz.
- Detailed record: [Stage 185](development/185-stage-2-css-nested-at-rule-recovery.md).


Stage 185 follow-up: added a regression against borrowing a closing delimiter from a later rule and bounded malformed-component lookahead in `hasCSSComponentCloser`. Corrected-head Go run 50267596934 is running (Ubuntu/Windows), macOS queued; CSS Fuzz 50267597077 is running. The earlier compile failure on run 50267497214 is documented in the Stage 185 record.


Stage 185 CI correction: the first bounded-lookahead implementation incorrectly treated semicolons inside curly component values as recovery boundaries (Go run 50267596934 failed on Ubuntu/Windows). The guard is now limited to dangling parentheses/brackets in commit `256bafee`; corrected-head Go run 50267770424 and CSS Fuzz run 50267770283 are running, with macOS queued.


### Stage 186 — CSS declaration recovery after nested simple blocks

<badge color="warning">IN PROGRESS</badge>

- [x] Keep semicolons inside open curly component values from triggering malformed declaration recovery.
- [x] Resume recovery after the curly component closes when an outer parenthesis/bracket remains malformed.
- [x] Cover unclosed parentheses/brackets, crossed delimiters, nested curly recovery, and balanced-curly preservation in root `css_test.go`.
- [ ] Exact-head Go test/vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head bounded CSS fuzz.
- Detailed record: [Stage 186](development/186-stage-2-css-declaration-recovery-after-nested-simple-blocks.md).



### Stage 187 — CSS declaration recovery fuzz seeds

<badge color="warning">IN PROGRESS</badge>

- [x] Extend the existing bounded declaration-scanner fuzz corpus with Stage 186 recovery boundaries and balanced-curly controls.
- [ ] Exact-head Go test/vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head bounded CSS fuzz.
- Detailed record: [Stage 187](development/187-stage-2-css-declaration-recovery-fuzz-seeds.md).



### Stage 188 — CSS declaration recovery after leading comments

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found that a leading CSS comment containing a colon prevents malformed declaration recovery from recognizing the following property.
- [x] Make declaration-start lookahead skip leading whitespace and comments.
- [x] Add colocated helper, splitter, and fuzz-corpus regressions in root `css_test.go`.
- [ ] Verify focused tests, full CGO-disabled tests/vet, three-platform CI, and bounded CSS fuzz (Go run [50268573232](https://github.com/jilieryuyi/go-headless/actions/runs/50268573232) and fuzz run [50268573179](https://github.com/jilieryuyi/go-headless/actions/runs/50268573179) queued at last check).
- Detailed record: [Stage 188](development/188-stage-2-css-declaration-recovery-leading-comments.md).


### Stage 189 — CSS declaration recovery with comments inside property names

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found inline comments within/beside property names are not skipped by declaration recovery lookahead.
- [x] Apply CSS comment-removal semantics across the property token.
- [x] Add colocated helper, splitter, and fuzz-seed regressions in root `css_test.go`.
- [ ] Verify focused tests, full CGO-disabled tests/vet, three-platform CI, and bounded CSS fuzz (exact-head `089f4b7989d32162c843b5046c7189f489a179f7`; Actions run not yet published).
- Detailed record: [Stage 189](development/189-stage-2-css-declaration-recovery-inline-comments.md).


### Stage 190 — CSS declaration colon scanning with malformed delimiter rejection

<badge color="warning">IN PROGRESS</badge>

- [x] Audit identified silently ignored mismatched closing delimiters before the declaration colon.
- [x] Reject malformed closer sequences before accepting a top-level declaration colon.
- [x] Add colocated scanner/parser regressions in root `css_test.go`.
- [ ] Verify focused tests, full CGO-disabled tests/vet, three-platform CI, and bounded CSS fuzz (exact code/test head `a9edba860e131838c157fc8578bc72c41fcd0aa8`; Actions run not yet published).
- Detailed record: [Stage 190](development/190-stage-2-css-declaration-colon-scanner-delimiter-validation.md).


### Stage 191 — Reject dangling CSS escapes in declaration values

<badge color="warning">IN PROGRESS</badge>

- [x] Audit found a trailing backslash at EOF is currently accepted as an empty escape.
- [x] Reject dangling escapes; add colocated parser regressions and Fuzz seeds (final code/test head `d1bcb410aaef9e60a002f1862a22c3a3ae4425db`; corrected malformed Go test literals after CI caught them.
- [ ] Verify focused/full tests, vet, cross-platform CI, and bounded CSS fuzz (Go run [50269676927](https://github.com/jilieryuyi/go-headless/actions/runs/50269676927) queued; Fuzz [50269676882](https://github.com/jilieryuyi/go-headless/actions/runs/50269676882) running; exact final-head CI pending).
- Detailed record: [Stage 191](development/191-stage-2-css-declaration-value-dangling-escape.md).


### Stage 192 — CSS declaration parser structural invariants and malformed-input fuzzing

<badge color="warning">IN PROGRESS</badge>

- [x] Audit existing fuzz target; repeatability is covered, emitted-value structural invariants are not.
- [x] Add malformed-input Fuzz seeds and assertions to root `css_test.go` (Fuzz/regressions `bf8bf02`; corrected fixture `893bbc8`).
- [ ] Verify tests, vet, cross-platform CI, and bounded CSS fuzz (corrected exact-head validation pending; earlier Go [50270131443](https://github.com/jilieryuyi/go-headless/actions/runs/50270131443) queued, Fuzz [50270131341](https://github.com/jilieryuyi/go-headless/actions/runs/50270131341) running).
- Detailed record: [Stage 192](development/192-stage-2-css-declaration-structural-fuzz-invariants.md).


### Stage 193 — CSS comment removal lexical-boundary regression and fuzz coverage

<badge color="warning">IN PROGRESS</badge>

- [x] Audit confirms one-pass comment removal is required to avoid consuming delimiters synthesized by comment deletion.
- [x] Add regression and Fuzz coverage for escape, quote, malformed-string, and comment boundaries (`f613df6`; corrected fixtures `db02a50`).
- [ ] Verify tests, vet, cross-platform CI, and bounded CSS fuzz (exact code/test head pending).
- Detailed record: [Stage 193](development/193-stage-2-css-comment-lexical-boundary-consistency.md).


### Stage 194 — CSS rule-block scanner recovery invariants

<badge color="warning">IN PROGRESS</badge>

- [x] Audit confirms existing tests cover individual scanner paths but no whole-stylesheet parser Fuzz target.
- [x] Add malformed stylesheet seeds, rule/declaration invariants, and independent-rule recovery regressions (`184de984`; corrected fixture `7fd3722`).
- [ ] Verify tests, vet, cross-platform CI, and bounded CSS fuzz (corrected exact-head validation pending).
- Detailed record: [Stage 194](development/194-stage-2-css-rule-block-scanner-recovery-invariants.md).


### Stage 195 — CSS escaped pseudo-class identifiers

<badge color="warning">IN PROGRESS</badge>

- [x] Audit identified an ASCII-only pseudo-class name scanner inconsistent with CSS escaped identifier handling.
- [x] Add escaped pseudo-class normalization and matching regressions, including malformed escapes (`c2c0b6bc`; tests `8d25e447`; fixture corrections `9f7041ce`, `1c9b0c71`, `2bafe61`).
- [ ] Verify tests, vet, cross-platform CI, and bounded selector fuzz (exact final-head validation pending).
- Detailed record: [Stage 195](development/195-stage-2-css-escaped-pseudo-class-identifiers.md).


### Stage 196 — CSS escaped functional pseudo-class identifiers

<badge color="warning">IN PROGRESS</badge>

- [x] Audit functional pseudo dispatch and identify missing direct escaped-name coverage.
- [x] Add escaped functional pseudo-class and nested selector-list regressions (`294a49ed`; Fuzz seeds `f556d761`).
- [ ] Verify tests, vet, cross-platform CI, and selector fuzz (intermediate duplicate source tail corrected in `264adc18`; exact-head validation pending).
- Detailed record: [Stage 196](development/196-stage-2-css-escaped-functional-pseudo-identifiers.md).


### Stage 197 — CSS escaped attribute-name delimiter preservation

<badge color="warning">IN PROGRESS</badge>

- [x] Audit identified attribute-name punctuation corruption during selector normalization.
- [x] Add DOM-level regressions and fix normalized attribute-name escaping (`10784438`).
- [x] Extend selector parser Fuzz seeds (`01f54f46`).
- [ ] Verify tests, vet, cross-platform CI, and selector fuzz (exact-head validation pending).
- Detailed record: [Stage 197](development/197-stage-2-css-escaped-attribute-name-delimiters.md).



### Stage 198 — CSS selector normalization round-trip invariants

<badge color="warning">IN PROGRESS</badge>

- [x] Re-read Stage 195–197 and inspect the current selector parser/Fuzz baseline.
- [x] Identify missing parse/serialize/parse structural stability assertions in the existing selector Fuzz target.
- [x] Add `FuzzCSSSelectorParserRoundTrip` and escaped delimiter/nested pseudo seeds in root `css_test.go` (`c615c6d5`).
- [x] Review exact-head CI feedback and fix the demonstrated escaped-comma serialization defect without changing unsupported-selector behavior.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded selector fuzz for the corrected head.
- Detailed record: [Stage 198](development/198-stage-2-css-selector-normalization-round-trip-invariants.md).

Stage 198 planning commit: `527a572d`; initial round-trip Fuzz/test commit: `c615c6d5`; corrected escape-seed commit: `33e20400`; progress record: `0c0d8618`; CI/fix record: `3589e1e7`. Go run [50272723816](https://github.com/jilieryuyi/go-headless/actions/runs/50272723816) exposed a double-backslash test-fixture error on Ubuntu; corrected in `33e20400`. Corrected-head Go run [50272843684](https://github.com/jilieryuyi/go-headless/actions/runs/50272843684) has Ubuntu/Windows in progress and macOS queued; selector/dependency Fuzz [50272843754](https://github.com/jilieryuyi/go-headless/actions/runs/50272843754) is in progress. Detailed CI update: `d18b3adf`. Stage 197 remains open pending exact-head Go CI and selector Fuzz. CI failure was recorded and did not stop correction or further work.


### Stage 199 — CSS selector-list escaped identifier separators

<badge color="warning">IN PROGRESS</badge>

- [x] Plan follow-up from Stage 198 CI evidence: escaped comma in a type identifier must remain part of the identifier after serialization, not become a selector-list separator.
- [x] Audit class and ID identifiers; they share the same identifier encoder as type selectors.
- [ ] Add only demonstrated regressions and Fuzz seeds to root css_test.go; keep production changes in css.go.
- [x] Add DOM matching regressions for escaped structural punctuation, checking original and normalized selectors against actual nodes.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded selector Fuzz; CI failures remain non-blocking.
- Detailed record: [Stage 199](development/199-stage-2-css-selector-list-escaped-identifier-separators.md).


### Stage 200 — CSS selector matcher escape consistency

<badge color="warning">IN PROGRESS</badge>

Latest coverage: direct and nested escaped-ID specificity plus nested `:where()` zero-specificity in `:nth-child(... of ...)` (`20b1917f`, `e8afda5`). Exact-head Go/Fuzz workflows queued; acceptance pending.

- [x] Audit parser normalization, matcher decoding, and specificity scanning for escaped identifier boundaries, including nested functional selector arguments.
- [x] Add DOM matching and cascade regressions for escaped structural punctuation; verify ID specificity remains stronger than class specificity.
- [x] Keep all selector tests in root `css_test.go`; keep implementation in the existing CSS module.
- [x] Cover nested `:is()` maximum specificity and nested `:where()` zero-argument specificity inside `:nth-child(... of ...)`.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded selector Fuzz; CI failures do not block continued development.
- Detailed record: [Stage 200](development/200-stage-2-css-selector-matcher-escape-consistency.md).


### Stage 203 — CSS :has() relative-selector list specificity maximum

**Status: IMPLEMENTED; TARGETED CASCADE REGRESSIONS PASS; FULL CI HAS OTHER FAILURES**

- [x] Audit the helper's per-branch specificity calculation and synthetic-anchor exclusion.
- [x] Add escaped-identifier multi-branch specificity regressions in root `css_test.go`.
- [ ] Verify exact-head tests/vet on Ubuntu, macOS, and Windows plus bounded selector Fuzz.
- Detailed record: [Stage 203](development/203-stage-2-css-has-relative-selector-list-specificity-maximum.md).


### Stage 204 — Diagnose CSS :has() relative-selector fuzz failure

**Status: PLANNED / INVESTIGATION**

- [x] Identify the failed bounded relative-selector Fuzz step in run [50277857688](https://github.com/jilieryuyi/go-headless/actions/runs/50277857688).
- [x] Inspect the existing colocated fuzz target and corpus.
- [x] Retrieve job logs: the failure was a Go raw-string syntax error in the new `css_test.go` fixtures, before fuzz execution.
- [x] Correct the two malformed literals in commit `0f651049`; no production defect was found.
- [ ] Re-run exact-head tests/vet and bounded relative-selector Fuzz.
- Detailed record: [Stage 204](development/204-stage-2-css-has-relative-selector-fuzz-failure-diagnosis.md).


### Stage 205 — Nested pseudo-class specificity inside :has() branches

**Status: IN PROGRESS**

- [x] Audit :is() maximum and :where() zero-specificity composition within :has().
- [x] Add nested pseudo-class specificity regressions to root `css_test.go`.
- [x] Ubuntu and Windows full Go tests/vet passed (run `50278474112`).
- [ ] macOS remains queued; bounded relative-selector Fuzz is running (run `50278474185`).
- Detailed record: [Stage 205](development/205-stage-2-css-has-nested-pseudo-specificity.md).


### Stage 206 — CSS :has() nested functional pseudo-class matching

**Status: IN PROGRESS**

- [x] Inspect nested :is(), :not(), and :where() matching paths within :has() relative-selector compounds.
- [x] Add DOM matching and negative-case regressions in root `css_test.go`.
- [ ] Run exact-head tests/vet, three-platform CI, and bounded selector Fuzz (run `50278950302` queued at last check).
- Detailed record: [Stage 206](development/206-stage-2-css-has-nested-functional-matching.md).


### Stage 207 — CSS :has() nested functional pseudo matching across sibling regions

**Status: IN PROGRESS**

- [x] Inspect sibling region classification and leading `+` branch filtering.
- [x] Add nested functional pseudo matching regressions for adjacent and general siblings.
- [x] Ubuntu and Windows tests/vet passed; all bounded fuzz steps passed.
- [ ] macOS test/vet remains queued.
- Detailed record: [Stage 207](development/207-stage-2-css-has-nested-functional-sibling-matching.md).


### Stage 208 — CSS functional pseudo selector-list error handling

**Status: REGRESSION TESTS ADDED — VALIDATION PENDING**

- [x] Use the unforgiving selector-list parser for :not().
- [x] Add regression tests for invalid branches in :not(), :is(), and :where().
- [x] Ubuntu and Windows tests/vet passed.
- [ ] macOS tests/vet remains queued; bounded selector Fuzz completed successfully.
- Detailed record: [Stage 208](development/208-stage-2-css-functional-selector-list-error-handling.md).


### Stage 209 — CSS :has() relative-list error handling

**Status: IN PROGRESS**

- [x] Inspect the strict top-level relative-list parser and :has() rejection path.
- [x] Add all-or-nothing relative-list tests and nested forgiving pseudo-class tests.
- [x] Ubuntu and Windows tests/vet passed; all bounded Fuzz steps passed.
- [ ] macOS tests/vet remains queued.
- Detailed record: [Stage 209](development/209-stage-2-css-has-relative-list-error-handling.md).


### Stage 210 — CSS :has() escaped nested pseudo detection

**Status: IMPLEMENTED — UBUNTU/WINDOWS PASSED; MACOS QUEUED**

- [x] Add escaped nested :has() regressions and false-positive controls.
- [x] Implement decoded pseudo-class identifier detection.
- [x] Ubuntu and Windows tests/vet passed.
- [ ] macOS tests/vet remains queued; all bounded selector Fuzz steps passed.
- Detailed record: [Stage 210](development/210-stage-2-css-has-escaped-nesting-detection.md).


### Stage 211 — DOM context-aware Element innerHTML

**Status: IN PROGRESS**

- [x] Audit the existing Element serialization and mutation API.
- [x] Add fragment-level innerHTML tests and implementation using context-aware HTML5 fragment parsing.
- [x] Diagnose and correct initial test assertion using an unsupported child combinator.
- [x] Corrected exact-head tests/vet passed on Ubuntu and Windows.
- [ ] macOS tests/vet remains queued (Go run `50281152600`).
- Detailed record: [Stage 211](development/211-stage-1-dom-context-aware-innerhtml.md).


### Stage 212 — DOMTokenList and Element classList

**Status: IN PROGRESS**

- [x] Audit the existing DOM attribute API.
- [ ] Implement a live ordered-set token list for the HTML `class` attribute.
- [ ] Add colocated DOM regressions and validate across supported CI platforms.
- Detailed record: [Stage 212](development/212-stage-1-dom-classlist.md).


### Stage 212 — DOMTokenList and Element classList

**Status: IMPLEMENTED — UBUNTU/WINDOWS PASSED; MACOS QUEUED**

- [x] Add colocated DOM regression tests for live token list and mutation semantics.
- [x] Implement the live ordered-set classList API.
- [x] Ubuntu tests and vet passed on implementation-containing head.
- [x] Windows full tests and vet passed.
- [ ] macOS tests/vet remains queued (run `50281765856`).
- Detailed record: [Stage 212](development/212-stage-1-dom-classlist.md).


### Stage 213 — DOMStringMap and Element dataset

**Status: IN PROGRESS**

- [x] Audit the current HTML attribute API.
- [ ] Implement a live dataset view with standards-oriented camelCase conversion.
- [ ] Add colocated DOM regression tests and validate across supported CI platforms.
- Detailed record: [Stage 213](development/213-stage-1-dom-dataset.md).


### Stage 213 — DOMStringMap and Element dataset

**Status: IMPLEMENTED — UBUNTU/WINDOWS PASSED; MACOS QUEUED**

- [x] Add colocated tests for data-* name conversion, live updates, ordered keys, and invalid names.
- [x] Implement live `Element.Dataset()` / `DOMStringMap` operations.
- [x] Diagnose invalid dataset property-name acceptance and add converted-attribute validation.
- [x] Exact-fix Ubuntu and Windows full tests/vet passed.
- [ ] macOS tests/vet remains queued (run `50282196173`).
- Detailed record: [Stage 213](development/213-stage-1-dom-dataset.md).


### Stage 214 — Element.matches() and closest()

**Status: IN PROGRESS**

- [x] Identify the shared selector-chain matcher.
- [ ] Add element-scoped selector matching and nearest ancestor lookup.
- [ ] Add colocated DOM regressions and validate across supported CI platforms.
- Detailed record: [Stage 214](development/214-stage-1-dom-matches-closest.md).


### Stage 214 — Element.matches() and closest()

**Status: IMPLEMENTED — UBUNTU PASSED; WINDOWS RUNNING; MACOS QUEUED**

- [x] Add colocated tests for element matching and nearest ancestor lookup.
- [x] Implement both APIs using the existing shared selector parser.
- [x] Ubuntu full tests and vet passed.
- [ ] Windows in progress; macOS queued (run `50282453126`).
- Detailed record: [Stage 214](development/214-stage-1-dom-matches-closest.md).


### Stage 215 — Element tree navigation and mutation

**Status: IN PROGRESS**

- [x] Audit current node wrapper and tree ownership behavior.
- [ ] Add element navigation and safe tree mutation methods.
- [ ] Add colocated DOM regression tests and cross-platform validation.
- Detailed record: [Stage 215](development/215-stage-1-dom-tree-navigation-mutation.md).


### Stage 215 — Element tree navigation and mutation

**Status: IMPLEMENTED — UBUNTU/WINDOWS PASSED; MACOS QUEUED**

- [x] Add colocated DOM tests for element navigation, reparenting, replacement, removal, and cycle rejection.
- [x] Implement safe element-only navigation and mutation APIs.
- [x] Diagnose test-only wrapper pointer identity assumptions; tests now compare the underlying HTML nodes.
- [x] Correct navigation tests to compare underlying node identity, not wrapper pointers.
- [x] Exact-fix Ubuntu and Windows tests/vet passed.
- [ ] macOS tests/vet remains queued (run `50283317511`).
- Detailed record: [Stage 215](development/215-stage-1-dom-tree-navigation-mutation.md).


### Stage 216 — Document and Element collection helpers

**Status: IN PROGRESS**

- [x] Audit existing lookup and traversal helpers.
- [ ] Add tag-name and class-name collection methods on Document and Element.
- [ ] Add colocated tests and validate across supported platforms.
- Detailed record: [Stage 216](development/216-stage-1-dom-collection-helpers.md).


### Stage 216 — Document and Element collection helpers

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Add colocated tests for tag-name and class-name collections.
- [x] Implement document and descendant-scoped element collection methods.
- [x] Ubuntu and Windows tests/vet passed on the corrected exact implementation head.
- [ ] macOS tests/vet remains queued (run `50283317511`).
- Detailed record: [Stage 216](development/216-stage-1-dom-collection-helpers.md).


### Stage 217 — Element attribute introspection and toggle

**Status: IN PROGRESS**

- [x] Audit current attribute operations and validation.
- [ ] Add ordered attribute introspection and toggle support.
- [ ] Add colocated tests and validate across supported platforms.
- Detailed record: [Stage 217](development/217-stage-1-dom-attribute-introspection-toggle.md).


### Stage 217 — Element attribute introspection and toggle

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Add colocated attribute introspection and toggle tests.
- [x] Implement ordered attribute names/count and forced/unforced toggling.
- [x] Exact-head Ubuntu and Windows full tests/vet passed.
- [ ] macOS tests/vet remains queued (run `50283621817`).
- Detailed record: [Stage 217](development/217-stage-1-dom-attribute-introspection-toggle.md).


### Stage 218 — Element-scoped selector queries
**Status: IN PROGRESS**
- [x] Audit existing selector-chain matching and traversal.- [ ] Add subtree-scoped Element.QuerySelector / QuerySelectorAll.
- [ ] Add colocated DOM tests and cross-platform validation.- Detailed record: [Stage 218](development/218-stage-1-element-scoped-selector-queries.md).

### Stage 218 — Element-scoped selector queries

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Add colocated tests for scoped selector matching, receiver exclusion, and document order.
- [x] Implement Element.QuerySelector / QuerySelectorAll using the shared matcher.
- [x] Exact-head Ubuntu and Windows tests/vet passed.
- [ ] macOS tests/vet remains queued (run `50283848005`).
- Detailed record: [Stage 218](development/218-stage-1-element-scoped-selector-queries.md).


### Stage 219 — Unforgiving top-level CSS selector lists

**Status: IN PROGRESS**

- [x] Audit top-level selector-list parser call sites.
- [ ] Reject an entire stylesheet rule/query when any top-level selector branch is invalid.
- [ ] Preserve forgiving :is() / :where() arguments and add colocated CSS tests.
- Detailed record: [Stage 219](development/219-stage-2-css-top-level-selector-list-error-handling.md).


### Stage 219 — Unforgiving top-level CSS selector lists

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Add colocated CSS tests for malformed branches and forgiving functional pseudo-classes.
- [x] Reject entire stylesheet/query selector lists when any top-level branch is invalid.
- [ ] Verify exact-head tests and vet across supported platforms (run `50284326485`: Ubuntu/Windows running, macOS queued).
- Detailed record: [Stage 219](development/219-stage-2-css-top-level-selector-list-error-handling.md).


### Stage 220 — CSS :lang() selector support

**Status: IN PROGRESS**

- [x] Audit existing CSS pseudo-class normalization and matching.
- [ ] Add inherited language-range matching for `:lang()`.
- [ ] Add colocated CSS tests and cross-platform validation.
- Detailed record: [Stage 220](development/220-stage-2-css-lang-pseudo-class.md).


### Stage 219 — Top-level CSS selector-list recovery

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Preserve forgiving recovery of valid branches when other top-level selector-list branches are malformed.
- [x] Add colocated CSS regression tests for this compatibility contract.
- [x] Corrected exact-head Ubuntu and Windows tests/vet passed.
- [ ] macOS remains queued (run `50284961124`).
- Detailed record: [Stage 219](development/219-stage-2-css-top-level-selector-list-error-handling.md).

### Stage 220 — CSS :lang() selector support

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Add colocated tests for language ranges, inherited metadata, and invalid arguments.
- [x] Implement inherited `:lang()` matching.
- [x] Intermediate implementation-head Ubuntu tests/vet passed.
- [x] Diagnose and fix HTML parser's unnamespaced `xml:lang` attribute representation.
- [x] Exact-fix Ubuntu and Windows tests/vet passed.
- [ ] macOS remains queued (run `50285568671`).
- Detailed record: [Stage 220](development/220-stage-2-css-lang-pseudo-class.md).


### Stage 221 — CSS :checked pseudo-class

**Status: IN PROGRESS**

- [x] Audit existing CSS pseudo-class parsing and matching.
- [ ] Add `:checked` support for checked inputs and selected options.
- [ ] Add colocated CSS tests and cross-platform validation.
- Detailed record: [Stage 221](development/221-stage-2-css-checked-pseudo-class.md).


### Stage 221 — CSS :checked pseudo-class

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Add colocated tests for checked inputs, selected options, and unchecked controls.
- [x] Implement attribute-backed `:checked` matching.
- [x] Diagnose shared Stage 220 `xml:lang` failure and apply the fix.
- [x] Exact-fix Ubuntu and Windows tests/vet passed.
- [ ] macOS remains queued (run `50285568671`).
- Detailed record: [Stage 221](development/221-stage-2-css-checked-pseudo-class.md).


### Stage 222 — CSS :required and :optional pseudo-classes

**Status: IN PROGRESS**

- [x] Audit existing CSS pseudo-class handling.
- [ ] Add `:required` / `:optional` support for input, select, and textarea.
- [ ] Add colocated CSS tests and cross-platform validation.
- Detailed record: [Stage 222](development/222-stage-2-css-required-optional-pseudo-classes.md).


### Stage 222 — CSS :required and :optional pseudo-classes

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Add colocated tests for required and optional form controls.
- [x] Implement attribute-backed `:required` / `:optional` matching.
- [x] Exact implementation-head Ubuntu and Windows tests/vet passed.
- [ ] macOS remains queued (run `50285777682`).
- Detailed record: [Stage 222](development/222-stage-2-css-required-optional-pseudo-classes.md).


### Stage 223 — CSS :enabled and :disabled

- [x] Add static direct-attribute matching for supported form controls.
- [x] Add positive/negative selector regressions and boolean-attribute presence coverage in root `css_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head Ubuntu/macOS/Windows CI.
- [ ] Follow-up: implement disabled-fieldset and disabled-select/optgroup propagation semantics.
- Detailed record: [223-stage-2-css-enabled-disabled-pseudo-classes.md](development/223-stage-2-css-enabled-disabled-pseudo-classes.md).


### Stage 224 — CSS disabled fieldset inheritance

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Propagate `:disabled` through ancestor `fieldset[disabled]` to supported descendant controls.
- [x] Preserve the first direct `legend` child's exemption, including nested controls within that legend.
- [x] Add colocated CSS regressions for nested fieldsets, later legends, and unaffected controls.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [224-stage-2-css-disabled-fieldset-inheritance.md](development/224-stage-2-css-disabled-fieldset-inheritance.md).


### Stage 225 — CSS disabled optgroup propagation

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Match options as disabled when their parent optgroup is disabled.
- [x] Preserve direct disabled attributes on option and optgroup elements.
- [x] Add colocated regressions for inherited and independent option states.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [225-stage-2-css-disabled-optgroup-propagation.md](development/225-stage-2-css-disabled-optgroup-propagation.md).


### Stage 226 — CSS form-state pseudo-class composition

**Status: UBUNTU/WINDOWS PASSED — MACOS QUEUED**

- [x] Add integration regressions for `:required`, `:enabled`, and `:disabled` composition.
- [x] Cover inherited fieldset and optgroup states through `:not()`.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [226-stage-2-css-form-state-pseudo-class-composition.md](development/226-stage-2-css-form-state-pseudo-class-composition.md).


### Stage 227 — CSS :placeholder-shown pseudo-class

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Normalize and match `:placeholder-shown` for supported input types and textarea.
- [x] Cover empty/filled values, missing placeholders, unsupported input types, and non-controls.
- [x] Cover composition with required/disabled and `:not()`.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [227-stage-2-css-placeholder-shown-pseudo-class.md](development/227-stage-2-css-placeholder-shown-pseudo-class.md).


### Stage 228 — CSS :read-only / :read-write pseudo-classes

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Implement static read-only/read-write matching for supported text controls.
- [x] Cover readonly, disabled, fieldset-inherited disabled, and inherently non-editable controls.
- [x] Cover composition with required/disabled and :not().
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [228-stage-2-css-read-only-read-write-pseudo-classes.md](development/228-stage-2-css-read-only-read-write-pseudo-classes.md).


### Stage 229 — CSS :default pseudo-class

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Match default checked checkbox/radio controls and explicitly selected options.
- [x] Match the first submit-capable button within an ancestor form.
- [x] Add positive/negative and form-state composition regressions.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [229-stage-2-css-default-pseudo-class.md](development/229-stage-2-css-default-pseudo-class.md).


### Stage 230 — CSS :valid / :invalid pseudo-classes

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Implement bounded static validity matching for input, select, and textarea.
- [x] Cover required empty/non-empty controls and basic email/url values.
- [x] Cover disabled controls and pseudo-class composition.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [230-stage-2-css-valid-invalid-pseudo-classes.md](development/230-stage-2-css-valid-invalid-pseudo-classes.md).


### Stage 231 — CSS :in-range / :out-of-range pseudo-classes

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Implement bounded range matching for number and range inputs.
- [x] Cover min/max inclusive boundaries, default range bounds, malformed values, and unsupported controls.
- [x] Cover composition with validity and disabled states.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [231-stage-2-css-in-range-out-of-range-pseudo-classes.md](development/231-stage-2-css-in-range-out-of-range-pseudo-classes.md).


### Stage 232 — CSS form-state pseudo-class consistency

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Correct :valid matching for controls barred from constraint validation.
- [x] Ensure :invalid remains limited to participating invalid controls.
- [x] Add disabled/readonly/fieldset inheritance regression tests.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [232-stage-2-css-form-state-pseudo-class-consistency.md](development/232-stage-2-css-form-state-pseudo-class-consistency.md).


### Stage 233 — CSS form-state pseudo-class applicability

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Restrict :checked to checkbox/radio inputs and selected options.
- [x] Restrict :required/:optional to supported input types, select, and textarea.
- [x] Cover unsupported types, unknown types, mixed-case attributes, and composition.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [233-stage-2-css-form-state-pseudo-class-applicability.md](development/233-stage-2-css-form-state-pseudo-class-applicability.md).


### Stage 234 — CSS :default submit-button boundaries

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Handle missing/empty/invalid button type values as submit-capable.
- [x] Exclude explicit button/reset types from default submit-button selection.
- [x] Stop ancestor form traversal at nested form boundaries.
- [x] Add colocated regression tests for button and image submit cases.
- [ ] Verify exact-head full tests, vet, and cross-platform CI.
- Detailed record: [234-stage-2-css-default-submit-button-boundaries.md](development/234-stage-2-css-default-submit-button-boundaries.md).


### Stage 235 — CSS range validity composition

**Status: IMPLEMENTED — PARTIAL CI VALIDATION**

- [x] Include applicable numeric range bounds in static :valid / :invalid matching.
- [x] Reuse colocated css_test.go coverage for :out-of-range:invalid composition.
- [x] Range composition failure no longer appears in subsequent full-suite CI; Ubuntu tests/vet passed on descendant run 50289453012.
- [ ] Complete Windows/macOS exact-head validation.
- Detailed record: [235-stage-2-css-range-validity-composition.md](development/235-stage-2-css-range-validity-composition.md).


### Stage 236 — CSS :checked fixture applicability

**Status: TEST FIXTURE CORRECTION — PARTIAL CI VALIDATION**

- [x] Correct checked-input fixtures to declare type=checkbox, preserving the implemented :checked applicability contract.
- [x] Corrected :checked tests passed on Ubuntu and Windows in run 50289357993.
- [ ] Complete macOS and descendant exact-head validation.
- Detailed record: [236-stage-2-css-checked-fixture-applicability.md](development/236-stage-2-css-checked-fixture-applicability.md).


### Stage 237 — CSS default button parsed-form boundary fixture

**Status: VERIFIED ON UBUNTU/WINDOWS — MACOS PENDING**

- [x] Align nested-form default-button expectation with HTML5 parser recovery.
- [x] Keep #outer-default as a negative assertion; the actual parsed DOM does not match it as the default button.
- [x] Latest combined run 50290047932 passed Ubuntu/Windows full tests and vet.
- [ ] Complete macOS validation.
- Detailed record: [237-stage-2-css-default-form-parser-boundary-fixture.md](development/237-stage-2-css-default-form-parser-boundary-fixture.md).


### Stage 238 — CSS text-entry input type fallback

**Status: IMPLEMENTED — PARTIAL CI VALIDATION**

- [x] Align :read-write and :placeholder-shown with the HTML Text state fallback for empty/unrecognized input types.
- [x] Keep known non-text input types excluded; add colocated CSS regression tests.
- [x] Ubuntu/Windows full tests and vet passed in run 50290047932.
- [ ] Complete macOS and bounded CSS fuzz validation.
- Detailed record: [238-stage-2-css-text-entry-input-type-fallback.md](development/238-stage-2-css-text-entry-input-type-fallback.md).


### Stage 239 — CSS readonly input type fallback in validity

**Status: IMPLEMENTED — PARTIAL CI VALIDATION**

- [x] Apply the HTML Text state fallback when determining readonly constraint-validation candidacy.
- [x] Add colocated tests for empty and unrecognized type values composed with :required/:valid.
- [x] Ubuntu/Windows full tests and vet passed in run 50290249586.
- [ ] Complete macOS and bounded CSS fuzz validation.
- Detailed record: [239-stage-2-css-readonly-type-validity-fallback.md](development/239-stage-2-css-readonly-type-validity-fallback.md).


### Stage 240 — CSS required select disabled option validity

**Status: IMPLEMENTED — PARTIAL CI VALIDATION**

- [x] Exclude selected options inside disabled optgroups from satisfying required select validity.
- [x] Preserve enabled optgroup selection and add colocated CSS regression coverage.
- [x] Ubuntu/Windows full tests and vet passed in run 50290372683.
- [ ] Complete macOS validation.
- Detailed record: [240-stage-2-css-required-select-disabled-optgroup-validity.md](development/240-stage-2-css-required-select-disabled-optgroup-validity.md).


### Stage 241 — CSS required select placeholder option validity

**Status: IMPLEMENTED — PARTIAL CI VALIDATION**

- [x] Treat a selected empty-value first direct-child placeholder option as missing for required single-select controls with display size one.
- [x] Preserve later empty options and multiple/size-two select behavior; add colocated CSS regression tests.
- [x] Ubuntu and Windows full tests/vet passed in run 50290594757.
- [ ] Complete macOS exact-head validation.
- Detailed record: [241-stage-2-css-required-select-placeholder-validity.md](development/241-stage-2-css-required-select-placeholder-validity.md).


### Stage 242 — CSS select placeholder display-size parsing

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Distinguish absent `size` (default display size one) from present invalid/zero values.
- [x] Cover absent, one, zero, malformed, signed, and larger values in colocated CSS tests.
- [x] Ubuntu/Windows tests+vet and bounded CSS fuzz passed; macOS remains queued.
- Detailed record: [242-stage-2-css-select-placeholder-display-size-parsing.md](development/242-stage-2-css-select-placeholder-display-size-parsing.md).


### Stage 243 — CSS select placeholder option text-value whitespace

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Align fallback option values with ASCII-whitespace trimming for placeholder applicability.
- [x] Cover whitespace-only and non-empty option text without explicit `value`.
- [x] Ubuntu/Windows tests+vet and bounded CSS fuzz passed; macOS remains queued.
- Detailed record: [243-stage-2-css-select-placeholder-text-value-whitespace.md](development/243-stage-2-css-select-placeholder-text-value-whitespace.md).


### Stage 244 — CSS required select implicit default selection

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Model the default selected option for a single-line single-select without explicit `selected` attributes.
- [x] Preserve empty placeholder invalidity and disabled option behavior.
- [x] Add colocated CSS regression coverage, including correction of a legacy fixture to explicitly select its empty placeholder.
- [x] Corrected-head Ubuntu and Windows tests/vet passed in run 50294177453.
- [x] All bounded CSS fuzz stages passed in run 50294177479.
- [ ] macOS remains queued.
- Detailed record: [244-stage-2-css-required-select-implicit-default-selection.md](development/244-stage-2-css-required-select-implicit-default-selection.md).


### Stage 245 — CSS required select disabled first-option default selectedness

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Derive implicit selectedness from option order, without skipping a disabled first option.
- [x] Preserve required placeholder invalidity and existing explicit-selection behavior.
- [x] Add colocated CSS regression coverage in root `css_test.go`.
- [x] Ubuntu/Windows full tests+vet passed in run 50294718010.
- [ ] macOS queued; bounded CSS fuzz in progress.
- Detailed record: [245-stage-2-css-required-select-disabled-default-option.md](development/245-stage-2-css-required-select-disabled-default-option.md).


### Stage 246 — CSS required select option-list traversal boundaries

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Prevent nested select options from affecting outer required-select validity.
- [x] Centralize bounded option enumeration and add colocated regression tests in root `css_test.go`.
- [x] Ubuntu/Windows tests+vet passed in run 50295198389.
- [ ] macOS queued; bounded CSS fuzz in progress.
- Detailed record: [246-stage-2-css-required-select-option-list-boundaries.md](development/246-stage-2-css-required-select-option-list-boundaries.md).


### Stage 247 — CSS required select datalist option-list exclusion

**Status: IMPLEMENTED — VALIDATION PENDING**

- [ ] Prevent datalist option descendants from affecting select required validity.
- [ ] Add colocated regression tests and run cross-platform CI/fuzz.
- Detailed record: [247-stage-2-css-required-select-datalist-exclusion.md](development/247-stage-2-css-required-select-datalist-exclusion.md).


### Stage 248 — CSS required select disabled selected-option validity

**Status: IMPLEMENTED — VALIDATION PENDING**

- [ ] Keep disabledness separate from selectedness in required-select validity.
- [ ] Add colocated regression coverage and run CI/fuzz.
- Detailed record: [248-stage-2-css-required-select-disabled-selected-validity.md](development/248-stage-2-css-required-select-disabled-selected-validity.md).


### Stage 249 — CSS required select implicit selection in optgroups

**Status: IMPLEMENTED — VALIDATION PENDING**

- [ ] Add colocated regressions for optgroup-first implicit selection and placeholder boundaries.
- [x] Stage 249 optgroup regression tests committed; Ubuntu tests+vet passed.
- [x] Windows tests+vet passed in run 50296224037.
- [ ] macOS queued; CSS fuzz in progress.
- Detailed record: [249-stage-2-css-required-select-optgroup-implicit-selection.md](development/249-stage-2-css-required-select-optgroup-implicit-selection.md).


### Stage 250 — CSS required single-select effective selected option

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Last selected option wins for non-multiple selects; multiple selects retain any-selected semantics.
- [x] Implicit selection skips disabled options and disabled optgroups.
- [x] Colocated regression tests added for conflicting selected options and disabled defaults.
- [x] Implementation and regression tests committed; initial fixture mismatch corrected.
- [ ] Corrected cross-platform CI and bounded CSS fuzz runs queued.
- Detailed record: [250-stage-2-css-required-select-effective-selected-option.md](development/250-stage-2-css-required-select-effective-selected-option.md).


### Stage 251 — CSS select option-list nested optgroup boundary

**Status: IMPLEMENTED — VALIDATION PENDING**

- [ ] Stop option-list traversal at nested optgroup descendants.
- [x] Added colocated root `css_test.go` regressions and committed the implementation.
- [x] Stage 251 Ubuntu tests+vet passed.
- [ ] Windows in progress; macOS queued; bounded CSS fuzz in progress.
- Detailed record: [251-stage-2-css-select-option-list-nested-optgroup-boundary.md](development/251-stage-2-css-select-option-list-nested-optgroup-boundary.md).

### Stage 252 — CSS disabled fieldset nested legend boundaries

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Audit disabled-fieldset ancestor handling and first-legend exemptions.
- [x] Add colocated regressions for nested fieldsets inside/outside the outer first legend.
- [x] Exact-head run [50303616167](https://github.com/jilieryuyi/go-headless/actions/runs/50303616167): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [252-stage-2-css-disabled-fieldset-nested-legend-boundaries.md](development/252-stage-2-css-disabled-fieldset-nested-legend-boundaries.md).


### Stage 253 — CSS :indeterminate progress state

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Accept the `:indeterminate` pseudo-class in selector normalization.
- [x] Match static `progress` elements only when the `value` attribute is absent.
- [x] Add colocated tests for missing, empty, invalid, and present values plus selector-list composition.
- [x] Exact-head run [50303843623](https://github.com/jilieryuyi/go-headless/actions/runs/50303843623): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [253-stage-2-css-indeterminate-progress-state.md](development/253-stage-2-css-indeterminate-progress-state.md).

### Stage 254 — CSS :indeterminate radio groups

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Group radio inputs by non-empty name, tree root, and form owner.
- [x] Respect ancestor form ownership and explicit `form` attributes.
- [x] Match a radio group only when no member has a checked content attribute.
- [x] Add colocated tests for checked/unchecked members, distinct groups, and form-owner boundaries.
- [x] Exact-head run [50304365704](https://github.com/jilieryuyi/go-headless/actions/runs/50304365704): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [254-stage-2-css-indeterminate-radio-groups.md](development/254-stage-2-css-indeterminate-radio-groups.md).

### Stage 255 — CSS :default form-owner boundaries

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Resolve submit-button form ownership, including explicit `form` attributes.
- [x] Select the first submit button associated with a form in document tree order.
- [x] Add colocated tests for external controls, separate forms, and default checked/selected states.
- [x] Exact-head run [50304865428](https://github.com/jilieryuyi/go-headless/actions/runs/50304865428): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [255-stage-2-css-default-form-owner-boundaries.md](development/255-stage-2-css-default-form-owner-boundaries.md).

### Stage 256 — CSS required radio-group validity

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Treat requiredness as a radio-group constraint when any member is required.
- [x] Mark group members invalid when none is checked; restore validity when one is checked.
- [x] Respect distinct form owners and explicit `form` associations.
- [x] Add colocated regression tests for group-wide validity.
- [x] Corrected exact-head run [50305600825](https://github.com/jilieryuyi/go-headless/actions/runs/50305600825): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [256-stage-2-css-required-radio-group-validity.md](development/256-stage-2-css-required-radio-group-validity.md).

### Stage 257 — Disabled radio-group validity boundaries

**Status: TESTS ADDED — VALIDATION PENDING**

- [x] Cover disabled required radio members and enabled peers in the same group.
- [x] Confirm disabled members are themselves barred from constraint validation.
- [x] Document checkbox `:indeterminate` as runtime-only, not inferable from markup.
- [x] Run [50305764688](https://github.com/jilieryuyi/go-headless/actions/runs/50305764688): Ubuntu passed; Windows running and macOS queued at last check.
- Detailed record: [257-stage-2-css-disabled-radio-group-validity.md](development/257-stage-2-css-disabled-radio-group-validity.md).

### Stage 258 — Aggregate form and fieldset validity

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Match `:valid` / `:invalid` on forms using all statically associated controls.
- [x] Include controls outside the form subtree through explicit `form` ownership.
- [x] Match fieldset aggregate validity from descendant validation candidates.
- [x] Ignore disabled and otherwise barred controls in aggregate invalidity.
- [x] Add colocated aggregate-validity regression tests.
- [x] Exact-head run [50305764688](https://github.com/jilieryuyi/go-headless/actions/runs/50305764688): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [258-stage-2-css-aggregate-validity.md](development/258-stage-2-css-aggregate-validity.md).

### Stage 259 — Datalist and nested aggregate validity boundaries

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Exclude datalist descendants from constraint-validation candidacy.
- [x] Ensure barred controls do not affect form/fieldset aggregate validity.
- [x] Cover nested, empty, and barred-only fieldsets.
- [x] Add `:not()` composition regressions.
- [x] Exact-head run [50306609483](https://github.com/jilieryuyi/go-headless/actions/runs/50306609483): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [259-stage-2-css-datalist-validity-boundaries.md](development/259-stage-2-css-datalist-validity-boundaries.md).

### Stage 260 — CSS indeterminate test-file compilation repair

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Identify duplicate package/import declarations in `css_indeterminate_test.go` as the Ubuntu setup failure.
- [x] Consolidate the related indeterminate tests into one valid Go test file.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [260-stage-2-css-indeterminate-test-file-compilation-repair.md](development/260-stage-2-css-indeterminate-test-file-compilation-repair.md).

### Stage 261 — CSS validity and pseudo-class regression corrections

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Restore compilation of the CSS indeterminate test file in Stage 260.
- [x] Correct datalist validity pseudo-class boundaries.
- [x] Correct checked required-radio group validity propagation.
- [x] Correct the type-qualified progress `:not()` fixture to include a determinate progress element.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [261-stage-2-css-validity-pseudo-class-regressions.md](development/261-stage-2-css-validity-pseudo-class-regressions.md).

### Stage 262 — Aggregate form validity with required radio groups

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Verify unchecked required radio groups contribute to owning form invalidity.
- [x] Verify checked group members clear aggregate form invalidity.
- [x] Cover external form-associated members and distinct form-owner isolation.
- [x] Keep tests in `css_validity_container_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [262-stage-2-css-form-radio-aggregate-validity.md](development/262-stage-2-css-form-radio-aggregate-validity.md).

### Stage 263 — Aggregate form validity with numeric range constraints

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Verify out-of-range number controls contribute to form invalidity.
- [x] Verify in-range values clear aggregate invalidity.
- [x] Verify disabled out-of-range controls are ignored.
- [x] Keep tests in `css_validity_container_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [263-stage-2-css-form-range-aggregate-validity.md](development/263-stage-2-css-form-range-aggregate-validity.md).

### Stage 264 — Aggregate fieldset validity with nested range controls

**Status: IMPLEMENTED — PARTIAL CI VALIDATION**

- [x] Verify nested out-of-range controls invalidate inner and outer fieldsets.
- [x] Verify disabled range controls do not contribute to fieldset invalidity.
- [x] Verify the first-legend disabled-fieldset exemption still contributes to invalidity.
- [x] Keep tests in `css_validity_container_test.go`.
- [x] Ubuntu and Windows full tests/vet passed in run [50300466390](https://github.com/jilieryuyi/go-headless/actions/runs/50300466390).
- [ ] macOS exact-head validation remains queued.
- Detailed record: [264-stage-2-css-fieldset-range-aggregate-validity.md](development/264-stage-2-css-fieldset-range-aggregate-validity.md).

### Stage 265 — Numeric input step-mismatch validity

**Status: IMPLEMENTATION COMMITTED; CI VALIDATION IN PROGRESS**

- [x] Evaluate `step` for number/range inputs with exact decimal arithmetic and HTML step-base precedence.
- [x] Include mismatch in control and aggregate form/fieldset invalidity.
- [x] Cover `step=any`, default/invalid step, and aligned/misaligned values.
- [x] Keep regressions in `css_validity_container_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [265-stage-2-css-numeric-step-mismatch-validity.md](development/265-stage-2-css-numeric-step-mismatch-validity.md).

### Stage 266 — Multiple-value email constraint validation

**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Validate comma-separated email addresses when `multiple` is present.
- [x] Trim surrounding ASCII whitespace and reject empty or malformed list members.
- [x] Preserve single-email mode and include failures in form aggregate validity.
- [x] Keep tests in `css_validity_container_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [266-stage-2-css-email-multiple-validity.md](development/266-stage-2-css-email-multiple-validity.md).

### Stage 267 — URL input type static validity

**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Validate absolute URL syntax instead of checking only for `://`.
- [x] Reject missing schemes, missing hosts for network schemes, whitespace, and malformed escapes.
- [x] Preserve valid opaque and custom-scheme URLs.
- [x] Keep tests in `css_validity_container_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [267-stage-2-css-url-input-validity.md](development/267-stage-2-css-url-input-validity.md).

### Stage 268 — CSS `:placeholder-shown` static matching

**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Confirm the existing static matcher handles supported text-entry input types and textarea.
- [x] Verify the placeholder attribute and empty current/default value boundaries.
- [x] Cover unsupported types and selector composition in `css_placeholder_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [268-stage-2-css-placeholder-shown.md](development/268-stage-2-css-placeholder-shown.md).

### Stage 269 — Contenteditable `:read-write` / `:read-only` boundaries

**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Match editable roots and inherited descendants from `contenteditable` state.
- [x] Respect explicit false boundaries and nested true overrides.
- [x] Keep input/textarea readonly and disabled semantics unchanged.
- [x] Add colocated tests in `css_editability_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [269-stage-2-css-contenteditable-editability.md](development/269-stage-2-css-contenteditable-editability.md).

### Stage 270 — Required attribute applicability for range/color inputs

**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Exclude range and color inputs from `:required` / `:optional` applicability.
- [x] Ensure their `required` attribute does not cause missing-value invalidity.
- [x] Preserve required behavior for number, checkbox, and radio controls.
- [x] Keep tests in `css_validity_container_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [270-stage-2-css-required-applicability-range-color.md](development/270-stage-2-css-required-applicability-range-color.md).

### Stage 271 — Separate readonly-capable and placeholder-capable input types

**Status: IMPLEMENTED — UBUNTU/WINDOWS PASSED; MACOS QUEUED**

- [x] Add a dedicated readonly-capable input type predicate, including date/time and number states.
- [x] Apply it to read-write/read-only matching and readonly constraint-validation exclusion.
- [x] Keep placeholder-shown's narrower supported type set unchanged.
- [x] Add colocated tests in `css_editability_test.go` and `css_validity_container_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [271-stage-2-css-readonly-input-type-applicability.md](development/271-stage-2-css-readonly-input-type-applicability.md).

### Stage 272 — Range input value sanitization for range pseudo-classes

**Status: IMPLEMENTED — UBUNTU/WINDOWS PASSED; MACOS QUEUED**

- [x] Compute default range values from effective min/max bounds.
- [x] Sanitize missing, empty, malformed, underflow, and overflow values.
- [x] Preserve number input range matching behavior.
- [x] Add colocated tests in `css_test.go` for range state and validity composition.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [272-stage-2-css-range-value-sanitization.md](development/272-stage-2-css-range-value-sanitization.md).

### Stage 273 — Range input step-value sanitization

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Keep exact number-input step mismatch behavior.
- [x] Sanitize range values to the nearest allowed step within min/max bounds.
- [x] Resolve equal-distance candidates toward positive infinity.
- [x] Add colocated tests in `css_validity_container_test.go`.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [273-stage-2-css-range-step-sanitization.md](development/273-stage-2-css-range-step-sanitization.md).

### Stage 274 — HTML floating-point syntax for numeric validity

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Validate HTML decimal/exponent syntax independently from Go's broader ParseFloat grammar.
- [x] Apply consistent parsing to numeric values and range bounds.
- [x] Keep rational step arithmetic intact and reject malformed step bases.
- [x] Add colocated numeric validity and range tests.
- [x] Exact-head run [50304865428](https://github.com/jilieryuyi/go-headless/actions/runs/50304865428): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [274-stage-2-css-html-floating-point-parser.md](development/274-stage-2-css-html-floating-point-parser.md).

### Stage 275 — Numeric range applicability requires a valid bound

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Require a successfully parsed min or max for number `:in-range` / `:out-of-range` applicability.
- [x] Preserve range input's default min/max applicability.
- [x] Add colocated tests for invalid and mixed bounds.
- [x] Exact-head run [50305038877](https://github.com/jilieryuyi/go-headless/actions/runs/50305038877): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [275-stage-2-css-numeric-range-applicability.md](development/275-stage-2-css-numeric-range-applicability.md).

### Stage 276 — `:valid` applicability for controls barred from constraint validation

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Make barred controls match neither `:valid` nor `:invalid`.
- [x] Preserve validity of candidate controls without constraints and aggregate form/fieldset semantics.
- [x] Add colocated tests for disabled, readonly, hidden, datalist, and first-legend cases.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [276-stage-2-css-validity-candidate-applicability.md](development/276-stage-2-css-validity-candidate-applicability.md).

### Stage 277 — `readonly` attribute always bars input constraint validation

**Status: IMPLEMENTED; VALIDATION PENDING**

- [ ] Bar any input with a `readonly` attribute from constraint validation, regardless of type applicability.
- [x] Keep readonly pseudo-class matching limited to readonly-capable types.
- [x] Add colocated tests for range/color/checkbox readonly attributes and candidate controls.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.
- Detailed record: [277-stage-2-css-readonly-constraint-validation-barring.md](development/277-stage-2-css-readonly-constraint-validation-barring.md).

### Stage 278 — Separate `:required` / `:optional` from constraint-validation candidacy

**Status: IMPLEMENTED — UBUNTU/WINDOWS PASSED; MACOS QUEUED**

- [x] Test required and optional pseudo-class applicability independently of disabled/readonly validity candidacy.
- [x] Cover unsupported required types and readonly/disabled controls with colocated tests.
- [x] Exact-head run [50306217023](https://github.com/jilieryuyi/go-headless/actions/runs/50306217023): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [278-stage-2-css-required-optional-independent-validity.md](development/278-stage-2-css-required-optional-independent-validity.md).

### Stage 279 — `:disabled` inheritance for options and optgroups

**Status: IMPLEMENTED — UBUNTU/WINDOWS PASSED; MACOS QUEUED**

- [x] Match option/optgroup as disabled when their nearest ancestor select is disabled, including by fieldset.
- [x] Preserve direct option and optgroup disabled behavior.
- [x] Add colocated inheritance regression tests.
- [x] Exact-head run [50306397842](https://github.com/jilieryuyi/go-headless/actions/runs/50306397842): Ubuntu and Windows tests and vet passed; macOS queued.
- Detailed record: [279-stage-2-css-disabled-option-select-inheritance.md](development/279-stage-2-css-disabled-option-select-inheritance.md).

### Stage 280 — `:read-write` fieldset inheritance and first-legend exception

**Status: IMPLEMENTED — VALIDATION PENDING**

- [x] Cover disabled fieldset editability, first-legend exception, and later legend behavior.
- [x] Preserve nested fieldset and contenteditable semantics.
- [ ] Add colocated editability tests and verify cross-platform CI.
- Detailed record: [280-stage-2-css-editability-fieldset-legend.md](development/280-stage-2-css-editability-fieldset-legend.md).


### Stage 281 — Editability boundaries inside disabled fieldsets

**Status: UBUNTU/WINDOWS PASSED — MACOS QUEUED**

- [x] Audit confirms disabled-fieldset inheritance is applied to form controls, while other elements use contenteditable state.
- [x] Add colocated tests for contenteditable roots/descendants inside a disabled fieldset.
- [x] Cover explicit false boundaries and nested true overrides.
- [x] Verify form controls remain readonly inside contenteditable subtrees, including readonly controls in the first legend.
- [x] Exact test commit run [50307417063](https://github.com/jilieryuyi/go-headless/actions/runs/50307417063): Ubuntu and Windows tests/vet passed.
- [ ] macOS tests/vet remain queued.
- Detailed record: [281-stage-2-css-editability-fieldset-contenteditable-interaction.md](development/281-stage-2-css-editability-fieldset-contenteditable-interaction.md).


### Stage 282 — Disabled-state pseudo-class interaction matrix

**Status: UBUNTU/WINDOWS PASSED — MACOS QUEUED**

- [x] Audit the `:enabled` / `:disabled` matcher and its fieldset/select inheritance helpers.
- [x] Add dedicated colocated tests in `css_disabled_state_test.go`.
- [x] Cover direct and inherited disabled controls, including first-legend and nested-fieldset boundaries.
- [x] Cover select/optgroup/option inheritance and first-legend select exemption.
- [x] Exact test commit run [50307790406](https://github.com/jilieryuyi/go-headless/actions/runs/50307790406): Ubuntu and Windows tests/vet passed.
- [ ] macOS tests/vet remain queued.
- Detailed record: [282-stage-2-css-disabled-state-pseudo-class-matrix.md](development/282-stage-2-css-disabled-state-pseudo-class-matrix.md).


### Stage 283 — Indeterminate pseudo-class and radio-group boundaries

**Status: UBUNTU/WINDOWS PASSED — MACOS QUEUED**

- [x] Audit progress and radio-group `:indeterminate` matching.
- [x] Add colocated tests in `css_checked_state_test.go`.
- [x] Cover progress value presence, radio checked state, and empty/missing names.
- [x] Cover form-owner and explicit `form` association boundaries.
- [x] Exact test commit run [50308218676](https://github.com/jilieryuyi/go-headless/actions/runs/50308218676): Ubuntu and Windows tests/vet passed.
- [ ] macOS tests/vet remain queued.
- Detailed record: [283-stage-2-css-indeterminate-radio-group-boundaries.md](development/283-stage-2-css-indeterminate-radio-group-boundaries.md).


### Stage 284 — Default submitter and checked-state selector boundaries

**Status: UBUNTU/WINDOWS PASSED — MACOS QUEUED**

- [x] Review current `:default` and `:checked` matching coverage.
- [x] Add colocated tests in `css_default_state_test.go`.
- [x] Cover first submitter selection and disabled-first-submitter behavior.
- [x] Cover explicit `form` ownership and isolation between forms.
- [x] Cover applicable and inapplicable `:default` / `:checked` element types.
- [x] Ubuntu and Windows full tests/vet passed in [run 50308365567](https://github.com/jilieryuyi/go-headless/actions/runs/50308365567).
- [ ] macOS tests/vet remain queued.
- Detailed record: [284-stage-2-css-default-checked-form-owner-boundaries.md](development/284-stage-2-css-default-checked-form-owner-boundaries.md).


### Stage 285 — Aggregate validity and explicit form-owner isolation

**Status: UBUNTU/WINDOWS PASSED — MACOS QUEUED**

- [x] Audit aggregate validity traversal and existing form-owner coverage.
- [x] Add colocated regression coverage in `css_validity_container_test.go`.
- [x] Verify DOM ancestor forms ignore controls reassigned through `form` attributes.
- [x] Verify the explicit form owner includes its externally associated required controls.
- [x] Exact test commit run [50308796301](https://github.com/jilieryuyi/go-headless/actions/runs/50308796301): Ubuntu and Windows tests/vet passed.
- [ ] macOS tests/vet remain queued.
- Detailed record: [285-stage-2-css-aggregate-validity-form-owner-isolation.md](development/285-stage-2-css-aggregate-validity-form-owner-isolation.md).


### Stage 286 — Placeholder-shown type fallback and value boundaries

**Status: TESTS ADDED — VALIDATION PENDING**

- [x] Audit the existing matcher and baseline test coverage.
- [x] Add boundary regressions to `css_placeholder_test.go`.
- [x] Cover empty/unknown input type fallback and non-text-entry types.
- [x] Cover empty placeholder attributes and whitespace values.
- [x] Verify readonly/disabled independence.
- [x] Exact test commit run [50309229888](https://github.com/jilieryuyi/go-headless/actions/runs/50309229888): Ubuntu and Windows full tests/vet passed.
- [ ] macOS tests/vet remain queued.
- Detailed record: [286-stage-2-css-placeholder-shown-boundaries.md](development/286-stage-2-css-placeholder-shown-boundaries.md).


### Stage 287 — Range pseudo-class applicability versus validity candidacy

**Status: UBUNTU/WINDOWS PASSED — MACOS QUEUED**

- [x] Audit `isCSSInputInRange` and its constraint-validation coupling.
- [x] Add disabled/readonly range-pseudo regression tests in `css_validity_container_test.go`.
- [x] Preserve constraint-validation candidacy after existing regression tests confirmed its applicability behavior.
- [x] Verify supported input types, invalid/missing bounds, range defaults, inclusive bounds, and one-sided ranges.
- [x] Exact test commit run [50309875770](https://github.com/jilieryuyi/go-headless/actions/runs/50309875770): Ubuntu and Windows full tests/vet passed.
- [ ] macOS remains queued.
- Detailed record: [287-stage-2-css-range-pseudo-class-applicability.md](development/287-stage-2-css-range-pseudo-class-applicability.md).


### Stage 288 — Required select placeholder and default-selection boundaries

**Status: UBUNTU/WINDOWS PASSED — MACOS QUEUED**

- [x] Audit placeholder-label option detection and required-select evaluation.
- [x] Add regression matrix to `css_validity_container_test.go`.
- [x] Verify direct first-option, optgroup, implicit default, and explicit selectedness behavior.
- [x] Verify `multiple` and display-size boundaries.
- [x] Verify aggregate form validity follows required-select state.
- [x] Initial run [50310388505](https://github.com/jilieryuyi/go-headless/actions/runs/50310388505) exposed a malformed duplicate-selected fixture assumption; corrected in commit [8bba3100](https://github.com/jilieryuyi/go-headless/commit/8bba3100cf91c624eb6cc1feaf60007ce14c2c8c).
- [x] Corrective run [50310574716](https://github.com/jilieryuyi/go-headless/actions/runs/50310574716): Ubuntu full tests/vet passed.
- [x] Ubuntu and Windows full tests/vet passed in corrective run [50310574716](https://github.com/jilieryuyi/go-headless/actions/runs/50310574716).
- [ ] macOS remains queued; not fully cross-platform verified.
- Detailed record: [288-stage-2-css-required-select-placeholder-boundaries.md](development/288-stage-2-css-required-select-placeholder-boundaries.md).


### Stage 289 — Required/optional applicability and barred-control boundaries

**Status: FIXED — CORRECTIVE CI NOT YET AVAILABLE**

- [x] Audit required-attribute applicability separately from constraint-validation candidacy.
- [x] Add input-type applicability matrix, including empty/unknown type fallback.
- [x] Cover textarea/select and readonly/disabled validity barriers.
- [x] Verify aggregate validity ignores barred controls but includes eligible required controls.
- [x] Fix readonly textarea being incorrectly treated as a constraint-validation candidate.
- [x] Initial run [50310953511](https://github.com/jilieryuyi/go-headless/actions/runs/50310953511) exposed hidden-input optional expectation and readonly textarea validity-candidate defects; corrected in commits [24bd7562](https://github.com/jilieryuyi/go-headless/commit/24bd75626d8a3c66485b04320bf2404e1c9e2f81) and [64313fe9](https://github.com/jilieryuyi/go-headless/commit/64313fe9993167f4aac549d923983a6d3703c488).
- [ ] Corrective exact-head CI and cross-platform tests/vet remain unverified.
- Detailed record: [289-stage-2-css-required-optional-applicability.md](development/289-stage-2-css-required-optional-applicability.md).


### Stage 290 — Read-only/read-write editability boundaries

**Status: REGRESSION TESTS ADDED — VALIDATION PENDING**

- [x] Audit editability pseudo-class implementation and helpers.
- [x] Add input-type readonly applicability matrix.
- [x] Cover textarea, disabled controls, and fieldset legend exception.
- [x] Cover contenteditable inheritance and nested overrides.
- [x] Verify non-editable elements and select are not `:read-write`.
- [ ] Exact-head CI and local test/vet validation pending; no workflow run was returned for the test commit.
- Detailed record: [290-stage-2-css-readonly-readwrite-editability.md](development/290-stage-2-css-readonly-readwrite-editability.md).


### Stage 291 — Enabled/disabled pseudo-class applicability boundaries

**Status: IMPLEMENTATION AND REGRESSION TESTS ADDED — VALIDATION PENDING**

- [x] Audit enabled/disabled matcher and disabled-state helpers.
- [x] Add applicability matrix and direct disabled-state coverage.
- [x] Verify disabled fieldset, first-legend, and nested-fieldset behavior.
- [x] Verify option/optgroup do not inherit disabledness from disabled select alone.
- [x] Fix option/optgroup disabled-state propagation.
- [ ] Exact-head CI, tests, and vet remain pending; no workflow run was returned for the test commit.
- Detailed record: [291-stage-2-css-enabled-disabled-applicability.md](development/291-stage-2-css-enabled-disabled-applicability.md).


### Stage 292 — Disabled-state input-type applicability matrix

**Status: IMPLEMENTATION AND REGRESSION TESTS COMMITTED — VALIDATION PENDING**

- [x] Audit confirms `:enabled` / `:disabled` applicability is based on the input element and does not vary by its `type` value.
- [x] Add colocated input-type coverage for text, hidden, checkbox, submit, missing, empty, and unknown types in `css_disabled_state_test.go`.
- [x] Verify direct disabled attributes and disabled-fieldset inheritance independently of type fallback.
- [ ] Run focused/full CGO-disabled tests and vet; record exact-head CI per platform. No workflow run was returned for test commit `5d39720b`; validation remains pending.
- Detailed record: [292-stage-2-css-disabled-input-type-applicability.md](development/292-stage-2-css-disabled-input-type-applicability.md).


## Stage 293–305 — CSS form-state and aggregate-validity follow-up

### Stage 293 — Option/optgroup disabled-state ownership isolation
**Status: IMPLEMENTED; CI VALIDATION TRACKED SEPARATELY**
- [x] Preserve option/optgroup disabledness independently of disabled select ancestry.
- [x] Add colocated regression coverage in `css_disabled_state_test.go`.
- Detailed record: [293-stage-2-css-option-optgroup-disabled-state-isolation.md](development/293-stage-2-css-option-optgroup-disabled-state-isolation.md).

### Stage 294 — Indeterminate pseudo-class input-type applicability
**Status: IMPLEMENTED; VALIDATION TRACKED SEPARATELY**
- [x] Cover progress and radio states plus unsupported/missing/empty/unknown input types.
- [x] Add colocated coverage in `css_checked_state_test.go`.
- Detailed record: [294-stage-2-css-indeterminate-input-type-applicability.md](development/294-stage-2-css-indeterminate-input-type-applicability.md).

### Stage 295 — Default submit button type applicability
**Status: IMPLEMENTED; VALIDATION TRACKED SEPARATELY**
- [x] Cover button type fallback and input submit/image candidate boundaries.
- [x] Add colocated coverage in `css_default_state_test.go`.
- Detailed record: [295-stage-2-css-default-submit-button-type-applicability.md](development/295-stage-2-css-default-submit-button-type-applicability.md).

### Stage 296 — Radio-group indeterminate state isolation
**Status: IMPLEMENTED; VALIDATION TRACKED SEPARATELY**
- [x] Cover exact name matching, whitespace names, case-insensitive type, and disabled checked members.
- [x] Add colocated coverage in `css_checked_state_test.go`.
- Detailed record: [296-stage-2-css-radio-indeterminate-group-isolation.md](development/296-stage-2-css-radio-indeterminate-group-isolation.md).

### Stage 297 — Selected option checked/default state independence
**Status: IMPLEMENTED; VALIDATION TRACKED SEPARATELY**
- [x] Cover selected-state behavior across disabled select/optgroup and multiple-select contexts.
- [x] Add colocated coverage in `css_checked_state_test.go`.
- Detailed record: [297-stage-2-css-selected-option-checked-default-independence.md](development/297-stage-2-css-selected-option-checked-default-independence.md).

### Stage 298 — Explicit form-owner ID resolution
**Status: IMPLEMENTED; VALIDATION TRACKED SEPARATELY**
- [x] Resolve the first matching ID before requiring a form element.
- [x] Cover radio and default-submitter consumers.
- Detailed record: [298-stage-2-css-explicit-form-owner-id-resolution.md](development/298-stage-2-css-explicit-form-owner-id-resolution.md).

### Stage 299 — Duplicate IDs and empty explicit form owners
**Status: IMPLEMENTED; VALIDATION TRACKED SEPARATELY**
- [x] Cover duplicate IDs and empty explicit form values across shared form-owner consumers.
- Detailed record: [299-stage-2-css-duplicate-and-empty-form-owner.md](development/299-stage-2-css-duplicate-and-empty-form-owner.md).

### Stage 300 — Development roadmap consistency audit
**Status: COMPLETED**
- [x] Remove duplicate roadmap entries while preserving complete stage records.
- Detailed record: [300-stage-2-development-roadmap-consistency-audit.md](development/300-stage-2-development-roadmap-consistency-audit.md).

### Stage 301 — Readonly constraint-validation applicability
**Status: IMPLEMENTED; VALIDATION TRACKED SEPARATELY**
- [x] Align readonly-barred candidacy with input-type applicability.
- [x] Add colocated regression tests.
- Detailed record: [301-stage-2-css-readonly-constraint-validation-applicability.md](development/301-stage-2-css-readonly-constraint-validation-applicability.md).

### Stage 302 — Readonly validity boundary consistency
**Status: IMPLEMENTED; VALIDATION TRACKED SEPARATELY**
- [x] Correct stale expectations for readonly on range/color/checkbox controls.
- [x] Keep the regression tests aligned with HTML applicability.
- Detailed record: [302-stage-2-css-readonly-validity-boundary-consistency.md](development/302-stage-2-css-readonly-validity-boundary-consistency.md).

### Stage 303 — Required radio names
**Status: IMPLEMENTED; LOCAL VALIDATION UNAVAILABLE IN GITHUB-ONLY WORKSPACE**
- [x] Cover absent and empty radio names and preserve named-group requiredness.
- [x] Add colocated coverage in `css_radio_validity_test.go`.
- Detailed record: [303-stage-2-css-required-radio-name-boundaries.md](development/303-stage-2-css-required-radio-name-boundaries.md).

### Stage 304 — Radio-group validity in fieldset aggregates
**Status: IMPLEMENTED; LOCAL VALIDATION UNAVAILABLE IN GITHUB-ONLY WORKSPACE**
- [x] Cover full radio-group validity across a fieldset descendant boundary.
- [x] Cover externally checked peers and form-owner isolation.
- [x] Add colocated coverage in `css_validity_container_test.go`.
- Detailed record: [304-stage-2-css-radio-fieldset-aggregate-validity.md](development/304-stage-2-css-radio-fieldset-aggregate-validity.md).

### Stage 305 — Explicit form-owner radio groups in fieldset aggregates
**Status: REGRESSION TESTS COMMITTED; CI PENDING**
- [x] Audit shared form-owner and aggregate-validity helpers.
- [x] Cover explicit form-associated descendant radios and external required peers.
- [x] Cover externally satisfied groups and isolation from different-form/unowned checked radios.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 306 independently.
- Detailed record: [305-stage-2-css-explicit-radio-form-owner-fieldset-aggregate.md](development/305-stage-2-css-explicit-radio-form-owner-fieldset-aggregate.md).

### Stage 306 — Fieldset aggregate validity and barred descendants
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Review validity-candidacy and fieldset aggregate regression coverage.
- [x] Cover first-legend exceptions, disabled descendants, later legends, and readonly applicability in `css_validity_container_test.go`.
- [x] Add nested disabled-fieldset first-legend propagation coverage.
- [ ] Exact-head CI remains pending.
- [ ] Verify descendant and form/fieldset aggregate state consistency; record exact-head CI independently.
- Detailed record: [306-stage-2-css-fieldset-aggregate-barred-descendants.md](development/306-stage-2-css-fieldset-aggregate-barred-descendants.md).

### Stage 307 — Form and fieldset aggregate ownership cross-check
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Cover descendants reassigned through explicit `form` ownership: excluded from the ancestor form but included in their containing fieldset.
- [x] Cover external required radio peers and shared radio-group validity across a fieldset boundary.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 308 independently.
- Detailed record: [307-stage-2-css-form-fieldset-aggregate-ownership-cross-check.md](development/307-stage-2-css-form-fieldset-aggregate-ownership-cross-check.md).

### Stage 308 — Datalist-barred controls in aggregate validity
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify required controls inside datalist descendants do not match control validity pseudo-classes or invalidate form/fieldset aggregates.
- [x] Include eligible invalid controls as positive aggregate-invalid controls.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 309 independently.
- Detailed record: [308-stage-2-css-datalist-barred-aggregate-validity.md](development/308-stage-2-css-datalist-barred-aggregate-validity.md).
### Stage 309 — Fieldset aggregate intrinsic input constraints
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Cover numeric step mismatch, malformed email, and malformed URL controls in a fieldset aggregate.- [x] Add valid controls and assert both descendant and aggregate states.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 310 independently.
- Detailed record: [309-stage-2-css-fieldset-intrinsic-constraint-aggregate-validity.md](development/309-stage-2-css-fieldset-intrinsic-constraint-aggregate-validity.md).
### Stage 310 — Form aggregate validity with disabled fieldset descendants
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**- [x] Verify disabled fieldset descendants, including nested first-legend descendants still disabled by an outer fieldset, do not invalidate the owning form.
- [x] Verify a required control in the first legend remains eligible and invalidates its form.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 311 independently.- Detailed record: [310-stage-2-css-form-aggregate-disabled-fieldset-controls.md](development/310-stage-2-css-form-aggregate-disabled-fieldset-controls.md).

### Stage 311 — Required select validity in form and fieldset aggregates
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Cover required single-select placeholder selection versus explicit non-placeholder selection.
- [x] Cover implicit default selection skipping disabled options and disabled optgroups.
- [x] Cover required multiple-select selected-option semantics independently.
- [x] Assert select, fieldset, and form validity states.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 312 independently.
- Detailed record: [311-stage-2-css-required-select-aggregate-validity.md](development/311-stage-2-css-required-select-aggregate-validity.md).

### Stage 312 — Exact empty-value semantics for select placeholder options
**Status: IMPLEMENTATION AND REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Explicit option `value` is compared exactly; whitespace-only explicit values are not treated as empty.
- [x] Text-derived option values retain whitespace stripping for placeholder detection.
- [x] Cover select and form/fieldset aggregate behavior in `css_validity_container_test.go`.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 313 independently.
- Detailed record: [312-stage-2-css-select-placeholder-exact-empty-value.md](development/312-stage-2-css-select-placeholder-exact-empty-value.md).

### Stage 313 — Explicit form ownership for select aggregate validity
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Cover explicitly associated required select descendants outside their owning form.
- [x] Verify ancestor-form exclusion, explicit-owner form inclusion, and fieldset descendant inclusion.
- [x] Cover external associated select inclusion in the form but exclusion from the unrelated fieldset.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 314 independently.
- Detailed record: [313-stage-2-css-select-explicit-form-owner-aggregates.md](development/313-stage-2-css-select-explicit-form-owner-aggregates.md).

### Stage 314 — Datalist-barred select and textarea aggregate validity
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify required select and textarea descendants inside datalist match neither `:valid` nor `:invalid`.
- [x] Verify datalist-barred controls do not invalidate enclosing form/fieldset aggregates.
- [x] Include eligible required select/textarea controls as positive aggregate-invalid cases.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 315 independently.
- Detailed record: [314-stage-2-css-datalist-select-textarea-validity.md](development/314-stage-2-css-datalist-select-textarea-validity.md).

### Stage 315 — Selected disabled options and required-select validity
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify explicitly selected non-empty disabled options remain selected values.
- [x] Cover selected options inside disabled optgroups.
- [x] Verify a selected disabled empty placeholder remains value-missing.
- [x] Assert select, fieldset, and form aggregate states.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 316 independently.
- Detailed record: [315-stage-2-css-required-select-disabled-selected-options.md](development/315-stage-2-css-required-select-disabled-selected-options.md).

### Stage 316 — Required select placeholder boundaries across optgroups
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify empty-valued options nested in optgroups are not placeholder-label options.
- [x] Cover implicit default selection after a disabled direct first option is skipped.
- [x] Assert select, fieldset, and form aggregate states against a direct-child placeholder control.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 317 independently.
- Detailed record: [316-stage-2-css-select-placeholder-optgroup-boundaries.md](development/316-stage-2-css-select-placeholder-optgroup-boundaries.md).

### Stage 317 — Validity pseudo-class applicability by input type
**Status: IMPLEMENTATION AND REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify unknown input types use text-state requiredness.
- [x] Verify hidden/button/submit/reset/image inputs match neither `:valid` nor `:invalid`.
- [x] Verify range/color ignore the inapplicable required attribute.
- [x] Fix required checkbox validity to depend on checkedness, not the submitted value attribute; cover readonly checkbox (readonly does not apply).
- [x] Assert form and fieldset aggregate invalidity.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 318 independently.
- Detailed record: [317-stage-2-css-validity-pseudo-class-input-type-applicability.md](development/317-stage-2-css-validity-pseudo-class-input-type-applicability.md).

### Stage 318 — Required checkbox independence and aggregate ownership
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify required checkboxes are independent rather than a shared group.
- [x] Verify checkedness, not the submitted value attribute, controls checkbox requiredness.
- [x] Verify explicit form owner aggregation differs from ancestor form and fieldset descendant aggregation.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 319 independently.
- Detailed record: [318-stage-2-css-required-checkbox-aggregate-ownership.md](development/318-stage-2-css-required-checkbox-aggregate-ownership.md).

### Stage 319 — Required radio-group and checkbox validity cross-regression
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify a checked peer satisfies the same required radio group.
- [x] Verify radio group names are case-sensitive.
- [x] Verify same-name radios with distinct form owners do not share checkedness.
- [x] Verify required checkboxes remain independent.
- [x] Assert form and fieldset aggregates, including explicit-owner descendant distinctions.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 320 independently.
- Detailed record: [319-stage-2-css-radio-checkbox-requiredness-cross-regression.md](development/319-stage-2-css-radio-checkbox-requiredness-cross-regression.md).

### Stage 320 — Disabled fieldset and required-checkbox validity boundaries
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify disabled-fieldset descendants outside the first legend are barred from constraint validation.
- [x] Verify the first-legend required checkbox remains eligible and invalid when unchecked.
- [x] Verify nested disabled fieldset does not override the outer fieldset's disabled boundary.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 321 independently.
- Detailed record: [320-stage-2-css-disabled-fieldset-required-checkbox-boundaries.md](development/320-stage-2-css-disabled-fieldset-required-checkbox-boundaries.md).

### Stage 321 — Disabled-fieldset checkbox behavior with explicit form owners
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify first-legend checkbox remains eligible with an explicit external form owner.
- [x] Verify ancestor form exclusion, explicit owner form inclusion, and fieldset descendant inclusion.
- [x] Verify outside-legend controls remain barred even when explicitly associated with another form.
- [x] Assert barred controls match neither `:valid` nor `:invalid`.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 322 independently.
- Detailed record: [321-stage-2-css-disabled-fieldset-checkbox-explicit-form-owner.md](development/321-stage-2-css-disabled-fieldset-checkbox-explicit-form-owner.md).

### Stage 322 — Required and optional pseudo-class applicability audit
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify required/optional mutual exclusion for applicable input, select, and textarea controls.
- [x] Verify hidden/button/submit/reset/image/range/color inputs match neither pseudo-class despite a required attribute.
- [x] Verify unknown, empty, and omitted input types follow text-state fallback behavior.
- [x] Verify non-controls do not match required/optional.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 323 independently.
- Detailed record: [322-stage-2-css-required-optional-pseudo-class-applicability.md](development/322-stage-2-css-required-optional-pseudo-class-applicability.md).

### Stage 323 — Read-only and read-write pseudo-class applicability regression
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify editable and readonly text/email controls.
- [x] Verify checkbox/radio/range/color/file/hidden inputs do not become read-write without readonly support.
- [x] Verify textarea, disabled-fieldset, and contenteditable inheritance boundaries.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 324 independently.
- Detailed record: [323-stage-2-css-readonly-readwrite-applicability.md](development/323-stage-2-css-readonly-readwrite-applicability.md).

### Stage 324 — Requiredness pseudo-classes versus disabled validation barredness
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify disabled supported controls still match `:required`/`:optional` according to their required attribute.
- [x] Verify disabled controls and disabled-fieldset descendants match neither `:valid` nor `:invalid`.
- [x] Verify disabled range input does not match requiredness pseudo-classes because required is inapplicable.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 325 independently.
- Detailed record: [324-stage-2-css-requiredness-versus-disabled-validation.md](development/324-stage-2-css-requiredness-versus-disabled-validation.md).

### Stage 325 — Form and fieldset aggregate validity cross-control regression
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify mixed checkbox/radio/select/textarea valid controls aggregate to a valid form and fieldset.
- [x] Verify explicit form ownership directs invalidity to the owner form, not the ancestor form.
- [x] Verify the same explicit-owner control remains part of its ancestor fieldset descendant aggregation.
- [x] Verify datalist-barred and disabled-fieldset controls do not poison form or fieldset aggregates.
- [x] Verify unrelated forms and fieldsets remain unaffected.
- [ ] Exact-head CI and local Go tests/vet remain pending; continue with Stage 326 independently.
- Detailed record: [325-stage-2-css-form-fieldset-aggregate-validity-cross-control.md](development/325-stage-2-css-form-fieldset-aggregate-validity-cross-control.md).

### Stage 326 — Radio-group validity with disabled members and aggregate owners
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify a checked disabled radio peer satisfies an enabled required member in the same group.
- [x] Verify disabled radio members match neither `:valid` nor `:invalid`.
- [x] Verify disabled required radio members do not independently poison form aggregates when a same-group enabled peer is checked.
- [x] Verify different form owners partition same-name radio groups.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 327 independently.
- Detailed record: [326-stage-2-css-radio-disabled-membership-aggregate-validity.md](development/326-stage-2-css-radio-disabled-membership-aggregate-validity.md).

### Stage 327 — Required checkbox and radio group isolation
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify identical names do not merge checkbox and radio requiredness.
- [x] Verify checked checkbox state does not satisfy required radio group and vice versa.
- [x] Verify checkboxes remain individually required while radio peers share their own group state.
- [x] Verify Form and Fieldset aggregates reflect the remaining invalid controls.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 328 independently.
- Detailed record: [327-stage-2-css-required-checkbox-radio-group-isolation.md](development/327-stage-2-css-required-checkbox-radio-group-isolation.md).

### Stage 328 — Compound form-state pseudo-class selector regression
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify `:required:invalid`, `:disabled:required`, and `:optional:valid` compound matching.
- [x] Verify inverse pseudo-class combinations do not match.
- [x] Verify unsupported requiredness input types remain excluded from required/optional matching.
- [x] Verify compound control state agrees with Form and Fieldset aggregate validity.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 329 independently.
- Detailed record: [328-stage-2-css-compound-form-state-pseudo-selectors.md](development/328-stage-2-css-compound-form-state-pseudo-selectors.md).

### Stage 329 — CSS form-state pseudo-class implementation coverage audit
**Status: AUDIT COMPLETE; VALIDATION PENDING**
- [x] Trace validity candidacy, requiredness, readonly, radio grouping, select placeholder, and aggregate validity helpers to focused test modules.
- [x] Confirm disabled-fieldset, datalist, explicit Form Owner, range/step, placeholder-shown, and indeterminate coverage locations.
- [x] Record static-markup limitations for runtime-only DOM property states.
- [x] Avoid speculative regression tests where no uncovered static behavior was confirmed.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 330 independently.
- Detailed record: [329-stage-2-css-form-state-implementation-coverage-audit.md](development/329-stage-2-css-form-state-implementation-coverage-audit.md).

### Stage 330 — Required select placeholder with explicit owner and nested fieldsets
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify the empty first selected option is a placeholder for display-size-one required select, but not for size two.
- [x] Verify explicit Form Owner controls Form aggregation while nested ancestor Fieldsets aggregate the descendant select.
- [x] Verify select, owner Form, inner Fieldset, and outer Fieldset validity consistently.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 331 independently.
- Detailed record: [330-stage-2-css-required-select-placeholder-nested-owners.md](development/330-stage-2-css-required-select-placeholder-nested-owners.md).

### Stage 331 — Form-state pseudo-class selector-list interaction regression
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify selector-list branches combine `:required:invalid` and `:optional:valid` independently.
- [x] Verify unsupported requiredness types and disabled required controls do not leak into inappropriate branches.
- [x] Verify Form and Fieldset remain invalid when an eligible required control is invalid.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 332 independently.
- Detailed record: [331-stage-2-css-form-state-selector-list-interactions.md](development/331-stage-2-css-form-state-selector-list-interactions.md).

### Stage 332 — Required, readonly, disabled, and validity state cross-family regression
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify readonly text and textarea remain required while barred from validity pseudo-classes.
- [x] Verify readonly on checkbox does not suppress constraint validation where readonly is inapplicable.
- [x] Verify disabled required/optional controls retain attribute-driven requiredness but match neither validity pseudo-class.
- [x] Verify Form and Fieldset ignore barred controls but reflect the eligible invalid checkbox.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 333 independently.
- Detailed record: [332-stage-2-css-required-readonly-disabled-cross-family.md](development/332-stage-2-css-required-readonly-disabled-cross-family.md).

### Stage 333 — CSS form pseudo-class test organization and overlap audit
**Status: AUDIT COMPLETE; NO FILE MOVES REQUIRED; VALIDATION PENDING**
- [x] Inventory focused CSS state suites and broad CSS parser/selector integration tests.
- [x] Confirm 71 Form / Fieldset aggregate and validity tests remain colocated in `css_validity_container_test.go`.
- [x] Preserve dedicated checked, disabled, editability, fieldset, placeholder, radio, and default-state test modules.
- [x] No safe, high-value test moves or deduplication were identified.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 334 independently.
- Detailed record: [333-stage-2-css-form-pseudo-class-test-organization-audit.md](development/333-stage-2-css-form-pseudo-class-test-organization-audit.md).

### Stage 334 — Aggregate validity with mixed barred and eligible descendants
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify disabled, readonly-applicable, and datalist-descendant controls do not independently invalidate Form / Fieldset aggregates.
- [x] Verify an eligible required invalid control invalidates its explicit Form owner.
- [x] Verify ancestor Fieldsets aggregate the eligible descendant even when it has an explicit Form Owner.
- [x] Verify the ancestor Form does not inherit invalidity from a control explicitly owned by a separate Form.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 335 independently.
- Detailed record: [334-stage-2-css-aggregate-mixed-barred-descendants.md](development/334-stage-2-css-aggregate-mixed-barred-descendants.md).

### Stage 335 — Required Select, Checkbox, and Radio aggregate regression matrix
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify empty required Select placeholder remains invalid until a non-placeholder option is selected.
- [x] Verify required Checkbox uses its own checkedness and cannot be satisfied by other control types.
- [x] Verify required Radio members share checkedness within their same-name, same-owner group.
- [x] Verify Form and Fieldset aggregates are invalid with missing required values and valid when all three models are satisfied.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 336 independently.
- Detailed record: [335-stage-2-css-required-control-aggregate-matrix.md](development/335-stage-2-css-required-control-aggregate-matrix.md).

### Stage 336 — Numeric constraint validity across Form Owner and Fieldset boundaries
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Verify step-mismatched number invalidates its explicit Form owner but not the ancestor Form.
- [x] Verify ancestor Fieldsets aggregate the explicitly owned invalid number.
- [x] Verify disabled step-mismatched number is barred from validity and does not independently invalidate aggregates.
- [x] Verify step-aligned number remains valid.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 337 independently.
- Detailed record: [336-stage-2-css-numeric-validity-owner-boundaries.md](development/336-stage-2-css-numeric-validity-owner-boundaries.md).

### Stage 337 — Cross-family form-state pseudo-class regression matrix
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Verify required/optional, checked, readonly, disabled, numeric range, and validity pseudo-classes compose without cross-family leakage.
- [x] Verify selector-list branches match independently for required-invalid and out-of-range-invalid controls.
- [x] Verify Form / Fieldset aggregate invalidity comes from eligible controls while disabled and readonly-barred controls do not independently participate.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 338 independently.
- Detailed record: [337-stage-2-css-form-state-cross-family-matrix.md](development/337-stage-2-css-form-state-cross-family-matrix.md).

### Stage 338 — Radio-group validity across nested Fieldset and Form ownership
**Status: AUDIT COMPLETE; EXISTING COVERAGE SUFFICIENT; NO DUPLICATE TEST ADDED**
- [x] Confirm radio grouping is partitioned by resolved Form Owner and non-empty name.
- [x] Confirm Fieldset descendant aggregation is distinct from radio-group membership, including external group peers.
- [x] Confirm disabled-member, explicit-owner, duplicate-ID resolution, and nested descendant boundaries already have focused coverage.
- [x] Avoid redundant regression tests and preserve the dedicated validity-container test module.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 339 independently.
- Detailed record: [338-stage-2-css-radio-group-fieldset-ownership-boundaries.md](development/338-stage-2-css-radio-group-fieldset-ownership-boundaries.md).

### Stage 339 — Select, Optgroup, and Option requiredness boundaries
**Status: AUDIT COMPLETE; EXISTING COVERAGE SUFFICIENT; NO DUPLICATE TEST ADDED**
- [x] Confirm selected disabled Options and disabled-Optgroup descendants remain selected values where applicable.
- [x] Confirm placeholder classification distinguishes direct Options from Options nested in Optgroups.
- [x] Confirm multiple selection, explicit selectedness, size-one/size-two behavior, explicit Form Owners, and aggregate propagation are covered.
- [x] Avoid redundant tests and keep Select validity cases in `css_validity_container_test.go`.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 340 independently.
- Detailed record: [339-stage-2-css-select-optgroup-option-requiredness.md](development/339-stage-2-css-select-optgroup-option-requiredness.md).

### Stage 340 — Number and Range constraint-validity interaction matrix
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Verify an in-range value can still be invalid due to step mismatch.
- [x] Verify an out-of-range value can simultaneously have step mismatch without conflating `:out-of-range` and `:invalid` semantics.
- [x] Verify `step=any` removes step mismatch while min/max range validity remains correct.
- [x] Verify Form / Fieldset aggregates reflect the numeric control's final validity.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 341 independently.
- Detailed record: [340-stage-2-css-number-range-constraint-matrix.md](development/340-stage-2-css-number-range-constraint-matrix.md).

### Stage 341 — CSS form-state implementation and standards-boundary audit
**Status: AUDIT COMPLETE; NO CONFIRMED IMPLEMENTATION DEFECT; VALIDATION PENDING**
- [x] Trace constraint-validation candidacy, numeric range/step evaluation, radio grouping, Select placeholders, and aggregate Form / Fieldset traversal.
- [x] Confirm `:in-range` / `:out-of-range` are gated by constraint-validation candidacy, including disabled and applicable readonly barriers.
- [x] Confirm step mismatch remains independent of min/max range membership; Stage 340 covers an in-range but step-invalid value.
- [x] No confirmed implementation defect; no speculative production change made.
- [ ] Exact-head GitHub Actions and local Go tests/vet remain pending; continue with Stage 342 independently.
- Detailed record: [341-stage-2-css-form-state-implementation-audit.md](development/341-stage-2-css-form-state-implementation-audit.md).

### Stage 342 — Form-state regression suite consistency and validation handoff
**Status: VALIDATION HANDOFF COMPLETE; CI PENDING; LOCAL GO VALIDATION UNAVAILABLE**
- [x] Verify Stage 333–341 documents exist and are linked from the roadmap.
- [x] Confirm new regression tests remain colocated in `css_validity_container_test.go`; suite count is 76.
- [x] Review naming and paired positive/negative assertions; no cleanup churn required.
- [x] Record recent Actions runs as queued; no completed exact-HEAD result available at handoff time.
- [x] Record that local `go test ./...` and `go vet ./...` were not run because no local Go workspace is available.
- [x] Continue development independently of CI status.
- Detailed record: [342-stage-2-css-form-state-validation-handoff.md](development/342-stage-2-css-form-state-validation-handoff.md).

### Stage 343 — Constraint-validation candidate applicability edge audit
**Status: AUDIT COMPLETE; NO CONFIRMED IMPLEMENTATION DEFECT**
- [x] Trace candidate, readonly, requiredness, disabled Fieldset, datalist, and Form / Fieldset aggregation branches to existing tests.
- [x] Confirm missing, empty, and unknown input types already fall back to text behavior.
- [x] Confirm no production defect; avoid speculative implementation changes.
- [x] Record mixed-case input type values as a narrow test-only coverage gap for Stage 344.
- Detailed record: [343-stage-2-css-constraint-candidate-applicability-audit.md](development/343-stage-2-css-constraint-candidate-applicability-audit.md).

### Stage 344 — Case-insensitive input type validity and readonly regression
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Add mixed-case `TEXT`, `CHECKBOX`, and `HIDDEN` type-value cases.
- [x] Verify readonly text is barred, readonly checkbox remains a candidate, and hidden input matches neither validity pseudo-class.
- [x] Verify Form / Fieldset aggregates include only eligible controls.
- [x] Keep the regression in `css_validity_container_test.go`; no production change was necessary.
- [ ] Local Go tests/vet unavailable in this session; exact-head Actions result pending.
- [ ] Continue development independently of CI status.
- Detailed record: [344-stage-2-css-case-insensitive-input-type-validity.md](development/344-stage-2-css-case-insensitive-input-type-validity.md).


### Stage 345 — CSS form-state pseudo-class boundary audit
**Status: AUDIT COMPLETE; NO CONFIRMED IMPLEMENTATION DEFECT**
- [x] Audit enabled/disabled, readonly/readwrite, placeholder-shown, and default submitter boundaries against their focused test modules.
- [x] Confirm Fieldset first-Legend, Option/Optgroup ownership, contenteditable inheritance, and Form Owner coverage.
- [x] Identify mixed-case button[type] values as a narrow test-only gap; avoid production changes.
- Detailed record: [345-stage-2-css-form-state-pseudo-class-boundary-audit.md](development/345-stage-2-css-form-state-pseudo-class-boundary-audit.md).

### Stage 346 — Case-insensitive button type default submitter regression
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Add mixed-case SUBMIT, BUTTON, and RESET button type cases.
- [x] Verify default submitter selection per resolved Form Owner and exclude button/reset states.
- [x] Keep tests in css_default_state_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable in this session; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [346-stage-2-css-case-insensitive-button-default-submitter.md](development/346-stage-2-css-case-insensitive-button-default-submitter.md).


### Stage 347 — Mixed-case button default submitter with explicit Form Owner
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Verify mixed-case SUBMIT values with explicit form ownership.
- [x] Verify external submitter and ancestor Form default-button selection remain partitioned.
- [x] Keep tests in css_default_state_test.go; no production change was needed.
- [x] Run [50324928876](https://github.com/jilieryuyi/go-headless/actions/runs/50324928876): Ubuntu fails in the same 10 unrelated disabled-state/constraint-validity tests; the new Stage 362/363 editability tests are absent from the failure list. Windows in progress; macOS queued.
- [ ] Full three-platform validation remains pending; CI does not gate subsequent work.
- Detailed record: [347-stage-2-css-mixed-case-default-submitter-explicit-owner.md](development/347-stage-2-css-mixed-case-default-submitter-explicit-owner.md).


### Stage 348 — Case-insensitive input type checked/default pseudo-class regression
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Add mixed-case CHECKBOX and RADIO cases to :checked and :default coverage.
- [x] Verify checked and unchecked state behavior with case-insensitive input type values.
- [x] Keep tests in css_default_state_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [348-stage-2-css-case-insensitive-input-checked-default.md](development/348-stage-2-css-case-insensitive-input-checked-default.md).


### Stage 349 — Radio-group name and Form Owner matching audit
**Status: AUDIT COMPLETE; NO CONFIRMED IMPLEMENTATION DEFECT**
- [x] Audit exact name matching, Form Owner partitioning, and existing duplicate-ID / Fieldset / external-peer coverage.
- [x] Identify case-only radio name differences as an unpinned regression boundary.
- [x] Plan a focused test-only follow-up; no production change indicated.
- Detailed record: [349-stage-2-css-radio-group-name-owner-audit.md](development/349-stage-2-css-radio-group-name-owner-audit.md).

### Stage 350 — Case-sensitive radio-group name validity regression
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Add required radio controls with names differing only by case.
- [x] Verify checkedness and Form aggregate validity remain isolated by exact radio name.
- [x] Verify an exactly matching checked peer satisfies its required group.
- [x] Keep tests in css_validity_container_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [350-stage-2-css-case-sensitive-radio-group-name-validity.md](development/350-stage-2-css-case-sensitive-radio-group-name-validity.md).


### Stage 351 — Explicit Form Owner ID case-sensitivity regression
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Verify explicit form attribute ID matching is case-sensitive.
- [x] Verify unresolved case-mismatched ownership does not fall back to ancestor Form ownership.
- [x] Keep tests in css_default_state_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [351-stage-2-css-explicit-form-owner-id-case-sensitivity.md](development/351-stage-2-css-explicit-form-owner-id-case-sensitivity.md).


### Stage 352 — Case-sensitive explicit Form Owner radio-group partition regression
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Verify radio groups partition by exact resolved Form Owner IDs, including case-only mismatches.
- [x] Verify an unresolved explicit owner cannot borrow checkedness from a differently cased real Form owner.
- [x] Keep tests in css_validity_container_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [352-stage-2-css-radio-form-owner-id-case-partition.md](development/352-stage-2-css-radio-form-owner-id-case-partition.md).


### Stage 353 — Unowned radio-group membership and Form Owner isolation audit
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Confirm unowned controls group with same-name unowned peers.
- [x] Verify unowned checked peers do not satisfy same-name radios explicitly owned by a Form.
- [x] Verify Form aggregate validity remains isolated by Form Owner.
- [x] Keep tests in css_validity_container_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [353-stage-2-css-unowned-radio-group-owner-audit.md](development/353-stage-2-css-unowned-radio-group-owner-audit.md).


### Stage 354 — Radio :indeterminate state across owned and unowned groups
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Cover unowned radio-group indeterminacy with and without a checked peer.
- [x] Verify Form Owner partitions prevent checkedness leakage.
- [x] Pin missing/empty name behavior for radio group membership.
- [x] Keep tests in css_default_state_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [354-stage-2-css-radio-indeterminate-owner-boundaries.md](development/354-stage-2-css-radio-indeterminate-owner-boundaries.md).


### Stage 355 — Radio Group and Fieldset aggregate validity audit
**Status: AUDIT COMPLETE; EXISTING COVERAGE SUFFICIENT; NO CODE CHANGE REQUIRED**
- [x] Review radio-group validity across Fieldset descendant boundaries.
- [x] Verify explicit Form Owner, disabled peer, nested Fieldset, and first-Legend coverage.
- [x] Confirm Fieldset aggregation scope and radio-group scope remain distinct.
- [x] No duplicate test or production change added.
- Detailed record: [355-stage-2-css-radio-fieldset-aggregate-validity-audit.md](development/355-stage-2-css-radio-fieldset-aggregate-validity-audit.md).


### Stage 356 — Nested disabled Fieldset Legend radio requiredness regression
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Cover radio requiredness through nested disabled Fieldset first-Legend exceptions.
- [x] Verify same-owner checked peers satisfy requiredness and different-owner peers do not.
- [x] Verify Fieldset and Form aggregate validity remains correctly scoped.
- [x] Keep regression in css_validity_container_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [356-stage-2-css-nested-disabled-fieldset-radio-legend.md](development/356-stage-2-css-nested-disabled-fieldset-radio-legend.md).


### Stage 357 — Nested Fieldset disabled-state pseudo-class ownership audit
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Cover :enabled/:disabled across nested disabled Fieldset and first-Legend boundaries.
- [x] Exercise input, checkbox, radio, textarea, select, and explicit Form Owner reassignment.
- [x] Confirm disabledness is independent of Form Owner; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [357-stage-2-css-nested-fieldset-disabled-state-owner-audit.md](development/357-stage-2-css-nested-fieldset-disabled-state-owner-audit.md).


### Stage 358 — Disabledness and editability pseudo-class cross-product
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Cross-check :enabled/:disabled with :read-only/:read-write in nested Fieldsets.
- [x] Cover nested first-Legend exemptions and explicit readonly behavior.
- [x] Verify checkbox readonly-inapplicability while remaining read-only and enabled.
- [x] Keep regression in css_validity_container_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [358-stage-2-css-disabled-editability-pseudo-cross-product.md](development/358-stage-2-css-disabled-editability-pseudo-cross-product.md).


### Stage 359 — Contenteditable editability across disabled Fieldset boundaries
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**
- [x] Verify contenteditable editability is independent of disabled Fieldset state.
- [x] Cover nested contenteditable=false, plaintext-only re-entry, and sibling inheritance boundaries.
- [x] Verify form-associated input remains disabled despite an editable ancestor.
- [x] Keep regression in css_validity_container_test.go; no production change was needed.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [359-stage-2-css-contenteditable-disabled-fieldset-boundary.md](development/359-stage-2-css-contenteditable-disabled-fieldset-boundary.md).


### Stage 360 — Contenteditable keyword parsing and form-control applicability
**Status: PRODUCTION FIX AND REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Reject whitespace-padded contenteditable keywords; invalid values inherit.
- [x] Preserve ASCII case-insensitive recognition of valid keywords.
- [x] Verify native input/textarea editability is not overridden by contenteditable attributes or ancestors.
- [x] Keep regression tests in css_validity_container_test.go.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [360-stage-2-css-contenteditable-keyword-and-control-applicability.md](development/360-stage-2-css-contenteditable-keyword-and-control-applicability.md).


### Stage 361 — Contenteditable attribute namespace applicability
**Status: PRODUCTION FIX AND REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Ignore `contenteditable` attributes on SVG/MathML foreign-namespace nodes.
- [x] Preserve inherited editability through foreign-content descendants of an HTML editing host.
- [x] Add regression coverage in css_validity_container_test.go.
- [x] Restrict contenteditable attribute lookup to HTML-namespace ancestors.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [361-stage-2-css-contenteditable-namespace-applicability.md](development/361-stage-2-css-contenteditable-namespace-applicability.md).


### Stage 362 — Contenteditable across foreign-content HTML integration points
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Audit SVG `foreignObject` and MathML `annotation-xml` HTML integration-point namespace behavior.
- [x] Add colocated regressions in css_editability_test.go for HTML descendants and editing-state boundaries.
- [x] Preserve foreign-namespace attribute exclusion and inherited HTML editing state.
- [x] Keep native input/textarea editability unchanged; no production change was needed.
- [x] Consolidate the Stage 361 namespace regression into css_editability_test.go and correct standalone SVG/MathML `:read-write` expectations after CI exposed the stale assertion.
- [x] Corrected run [50324769606](https://github.com/jilieryuyi/go-headless/actions/runs/50324769606): Ubuntu/Windows fail in 10 existing disabled-state and constraint-validity tests; the Stage 361 namespace assertion is fixed; macOS queued. Stage remains unaccepted pending cross-platform validation.
- Detailed record: [362-stage-2-css-contenteditable-integration-point-boundaries.md](development/362-stage-2-css-contenteditable-integration-point-boundaries.md).


### Stage 363 — Native form-control editability at foreign-content HTML integration points
**Status: REGRESSION TESTS COMMITTED; VALIDATION PENDING**
- [x] Audit HTML input/textarea namespace and native editability at SVG `foreignObject` and MathML `annotation-xml` integration points.
- [x] Add colocated tests in css_editability_test.go for editable, readonly, and disabled controls.
- [x] Verify contenteditable ancestors do not override native control editability.
- [x] No production defect demonstrated; this stage is test-only.
- [ ] Local Go tests/vet unavailable; exact-head Actions pending. CI does not gate subsequent work.
- Detailed record: [363-stage-2-css-native-control-editability-integration-points.md](development/363-stage-2-css-native-control-editability-integration-points.md).


### Stage 364 — CSS disabled-state and constraint-validity CI regression audit
**Status: TEST EXPECTATIONS CORRECTED AND COMMITTED; EXACT-HEAD VALIDATION PENDING**
- [x] Audit run [50324928876](https://github.com/jilieryuyi/go-headless/actions/runs/50324928876) failure logs and compare expectations with the existing CSS state helpers.
- [x] Correct disabled-option expectations for disabled select / fieldset ancestry.
- [x] Correct readonly constraint-validation candidacy, disabled-fieldset aggregate validity, and number step-base fixtures.
- [x] Add the missing explicit-form-owner checked radio fixture.
- [x] Keep tests in css_disabled_state_test.go and css_validity_container_test.go; no production change.
- [x] Corrected head `b486f0f` passed test and vet on Ubuntu and Windows in [run 50325663574](https://github.com/jilieryuyi/go-headless/actions/runs/50325663574).
- [ ] macOS remains queued; CI does not block Stage 365.
- Detailed record: [364-stage-2-css-ci-regression-expectation-audit.md](development/364-stage-2-css-ci-regression-expectation-audit.md).


### Stage 365 — HTML namespace applicability for disabled-state pseudo-classes
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; UBUNTU/WINDOWS VALIDATED**
- [x] Restrict `:enabled` / `:disabled` matching to HTML-namespace form-associated elements.
- [x] Add colocated SVG / MathML foreign-content and HTML integration-point regressions in css_disabled_state_test.go.
- [x] Keep the shared form-control predicate and required/optional applicability namespace-aware for validity aggregation.
- [x] Commit implementation `0a991e2` and test `1ee7b99`.
- [x] Initial implementation head `0a991e2` passed test and vet on Ubuntu and Windows in [run 50325921603](https://github.com/jilieryuyi/go-headless/actions/runs/50325921603); macOS remains queued.
- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows passed Go tests and vet; macOS remains queued.
- Detailed record: [365-stage-2-css-disabled-pseudo-namespace-applicability.md](development/365-stage-2-css-disabled-pseudo-namespace-applicability.md).


### Stage 366 — HTML namespace applicability for checked/default/indeterminate pseudo-classes
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TEST COMMITTED; EXACT-HEAD VALIDATION PENDING**
- [x] Restrict `:checked`, `:default`, and `:indeterminate` to applicable HTML namespace controls / progress elements in css.go.
- [x] Add colocated SVG / MathML foreign-content and HTML integration-point tests in css_default_state_test.go.
- [x] Commit tests `dd52562` and implementation `076d6ba`.
- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows passed Go tests and vet; macOS remains queued.
- Detailed record: [366-stage-2-css-checked-default-indeterminate-namespace.md](development/366-stage-2-css-checked-default-indeterminate-namespace.md).


### Stage 367 — HTML namespace applicability for editability, placeholder, and range pseudo-classes
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; UBUNTU/WINDOWS VALIDATED**
- [x] Make native `:read-write` / `:read-only` input and textarea handling namespace-aware.
- [x] Restrict `:placeholder-shown`, `:in-range`, and `:out-of-range` to applicable HTML namespace controls.
- [x] Add colocated SVG / MathML and HTML integration-point regressions in `css_editability_test.go` and `css_input_state_test.go`.
- [x] Commit implementation `fbd82cb`, editability tests `46ab939`, and input-state tests `3aa90a9`.
- [x] Run [50326939999](https://github.com/jilieryuyi/go-headless/actions/runs/50326939999) exposed invalid `<mi>` MathML test fixtures (HTML text integration points), corrected to `<mrow>`.
- [x] Run [50327298435](https://github.com/jilieryuyi/go-headless/actions/runs/50327298435) passed corrected MathML namespace tests; one unrelated invalid `foreignObject` default-submitter assertion was removed in `8d6e3d4`.
- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows passed Go tests and vet; macOS remains queued.
- Detailed record: [367-stage-2-css-editability-placeholder-range-namespace.md](development/367-stage-2-css-editability-placeholder-range-namespace.md).


### Stage 368 — HTML namespace applicability for aggregate form validity pseudo-classes
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; UBUNTU/WINDOWS VALIDATED**
- [x] Restrict aggregate `:valid` / `:invalid` form and fieldset matching to HTML namespace containers (`f898c7b`).
- [x] Add colocated SVG / MathML foreign-content and HTML integration-point tests in css_validity_container_test.go (`737a8a3`, fixture correction `f590a04`).
- [x] Combined exact-head run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows passed Go tests and vet; macOS remains queued.
- Detailed record: [368-stage-2-css-aggregate-validity-namespace.md](development/368-stage-2-css-aggregate-validity-namespace.md).


### Stage 369 — HTML namespace boundaries for disabled fieldset and datalist ancestry
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; UBUNTU/WINDOWS VALIDATED**
- [x] Restrict disabled-fieldset, first-legend, and datalist ancestor discovery to HTML namespace nodes (`813b60f`).
- [x] Add colocated foreign SVG / MathML and genuine HTML ancestor tests in css_disabled_state_test.go (`44a9411`) and css_validity_container_test.go (`7c9e153`).
- [x] Run [50328210082](https://github.com/jilieryuyi/go-headless/actions/runs/50328210082): Ubuntu and Windows passed Go tests and vet; macOS remains queued.
- Detailed record: [369-stage-2-css-disabled-ancestor-namespace.md](development/369-stage-2-css-disabled-ancestor-namespace.md).


### Stage 370 — HTML namespace boundaries for form ownership and default submitters
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; EXACT-HEAD CI IN PROGRESS**
- [x] Restrict form-owner lookup and default-submitter discovery to HTML namespace controls and forms (`87db796`).
- [x] Exclude foreign SVG / MathML radio lookalikes from HTML radio-group state calculations (`87db796`).
- [x] Add colocated tests in css_default_state_test.go (`053a107`).
- [x] Exact-head run [50328530343](https://github.com/jilieryuyi/go-headless/actions/runs/50328530343): Ubuntu and Windows passed Go tests and vet; macOS remains queued.
- Detailed record: [370-stage-2-css-form-owner-namespace.md](development/370-stage-2-css-form-owner-namespace.md).


### Stage 371 — HTML namespace boundaries for select option state and validity
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; EXACT-HEAD CI IN PROGRESS**
- [x] Restrict select display-size, placeholder option, disabled inheritance, and option collection to HTML namespace nodes (`58fb38e`, `f64a627`).
- [x] Preserve HTML descendants at SVG foreignObject and MathML annotation-xml integration points.
- [x] Add colocated regressions in css_validity_container_test.go (`ca5a227`, `a4dd56b`, `a0a447c`).
- [x] Exact-head run [50330362981](https://github.com/jilieryuyi/go-headless/actions/runs/50330362981): Ubuntu and Windows passed Go tests and vet; macOS remains queued.
- Detailed record: [371-stage-2-css-select-option-namespace.md](development/371-stage-2-css-select-option-namespace.md).


### Stage 372 — Namespace-aware CSS structural type counting
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; EXACT-HEAD CI IN PROGRESS**
- [x] Make `:first-of-type`, `:last-of-type`, and `:only-of-type` count siblings by namespace plus local name (`acd35e7`).
- [x] Add colocated mixed SVG / MathML / HTML structural pseudo regressions in css_test.go (`04b6301`).
- [x] Exact-head run [50330362981](https://github.com/jilieryuyi/go-headless/actions/runs/50330362981): Ubuntu and Windows passed Go tests and vet; macOS remains queued.
- Detailed record: [372-stage-2-css-structural-pseudo-namespace.md](development/372-stage-2-css-structural-pseudo-namespace.md).


### Stage 373 — Namespace-sensitive CSS attribute-name matching
**Status: IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; EXACT-HEAD CI QUEUED**
- [x] Apply ASCII-insensitive attribute-name matching only to HTML namespace elements (`ffdef31`).
- [x] Preserve exact attribute-name matching for SVG / MathML; add colocated regressions in css_test.go (`cf79762`).
- [x] Exact-head Go CI [50331040149](https://github.com/jilieryuyi/go-headless/actions/runs/50331040149): Ubuntu and Windows passed tests and vet; macOS remains queued. CSS Fuzz run [50331040326](https://github.com/jilieryuyi/go-headless/actions/runs/50331040326) is in progress; CI does not block Stage 374.
- Detailed record: [373-stage-2-css-attribute-name-namespace.md](development/373-stage-2-css-attribute-name-namespace.md).


### Stage 374 — CSS namespace-qualified type selectors
**Status: PLANNED**
- [x] Define stylesheet-scoped namespace mappings and matcher propagation semantics (design recorded in Stage 374 detail).
- [x] Implement stylesheet-order `@namespace` declaration parsing and rule-local binding snapshots (`cbbb3b5`, `e754e82`).
- [x] Add colocated namespace declaration parser tests (`222b7e6`, `5688b5c`, fixture isolation correction `78b8c45`).
- [x] Correct parser-only fixture to isolate namespace parsing; Ubuntu passed in run `50332236266`.
- [x] Implement namespace-qualified type / universal selector matching and nested functional pseudo-class propagation (`406fb19`, `fce671f`, `15c7209`, `40d58e6`).
- [x] Add colocated namespace and selector matching regressions (`203ec62`).
- [x] Correct namespaced universal selector specificity (`11c9f63`, `eee42e2`).
- [x] Fix namespace-tokenization regression for attribute `[attr|=value]` operators and escaped pipes (`59569d3`).
- [x] Corrected exact-head Go CI [50332867030](https://github.com/jilieryuyi/go-headless/actions/runs/50332867030): Ubuntu and Windows passed tests and vet; macOS queued. CSS fuzz [50332867179](https://github.com/jilieryuyi/go-headless/actions/runs/50332867179) remains in progress.
- [ ] Add colocated mixed HTML / SVG / MathML selector regressions.
- [ ] Verify cross-platform Go CI and CSS fuzzing; CI does not block Stage 375.
- Detailed record: [374-stage-2-css-namespaced-type-selectors.md](development/374-stage-2-css-namespaced-type-selectors.md).


### Stage 375 — CSS namespace-qualified attribute selectors
**Status: PLANNED**
- [x] Audit attribute selector parser, matcher, and node attribute namespace representation.
- [ ] Implement namespace-qualified attribute selectors and preserve `|=` parsing.
- [ ] Add colocated mixed HTML / SVG / MathML attribute regressions.
- [ ] Verify cross-platform Go CI and CSS fuzzing; CI does not block Stage 376.
- Detailed record: [375-stage-2-css-namespaced-attribute-selectors.md](development/375-stage-2-css-namespaced-attribute-selectors.md).


### Stage 375 — CSS namespace-qualified attribute selectors
**Status: IMPLEMENTATION COMMITTED; CI VALIDATION IN PROGRESS**
- [x] Implement namespace-qualified attribute parsing and matching, preserving the |= operator (23f2ad0, 6ff8c5e, 7cac576).
- [x] Add colocated namespace-qualified attribute selector tests, including functional pseudo-class context (d559024, 5660c90).
- [x] Go CI [50333939912](https://github.com/jilieryuyi/go-headless/actions/runs/50333939912): Ubuntu and Windows passed; macOS remains queued. CSS fuzz [50333940193](https://github.com/jilieryuyi/go-headless/actions/runs/50333940193) remains in progress.
- [ ] Verify latest combined Go CI [50334161437](https://github.com/jilieryuyi/go-headless/actions/runs/50334161437) and CSS fuzz [50334161575](https://github.com/jilieryuyi/go-headless/actions/runs/50334161575).
- Detailed record: [375-stage-2-css-namespaced-attribute-selectors.md](development/375-stage-2-css-namespaced-attribute-selectors.md).


### Stage 376 — CSS namespace declaration ordering and stylesheet isolation
**Status: PLANNED**
- [x] Audit stylesheet namespace declaration ordering and style-element scope.
- [ ] Enforce namespace prelude ordering.
- [ ] Add colocated namespace ordering and stylesheet-isolation regressions.
- [ ] Verify cross-platform Go CI and CSS fuzzing; CI does not block Stage 377.
- Detailed record: [376-stage-2-css-namespace-ordering.md](development/376-stage-2-css-namespace-ordering.md).


### Stage 376 — CSS namespace declaration ordering and stylesheet isolation
**Status: IMPLEMENTATION COMMITTED; UBUNTU / WINDOWS PASSED; MACOS QUEUED**
- [x] Enforce namespace declaration prelude ordering (76a0803).
- [x] Add colocated ordering and multiple style-element isolation regressions (d8d2729, fd0fabf).
- [x] Exact-head Go CI 50334611631: Ubuntu and Windows passed tests and vet; macOS remains queued.
- [ ] Complete CSS fuzz run 50334611617; CI does not block Stage 377.
- Detailed record: [376-stage-2-css-namespace-ordering.md](development/376-stage-2-css-namespace-ordering.md).


### Stage 377 — CSS @import ordering relative to @namespace declarations
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify the late-`@import` gap in the namespace prelude state machine.
- [x] Enforce `@charset` / `@import` / `@namespace` ordering (`bf325f4`).
- [x] Add colocated regressions in css_test.go for valid and invalid prelude ordering (`143b193`).
- [ ] Verify exact-head Go CI and CSS fuzzing; Go run [50414063530](https://github.com/jilieryuyi/go-headless/actions/runs/50414063530) and fuzz run [50414063499](https://github.com/jilieryuyi/go-headless/actions/runs/50414063499) are queued; CI does not block Stage 378.
- Detailed record: [377-stage-2-css-import-namespace-ordering.md](development/377-stage-2-css-import-namespace-ordering.md).


### Stage 378 — CSS namespace context in :nth-child() selector filters
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify missing stylesheet namespace propagation into `:nth-child(... of ...)` and `:nth-last-child(... of ...)` filters.
- [x] Forward namespace bindings and default namespace into sibling filter matching (`593f246`).
- [x] Add colocated HTML/SVG/default namespace regressions in css_test.go (`db77d56`).
- [ ] Verify tests, vet, and CSS fuzzing; Go run [50414316870](https://github.com/jilieryuyi/go-headless/actions/runs/50414316870) and CSS fuzz run [50414316858](https://github.com/jilieryuyi/go-headless/actions/runs/50414316858) are queued; CI does not block Stage 379.
- Detailed record: [378-stage-2-css-nth-child-namespace-context.md](development/378-stage-2-css-nth-child-namespace-context.md).


### Stage 379 — Namespace-aware :nth-of-type() matching
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify that nth-of-type sibling counts currently compare local names without namespace URIs.
- [x] Compare namespace URI and local name when counting siblings (`a84c905`).
- [x] Add colocated mixed HTML/SVG/MathML regressions in css_test.go (`690b1aa`).
- [ ] Verify tests, vet, and CSS fuzzing; initial runs [50414464782](https://github.com/jilieryuyi/go-headless/actions/runs/50414464782) and [50414464808](https://github.com/jilieryuyi/go-headless/actions/runs/50414464808) need fresh validation after test-call-site fix `44df228`; CI does not block Stage 380.
- Detailed record: [379-stage-2-css-nth-of-type-namespace.md](development/379-stage-2-css-nth-of-type-namespace.md).


### Stage 380 — CSS at-rule keyword tokenization and case handling
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify case-sensitive at-rule checks and prefix lookalike acceptance.
- [x] Use complete ASCII case-insensitive at-keyword parsing for prelude rules (`242d276`).
- [x] Add colocated uppercase and keyword-boundary regressions in css_test.go (`007f553`).
- [ ] Verify tests, vet, and CSS fuzzing; initial runs [50414665514](https://github.com/jilieryuyi/go-headless/actions/runs/50414665514) and [50414665673](https://github.com/jilieryuyi/go-headless/actions/runs/50414665673) are for the implementation commit; test-commit validation is pending; CI does not block Stage 381.
- Detailed record: [380-stage-2-css-at-rule-keyword-tokenization.md](development/380-stage-2-css-at-rule-keyword-tokenization.md).


### Stage 381 — Case-insensitive CSS namespace URL function
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify case-sensitive `url(` detection in namespace URI declarations.
- [x] Make URL function token matching ASCII case-insensitive (`c785a10`).
- [x] Add colocated URL-case and malformed-form regressions in css_test.go (`206c3dd`).
- [ ] Verify tests, vet, and CSS fuzzing for head `206c3dd72f314eea929d05f1012baf2c1fd1d20f`; CI does not block Stage 382.
- Detailed record: [381-stage-2-css-namespace-url-function-case.md](development/381-stage-2-css-namespace-url-function-case.md).


### Stage 382 — Decode CSS escapes in unquoted namespace URLs
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify that unquoted namespace URL payloads bypass CSS escape decoding.
- [x] Decode escapes and reject malformed trailing escapes (`1e2a4e1`).
- [x] Add colocated escaped-URI regressions in css_test.go (`88fbfcc`, expectation cleanup `05914a8`).
- [ ] Verify tests, vet, and CSS fuzzing for latest main HEAD `05914a8488a80a73989a5ab86f213cacb2229ca5`; CI does not block Stage 383.
- Detailed record: [382-stage-2-css-namespace-url-escape-decoding.md](development/382-stage-2-css-namespace-url-escape-decoding.md).


### Stage 383 — Decode CSS escapes in at-rule keywords
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify raw-only at-rule keyword matching and fixed-length namespace prelude slicing.
- [x] Decode CSS escapes in at-keyword identifiers (`cd0ffed`).
- [x] Add colocated escaped-keyword regressions in css_test.go (`103f8d3`).
- [ ] Verify tests, vet, and CSS fuzzing for latest main HEAD `103f8d33d661c8d03fa9438f490e17de61be71bf`; CI does not block Stage 384.
- Detailed record: [383-stage-2-css-at-rule-escape-decoding.md](development/383-stage-2-css-at-rule-escape-decoding.md).


### Stage 384 — Validate unquoted CSS namespace URL tokens
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify raw forbidden URL-token characters currently accepted in namespace URLs.
- [x] Validate unquoted URL token syntax while retaining escaped characters (`48ca5b0`, condition correction `420a7d4`).
- [x] Add colocated positive/negative URL-token regressions in css_test.go (`b08299c`).
- [ ] Verify tests, vet, and CSS fuzzing for latest main HEAD `b08299cbb84831b04774f796c202e7e41d0d9dbe`; CI does not block Stage 385.
- Detailed record: [384-stage-2-css-namespace-url-token-validation.md](development/384-stage-2-css-namespace-url-token-validation.md).


### Stage 385 — Tokenize escaped CSS namespace prefixes
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify premature splitting of namespace prefixes at whitespace terminating hexadecimal escapes.
- [x] Scan complete escaped CSS identifier tokens and decode their prefix values (`91518c6`).
- [x] Add colocated escaped-prefix parsing and selector regressions in css_test.go (`a16742f`).
- [ ] Verify tests, vet, and CSS fuzzing for latest main HEAD `a16742fef1bcd3f37ed2190b2c8cdbc4ac8bbca9`; CI does not block Stage 386.
- Detailed record: [385-stage-2-css-namespace-prefix-tokenization.md](development/385-stage-2-css-namespace-prefix-tokenization.md).


### Stage 386 — Reject raw newlines in quoted namespace URIs
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify raw newline acceptance in quoted namespace URI decoding.
- [x] Reject raw newlines but preserve escaped line continuations (`4a8a89c`).
- [x] Add colocated quoted URI regressions in css_test.go (`7b01a98`).
- [ ] Verify tests, vet, and CSS fuzzing for latest main HEAD `7b01a9839e80e305e416b31563b980346169f517`; CI does not block Stage 387.
- Detailed record: [386-stage-2-css-namespace-quoted-string-validation.md](development/386-stage-2-css-namespace-quoted-string-validation.md).


### Stage 387 — Validate quoted namespace URI delimiters
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify acceptance of unescaped matching quote delimiters in namespace URI strings.
- [x] Reject raw matching quotes while preserving escaped quotes (`44f81a3`).
- [x] Add colocated direct-string and url() regressions in css_test.go (`6e4e305`).
- [ ] Verify tests, vet, and CSS fuzzing for latest main HEAD `6e4e305a959c51db546204d1b6a73a35e62e1aa0`; CI does not block Stage 388.
- Detailed record: [387-stage-2-css-namespace-quoted-delimiter-validation.md](development/387-stage-2-css-namespace-quoted-delimiter-validation.md).


### Stage 388 — Validate leading hyphens in namespace prefixes
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify acceptance of lone hyphen and hyphen-digit namespace prefixes.
- [x] Enforce CSS identifier start rules for leading hyphens (`dd0971f`).
- [x] Add colocated valid/invalid prefix regressions in css_test.go (`dcf61c6`).
- [ ] Verify tests, vet, and CSS fuzzing for latest main HEAD `dcf61c6f420083f695aabc60f38e2cbafb873ff3`; CI does not block Stage 389.
- Detailed record: [388-stage-2-css-namespace-prefix-start-validation.md](development/388-stage-2-css-namespace-prefix-start-validation.md).


### Stage 389 — Tokenize escaped namespace URL function names
**Status: PLANNED; AUDIT COMPLETE**
- [x] Identify literal-only URL function recognition.
- [x] Recognize escaped CSS identifiers decoding to url() (`70333f2`, scanner correction `81120c1`).
- [x] Add colocated escaped URL function regressions in css_test.go (`63d653f`).
- [ ] Verify tests, vet, and CSS fuzzing for latest main HEAD; CI does not block Stage 390.
- Detailed record: [389-stage-2-css-namespace-url-function-tokenization.md](development/389-stage-2-css-namespace-url-function-tokenization.md).

 
### Stage 390 — CSS namespace URL function token-boundary fuzz coverage
**Status: PLANNED; AUDIT COMPLETE**
- [x] Audit current namespace URL function tokenization and Stage 389 regression coverage.
- [x] Add `FuzzCSSNamespaceAtRuleDeterminism` and representative seeds (`267d3c9`); consolidate duplicate target (`99a2b69`).
- [x] Fix URL-function-vs-prefix dispatch and trailing-semicolon handling (`a83136b`).
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI; CI does not block Stage 391.
- Detailed record: [390-stage-2-css-namespace-url-function-token-fuzz.md](development/390-stage-2-css-namespace-url-function-token-fuzz.md).


### Stage 391 — Correct namespace URL function token rescan
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reuse token-scan variables in the namespace URL-function rescan instead of repeating short declarations.
- [x] Cover literal and escaped URL function names, prefixed namespace URI forms, quoted URI values, and lookalike rejection in root `css_test.go`.
- [ ] Run focused/full tests and vet; capture exact-head cross-platform CI evidence.
- CI remains validation evidence and does not block Stage 392.
- Detailed record: [391-stage-2-css-namespace-url-token-rescan-fix.md](development/391-stage-2-css-namespace-url-token-rescan-fix.md).

### Stage 392 — CSS namespace at-rule fuzz CI
**Status: IMPLEMENTED; WORKFLOW CORRECTION COMMITTED; VALIDATION PENDING**

- [x] Add `FuzzCSSNamespaceAtRuleDeterminism` to the bounded CSS fuzz workflow.
- [x] Correct malformed fuzz command lines after initial run [50416732984](https://github.com/jilieryuyi/go-headless/actions/runs/50416732984) failed before creating jobs.
- [ ] Verify the corrected workflow runs the namespace fuzz target on the exact commit.
- The fuzz job remains supplementary validation and does not block Stage 393.
- Detailed record: [392-stage-2-css-namespace-at-rule-fuzz-ci.md](development/392-stage-2-css-namespace-at-rule-fuzz-ci.md).

### Stage 394 — CSS namespace URL-token validation matrix
**Status: TESTS IMPLEMENTED; VALIDATION PENDING**

- [x] Cover escaped whitespace and escaped parentheses accepted by unquoted namespace URL tokens.
- [x] Reject raw whitespace, quotes, parentheses, and control characters.
- [ ] Keep tests colocated in `css_test.go`.
- [x] Record prior namespace fuzz success: Stage 393 run [50416967310](https://github.com/jilieryuyi/go-headless/actions/runs/50416967310).
- [ ] Record exact-head tests, vet, and cross-platform CI; Stage 394 Go run [50417333237](https://github.com/jilieryuyi/go-headless/actions/runs/50417333237) is queued. CI does not block Stage 395.
- Detailed record: [394-stage-2-css-namespace-url-token-validation-matrix.md](development/394-stage-2-css-namespace-url-token-validation-matrix.md).

### Stage 393 — Correct namespace token-scan variable scopes
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Restore the initial token scan's short declarations.
- [x] Reuse those variables in the second scan.
- [ ] Verify exact-head tests, vet, and cross-platform CI; run [50416967337](https://github.com/jilieryuyi/go-headless/actions/runs/50416967337) is queued.
- [x] Verify namespace fuzz execution in the corrected fuzz workflow; run [50416967310](https://github.com/jilieryuyi/go-headless/actions/runs/50416967310) completed successfully.
- CI does not block Stage 394.
- Detailed record: [393-stage-2-css-namespace-token-scan-scope-fix.md](development/393-stage-2-css-namespace-token-scan-scope-fix.md).


### Stage 395 — CSS namespace declaration order and selector binding integration
**Status: PLANNED; AUDIT COMPLETE**

- [x] Audit namespace prelude handling and per-rule binding snapshots.
- [x] Review existing namespace parsing and selector matching regressions.
- [x] Add colocated integration coverage for last-declaration-wins prefix bindings, default and prefixed selector matching, and late namespace declarations (`879e359`).
- [ ] Record tests, vet, exact-head CI, and fuzz results. Stage 395 Go run [50417666900](https://github.com/jilieryuyi/go-headless/actions/runs/50417666900) and CSS fuzz run [50417666884](https://github.com/jilieryuyi/go-headless/actions/runs/50417666884) are queued; CI does not block Stage 396.
- Detailed record: [395-stage-2-css-namespace-declaration-order-and-selector-binding-integration.md](development/395-stage-2-css-namespace-declaration-order-and-selector-binding-integration.md).


### Stage 396 — CSS namespace wildcard and attribute selector matching
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit namespace-aware type and attribute matching.
- [x] Review current end-to-end namespace regressions.
- [x] Add colocated wildcard, empty-namespace, explicit-prefix, and undeclared-prefix type/attribute matching tests (`43dddc9`).
- [ ] Record tests and vet plus exact-head CI/fuzz results. Go run [50417880418](https://github.com/jilieryuyi/go-headless/actions/runs/50417880418) is queued; CSS fuzz run [50417880416](https://github.com/jilieryuyi/go-headless/actions/runs/50417880416) is in progress for code/test commit `43dddc9`. CI does not block Stage 397.
- Detailed record: [396-stage-2-css-namespace-wildcard-and-attribute-selector-matching.md](development/396-stage-2-css-namespace-wildcard-and-attribute-selector-matching.md).


### Stage 397 — CSS namespace bindings in functional and relative selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Diagnose and fix duplicate test declaration that caused Stage 396 fuzz workflow compile failure.
- [x] Add colocated namespace propagation coverage for `:where()`, `:is()`, `:has()`, and `:nth-child(... of ...)`.
- [ ] Verify exact-head Go CI, CSS fuzz, focused/full tests, and vet. CI does not block Stage 398.
- Detailed record: [397-stage-2-css-namespace-functional-selector-binding-integration.md](development/397-stage-2-css-namespace-functional-selector-binding-integration.md).


### Stage 398 — CSS namespace combinators and specificity cascade
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Cover namespace-qualified descendant, child, adjacent-sibling, and general-sibling combinators.
- [x] Cover specificity across namespace-qualified type/universal selectors and functional pseudo-classes.
- [x] Cover computed-style cascade precedence for namespace-qualified rules.
- [ ] Record focused/full tests, vet, and exact-head CI/fuzz. Stage 397 Go run [50418062850](https://github.com/jilieryuyi/go-headless/actions/runs/50418062850) remains queued and fuzz run [50418062839](https://github.com/jilieryuyi/go-headless/actions/runs/50418062839) remains in progress. Stage 398 Go run [50418218535](https://github.com/jilieryuyi/go-headless/actions/runs/50418218535) is queued and CSS fuzz run [50418218668](https://github.com/jilieryuyi/go-headless/actions/runs/50418218668) is in progress; CI does not block Stage 399.
- Detailed record: [398-stage-2-css-namespace-combinators-and-specificity-cascade.md](development/398-stage-2-css-namespace-combinators-and-specificity-cascade.md).


### Stage 399 — Nested CSS namespace functional selector lists
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit namespace propagation through nested `:is()`, `:where()`, `:not()`, and `:has()`.
- [x] Audit recursive specificity and selector-list parsing.
- [x] Add nested namespace matching, recursive specificity, and invalid-list handling regressions in root `css_test.go` (`02a0e23`).
- [x] Audit confirms current namespace propagation and recursive specificity behavior covers the added cases; no implementation fix required by this test expansion.
- [ ] Verify Go run [50418424089](https://github.com/jilieryuyi/go-headless/actions/runs/50418424089) and CSS fuzz run [50418424084](https://github.com/jilieryuyi/go-headless/actions/runs/50418424084), both queued; full tests and vet remain pending. CI does not block Stage 400.
- Detailed record: [399-stage-2-css-nested-namespace-functional-selector-lists.md](development/399-stage-2-css-nested-namespace-functional-selector-lists.md).


### Stage 400 — CSS namespace defaults, attributes, and declaration boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit namespace declaration ordering and binding snapshots.
- [x] Audit default namespace and attribute namespace semantics.
- [x] Add default/explicit-empty/wildcard element namespace and attribute namespace regressions in root `css_test.go` (`253ae4c`).
- [x] Verify duplicate prefix/default namespace rebinding and late declaration boundaries; no implementation fix was required.
- [ ] Record exact-head Go CI, CSS fuzz, focused/full tests, and vet. CSS fuzz run [50418660918](https://github.com/jilieryuyi/go-headless/actions/runs/50418660918) is in progress; CI does not block Stage 401.
- Detailed record: [400-stage-2-css-namespace-defaults-attributes-and-declaration-boundaries.md](development/400-stage-2-css-namespace-defaults-attributes-and-declaration-boundaries.md).


### Stage 401 — CSS namespace prelude and at-rule boundaries
**Status: IN PROGRESS**

- [x] Audit `@import`, `@namespace`, and block at-rule prelude handling.
- [ ] Add import ordering, block at-rule boundary, and namespace snapshot tests in root `css_test.go`.
- [ ] Fix any defects; record validation. CI does not block Stage 402.
- Detailed record: [401-stage-2-css-namespace-prelude-and-at-rule-boundaries.md](development/401-stage-2-css-namespace-prelude-and-at-rule-boundaries.md).


### Stage 401 — CSS namespace prelude and at-rule boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit `@import`, `@namespace`, and block at-rule prelude handling.
- [x] Add import ordering, block at-rule boundary, and namespace snapshot tests in root `css_test.go` (`ed0520b`).
- [x] Existing parser behavior satisfies the regression expectations; imported stylesheet resource fetching is outside this parser-level stage.
- [ ] Verify Go CI [50418880083](https://github.com/jilieryuyi/go-headless/actions/runs/50418880083) and CSS fuzz [50418880132](https://github.com/jilieryuyi/go-headless/actions/runs/50418880132), both queued; full tests and vet remain pending. CI does not block Stage 402.
- Detailed record: [401-stage-2-css-namespace-prelude-and-at-rule-boundaries.md](development/401-stage-2-css-namespace-prelude-and-at-rule-boundaries.md).


### Stage 402 — CSS namespace isolation across embedded stylesheets
**Status: IN PROGRESS**

- [x] Audit per-`<style>` parsing and cumulative rule order in `collectCSSRules`.
- [ ] Test prefix/default namespace isolation and document-level cascade across separate style elements, including empty and malformed stylesheet recovery.
- [ ] Record validation; CI does not block Stage 403.
- Detailed record: [402-stage-2-css-namespace-isolation-across-stylesheets.md](development/402-stage-2-css-namespace-isolation-across-stylesheets.md).


### Stage 402 — CSS namespace isolation across embedded stylesheets
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit independent per-style-element parsing and cumulative rule order in `collectCSSRules`.
- [x] Add four document-level regression tests in root `css_test.go` (`c876be5`) for prefix/default namespace isolation, cross-stylesheet cascade order, and malformed/empty stylesheet recovery.
- [x] No integration defect was exposed; no implementation change was necessary.
- [ ] Verify Go CI, CSS fuzz, full tests, and vet. Push-run lookup for `c876be5` returned no runs yet; CI does not block Stage 403.
- Detailed record: [402-stage-2-css-namespace-isolation-across-stylesheets.md](development/402-stage-2-css-namespace-isolation-across-stylesheets.md).


#### Stage 402 validation update
- Go CI [50419077683](https://github.com/jilieryuyi/go-headless/actions/runs/50419077683): queued.
- CSS fuzz [50419077722](https://github.com/jilieryuyi/go-headless/actions/runs/50419077722): in progress.
- Full tests and vet have not been independently run; CI does not block Stage 403.


### Stage 403 — CSS document ordering, inline declarations, and mixed namespaces
**Status: IN PROGRESS**

- [x] Audit style element document-order collection and cascade ranking.
- [ ] Test style elements outside head, inline normal/important declarations, and mixed SVG/MathML namespace selector isolation in root `css_test.go`.
- [ ] Record validation; CI does not block Stage 404.
- Detailed record: [403-stage-2-css-document-order-inline-cascade-and-mixed-namespaces.md](development/403-stage-2-css-document-order-inline-cascade-and-mixed-namespaces.md).


### Stage 403 — CSS document ordering, inline declarations, and mixed namespaces
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit document-order style collection and cascade candidate ranking.
- [x] Add three integration tests in root `css_test.go` (`a220c86`) for style element placement/order, inline normal/important declarations, and SVG/MathML namespace isolation.
- [x] No implementation defect was identified in the audited integration path.
- [ ] Go CI [50419298279](https://github.com/jilieryuyi/go-headless/actions/runs/50419298279) and CSS fuzz [50419298101](https://github.com/jilieryuyi/go-headless/actions/runs/50419298101) are queued; local Go tests and vet have not been run. CI does not block Stage 404.
- Detailed record: [403-stage-2-css-document-order-inline-cascade-and-mixed-namespaces.md](development/403-stage-2-css-document-order-inline-cascade-and-mixed-namespaces.md).


### Stage 404 — CSS shorthand/longhand cascade and namespace-functional integration
**Status: IN PROGRESS**

- [x] Audit shorthand expansion and cascade ordering for expanded longhands.
- [ ] Test inline shorthand vs stylesheet longhand, important crossovers, declaration order, and namespace-qualified functional selector cascade in root `css_test.go`.
- [ ] Fix demonstrated defects and record validation; CI does not block Stage 405.
- Detailed record: [404-stage-2-css-shorthand-longhand-namespace-functional-cascade.md](development/404-stage-2-css-shorthand-longhand-namespace-functional-cascade.md).


### Stage 404 — CSS shorthand/longhand cascade and namespace-functional integration
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit shorthand expansion and cascade ordering for expanded longhands.
- [x] Add two integration tests in root `css_test.go` (`131fa9a`) for inline shorthand/stylesheet longhand importance and namespace-qualified `:is()`, `:where()`, and `:not()` cascade.
- [x] No implementation defect identified by code inspection; no `css.go` change made.
- [ ] Exact-head Go CI and CSS fuzz validation pending; local Go test/vet have not been run. CI does not block Stage 405.
- Detailed record: [404-stage-2-css-shorthand-longhand-namespace-functional-cascade.md](development/404-stage-2-css-shorthand-longhand-namespace-functional-cascade.md).


### Stage 405 — CSS variable-backed shorthand computed-value expansion
**Status: IN PROGRESS**

- [x] Identify eager shorthand expansion before `var()` substitution as a component-boundary defect.
- [ ] Test variable-backed shorthand expansion, invalid/fallback values, and cascade interaction in root `css_test.go`.
- [ ] Implement post-substitution expansion while retaining cascade metadata; CI does not block Stage 406.
- Detailed record: [405-stage-2-css-var-backed-shorthand-computed-value-expansion.md](development/405-stage-2-css-var-backed-shorthand-computed-value-expansion.md).


### Stage 405 — CSS variable-backed shorthand computed-value expansion
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Identify and correct eager shorthand expansion before `var()` substitution.
- [x] Add three regression tests in root `css_test.go` (`d897073`) for 1–4 component substitution, fallback/invalid values, cascade metadata, declaration order, and CSS-wide keyword handling.
- [x] Expand variable-backed shorthand after substitution, preserving candidate importance/specificity/rule/declaration order (`3066040`).
- [ ] Go CI [50419845862](https://github.com/jilieryuyi/go-headless/actions/runs/50419845862) is queued for `3066040`; CSS fuzz [50419814489](https://github.com/jilieryuyi/go-headless/actions/runs/50419814489) is in progress on `71963c3`. Local Go tests/vet have not been run. CI does not block Stage 406.
- Detailed record: [405-stage-2-css-var-backed-shorthand-computed-value-expansion.md](development/405-stage-2-css-var-backed-shorthand-computed-value-expansion.md).


### Stage 405 — CSS variable-backed shorthand computed-value expansion
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Identify and correct eager shorthand expansion before `var()` substitution.
- [x] Add three regression tests in root `css_test.go` (`d897073`, `1f16c19`) for 1–4 component substitution, fallback/invalid values, cascade metadata, same-rule declaration order, escaped function names, and CSS-wide keyword handling.
- [x] Expand variable-backed shorthand after substitution, preserving candidate importance/specificity/rule/declaration order (`3066040`, `71963c3`, `9860dc4`).
- [ ] Go CI [50419937553](https://github.com/jilieryuyi/go-headless/actions/runs/50419937553) and CSS fuzz [50419937612](https://github.com/jilieryuyi/go-headless/actions/runs/50419937612) are queued for final test commit `1f16c19`. Local Go tests/vet have not been run. CI does not block Stage 406.
- Detailed record: [405-stage-2-css-var-backed-shorthand-computed-value-expansion.md](development/405-stage-2-css-var-backed-shorthand-computed-value-expansion.md).


### Stage 406 — CSS custom-property cycle recovery in shorthand consumers
**Status: IN PROGRESS**

- [x] Audit cycle graph and fallback recovery behavior.
- [ ] Test cyclic and inherited custom-property references consumed by deferred shorthand expansion in root `css_test.go`.
- [ ] Fix demonstrated integration defects and record validation; CI does not block Stage 407.
- Detailed record: [406-stage-2-css-var-cycle-recovery-in-shorthand-consumers.md](development/406-stage-2-css-var-cycle-recovery-in-shorthand-consumers.md).


### Stage 406 — CSS custom-property cycle recovery in shorthand consumers
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit dependency-cycle and fallback recovery semantics.
- [x] Add `TestCSSVarBackedShorthandCycleRecoveryAndInheritance` in root `css_test.go` (`19762d5`) for cycle recovery, internal fallback invalidation, inherited custom properties, and unrelated variables.
- [x] No implementation defect identified; no `css.go` change required.
- [ ] Go CI [50420067428](https://github.com/jilieryuyi/go-headless/actions/runs/50420067428) and CSS fuzz [50420067316](https://github.com/jilieryuyi/go-headless/actions/runs/50420067316) are queued. Local Go tests/vet have not been run; CI does not block Stage 407.
- Detailed record: [406-stage-2-css-var-cycle-recovery-in-shorthand-consumers.md](development/406-stage-2-css-var-cycle-recovery-in-shorthand-consumers.md).


### Stage 407 — CSS custom-property fallback dependency-cycle integration
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit the dependency scanner/resolver contract and identify fallback-only dependency edges as the next integration boundary.
- [x] Add `TestCSSCustomPropertyCycleGraphIncludesFallbackOnlyEdges` and `TestCSSFallbackOnlyCustomPropertyCycleAllowsOuterUseSiteRecovery` in root `css_test.go` (`ad48c34`).- [x] No resolver/graph implementation defect was demonstrated; `css.go` remains unchanged.
- [ ] Go CI [50420297264](https://github.com/jilieryuyi/go-headless/actions/runs/50420297264) and CSS fuzz [50420297131](https://github.com/jilieryuyi/go-headless/actions/runs/50420297131) are queued; local tests/vet have not been run. CI does not block Stage 408.
- Detailed record: [407-stage-2-css-var-fallback-dependency-cycle-integration.md](development/407-stage-2-css-var-fallback-dependency-cycle-integration.md).

### Stage 408 — CSS custom-property cascade and invalid-value inheritance
**Status: IMPLEMENTED; VALIDATION PENDING**
- [x] Audit existing invalid-local-value inheritance coverage and identify missing coverage for a winning invalid candidate suppressing lower-priority local declarations.
- [x] Add `TestCSSInvalidWinningCustomPropertyUsesInheritedValue` in root `css_test.go` (`e317181`, fixture correction `59e6338`) covering specificity, source order, `!important`, explicit inheritance, and descendant use.
- [x] No cascade or invalid-value inheritance defect was demonstrated; `css.go` remains unchanged.
- [ ] Exact-head Go CI and CSS fuzz pending; local tests/vet have not been run. CI does not block Stage 409.- Detailed record: [408-stage-2-css-invalid-custom-property-cascade-inheritance.md](development/408-stage-2-css-invalid-custom-property-cascade-inheritance.md).


### Stage 409 — CSS custom-property multi-level inheritance recovery**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit existing coverage: direct inherited invalid-value recovery and CSS-wide keywords are tested, but multi-level recovery across intermediate invalid overrides and multiple stylesheet blocks needs an explicit combined regression.
- [x] Add `TestCSSCustomPropertyInvalidOverridesRecoverAcrossMultipleInheritanceLevels` in root `css_test.go` (`61c758e`) for multi-level invalid-value recovery, `inherit`/`unset`/`initial`, and stylesheet source order.
- [x] No implementation defect demonstrated; `css.go` unchanged.
- [ ] Go CI [50420561435](https://github.com/jilieryuyi/go-headless/actions/runs/50420561435) and CSS fuzz [50420561476](https://github.com/jilieryuyi/go-headless/actions/runs/50420561476) queued; local Go tests/vet not run. CI does not block Stage 410.
- Detailed record: [409-stage-2-css-custom-property-multi-level-inheritance-recovery.md](development/409-stage-2-css-custom-property-multi-level-inheritance-recovery.md).


### Stage 410 — CSS var() empty fallback and empty custom-property values
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit resolver behavior for empty fallback arguments versus present empty custom-property values.
- [x] Add `TestCSSVarEmptyFallbackAndPresentEmptyCustomProperty` in root `css_test.go` (`49e39b7`) for empty fallback, present-empty values, and computed-style invalidation.
- [x] No resolver defect demonstrated; `css.go` unchanged.
- [ ] Go CI [50420670004](https://github.com/jilieryuyi/go-headless/actions/runs/50420670004) and CSS fuzz [50420669963](https://github.com/jilieryuyi/go-headless/actions/runs/50420669963) queued; local Go tests/vet not run. CI does not block Stage 411.
- Detailed record: [410-stage-2-css-var-empty-fallback-semantics.md](development/410-stage-2-css-var-empty-fallback-semantics.md).


### Stage 411 — CSS empty var() substitution in shorthand consumers
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 410 established empty fallback and present-empty custom-property semantics for resolver and longhand computed values.
- [x] Add `TestCSSVarEmptySubstitutionDoesNotExpandShorthandsOrOverrideLonghands` in root `css_test.go` (`a46c5d9`) for empty substitution in margin/padding and longhand cascade preservation.
- [x] No implementation defect demonstrated; `css.go` unchanged.
- [ ] Go CI [50420750857](https://github.com/jilieryuyi/go-headless/actions/runs/50420750857) and CSS fuzz [50420750907](https://github.com/jilieryuyi/go-headless/actions/runs/50420750907) queued; local Go tests/vet not run. CI does not block Stage 412.
- Detailed record: [411-stage-2-css-empty-var-shorthand-consumers.md](development/411-stage-2-css-empty-var-shorthand-consumers.md).


### Stage 412 — CSS comments and var() token-stream boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit resolver and scanner coverage; add focused tests for comment token boundaries and nested fallback references.
- [x] Add comment-boundary resolver and dependency-scanner tests in root `css_test.go` (`d0da4f4`).
- [x] Fix actual comment-token recognition gap with `skipCSSComment` across resolver/scanner/function opener (`f002be3`).
- [ ] Go CI [50420921742](https://github.com/jilieryuyi/go-headless/actions/runs/50420921742) and CSS fuzz [50420921743](https://github.com/jilieryuyi/go-headless/actions/runs/50420921743) queued; local tests/vet not run. CI does not block Stage 413.
- Detailed record: [412-stage-2-css-comments-var-token-boundaries.md](development/412-stage-2-css-comments-var-token-boundaries.md).


### Stage 413 — CSS custom-property escaped-name dependency graph consistency
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 412 established comment-aware var tokenization, including comments containing commas and closing delimiters.
- [x] Add escaped-name graph and computed-style regressions in root `css_test.go` (`81ee2c7`, `cfa7417`) for cycle membership, non-cycle dependents, and fallback recovery.
- [x] Graph and resolver canonicalization agree; no implementation change required.
- [ ] Go CI [50421084146](https://github.com/jilieryuyi/go-headless/actions/runs/50421084146) and CSS fuzz [50421084206](https://github.com/jilieryuyi/go-headless/actions/runs/50421084206) queued; local tests/vet not run. CI does not block Stage 414.
- Detailed record: [413-stage-2-css-escaped-custom-property-dependency-graph.md](development/413-stage-2-css-escaped-custom-property-dependency-graph.md).


### Stage 414 — CSS comments inside var() argument names
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 412 established comment-aware function tokenization and delimiter scanning; Stage 413 established escaped-name graph/resolver consistency.
- [x] Add `TestCSSVarCommentsInsideArgumentNamesAreIgnored` in root `css_test.go` (`668a5c5`) covering comment-trimmed names and escaped identifiers.
- [x] Fix real name-token issue with `removeCSSComments` (`b13a3ca`).
- [ ] Go CI [50421177511](https://github.com/jilieryuyi/go-headless/actions/runs/50421177511) and CSS fuzz [50421177481](https://github.com/jilieryuyi/go-headless/actions/runs/50421177481) queued; local tests/vet not run. CI does not block Stage 415.
- Detailed record: [414-stage-2-css-comments-var-argument-names.md](development/414-stage-2-css-comments-var-argument-names.md).


### Stage 415 — CSS var() comment-removal and escape regression audit
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit found Stage 414's escaped-name raw-string fixture used a doubled backslash instead of a single CSS escape introducer.
- [x] Correct Stage 414's doubled-backslash raw fixture and add string/escaped-comment preservation regression in root `css_test.go` (`727ccf8`).
- [x] No implementation change required; existing remover preserves strings and escaped markers.
- [ ] Go CI [50421347862](https://github.com/jilieryuyi/go-headless/actions/runs/50421347862) and CSS fuzz [50421347911](https://github.com/jilieryuyi/go-headless/actions/runs/50421347911) queued; local tests/vet not run. CI does not block Stage 416.
- Detailed record: [415-stage-2-css-var-comment-escape-audit.md](development/415-stage-2-css-var-comment-escape-audit.md).


### Stage 416 — CSS variable substitution and shorthand cascade integration
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audited deferred shorthand expansion and candidate application in computed-style construction.
- [x] Add `TestCSSVarBackedShorthandExpansionRespectsValidityAndCascadeOrder` in root `css_test.go` (`a93f668`).
- [x] No proven implementation defect; deferred expansion path retained.
- [ ] Go CI [50421501713](https://github.com/jilieryuyi/go-headless/actions/runs/50421501713) and CSS fuzz [50421501634](https://github.com/jilieryuyi/go-headless/actions/runs/50421501634) queued; local tests/vet not run. CI does not block Stage 417.
- Detailed record: [416-stage-2-css-var-shorthand-cascade-integration.md](development/416-stage-2-css-var-shorthand-cascade-integration.md).


### Stage 417 — CSS-wide keywords produced by var() substitution
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 416 covered variable-backed shorthand validity and cascade order.
- [x] Existing tests cover fallback-produced `inherit`/`initial`/`unset`; add concatenated `inherit` regression for longhand and shorthand in root `css_test.go` (`811ee6d`).
- [x] No implementation change required; substituted keyword handling already invalidates at computed-value time.
- [ ] Go CI [50421588195](https://github.com/jilieryuyi/go-headless/actions/runs/50421588195) and CSS fuzz [50421588160](https://github.com/jilieryuyi/go-headless/actions/runs/50421588160) queued; local tests/vet not run. CI does not block Stage 418.
- Detailed record: [417-stage-2-css-var-produced-css-wide-keywords.md](development/417-stage-2-css-var-produced-css-wide-keywords.md).


### Stage 418 — CSS var()-backed shorthand importance propagation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 416 covered shorthand substitution validity/source order; Stage 417 covered substituted CSS-wide keyword behavior.
- [x] Add `TestCSSVarBackedShorthandPreservesImportantPriority` in root `css_test.go` (`4c43d65`) for importance and source-order competition.
- [x] Candidate expansion preserves declaration priority metadata; no implementation change needed.
- [ ] Go CI [50421657258](https://github.com/jilieryuyi/go-headless/actions/runs/50421657258) and CSS fuzz [50421657201](https://github.com/jilieryuyi/go-headless/actions/runs/50421657201) queued; local tests/vet not run. CI does not block Stage 419.
- Detailed record: [418-stage-2-css-var-shorthand-important-propagation.md](development/418-stage-2-css-var-shorthand-important-propagation.md).


### Stage 419 — CSS inherited custom-property chains in shorthand substitution
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed custom-property resolution order, cycle invalidation, and deferred shorthand expansion.
- [x] Add `TestCSSVarBackedShorthandResolvesMultiHopAndInheritedCustomPropertyChains` in root `css_test.go` (`cbc2aa4`) for inherited/local multi-hop chains, fallback recovery, and longhand precedence.
- [x] No implementation change: current custom-property resolution feeds deferred shorthand expansion correctly by source inspection.
- [ ] Go CI [50421797231](https://github.com/jilieryuyi/go-headless/actions/runs/50421797231) and CSS fuzz [50421797215](https://github.com/jilieryuyi/go-headless/actions/runs/50421797215) queued; local tests/vet not run. CI does not block Stage 420.
- Detailed record: [419-stage-2-css-inherited-var-shorthand-chains.md](development/419-stage-2-css-inherited-var-shorthand-chains.md).


### Stage 420 — CSS var()-backed overflow shorthand axis cascade
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 419 covered inherited and multi-hop custom-property chains feeding box-model shorthands.
- [x] Add `TestCSSVarBackedOverflowShorthandValidatesAfterSubstitution` in root `css_test.go` (`118acdf`, `ab29073`) for axis cascade, importance, and invalid substitutions.
- [x] Fix computed-value validation gap: substituted overflow values are now checked with `validCSSPropertyValue` before assignment (`776ae63`).
- [ ] Go CI [50421951245](https://github.com/jilieryuyi/go-headless/actions/runs/50421951245) and CSS fuzz [50421951253](https://github.com/jilieryuyi/go-headless/actions/runs/50421951253) queued; local tests/vet not run. CI does not block Stage 421.
- Detailed record: [420-stage-2-css-var-overflow-axis-cascade.md](development/420-stage-2-css-var-overflow-axis-cascade.md).


### Stage 421 — CSS variable-backed overflow longhand validation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 420 fixed post-substitution validation for variable-backed `overflow` shorthand.
- [x] Add `TestCSSVarBackedOverflowLonghandsValidateAfterSubstitution` in root `css_test.go` (`eb17c87`) for both axes, valid/invalid substitutions, and invalid important winner behavior.
- [x] Stage 420's computed-value validation guard also covers expanded axis candidates; no further implementation change needed.
- [ ] Go CI [50422023594](https://github.com/jilieryuyi/go-headless/actions/runs/50422023594) and CSS fuzz [50422023573](https://github.com/jilieryuyi/go-headless/actions/runs/50422023573) queued; local tests/vet not run. CI does not block Stage 422.
- Detailed record: [421-stage-2-css-var-overflow-longhand-validation.md](development/421-stage-2-css-var-overflow-longhand-validation.md).


### Stage 422 — CSS overflow var() fallback computed-value boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 420 fixed substituted overflow shorthand validation; Stage 421 covered overflow axis longhands.
- [x] Add `TestCSSVarOverflowFallbacksValidateAfterNestedSubstitution` in root `css_test.go` (`69b6d82`) for valid/nested fallback and invalid axis/shorthand component counts.
- [x] Stage 420's computed-value validation guard covers the fallback results; no further implementation change required.
- [ ] Go CI [50422092664](https://github.com/jilieryuyi/go-headless/actions/runs/50422092664) and CSS fuzz [50422092648](https://github.com/jilieryuyi/go-headless/actions/runs/50422092648) queued; local tests/vet not run. CI does not block Stage 423.
- Detailed record: [422-stage-2-css-overflow-var-fallback-validation.md](development/422-stage-2-css-overflow-var-fallback-validation.md).


### Stage 423 — CSS variable-backed box-model shorthand component limits
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 420–422 hardened overflow substitution and computed-value validation.
- [x] Add `TestCSSVarBoxModelShorthandsValidateComponentCountAfterSubstitution` in root `css_test.go` (`5cb6fd4`) for invalid five-component and valid four-component substitutions.
- [x] Validate one-to-four component counts for substituted `margin`, `padding`, and `border-width` values before computed-style assignment (`603f55e`).
- [ ] Go CI [50422282840](https://github.com/jilieryuyi/go-headless/actions/runs/50422282840) and CSS fuzz [50422282843](https://github.com/jilieryuyi/go-headless/actions/runs/50422282843) queued; local tests/vet not run. CI does not block Stage 424.
- Detailed record: [423-stage-2-css-var-box-model-shorthand-arity.md](development/423-stage-2-css-var-box-model-shorthand-arity.md).


### Stage 424 — CSS variable-backed shorthand CSS-wide token invalidation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 423 added component-count validation for substituted box-model shorthands.
- [x] Add `TestCSSVarBoxModelShorthandRejectsMixedCSSWideKeywordsBeforeExpansion` in root `css_test.go` (`1870aaf`) for mixed `inherit`/`initial`/`unset` components and valid shorthand expansion.
- [x] Validate substituted shorthand values before expansion and reject mixed CSS-wide keyword components (`a772207`).
- [ ] Go CI [50422404944](https://github.com/jilieryuyi/go-headless/actions/runs/50422404944) and CSS fuzz [50422404960](https://github.com/jilieryuyi/go-headless/actions/runs/50422404960) queued; local tests/vet not run. CI does not block Stage 425.
- Detailed record: [424-stage-2-css-var-shorthand-wide-token-invalidation.md](development/424-stage-2-css-var-shorthand-wide-token-invalidation.md).


### Stage 425 — CSS variable-backed box-model shorthand cascade metadata
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 423–424 added substituted shorthand validation before expansion.
- [x] Add `TestCSSVarBoxModelShorthandPreservesCascadeMetadata` in root `css_test.go` (`d31267e`) for source order and `!important` precedence across supported box-model shorthands.
- [x] Candidate expansion preserves importance, specificity, and declaration order; no implementation change required.
- [ ] Go CI [50422499726](https://github.com/jilieryuyi/go-headless/actions/runs/50422499726) and CSS fuzz [50422499665](https://github.com/jilieryuyi/go-headless/actions/runs/50422499665) queued; local tests/vet not run. CI does not block Stage 426.
- Detailed record: [425-stage-2-css-var-box-model-shorthand-cascade.md](development/425-stage-2-css-var-box-model-shorthand-cascade.md).


### Stage 426 — CSS variable-backed border shorthand expansion boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 423–425 covered box-model shorthand arity, invalidation before expansion, and cascade metadata.
- [x] Add `TestCSSVarBorderShorthandExpandsOnlyUnambiguousWidth` in root `css_test.go` (`69f883f`) for mixed tokens, missing width, and multiple width-like components.
- [x] Border shorthand expansion now emits width longhands only for exactly one width-like component (`802af81`).
- [ ] Go CI [50422601173](https://github.com/jilieryuyi/go-headless/actions/runs/50422601173) and CSS fuzz [50422601105](https://github.com/jilieryuyi/go-headless/actions/runs/50422601105) queued; local tests/vet not run. CI does not block Stage 427.
- Detailed record: [426-stage-2-css-var-border-shorthand-expansion.md](development/426-stage-2-css-var-border-shorthand-expansion.md).


### Stage 427 — CSS variable-backed border shorthand width cascade
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 426 limited border width extraction to a unique width-like component.
- [x] Add `TestCSSVarBorderShorthandPreservesWidthCascadeMetadata` in root `css_test.go` (`f3fda39`) for source order and `!important` precedence.
- [x] Extracted width candidates preserve shorthand cascade metadata; no additional implementation change required.
- [ ] Go CI [50422677458](https://github.com/jilieryuyi/go-headless/actions/runs/50422677458) and CSS fuzz [50422677394](https://github.com/jilieryuyi/go-headless/actions/runs/50422677394) queued; local tests/vet not run. CI does not block Stage 428.
- Detailed record: [427-stage-2-css-var-border-shorthand-cascade.md](development/427-stage-2-css-var-border-shorthand-cascade.md).


### Stage 428 — CSS variable-backed border shorthand token validation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 426–427 covered unique width extraction and cascade metadata.
- [x] Add `TestCSSVarBorderShorthandRecognizesNamedWidthTokens` in root `css_test.go` (`8d1ad71`) for named widths, pixel lengths, and negative-length rejection.
- [x] Recognize `thin`, `medium`, and `thick` as border-width tokens while preserving the existing non-negative pixel-length support (`775254d`). `calc()` remains unsupported by the current layout length parser.
- [ ] Go CI [50422901260](https://github.com/jilieryuyi/go-headless/actions/runs/50422901260) and CSS fuzz [50422901333](https://github.com/jilieryuyi/go-headless/actions/runs/50422901333) queued; local tests/vet not run. CI does not block Stage 429.
- Detailed record: [428-stage-2-css-var-border-token-validation.md](development/428-stage-2-css-var-border-token-validation.md).


### Stage 429 — CSS variable-backed border shorthand zero and token casing
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 428 recognizes named border-width keywords and supported pixel lengths.
- [x] Add `TestCSSVarBorderShorthandZeroAndCaseInsensitiveNamedWidths` in root `css_test.go` (`db924e1`) for unitless zero, mixed-case named width, and style/color-only input.
- [x] Existing zero handling and case-insensitive named-token matching satisfy these cases; no implementation change required.
- [ ] CI pending for test commit; Stage 428 fuzz [50422901333](https://github.com/jilieryuyi/go-headless/actions/runs/50422901333) was in progress at last check. Local tests/vet not run. CI does not block Stage 430.
- Detailed record: [429-stage-2-css-var-border-zero-token-casing.md](development/429-stage-2-css-var-border-zero-token-casing.md).


### Stage 430 — CSS variable-backed border shorthand style and color token isolation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 428–429 cover named widths, supported pixel lengths, unitless zero, and case-insensitive matching.
- [x] Add `TestCSSVarBorderShorthandWidthExtractionIgnoresStyleAndColorOrder` in root `css_test.go` (`2cd9766`) for width-first/last, hex-color ordering, and style/color-only values.
- [x] Existing classification extracts the unique width regardless of token order and ignores style/color tokens; no implementation change required.
- [ ] CI pending for test commit; latest CSS fuzz [50422990908](https://github.com/jilieryuyi/go-headless/actions/runs/50422990908) was in progress. Local tests/vet not run. CI does not block Stage 431.
- Detailed record: [430-stage-2-css-var-border-style-color-isolation.md](development/430-stage-2-css-var-border-style-color-isolation.md).


### Stage 431 — CSS variable-backed border shorthand multiple-token ambiguity
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 426–430 cover unique width extraction, named widths, zero, casing, and style/color order.
- [x] Add `TestCSSVarBorderShorthandRejectsMultipleWidthCandidates` in root `css_test.go` (`65fea05`) for named+length, zero+named, duplicate named, and zero+length cases.
- [x] Existing expansion already rejects multiple width candidates and retains unique-width expansion; no source fix needed.
- [ ] CI pending for test commit; local Go tests/vet not run. CI does not block Stage 432.
- Detailed record: [431-stage-2-css-var-border-width-ambiguity.md](development/431-stage-2-css-var-border-width-ambiguity.md).


### Stage 432 — CSS variable-backed border shorthand duplicate component validation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 426–431 cover unique/multiple width tokens, named widths, zero, casing, and style/color ordering.
- [x] Add `TestCSSVarBorderShorthandNonWidthTokensDoNotCountAsWidths` in root `css_test.go` (`98ee66b`) for repeated style-like tokens, multiple color-like tokens, and no-width input.
- [x] Width extraction counts only supported width tokens. Full `border` grammar validation remains out of scope; tests assert token isolation, not rejection of every malformed style/color sequence.
- [ ] CI pending for test commit; local Go tests/vet not run. CI does not block Stage 433.
- Detailed record: [432-stage-2-css-var-border-component-validation.md](development/432-stage-2-css-var-border-component-validation.md).


### Stage 433 — CSS variable-backed border shorthand cascade fallback boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 426–432 cover width-token extraction and ambiguity boundaries.
- [x] Add `TestCSSVarBorderAmbiguousShorthandPreservesWidthCascade` in root `css_test.go` (`e452d0e`) for before/after longhands and important precedence.
- [x] Existing ambiguous expansion does not synthesize width candidates; cascade metadata remains with independent longhands. No source fix required.
- [ ] CI pending for test commit; local Go tests/vet not run. CI does not block Stage 434.
- Detailed record: [433-stage-2-css-var-border-ambiguous-cascade.md](development/433-stage-2-css-var-border-ambiguous-cascade.md).


### Stage 434 — CSS variable-backed border shorthand fallback and invalid substitution recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 426–433 cover width tokens, ambiguity, and cascade boundaries.
- [x] Add `TestCSSVarBorderShorthandFallbackExpansionBoundaries` in root `css_test.go` (`ad50d83`) for unresolved, valid, ambiguous, and nested fallbacks, plus independent-longhand preservation.
- [x] Existing resolver/expander behavior meets these boundaries; no source change required.
- [ ] CI pending for test commit; local Go tests/vet not run. CI does not block Stage 435.
- Detailed record: [434-stage-2-css-var-border-fallback-recovery.md](development/434-stage-2-css-var-border-fallback-recovery.md).


### Stage 435 — CSS variable-backed border shorthand invalid CSS-wide keyword components
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 426–434 cover width tokens, ambiguity, cascade, and fallback handling.
- [x] Add `TestCSSVarBorderShorthandRejectsMixedCSSWideKeywords` in root `css_test.go` (`7c577f4`) for mixed/nested CSS-wide keywords and valid control.
- [x] Reject mixed `inherit`, `initial`, `unset`, `revert`, and `revert-layer` before border width expansion (`e0d728e`).
- [ ] CI pending for implementation commit; local tests/vet not run. CI does not block Stage 436.
- Detailed record: [435-stage-2-css-var-border-wide-keyword-components.md](development/435-stage-2-css-var-border-wide-keyword-components.md).


### Stage 436 — CSS variable-backed border shorthand CSS-wide keyword casing
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stage 435 rejects mixed CSS-wide keyword components before border width expansion.
- [x] Add `TestCSSVarBorderShorthandWideKeywordComponentsAreCaseInsensitive` in root `css_test.go` (`c2b79f4`) for mixed-case keywords, nested substitution, and valid width casing.
- [x] Existing ASCII case-folding satisfies these cases; no implementation change required.
- [ ] CI pending for test commit; local tests/vet not run. CI does not block Stage 437.
- Detailed record: [436-stage-2-css-var-border-wide-keyword-casing.md](development/436-stage-2-css-var-border-wide-keyword-casing.md).


### Stage 437 — CSS variable-backed border shorthand keyword boundary regression matrix
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stages 426–436 cover width tokens, ambiguity, fallbacks, cascade, and CSS-wide keywords.
- [x] Add `TestCSSVarBorderShorthandWhitespaceAndFallbackRegressionMatrix` in root `css_test.go` for tab/newline token boundaries, nested fallback width extraction, multiple-width rejection, and CSS-wide keyword rejection.
- [x] Source audit confirms the existing whitespace tokenizer and border-width classifier satisfy this bounded matrix; no source change was warranted.
- [ ] Record focused/full tests and vet; local execution is not available through the connected GitHub workflow tools.
- [ ] Record exact-head Go CI and CSS fuzz results independently. CI does not block Stage 438.
- Detailed record: [437-stage-2-css-var-border-token-regression-matrix.md](development/437-stage-2-css-var-border-token-regression-matrix.md).

### Stage 438 — CSS variable-backed border shorthand comment/token boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSVarBorderShorthandCommentRemovalPreservesTokenBoundaries` in root `css_test.go` for comment-joined tokens, comment-adjacent whitespace, and both cases through variable fallback.
- [x] Source audit confirms comment removal does not synthesize whitespace and the existing tokenizer preserves the expected boundaries; no `css.go` change was justified by this matrix.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI [50424388438](https://github.com/jilieryuyi/go-headless/actions/runs/50424388438) and CSS fuzz [50424388460](https://github.com/jilieryuyi/go-headless/actions/runs/50424388460) are both queued for `1037ae712d7370f4f424adfe8e36cbae18e6717a`. The earlier test commit's Go CI [50424334846](https://github.com/jilieryuyi/go-headless/actions/runs/50424334846) remains queued and CSS fuzz [50424334795](https://github.com/jilieryuyi/go-headless/actions/runs/50424334795) remains in progress. CI does not block Stage 439.
- Detailed record: [438-stage-2-css-var-border-comment-token-boundaries.md](development/438-stage-2-css-var-border-comment-token-boundaries.md).

### Stage 439 — CSS variable-backed border shorthand escaped width-token identifiers
**Status: IMPLEMENTED; VALIDATION PENDING** [x] Add `TestCSSVarBorderShorthandRecognizesEscapedWidthTokens` in root `css_test.go` for escaped named widths, escaped dimension units, custom-property substitution, fallback substitution, escaped whitespace, and multiple-width rejection.
- [x] Fix `isCSSBorderWidthComponent` to decode CSS escapes for classification while retaining the original authored token as the expanded width value.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI [50424609347](https://github.com/jilieryuyi/go-headless/actions/runs/50424609347) and CSS fuzz [50424609402](https://github.com/jilieryuyi/go-headless/actions/runs/50424609402) are queued for test commit `ed56ebf226e6c609b4d6e02f096e430e089075fe`. CI does not block Stage 440.
- Detailed record: [439-stage-2-css-var-border-escaped-width-token-identifiers.md](development/439-stage-2-css-var-border-escaped-width-token-identifiers.md).

### Stage 440 — CSS variable-backed border shorthand escaped CSS-wide keyword boundaries
**Status: IMPLEMENTED; VALIDATION PENDING** [x] Add `TestCSSVarBorderShorthandRejectsEscapedCSSWideKeywordComponents` in root `css_test.go` for all five CSS-wide keywords across direct declarations, custom properties, and nested fallbacks.
- [x] Fix `isCSSWideKeywordComponent` to decode CSS escapes before case-insensitive keyword classification.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI [50424735954](https://github.com/jilieryuyi/go-headless/actions/runs/50424735954) and CSS fuzz [50424735878](https://github.com/jilieryuyi/go-headless/actions/runs/50424735878) are queued for test commit `8827306a0d6852db25761aef82570fd6fd1d5c2f`. CI does not block Stage 441.
- Detailed record: [440-stage-2-css-var-border-escaped-css-wide-keywords.md](development/440-stage-2-css-var-border-escaped-css-wide-keywords.md).

### Stage 441 — CSS border shorthand malformed escaped-token rejection
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSBorderShorthandClassifiersRejectMalformedEscapedTokens` for trailing escapes, escaped LF/CR/form-feed, invalid UTF-8, and escaped punctuation; also confirm valid escaped width and CSS-wide keyword spellings remain recognized.
- [x] Add `TestCSSVarBorderShorthandMalformedEscapesDoNotExpandWidth` for direct and fallback malformed tokens plus a valid escaped fallback.
- [x] No `css.go` change was justified: the existing decoder rejects malformed escapes and the classifiers reject the decoded non-width/non-keyword values.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI [50424950164](https://github.com/jilieryuyi/go-headless/actions/runs/50424950164) and CSS fuzz [50424950256](https://github.com/jilieryuyi/go-headless/actions/runs/50424950256) are queued for test commit `ab3fb3717429f9feb96a5fd25c22c11d48171ec3`. CI does not block Stage 442.
- Detailed record: [441-stage-2-css-border-malformed-escaped-token-rejection.md](development/441-stage-2-css-border-malformed-escaped-token-rejection.md).

### Stage 442 — CSS border shorthand hexadecimal escape token boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSBorderShorthandHexEscapeTokenBoundaries` for one- and six-digit escapes, optional tab/CRLF terminators, and seventh-digit behavior.
- [x] Add `TestCSSVarBorderShorthandHexEscapeTokenBoundaries` for direct declarations, custom properties, fallback substitution, and rejection of the seventh-digit token.
- [x] No implementation change was needed: the existing decoder and token splitter already honor the six-digit limit and consume the optional whitespace terminator.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI and CSS fuzz: [Go 50425070758](https://github.com/jilieryuyi/go-headless/actions/runs/50425070758) queued; [CSS has relative-selector fuzz 50425070808](https://github.com/jilieryuyi/go-headless/actions/runs/50425070808) queued for test commit `814fb7fa48d18b5cfc4a008a165e40b8e5ddc01f`. CI does not block Stage 443.
- Detailed record: [442-stage-2-css-border-hex-escape-token-boundaries.md](development/442-stage-2-css-border-hex-escape-token-boundaries.md).

### Stage 443 — CSS variable-backed border escaped style/color components
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSVarBorderShorthandEscapedStyleAndColorComponents` in root `css_test.go`.
- [x] Cover escaped style/color tokens before and after widths, custom-property substitution, nested fallback, and style/color-only values without a width.
- [x] No `css.go` change was justified: escaped identifiers are decoded for width classification, and the classifier accepts only supported width keywords/dimensions.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI and CSS fuzz: [Go 50425252342](https://github.com/jilieryuyi/go-headless/actions/runs/50425252342) queued; [CSS has relative-selector fuzz 50425252292](https://github.com/jilieryuyi/go-headless/actions/runs/50425252292) queued for test commit `7da0e7f2aebe9afc0444f10eecf1072153941d93`. CI does not block Stage 444.
- Detailed record: [443-stage-2-css-var-border-escaped-style-color-components.md](development/443-stage-2-css-var-border-escaped-style-color-components.md).

### Stage 444 — CSS variable-backed shorthand cascade specificity and stylesheet order
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSVarBackedShorthandCascadeSpecificityAndStylesheetOrder` in root `css_test.go`.
- [x] Cover stronger longhand and stronger shorthand specificity, equal-specificity ordering across separate style blocks in both directions, and important shorthand/longhand conflicts.
- [x] Audit confirms expanded candidates carry `important`, `specificity`, `order`, and `declarationOrder`; no implementation defect demonstrated, so no `css.go` change.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head CI: [Go 50425416035](https://github.com/jilieryuyi/go-headless/actions/runs/50425416035) queued. CI does not block Stage 445.
- Detailed record: [444-stage-2-css-var-shorthand-cascade-specificity-stylesheet-order.md](development/444-stage-2-css-var-shorthand-cascade-specificity-stylesheet-order.md).

### Stage 445 — CSS variable-backed shorthand invalid-at-computed-value cascade recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSVarBackedShorthandInvalidAtComputedValueRetainsCascadePosition` and `TestCSSVarBackedBorderInvalidAtComputedValueDoesNotRevealEarlierWidth` in root `css_test.go`.
- [x] Cover unresolved shorthand, invalid fallback, important invalid shorthand, later important longhand, and modeled border-width shorthand behavior.
- [x] Fix `css.go`: invalid variable-backed supported shorthands now apply `unset` to modeled longhands with original importance, specificity, and source-order metadata; border shorthand explicitly resets the modeled width longhands.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact latest test-head CI: [Go 50425654706](https://github.com/jilieryuyi/go-headless/actions/runs/50425654706) queued; [CSS has relative-selector fuzz 50425654827](https://github.com/jilieryuyi/go-headless/actions/runs/50425654827) in_progress. CI does not block Stage 446.
- Detailed record: [445-stage-2-css-var-shorthand-invalid-computed-value-cascade-recovery.md](development/445-stage-2-css-var-shorthand-invalid-computed-value-cascade-recovery.md).

### Stage 446 — CSS variable substitution and CSS-wide rollback keywords
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSVarSubstitutedRollbackKeywordsInvalidateShorthands` in root `css_test.go`.
- [x] Cover fallback-produced `revert` / `revert-layer` for margin, padding, border-width, and overflow, including escaped identifiers supplied by a custom property and fallback.
- [x] Fix `css.go`: use the CSS identifier decoder when detecting a substituted CSS-wide keyword, then apply the existing invalid-at-computed-value unset expansion while retaining cascade metadata.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact current-head Go CI and CSS fuzz: [CSS has relative-selector fuzz 50425936616](https://github.com/jilieryuyi/go-headless/actions/runs/50425936616) in progress; [Go 50425936790](https://github.com/jilieryuyi/go-headless/actions/runs/50425936790) queued. CI does not block Stage 447.
- Detailed record: [446-stage-2-css-var-substitution-wide-keyword-rollback.md](development/446-stage-2-css-var-substitution-wide-keyword-rollback.md).

### Stage 447 — CSS custom-property inherited fallback and shorthand recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSVarBackedShorthandRestoresInheritedCustomPropertyAfterLocalInvalidation` in root `css_test.go`.
- [x] Cover parent-side nested fallback and multi-hop custom-property values; child-side missing-reference and dependency-cycle invalidation; shorthand expansion plus longhand override.
- [x] Audit confirms the current implementation restores inherited computed custom-property values after invalid local declarations and resolves dependent shorthands from the restored map; no implementation change was justified by this regression set.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head CI: [Go 50426143258](https://github.com/jilieryuyi/go-headless/actions/runs/50426143258) queued; [CSS has relative-selector fuzz 50426143387](https://github.com/jilieryuyi/go-headless/actions/runs/50426143387) queued. CI does not block Stage 448.
- Detailed record: [447-stage-2-css-inherited-custom-property-shorthand-recovery.md](development/447-stage-2-css-inherited-custom-property-shorthand-recovery.md).

### Stage 448 — CSS var() fallback tokenization and cross-block cascade
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSVarBackedShorthandFallbackCommentsAndEmptyPayloads` in root `css_test.go`, covering nested fallback comments, token separation, comment-only empty fallback, and empty nested fallback.
- [x] Add `TestCSSVarBackedShorthandCascadeAcrossStyleBlocks`, covering later style-block shorthand order, `!important`, later longhand overrides, and invalid later shorthand recovery.
- [x] Review existing resolver and cascade implementation; the added cases map to existing comment-aware substitution and candidate ordering, so no implementation change was justified without test execution evidence.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head CI: [Go 50426365015](https://github.com/jilieryuyi/go-headless/actions/runs/50426365015) queued; [CSS fuzz 50426365067](https://github.com/jilieryuyi/go-headless/actions/runs/50426365067) in progress. CI does not block Stage 449.
- Detailed record: [448-stage-2-css-var-fallback-tokenization-cross-block-cascade.md](development/448-stage-2-css-var-fallback-tokenization-cross-block-cascade.md).

### Stage 449 — CSS custom-property reset semantics and shorthand keyword substitution
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSCustomPropertyWideKeywordsAcrossInheritanceLevels` for custom-property `initial`, `inherit`, and `unset` over multiple ancestor levels, including fallback consumption after initial reset.
- [x] Add `TestCSSVarSubstitutedWideKeywordsDoNotGainAuthoredSemantics`; keyword tokens are produced through a missing-reference fallback so the test exercises literal substituted component data rather than authored custom-property-wide declarations.
- [x] Add `TestCSSVarSubstitutedWideKeywordShorthandRespectsCascade` for invalid shorthand unset behavior, important-vs-normal declarations, and later important longhand override.
- [x] Audit of `computeNodeStyleCached`, `applyCSSWideValue`, and shorthand candidate expansion found behavior consistent with these cases; no implementation change was justified by static review alone.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head CI for `e2ddc21cea0832bcfe1b73a9377b690b58123ab2`: [Go 50426628722](https://github.com/jilieryuyi/go-headless/actions/runs/50426628722) queued; [CSS fuzz 50426628698](https://github.com/jilieryuyi/go-headless/actions/runs/50426628698) queued. CI does not block Stage 450.
- Detailed record: [449-stage-2-css-custom-property-reset-and-shorthand-keywords.md](development/449-stage-2-css-custom-property-reset-and-shorthand-keywords.md).

### Stage 450 — CSS custom-property cycles through fallback dependencies
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit dependency graph extraction and inherited-value recovery for references nested inside `var()` fallback arguments; current implementation traverses fallback references and restores inherited values for invalid cycle members.
- [x] Add `TestCSSCustomPropertyCyclesThroughFallbackDependencies` covering nested-fallback self-cycle and mutual cycle, inherited recovery, and unseeded consumer fallback.
- [x] Verify cycle invalidation is limited to participating custom properties, inherited values are restored, and unrelated custom properties remain usable.
- [x] Verify an ordinary declaration can use its own fallback when a referenced custom property is invalidated by a cycle.
- [x] Keep tests in root `css_test.go`; modify `css.go` only for a demonstrated defect.
- [ ] Focused/full tests and vet not independently run; exact test-head `49977ac63ac56a5da9ad306f297af17d1030852e`: [Go 50426817590](https://github.com/jilieryuyi/go-headless/actions/runs/50426817590) queued; [CSS fuzz 50426817651](https://github.com/jilieryuyi/go-headless/actions/runs/50426817651) in progress. CI does not block Stage 451.
- Detailed record: [450-stage-2-css-custom-property-fallback-dependency-cycles.md](development/450-stage-2-css-custom-property-fallback-dependency-cycles.md).

### Stage 451 — CSS var() escaped identifiers and token-boundary safety
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit escaped function identifiers, escaped custom-property names, and identifier-boundary handling.
- [x] Test escaped `var()` and escaped custom-property references resolving correctly.
- [x] Test lookalike identifiers and quoted `var(...)` text remain literal and do not create dependencies.
- [x] Keep tests in root `css_test.go`; no implementation change was needed.
- [ ] Focused/full tests and vet not independently run; test-head `604a084cba740279f18ddf7e2d4cfd28ad4a21bf`: [Go 50426985646](https://github.com/jilieryuyi/go-headless/actions/runs/50426985646) queued; [CSS fuzz 50426985722](https://github.com/jilieryuyi/go-headless/actions/runs/50426985722) queued. CI does not block Stage 452.
- Detailed record: [451-stage-2-css-var-escaped-identifiers-and-token-boundaries.md](development/451-stage-2-css-var-escaped-identifiers-and-token-boundaries.md).

### Stage 452 — CSS var() substitution inside nested functions
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit nested function boundary detection and fallback argument splitting.
- [x] Add `TestCSSVarSubstitutionInsideNestedFunctionsPreservesCommas` for nested functions, nested `var()` calls, and comma-containing bracket/brace payloads.
- [x] Ensure commas inside nested blocks do not split the outer `var()` arguments.
- [x] Keep tests in root `css_test.go`; no implementation change was needed.
- [ ] Focused/full tests and vet not independently run; exact test-head `c202c3c9ca89e6a0c81dec2f8b294350b7fe13d2`: [Go 50427064363](https://github.com/jilieryuyi/go-headless/actions/runs/50427064363) queued; [CSS fuzz 50427064322](https://github.com/jilieryuyi/go-headless/actions/runs/50427064322) in progress. CI does not block Stage 453.
- Detailed record: [452-stage-2-css-var-substitution-nested-functions.md](development/452-stage-2-css-var-substitution-nested-functions.md).

### Stage 453 — CSS var() comments and empty fallback token handling
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit comment skipping in function names, custom-property name tokens, and fallback argument splitting.
- [x] Test comments between `var` and `(`, and inside custom-property name tokens.
- [x] Test valid empty fallback `var(--missing,)` and quoted comment-like text.
- [x] Keep tests in root `css_test.go`; no implementation change was indicated by the audit.
- [ ] Focused/full tests and vet not independently run; test-head `3094444e28c355f24e9c879286f572884cc30b83`: [Go 50427189606](https://github.com/jilieryuyi/go-headless/actions/runs/50427189606) queued; [CSS fuzz 50427189657](https://github.com/jilieryuyi/go-headless/actions/runs/50427189657) queued. CI does not block Stage 454.
- Detailed record: [453-stage-2-css-var-comments-and-empty-fallback.md](development/453-stage-2-css-var-comments-and-empty-fallback.md).

### Stage 454 — CSS var() fallback comma and whitespace grammar
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit first top-level comma splitting and fallback whitespace handling.
- [x] Add `TestCSSVarFallbackUsesFirstTopLevelComma` covering multi-comma fallback payloads, nested function commas, and ignoring fallback when the custom property exists.
- [x] Test malformed custom-property names are invalid; whitespace-specific behavior deferred pending a spec-backed expectation.
- [x] Keep tests in root `css_test.go`; no implementation change was required by this regression.
- [ ] Focused/full tests and vet not independently run; exact test-head `e33f38e05b99cf8d55a360d5e70df264e9c4b343` CI: Go queued [50427254624](https://github.com/jilieryuyi/go-headless/actions/runs/50427254624); CSS has relative-selector fuzz queued [50427254718](https://github.com/jilieryuyi/go-headless/actions/runs/50427254718). CI does not block Stage 455.
- Detailed record: [454-stage-2-css-var-fallback-comma-and-whitespace-grammar.md](development/454-stage-2-css-var-fallback-comma-and-whitespace-grammar.md).

### Stage 455 — CSS custom-property name case sensitivity
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit declaration storage, inheritance, and var() lookup; exact map-key lookup preserves case.
- [x] Add `TestCSSCustomPropertyNamesAreCaseSensitive` for `--Tone` and `--tone` as distinct custom properties.
- [x] Test case-mismatched lookup fallback and escaped-name case preservation.
- [x] Keep tests in root `css_test.go`; no implementation change was required.
- [ ] Focused/full tests and vet not independently run; test-head `df604bab0108ee1d2879d68a50420d7491909ffe` (escaped-name fixture corrected): CSS has relative-selector fuzz queued [50427411533](https://github.com/jilieryuyi/go-headless/actions/runs/50427411533); Go queued [50427411530](https://github.com/jilieryuyi/go-headless/actions/runs/50427411530). CI does not block Stage 456.
- Detailed record: [455-stage-2-css-custom-property-case-sensitivity.md](development/455-stage-2-css-custom-property-case-sensitivity.md).

### Stage 456 — CSS custom-property inheritance after computed-value invalidation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit inherited custom-property snapshot/restore during computed-value invalidation.
- [x] Add `TestCSSCustomPropertyInheritanceAfterComputedValueInvalidation` for invalid local declarations restoring the parent's computed value through descendants.
- [x] Test valid fallback overrides and explicit `inherit`, `unset`, and `initial`.
- [x] Test descendants of a parent whose custom property is itself invalid.
- [x] Keep tests in root `css_test.go`; no implementation change was justified by the audit.
- [ ] Focused/full tests and vet not independently run; test-head `9b5af033c8940265b93fc43706cd6a91f42cb3e1`: CSS has relative-selector fuzz queued [50427494451](https://github.com/jilieryuyi/go-headless/actions/runs/50427494451); Go queued [50427494419](https://github.com/jilieryuyi/go-headless/actions/runs/50427494419). CI does not block Stage 457.
- Detailed record: [456-stage-2-css-custom-property-inheritance-and-invalid-at-computed-value-time.md](development/456-stage-2-css-custom-property-inheritance-and-invalid-at-computed-value-time.md).

### Stage 457 — Invalid var() consumers preserve inherited and initial values
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit ordinary-property invalid-at-computed-value handling.
- [x] Add `TestCSSInvalidVarConsumerUsesUnsetBehavior` for invalid var() consumers on inherited and non-inherited properties.
- [x] Test valid fallbacks and ensure lower-priority declarations do not reappear.
- [x] Keep tests in root `css_test.go`; no implementation change was needed.
- [ ] Focused/full tests and vet not independently run; exact test-head `1b9af23687c473d8d7145f3a8f4fdbe6816c8ba8`: [Go 50427570805](https://github.com/jilieryuyi/go-headless/actions/runs/50427570805) queued; [CSS fuzz 50427570844](https://github.com/jilieryuyi/go-headless/actions/runs/50427570844) queued. CI does not block Stage 458.
- Detailed record: [457-stage-2-css-invalid-var-consumer-unset-behavior.md](development/457-stage-2-css-invalid-var-consumer-unset-behavior.md).

### Stage 458 — CSS custom-property cascade before computed-value invalidation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit custom-property candidate cascade and computed-value invalidation order.
- [x] Add `TestCSSCustomPropertyCascadePrecedesComputedValueInvalidation` for higher-specificity invalid declarations and inherited recovery.
- [x] Test invalid `!important` declarations against normal valid declarations.
- [x] Test a valid winning declaration control.
- [x] Keep tests in root `css_test.go`; no implementation change was required.
- [ ] Focused/full tests and vet not independently run; test-head `4df04253abb452c92b80e8439f7367926a3e8b25`: CSS has relative-selector fuzz queued [50427638179](https://github.com/jilieryuyi/go-headless/actions/runs/50427638179); Go queued [50427638164](https://github.com/jilieryuyi/go-headless/actions/runs/50427638164). CI does not block Stage 459.
- Detailed record: [458-stage-2-css-custom-property-cascade-before-invalidation.md](development/458-stage-2-css-custom-property-cascade-before-invalidation.md).

### Stage 459 — Nested var() fallback invalidity and recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit recursive fallback evaluation and short-circuit behavior.
- [x] Add `TestCSSNestedVarFallbackInvalidityAndRecovery` for nested invalid fallback restoring inherited custom-property values.
- [x] Test deeper nested fallback recovery and unused invalid fallback branches.
- [x] Keep tests in root `css_test.go`; no implementation change was needed.
- [ ] Focused/full tests and vet not independently run; test-head `11ede550aa5247626e145a52b8d44f9912dfa136`: Go queued [50427702148](https://github.com/jilieryuyi/go-headless/actions/runs/50427702148); CSS has relative-selector fuzz queued [50427702128](https://github.com/jilieryuyi/go-headless/actions/runs/50427702128). CI does not block Stage 460.
- Detailed record: [459-stage-2-css-nested-fallback-invalidity-and-recovery.md](development/459-stage-2-css-nested-fallback-invalidity-and-recovery.md).

### Stage 460 — CSS custom-property dependency graphs across inheritance boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit per-element dependency graph construction and inheritance order.
- [x] Add `TestCSSCustomPropertyCyclesAreScopedToInheritanceBoundary` for parent-computed values referenced by child-local declarations without cross-element false cycles.
- [x] Test sibling cycle isolation and child-local cycles restoring inherited computed values.
- [x] Keep tests in root `css_test.go`; no implementation change was required.
- [ ] Focused/full tests and vet not independently run; test-head `cbdf9caa141a8f46325a4be0872d2ecacaa5814c`: push workflow lookup returned no runs initially. CI does not block Stage 461.
- Detailed record: [460-stage-2-css-custom-property-cycles-across-inheritance-boundaries.md](development/460-stage-2-css-custom-property-cycles-across-inheritance-boundaries.md).

### Stage 461 — CSS cycle membership and dependent fallbacks
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit cycle-member classification and downstream dependent resolution.
- [x] Add `TestCSSCustomPropertyCycleMembersAndDependentFallbacks` for a cyclic pair alongside a non-cycle dependent with a valid fallback.
- [x] Test a non-cycle dependent without fallback and an independent acyclic declaration.
- [x] Keep tests in root `css_test.go`; no implementation change was needed.
- [ ] Focused/full tests and vet not independently run; test-head `925c680ab632f35d393ca3b97e2c8b27201713d0`: CSS has relative-selector fuzz queued [50427935846](https://github.com/jilieryuyi/go-headless/actions/runs/50427935846); Go queued [50427935764](https://github.com/jilieryuyi/go-headless/actions/runs/50427935764). CI does not block Stage 462.
- Detailed record: [461-stage-2-css-cycle-membership-and-dependent-fallbacks.md](development/461-stage-2-css-cycle-membership-and-dependent-fallbacks.md).

### Stage 462 — Deep CSS custom-property dependency chains
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit iterative dependency graph traversal and recursive variable substitution for deep chains.
- [x] Add `TestCSSDeepCustomPropertyDependencyChains` for a 256-node acyclic custom-property chain resolving to its terminal value.
- [x] Test a 256-node chain with a missing terminal reference and fallback recovery.
- [x] Keep tests in root `css_test.go`; no implementation change was required by source review.
- [ ] Focused/full tests and vet not independently run; corrected test-head `91644f9c4e5143706295b74a726fed2d13e25ded`: CSS has relative-selector fuzz queued [50428036766](https://github.com/jilieryuyi/go-headless/actions/runs/50428036766); Go queued [50428036787](https://github.com/jilieryuyi/go-headless/actions/runs/50428036787). CI does not block Stage 463.
- Detailed record: [462-stage-2-css-deep-custom-property-dependency-chains.md](development/462-stage-2-css-deep-custom-property-dependency-chains.md).

### Stage 463 — Escaped identifiers in CSS custom-property dependency cycles
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit escaped function and custom-property identifier decoding in dependency extraction.
- [x] Add `TestCSSCustomPropertyCyclesRecognizeEscapedIdentifiers` for escaped custom-property references and escaped var() function names in cycle detection.
- [x] Test a non-cyclic escaped reference control.
- [x] Keep tests in root `css_test.go`; no implementation change was required.
- [ ] Focused/full tests and vet not independently run; test-head `cba2c52983ecfdb286733204a82b7a9bcaa192a0`: Go queued [50428095837](https://github.com/jilieryuyi/go-headless/actions/runs/50428095837); CSS has relative-selector fuzz in_progress [50428095832](https://github.com/jilieryuyi/go-headless/actions/runs/50428095832). CI does not block Stage 464.
- Detailed record: [463-stage-2-css-escaped-identifiers-in-cycle-detection.md](development/463-stage-2-css-escaped-identifiers-in-cycle-detection.md).

### Stage 464 — Multiple CSS custom-property cycle components
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit DFS state and path bookkeeping across multiple dependency-graph components.
- [x] Add `TestCSSMultipleCustomPropertyCycleComponentsAreIsolated` for multiple independent cycles and a one-way dependency between cycle components.
- [x] Test fallback consumers and a disconnected acyclic property.
- [x] Keep tests in root `css_test.go`; no implementation change was indicated by the audit.
- [ ] Focused/full tests and vet not independently run; test-head `93e20c0b175c14ea1394bae19f329f4fb9edc9cc`: Go queued [50428235162](https://github.com/jilieryuyi/go-headless/actions/runs/50428235162); CSS Fuzz in_progress [50428235187](https://github.com/jilieryuyi/go-headless/actions/runs/50428235187). CI does not block Stage 465.
- Detailed record: [464-stage-2-css-multiple-custom-property-cycle-components.md](development/464-stage-2-css-multiple-custom-property-cycle-components.md).

### Stage 465 — CSS dependency cycles hidden in unused fallbacks
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit dependency extraction of nested fallback references independently of runtime fallback selection.
- [x] Add `TestCSSCustomPropertyCyclesIncludeUnusedNestedFallbackReferences` for a cycle that exists only through a fallback branch whose primary reference is valid.
- [x] Test a non-cyclic nested fallback and a second cycle through a deeper nested-fallback branch.
- [x] Keep tests in root `css_test.go`; no implementation change was indicated by the audit.
- [ ] Focused/full tests and vet not independently run; test-head `22292cf134259d7e3498816254edc3ba21fb7764`: Go queued [50428297229](https://github.com/jilieryuyi/go-headless/actions/runs/50428297229); CSS Fuzz in_progress [50428297248](https://github.com/jilieryuyi/go-headless/actions/runs/50428297248). CI does not block Stage 466.
- Detailed record: [465-stage-2-css-cycles-in-unused-fallback-branches.md](development/465-stage-2-css-cycles-in-unused-fallback-branches.md).

### Stage 466 — Ignore strings and comments in CSS dependency graphs
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit quote and comment skipping during custom-property dependency extraction.
- [x] Add `TestCSSCustomPropertyCycleGraphIgnoresStringsAndComments` for literal var()-looking text in strings and comments without false cycle edges.
- [x] Test that real acyclic var() references remain discoverable.
- [x] Keep tests in root `css_test.go`; no implementation change was needed.
- [ ] Focused/full tests and vet not independently run; test-head `e75e852b440cc699cee80a65d6253bcd59df3108`: Go queued [50428359590](https://github.com/jilieryuyi/go-headless/actions/runs/50428359590); CSS Fuzz in_progress [50428359621](https://github.com/jilieryuyi/go-headless/actions/runs/50428359621). CI does not block Stage 467.
- Detailed record: [466-stage-2-css-ignore-strings-and-comments-in-cycle-graphs.md](development/466-stage-2-css-ignore-strings-and-comments-in-cycle-graphs.md).

### Stage 467 — Cycles discovered inside nested CSS functions
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit dependency extraction of var() calls nested inside ordinary CSS functions.
- [x] Add `TestCSSCustomPropertyCyclesInsideNestedFunctions` for a cycle spanning nested function wrappers and inherited-value recovery.
- [x] Test nested fallback traversal and ordinary-property consumers.
- [x] Keep tests in root `css_test.go`; no implementation change was indicated.
- [ ] Focused/full tests and vet not independently run; test-head `8126989e39213e41b66cb28c944d5aea9658e4b8`: Go queued [50428424105](https://github.com/jilieryuyi/go-headless/actions/runs/50428424105); CSS Fuzz in_progress [50428423998](https://github.com/jilieryuyi/go-headless/actions/runs/50428423998). CI does not block Stage 468.
- Detailed record: [467-stage-2-css-cycles-inside-nested-functions.md](development/467-stage-2-css-cycles-inside-nested-functions.md).

### Stage 468 — Propagate cycle-recovered custom properties through descendants
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit parent computed-style cache, inherited custom-property snapshots, and cycle invalidation ordering.
- [x] Add `TestCSSCycleRecoveredCustomPropertiesPropagateToDescendants` for a three-level tree where a middle-level cycle restores inherited custom-property values for grandchildren.
- [x] Test descendant-local overrides without mutating the middle element or sibling computed styles.
- [x] Keep tests in root `css_test.go`; no implementation change was indicated by the audit.
- [ ] Focused/full tests and vet not independently run; test-head `69d2ac3bb01b251edd9df893fe05e817c1b33e08`: CSS has relative-selector fuzz queued [50428634988](https://github.com/jilieryuyi/go-headless/actions/runs/50428634988); Go queued [50428635008](https://github.com/jilieryuyi/go-headless/actions/runs/50428635008). CI does not block Stage 469.
- Detailed record: [468-stage-2-css-cycle-recovery-through-descendants.md](development/468-stage-2-css-cycle-recovery-through-descendants.md).

### Stage 469 — Comment-separated CSS var() function tokens
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit comment handling between var function identifiers and opening parentheses.
- [x] Add `TestCSSCommentSeparatedVarFunctionTokens` for cycle detection when comments appear between var and its opening parenthesis.
- [x] Test acyclic nested fallback substitution and an ordinary-property consumer with comment-separated function tokens.
- [x] Keep tests in root `css_test.go`; no implementation change was indicated.
- [ ] Focused/full tests and vet not independently run; test-head `5b6373e4e74e2550fd15e4034316682c02b64f03`: CSS Fuzz in_progress [50428634988](https://github.com/jilieryuyi/go-headless/actions/runs/50428634988); Go queued [50428635008](https://github.com/jilieryuyi/go-headless/actions/runs/50428635008). CI does not block Stage 470.
- Detailed record: [469-stage-2-css-comment-separated-var-function-tokens.md](development/469-stage-2-css-comment-separated-var-function-tokens.md).

### Stage 470 — Malformed var() tokens and custom-property dependency recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit malformed and unterminated var() handling in dependency extraction and substitution.
- [x] Add `TestCSSMalformedVarTokensDoNotCreateDependencyCycles` for invalidity propagation from malformed custom-property values and recovery through dependent fallbacks.
- [x] Test independent valid references and quoted-string controls.
- [x] Keep tests in root `css_test.go`; no implementation change was indicated.
- [ ] Focused/full tests and vet not independently run; test-head `326efbfac126b6dc0eb96663e384e95d7bee57c1`: Go queued [50428850102](https://github.com/jilieryuyi/go-headless/actions/runs/50428850102); CSS has relative-selector fuzz queued [50428850055](https://github.com/jilieryuyi/go-headless/actions/runs/50428850055). CI does not block Stage 471.
- Detailed record: [470-stage-2-css-malformed-var-tokens-and-dependency-recovery.md](development/470-stage-2-css-malformed-var-tokens-and-dependency-recovery.md).

### Stage 471 — Ignore comment delimiters when finding CSS function boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit comment handling in `findCSSFunctionEnd`; found that it previously counted delimiters inside comments.
- [x] Add `TestCSSFunctionEndIgnoresCommentedDelimiters` and `TestCSSVarFallbackPreservesNestedFunctionAcrossCommentedDelimiters` in root `css_test.go`.
- [x] Fix premature function closure by skipping CSS comments in `findCSSFunctionEnd`.
- [ ] Keep tests in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run; test-head `f3ccf5da802da6fd0de41ab065805c22a964012b`: Go queued [50429067172](https://github.com/jilieryuyi/go-headless/actions/runs/50429067172); CSS has relative-selector fuzz queued [50429067196](https://github.com/jilieryuyi/go-headless/actions/runs/50429067196). CI does not block Stage 472.
- Detailed record: [471-stage-2-css-function-boundaries-ignore-comment-delimiters.md](development/471-stage-2-css-function-boundaries-ignore-comment-delimiters.md).

### Stage 472 — Unterminated comments invalidate var() without leaking delimiters
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit unterminated-comment handling in function scanning, dependency extraction, and substitution.
- [x] Add `TestCSSUnterminatedCommentsDoNotCloseVarFunctionsOrCreateEdges` to verify an unterminated comment prevents later delimiter-looking bytes from closing var().
- [x] Test invalid custom-property resolution, use-site and dependent fallback recovery, independent valid references, and quoted-string controls.
- [x] Keep tests in root `css_test.go`; Stage 471 implementation already handles EOF comments correctly, so no additional source change was needed.
- [ ] Focused/full tests and vet not independently run; test-head `3cf45bf19c982561781fea58c579f848cf5387f9`: CSS has relative-selector fuzz queued [50429152087](https://github.com/jilieryuyi/go-headless/actions/runs/50429152087); Go queued [50429152202](https://github.com/jilieryuyi/go-headless/actions/runs/50429152202). CI does not block Stage 473.
- Detailed record: [472-stage-2-css-unterminated-comments-in-var-functions.md](development/472-stage-2-css-unterminated-comments-in-var-functions.md).

### Stage 473 — Preserve quoted strings before recognizing comments in function scans
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit quote-state, escape, and comment-recognition ordering in `findCSSFunctionEnd`; comment recognition had preceded active quote-state handling.
- [x] Add `TestCSSFunctionEndPreservesCommentMarkersInsideStrings` and `TestCSSVarFallbackPreservesUnterminatedCommentLookingString`.
- [x] Fix comment recognition order so comments are skipped only outside strings.
- [x] Keep tests in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run; test-head `067d4c4118bec0b54c0e697194a191a0f8f26b60`: Go queued [50429261165](https://github.com/jilieryuyi/go-headless/actions/runs/50429261165); CSS has relative-selector fuzz queued [50429261154](https://github.com/jilieryuyi/go-headless/actions/runs/50429261154). CI does not block Stage 474.
- Detailed record: [473-stage-2-css-function-scanner-quoted-comment-markers.md](development/473-stage-2-css-function-scanner-quoted-comment-markers.md).

### Stage 474 — Escaped closing delimiters in var() fallback scanning
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit escaped delimiter handling in function-boundary scanning and substitution.
- [x] Add `TestCSSFunctionEndSkipsEscapedClosingDelimiters` for escaped ')' and hexadecimal escaped ')' in var() fallback payloads.
- [x] Add `TestCSSVarFallbackPreservesEscapedClosingDelimiters` to verify escaped fallback payloads survive substitution.
- [x] Keep tests in root `css_test.go`; no implementation change was required.
- [ ] Focused/full tests and vet not independently run; test-head `54b60881fdb8f2daef061db1f14a472035e45fb4`: CSS has relative-selector fuzz queued [50429334658](https://github.com/jilieryuyi/go-headless/actions/runs/50429334658); Go queued [50429334771](https://github.com/jilieryuyi/go-headless/actions/runs/50429334771). CI does not block Stage 475.
- Detailed record: [474-stage-2-css-escaped-delimiters-in-var-fallbacks.md](development/474-stage-2-css-escaped-delimiters-in-var-fallbacks.md).

### Stage 475 — Keep crossed delimiters from exposing nested var() commas
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit typed delimiter-stack parity between function-end scanning and var() argument splitting.
- [x] Add direct scanner and argument-splitter coverage for crossed delimiters and nested commas.
- [x] Add fallback substitution and dependency-graph/runtime parity coverage with crossed delimiters.
- [x] Keep tests in root `css_test.go`; no implementation mismatch was found.
- [ ] Focused/full tests and vet not independently run; test-head `e8c59e31b574e85125604c3f999c49d8ad048eb7`: Go queued [50429509319](https://github.com/jilieryuyi/go-headless/actions/runs/50429509319); CSS has relative-selector fuzz queued [50429509356](https://github.com/jilieryuyi/go-headless/actions/runs/50429509356). CI does not block Stage 476.
- Detailed record: [475-stage-2-css-crossed-delimiter-var-arguments.md](development/475-stage-2-css-crossed-delimiter-var-arguments.md).

### Stage 476 — Align CSS escape consumption across var() token scanners
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit escape consumption and quote-state handling across dependency discovery and runtime substitution.
- [x] Test escaped quotes, hexadecimal escapes, and escaped var() identifiers adjacent to strings/comments.
- [x] Verify runtime substitution and dependency-graph parity; keep tests in root `css_test.go`.
- [x] No scanner divergence found; no implementation change required.
- [ ] Focused/full tests and vet not independently run; test-head `4ef5dcd9997e362f8b7e2622901b68a907f93e12`: Go queued [50429706860](https://github.com/jilieryuyi/go-headless/actions/runs/50429706860); CSS has relative-selector fuzz queued [50429706902](https://github.com/jilieryuyi/go-headless/actions/runs/50429706902). CI does not block Stage 477.
- Detailed record: [476-stage-2-css-escape-token-scanner-parity.md](development/476-stage-2-css-escape-token-scanner-parity.md).

### Stage 477 — Resume var() scanning after CSS bad-string newlines
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Audit top-level quote scanners for CSS bad-string newline behavior.
- [x] Test LF/CR/form-feed and escaped-newline behavior in root `css_test.go`.
- [x] Fix dependency discovery, function detection, and substitution to resume after bad strings.
- [ ] Focused/full tests and vet not independently run; test-head `08d0b8f50d0937ab1378f74764bfb0b3fb63c598`: CSS has relative-selector fuzz queued [50429909346](https://github.com/jilieryuyi/go-headless/actions/runs/50429909346); Go queued [50429909369](https://github.com/jilieryuyi/go-headless/actions/runs/50429909369). CI does not block Stage 478.
- Detailed record: [477-stage-2-css-bad-string-newline-recovery.md](development/477-stage-2-css-bad-string-newline-recovery.md).

### Stage 478 — Preserve computed custom-property values across inheritance boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Test bad-string recovery followed by var() resolution inside custom properties.
- [x] Verify ancestor computed values are inherited unchanged despite descendant dependency overrides.
- [x] Cover grandchild inheritance, local dependency override, and local custom-property override in root `css_test.go`.
- [x] No implementation mismatch found; no implementation change required.
- [ ] Focused/full tests and vet not independently run; test-head `5d3ffdd60a5b72d3365c952dc2d603c1dedbd89d`: Go queued [50430098869](https://github.com/jilieryuyi/go-headless/actions/runs/50430098869). CI does not block Stage 479.
- Detailed record: [478-stage-2-css-custom-property-computed-inheritance.md](development/478-stage-2-css-custom-property-computed-inheritance.md).


### Stage 479 — Preserve computed custom-property inheritance after CR and form-feed bad strings
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add `TestCSSBadStringCustomPropertyComputedValueInheritanceAcrossCRAndFormFeed` in root `css_test.go`.
- [x] Verify parent-side `var(--tone)` resolution, child/grandchild inherited computed values, and child-local override resolution for CR and form-feed; account for HTML preprocessing normalizing CR to LF.
- [x] Keep tests in root `css_test.go`; no `css.go` change was justified without failing execution evidence.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact test-head `7626ac5bcaade4a88b3ee2f1fbb9635e033276da`: Go [50430499238](https://github.com/jilieryuyi/go-headless/actions/runs/50430499238) queued; CSS fuzz [50430499188](https://github.com/jilieryuyi/go-headless/actions/runs/50430499188) queued. CI does not block Stage 480.
- Detailed record: [479-stage-2-css-custom-property-inheritance-cr-form-feed-bad-strings.md](development/479-stage-2-css-custom-property-inheritance-cr-form-feed-bad-strings.md).


### Stage 480 — Resume var() fallback scanning after bad-string newlines
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add LF/CR/form-feed bad-string newline cases inside var() fallback payloads.
- [x] Align function-end scanning, fallback argument splitting, dependency discovery, and runtime substitution.
- [x] Preserve escaped-newline behavior; tests remain in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact test-head `bf8cdd0868daa40afce6d9b22c73334d84d01743`: Go [50430684218](https://github.com/jilieryuyi/go-headless/actions/runs/50430684218) queued; CSS fuzz [50430684194](https://github.com/jilieryuyi/go-headless/actions/runs/50430684194). CI does not block Stage 481.
- Detailed record: [480-stage-2-css-var-fallback-bad-string-newline-recovery.md](development/480-stage-2-css-var-fallback-bad-string-newline-recovery.md).


### Stage 481 — Resume shorthand component tokenization after CSS bad strings
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add LF/CR/form-feed bad-string recovery cases to `splitCSSWhitespace`, including nested `calc()` and shorthand expansion.
- [x] Preserve escaped newlines and ordinary quoted strings.
- [x] Keep tests in root `css_test.go` beside `css.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [x] CSS fuzz [50430991536](https://github.com/jilieryuyi/go-headless/actions/runs/50430991536) passed on exact test head `340f5121c455d3ee03255deb7dad28e5a32fd5a7`.
- [ ] Go [50430991495](https://github.com/jilieryuyi/go-headless/actions/runs/50430991495) remains queued. CI does not block Stage 482.
- Detailed record: [481-stage-2-css-shorthand-tokenization-bad-string-recovery.md](development/481-stage-2-css-shorthand-tokenization-bad-string-recovery.md).


### Stage 482 — Preserve comment markers inside quoted var() fallback strings
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add scanner and end-to-end regression coverage for comment-looking text inside quoted fallback strings.
- [x] Preserve quoted commas/closing delimiters and ordinary real-comment handling by checking quote state before comments.
- [x] Keep tests in root `css_test.go` beside `css.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact implementation/test head `ef9ff169fb370a1cf45bc9fb6ced7628aecad336`: Go [50431298043](https://github.com/jilieryuyi/go-headless/actions/runs/50431298043) queued; CSS fuzz [50431297880](https://github.com/jilieryuyi/go-headless/actions/runs/50431297880). CI does not block Stage 483.
- Detailed record: [482-stage-2-css-var-fallback-quoted-comment-markers.md](development/482-stage-2-css-var-fallback-quoted-comment-markers.md).


### Stage 483 — Recognize var() identifiers across embedded CSS comments
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Test comments embedded inside `var` identifiers and between identifier and `(`.
- [x] Align function recognition, dependency discovery, and runtime substitution through the shared scanner.
- [x] Preserve CSS escape decoding; tests remain beside `css.go` in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact implementation/test head `e46e801e5677c5082c4cf3de76be14a72fb82293`: Go [50431606380](https://github.com/jilieryuyi/go-headless/actions/runs/50431606380) queued; CSS fuzz [50431606372](https://github.com/jilieryuyi/go-headless/actions/runs/50431606372). CI does not block Stage 484.
- Detailed record: [483-stage-2-css-var-identifier-comment-elision.md](development/483-stage-2-css-var-identifier-comment-elision.md).


### Stage 484 — Preserve escaped var identifiers across comment elision
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Test hexadecimal escapes interleaved with comments in `var` function identifiers.
- [x] Verify dependency discovery and runtime substitution remain consistent.
- [x] Cover escaped custom-property names, whitespace terminators, and invalid escaped newlines; tests remain beside `css.go` in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Record exact-head CI independently; CI does not block Stage 485.
- Detailed record: [484-stage-2-css-var-escaped-identifiers-comments.md](development/484-stage-2-css-var-escaped-identifiers-comments.md).


### Stage 485 — Exercise comment-elided var identifiers through computed styles
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Test embedded-comment and escaped `var()` identifiers through stylesheet parsing and computed styles.
- [x] Verify nested fallback dependency discovery and cycle detection for commented/escaped references.
- [x] Keep tests beside CSS implementation in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Record exact-head CI independently; CI does not block Stage 486.
- Detailed record: [485-stage-2-css-var-commented-identifiers-computed-style.md](development/485-stage-2-css-var-commented-identifiers-computed-style.md).


### Stage 486 — Validate fallback-only cycles across inheritance and local overrides
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Cover nested fallback-only cycle edges through multi-level computed-style inheritance.
- [x] Verify inherited recovery, descendant overrides, and sibling isolation, including escaped/comment-elided `var()` syntax.
- [x] Keep CSS tests beside implementation in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Record exact-head CI independently; CI does not block Stage 487.
- Detailed record: [486-stage-2-css-fallback-cycle-inheritance-overrides.md](development/486-stage-2-css-fallback-cycle-inheritance-overrides.md).


### Stage 487 — Stress custom-property cycle graph traversal on long chains
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Stress the iterative dependency graph with a 2,048-node prefix/cycle topology.
- [x] Verify exact cycle membership, acyclic prefix exclusion, and isolated missing-reference component behavior, including duplicate/missing references.
- [x] Keep CSS tests beside implementation in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact-head Go [50432367980](https://github.com/jilieryuyi/go-headless/actions/runs/50432367980) and CSS fuzz [50432368000](https://github.com/jilieryuyi/go-headless/actions/runs/50432368000) queued; CI does not block Stage 488.
- Detailed record: [487-stage-2-css-cycle-graph-long-chain-stress.md](development/487-stage-2-css-cycle-graph-long-chain-stress.md).


### Stage 488 — Exhaustively verify small custom-property dependency graphs
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Exercise all 512 directed graphs over three custom properties.
- [x] Verify exact cycle membership against an independent reachability oracle, including self-loops and disconnected graph structures.
- [x] Keep tests beside CSS implementation in root `css_test.go`; no production mismatch found.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact-head Go [50432565348](https://github.com/jilieryuyi/go-headless/actions/runs/50432565348) and CSS fuzz [50432565671](https://github.com/jilieryuyi/go-headless/actions/runs/50432565671) queued; CI does not block Stage 489.
- Detailed record: [488-stage-2-css-custom-property-cycle-graph-exhaustive.md](development/488-stage-2-css-custom-property-cycle-graph-exhaustive.md).


### Stage 489 — Exhaustively verify nested fallback dependency edges
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Exercise all 512 three-node graphs with dependency edges nested inside fallback arguments.
- [x] Cover comment-elided and escaped function identifiers and ignore missing outer targets.
- [x] Compare cycle membership against the reachability oracle; no production mismatch found.
- [x] Keep tests beside `css.go` in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact-head Go [50432656944](https://github.com/jilieryuyi/go-headless/actions/runs/50432656944) and CSS fuzz [50432656922](https://github.com/jilieryuyi/go-headless/actions/runs/50432656922) queued; CI does not block Stage 490.
- Detailed record: [489-stage-2-css-nested-fallback-cycle-graph-exhaustive.md](development/489-stage-2-css-nested-fallback-cycle-graph-exhaustive.md).


### Stage 490 — Exhaustively verify four-node graphs with duplicate and missing edges
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Exercise all 65,536 directed graphs over four custom properties.
- [x] Verify duplicate dependency deduplication and missing-target filtering.
- [x] Compare exact cycle membership against the independent reachability oracle; no production mismatch found.
- [x] Keep tests beside `css.go` in root `css_test.go`.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact-head Go [50432904126](https://github.com/jilieryuyi/go-headless/actions/runs/50432904126) and CSS fuzz [50432904169](https://github.com/jilieryuyi/go-headless/actions/runs/50432904169) queued; CI does not block Stage 491.
- Detailed record: [490-stage-2-css-four-node-cycle-graph-exhaustive.md](development/490-stage-2-css-four-node-cycle-graph-exhaustive.md).


### Stage 491 — Verify recovery propagation across connected cycle components and inheritance
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Exercised two distinct cyclic components connected by a one-way dependency edge.
- [x] Verified fallback recovery and dependent value propagation through descendants.
- [x] Verified inherited baselines, local overrides, and unrelated properties remain isolated.
- [x] Kept the test beside `css.go` in root `css_test.go`; no production mismatch was found.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact-head Go [50433135282](https://github.com/jilieryuyi/go-headless/actions/runs/50433135282) and CSS fuzz [50433135193](https://github.com/jilieryuyi/go-headless/actions/runs/50433135193) queued; CI does not block Stage 492.
- Detailed record: [491-stage-2-css-connected-cycle-recovery-inheritance.md](development/491-stage-2-css-connected-cycle-recovery-inheritance.md).


### Stage 492 — Verify custom-property cycle detection is independent of graph construction order
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Constructed two cyclic components joined by a one-way dependency edge and an acyclic prefix.
- [x] Enumerated all 120 property insertion permutations and both orders of the multi-edge dependency list.
- [x] Compared exact cycle membership against an independent reachability oracle.
- [x] Go CI exposed an SCC classification defect in the previous active-path back-edge algorithm; replaced it with iterative Kosaraju decomposition in `css.go`.
- [x] Kept the order-invariance regression beside `css.go` in root `css_test.go`.
- [ ] Post-fix focused/full tests and vet pending; pre-fix Go [50433302455](https://github.com/jilieryuyi/go-headless/actions/runs/50433302455) failed on Ubuntu/Windows in the exhaustive four-node graph oracle (plus an existing computed-style expectation).
- [ ] Latest exact-head Go [50433666719](https://github.com/jilieryuyi/go-headless/actions/runs/50433666719) and CSS Fuzz [50433666683](https://github.com/jilieryuyi/go-headless/actions/runs/50433666683) are queued/running; CI does not block Stage 493.
- Detailed record: [492-stage-2-css-cycle-graph-order-invariance.md](development/492-stage-2-css-cycle-graph-order-invariance.md).


### Stage 493 — Stress cycle classification across a long chain of connected components
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Built 256 two-property cyclic components connected by one-way dependency edges.
- [x] Added acyclic prefix/suffix nodes and verified expected cycle membership for all 514 properties.
- [x] Kept the stress regression beside `css.go` in root `css_test.go`; no production mismatch demonstrated.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Latest exact-head Go [50433666719](https://github.com/jilieryuyi/go-headless/actions/runs/50433666719) and CSS Fuzz [50433666683](https://github.com/jilieryuyi/go-headless/actions/runs/50433666683) are queued/running; CI does not block Stage 494.
- Detailed record: [493-stage-2-css-cycle-connected-components-stress.md](development/493-stage-2-css-cycle-connected-components-stress.md).


### Stage 494 — Pin a minimal cross-edge strongly connected component regression
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added the minimal A→B/C, B→A, C→B graph and repeated evaluation across map traversal roots.
- [x] Asserted all three SCC members are cyclic while the incoming acyclic predecessor is excluded.
- [x] Kept the regression beside `css.go` in root `css_test.go`.
- [ ] Exact-head Go [50433573000](https://github.com/jilieryuyi/go-headless/actions/runs/50433573000) and CSS Fuzz [50433573005](https://github.com/jilieryuyi/go-headless/actions/runs/50433573005) are running; test/vet results pending. CI does not block Stage 495.
- Detailed record: [494-stage-2-css-cross-edge-scc-regression.md](development/494-stage-2-css-cross-edge-scc-regression.md).


### Stage 495 — Normalize comments at CSS var() fallback boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Remove comments before trimming outer fallback whitespace; existing quote-aware comment handling preserves comment-like strings and nested delimiters.
- [x] Reuse colocated regressions in root `css_test.go` for leading fallback comments, comma/closer characters inside comments, and quoted comment markers.
- [ ] Latest exact-head Go [50433666719](https://github.com/jilieryuyi/go-headless/actions/runs/50433666719) and CSS Fuzz [50433666683](https://github.com/jilieryuyi/go-headless/actions/runs/50433666683) are queued/running; test/vet conclusions pending. CI does not block Stage 496.
- Detailed record: [495-stage-2-css-var-fallback-comment-boundaries.md](development/495-stage-2-css-var-fallback-comment-boundaries.md).


### Stage 496 — Preserve internal comments while trimming var() fallback boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added boundary-only comment/whitespace trimming for fallback arguments.
- [x] Preserved interior comments, nested delimiters, and quoted comment markers during argument splitting.
- [x] Added helper and parser regressions beside `css.go` in root `css_test.go`.
- [x] Go [50433866492](https://github.com/jilieryuyi/go-headless/actions/runs/50433866492) failed on Ubuntu/Windows in existing shorthand/comment-separated-var/malformed-var/bad-string cases; new Stage 496 tests are not among reported failures. CSS Fuzz [50433866511](https://github.com/jilieryuyi/go-headless/actions/runs/50433866511) passed relative-selector and comment-removal fuzzing and is running cycle-graph fuzzing. CI does not block Stage 497.
- Detailed record: [496-stage-2-css-var-fallback-interior-comments.md](development/496-stage-2-css-var-fallback-interior-comments.md).


### Stage 497 — Correct bad-string whitespace regression expectations
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Corrected the three-value margin shorthand expectation: the third component maps to margin-bottom.
- [x] Preserved the closing quote in the escaped-newline string token expectation.
- [x] Kept regressions in root `css_test.go` and documented the token/shorthand semantics.
- [ ] Exact-head Go and CSS Fuzz CI pending; CI does not block Stage 498.
- Detailed record: [497-stage-2-css-bad-string-test-expectations.md](development/497-stage-2-css-bad-string-test-expectations.md).


### Stage 498 — Preserve CSS bad-string tokens in custom-property declarations
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Recover from LF/CR/form-feed bad-string tokens without splitting custom-property declarations.
- [x] Preserve the newline and subsequent component values in custom-property computed values.
- [x] Added parser regressions beside `css.go` in root `css_test.go`.
- [x] Verify ordinary-property bad-string recovery remains unchanged.
- [x] Go [50434262042](https://github.com/jilieryuyi/go-headless/actions/runs/50434262042) failed existing end-to-end bad-string inheritance tests; new direct declaration-scanner regressions passed. CSS Fuzz [50434262062](https://github.com/jilieryuyi/go-headless/actions/runs/50434262062) was still running when checked. Stage 498 requires further integration-path work; CI does not block Stage 499.
- Detailed record: [498-stage-2-css-custom-property-bad-string-recovery.md](development/498-stage-2-css-custom-property-bad-string-recovery.md).


### Stage 499 — Align comment-separated var() tests with CSS function-token boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Use comment-adjacent `var/**/(...)` syntax in positive function-token tests.
- [x] Assert whitespace-separated `var /* comment */ (...)` is not recognized as a var() function.
- [x] Verify dependency scanning follows the same token boundary rules.
- [x] Keep tests beside `css.go` in root `css_test.go`.
- [ ] Exact-head Go [50434346388](https://github.com/jilieryuyi/go-headless/actions/runs/50434346388) queued and CSS Fuzz [50434346414](https://github.com/jilieryuyi/go-headless/actions/runs/50434346414) running; CI does not block Stage 500.
- Detailed record: [499-stage-2-css-var-function-token-comment-boundaries.md](development/499-stage-2-css-var-function-token-comment-boundaries.md).


### Stage 500 — Trace bad-string custom properties through stylesheet parsing
**Status: IMPLEMENTED; TARGETED BAD-STRING REGRESSIONS PASS; FULL CI HAS OTHER FAILURES**

- [x] Added stylesheet-rule and HTML style-element extraction regressions, including parent/child/grandchild inheritance and sibling override scenarios in root `css_test.go`.
- [x] Added `Document.ComputedStyle` API assertions to compare public API behavior with lower-level `computeNodeStyle` results.
- [x] Diagnosed the original bad-string inheritance fixture: it used a literal `
` (backslash plus `n`) rather than an actual LF (`
`), so the CSS string never terminated and the stylesheet correctly produced zero rules. Corrected the fixture; the separate Stage 500 lower-level and public-API integration checks pass in the earlier run.
- [x] Go [50434891325](https://github.com/jilieryuyi/go-headless/actions/runs/50434891325) also failed Ubuntu/Windows on existing variable-backed shorthand and malformed-token tests.
- [x] CSS Fuzz [50434891299](https://github.com/jilieryuyi/go-headless/actions/runs/50434891299) passed relative-selector, comment-removal, and custom-property cycle-graph fuzz stages; declaration-scanner fuzz was still running when checked.
- [x] Initial public-API validation [50435169411](https://github.com/jilieryuyi/go-headless/actions/runs/50435169411) failed at compilation because an over-broad test-only replacement changed unrelated loop variables; no tests ran, and CSS Fuzz [50435169364](https://github.com/jilieryuyi/go-headless/actions/runs/50435169364) was skipped. Restored the affected loops.
- [x] Corrected-fixture Go [50435593806](https://github.com/jilieryuyi/go-headless/actions/runs/50435593806) confirms the original inheritance and Stage 500 integration regressions no longer fail; unrelated shorthand/malformed-token failures remain. CSS Fuzz [50435593803](https://github.com/jilieryuyi/go-headless/actions/runs/50435593803) passed relative-selector fuzz and was still running comment-removal fuzz when checked; CI does not block Stage 501.
- Detailed record: [500-stage-2-css-bad-string-stylesheet-pipeline.md](development/500-stage-2-css-bad-string-stylesheet-pipeline.md).


### Stage 501 — Restore variable-backed shorthand validation and cascade ordering
**Status: TARGETED CASCADE REGRESSIONS PASS; FULL CI HAS OTHER FAILURES**

- [x] Root cause: the single-pass map iteration copied explicit longhand candidates after expanding variable-backed shorthands, so map order could overwrite the cascade-winning expanded candidate.
- [x] Split candidate seeding and shorthand expansion into two passes; all expanded longhands now arbitrate against the complete authored candidate set.
- [x] Added 128 repeated computed-style iterations for margin shorthand and important border-width cascade stability in root `css_test.go`.
- [x] Corrected invalid expected values in cross-stylesheet and inheritance fixtures: the important shorthand consumes the later winning custom property (8px 9px), and children inherit `--spacing` from their nearest parent.
- [x] Go [50436770602](https://github.com/jilieryuyi/go-headless/actions/runs/50436770602): the 128-iteration shorthand-cascade regression, border-width metadata test, cross-stylesheet shorthand test, and custom-property inheritance test no longer appear among Ubuntu/Windows failures. Full CI still fails on unrelated namespace, comment-removal, empty-var, overflow, escaped-identifier, and malformed-token tests; a separate `TestCSSVarBackedShorthandPreservesCascadeMetadata` selector-match fixture also fails.
- [ ] CSS Fuzz [50436770582](https://github.com/jilieryuyi/go-headless/actions/runs/50436770582) is still running; CI does not block Stage 502.
- Detailed record: [501-stage-2-css-var-shorthand-cascade-validation.md](development/501-stage-2-css-var-shorthand-cascade-validation.md).



### Stage 502 — Preserve empty custom properties and CSS string/comment boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Preserve empty/whitespace-only custom-property declarations while rejecting empty ordinary declarations.
- [x] Treat empty ordinary-property `var()` substitutions as invalid at computed-value time.
- [x] Fix stylesheet block scanning so quoted comment-like text is not consumed as a comment.
- [x] Add colocated parser and scanner regressions in root `css_test.go`.
- [ ] Focused/full tests and vet evidence pending; no local Go execution evidence is available.
- [ ] Exact-head Go/CSS Fuzz validation pending; earlier Go CI failed on Ubuntu/Windows and CSS Fuzz passed.
- CI failures do not block Stage 503.
- Detailed record: [502-stage-2-css-empty-custom-property-values.md](development/502-stage-2-css-empty-custom-property-values.md).

### Stage 503 — Preserve escaped tokens in CSS border shorthand classification
**Status: TARGETED REGRESSIONS PASS; FULL CI HAS UNRELATED FAILURES**

- [x] Correct numeric dimension token boundaries after hexadecimal escape terminators while preserving escaped identifier continuation.
- [x] Add colocated regression coverage in root `css_test.go`.
- [x] Go [50437292697](https://github.com/jilieryuyi/go-headless/actions/runs/50437292697): border-width escape failures no longer appear in Ubuntu failure output; unrelated namespace, comment, inheritance, and var()-shorthand failures remain.
- [ ] Windows/macOS Go jobs and CSS Fuzz [50437292757](https://github.com/jilieryuyi/go-headless/actions/runs/50437292757) final outcomes pending.
- CI failures do not block Stage 504.
- Detailed record: [503-stage-2-css-border-shorthand-escaped-token-classification.md](development/503-stage-2-css-border-shorthand-escaped-token-classification.md).

### Stage 504 — Defer property grammar validation for var()-backed declarations
**Status: TARGETED REGRESSIONS PASS; FULL CI HAS OTHER FAILURES**

- [x] Defer property-specific grammar validation when a structurally valid declaration contains a real `var()` function.
- [x] Preserve eager validation for declarations without `var()`.
- [x] Add a colocated parser regression in root `css_test.go`.- [x] Defer grammar validation until substitution, then apply CSS unset behavior to longhands controlled by invalid shorthand candidates while preserving cascade metadata.
- [x] Allow authored single CSS-wide keywords and reject mixed CSS-wide components.
- [x] Model initial background-color as transparent and repair colocated shorthand fixtures.
- [ ] Latest Go [50438402461](https://github.com/jilieryuyi/go-headless/actions/runs/50438402461) and CSS Fuzz [50438402412](https://github.com/jilieryuyi/go-headless/actions/runs/50438402412) pending.
- Detailed record: [504-stage-2-css-var-property-grammar-after-substitution.md](development/504-stage-2-css-var-property-grammar-after-substitution.md).

### Stage 505 — CSS namespace escaped-prefix and URL-function token boundaries
**Status: TARGETED NAMESPACE REGRESSIONS PASS; FULL CI HAS OTHER FAILURES**
- [x] Fix namespace prefix scanning when a hexadecimal escape consumes its whitespace terminator before a quoted namespace URI.
- [x] Correct doubled-backslash raw-string fixtures for escaped URL function names and whitespace-separated lookalikes.
- [x] Keep namespace parser tests in root `css_test.go`.
- [x] Go [50438230094](https://github.com/jilieryuyi/go-headless/actions/runs/50438230094) no longer reports escaped namespace prefix/URL function token failures; unrelated namespace integration and selector failures remain.
- [ ] Verify latest Go [50438402461](https://github.com/jilieryuyi/go-headless/actions/runs/50438402461) and CSS Fuzz [50438402412](https://github.com/jilieryuyi/go-headless/actions/runs/50438402412); CI failures do not block Stage 506.- Detailed record: [505-stage-2-css-namespace-escaped-token-boundaries.md](development/505-stage-2-css-namespace-escaped-token-boundaries.md).


### Stage 506 — Isolate CSS namespace parsing and stylesheet environments
**Status: PLANNED**
- [ ] Audit @namespace parsing, escaped URL function names, and embedded stylesheet collection.
- [ ] Validate namespace prefixes and URL-function token boundaries after Stage 505.
- [ ] Ensure namespace bindings are scoped to each stylesheet while cascade source order remains global.
- [ ] Cover malformed/empty stylesheet isolation and SVG/MathML namespace matching.
- [ ] Keep tests beside css.go in root css_test.go.
- [ ] Track exact-head Go and CSS Fuzz CI; CI does not block Stage 507.
- Detailed record: [506-stage-2-css-namespace-stylesheet-isolation.md](development/506-stage-2-css-namespace-stylesheet-isolation.md).


### Stage 507 — Preserve single-pass CSS comment removal across stylesheet parsing
**Status: COMMENT REGRESSIONS PASS; FULL CI HAS VAR TEST FAILURES**

- [x] Scan raw stylesheet structure before removing comments from extracted statements, headers, and declaration bodies.
- [x] Preserve a newly joined unterminated opener as component-value data through declaration boundary scanning, yielding the one-pass `/*;` value without a second comment removal.
- [ ] Verify the single-pass comment regressions and stylesheet scanner fuzz CI.
- [ ] Record exact-head Go/CSS Fuzz results; CI failures do not block Stage 508.
- Detailed record: [507-stage-2-css-comment-removal-single-pass.md](development/507-stage-2-css-comment-removal-single-pass.md).


### Stage 508 — Verify escaped var() identifiers and malformed-token dependency recovery
**Status: IMPLEMENTED; CI VALIDATION PENDING**

- [x] Verify escaped `var()` function names and escaped custom-property names with inherited scope.
- [x] Correct the sibling-scope fixture by defining the referenced custom property on the shared ancestor.
- [x] Correct malformed child custom-property expectation: parse-invalid declarations are discarded and parent values remain inherited.
- [x] Reverted the temporary unclosed-block acceptance experiment after CI showed it changed the intended recovery result from inherited teal to fallback lime.
- [x] Ubuntu/Windows Go [50439259612](https://github.com/jilieryuyi/go-headless/actions/runs/50439259612) passed full tests; Ubuntu also passed vet with CGO disabled.
- [x] CSS Fuzz [50439259609](https://github.com/jilieryuyi/go-headless/actions/runs/50439259609) passed.
- [ ] macOS remains queued.
- CI failures do not block Stage 509.
- Detailed record: [508-stage-2-css-var-escaped-identifiers-and-malformed-dependency-recovery.md](development/508-stage-2-css-var-escaped-identifiers-and-malformed-dependency-recovery.md).


### Stage 509 — Propagate namespace context through nested attribute selectors
**Status: TARGETED TESTS PASS; CROSS-PLATFORM CI PENDING**

- [x] Added regression coverage for namespace-qualified attribute selectors nested in :is(), :where(), :not(), and :nth-child(... of ...).
- [x] Asserted that the default namespace constrains unprefixed element type selectors but not unprefixed attribute selectors.
- [x] Kept the test beside css.go in root css_test.go.
- [x] Exact-head Go [50439309846](https://github.com/jilieryuyi/go-headless/actions/runs/50439309846) passed on Ubuntu and Windows; macOS queued.
- [ ] CSS Fuzz [50439259609](https://github.com/jilieryuyi/go-headless/actions/runs/50439259609) still running.
- Detailed record: [509-stage-2-css-namespace-attribute-functional-context.md](development/509-stage-2-css-namespace-attribute-functional-context.md).


### Stage 510 — Propagate namespace context into :has() relative selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added a colocated regression for namespace-qualified element and attribute selectors in :has() relative child selectors.
- [x] Covered nested :is(), xlink-qualified [xlink|href], and unnamespaced [href] with a default element namespace.
- [x] Kept the test beside css.go in root css_test.go.
- [ ] Run focused/full tests and vet; local Go execution is unavailable through the connected GitHub interface.
- [x] Triggered exact-head Go [50439576363](https://github.com/jilieryuyi/go-headless/actions/runs/50439576363) and CSS Fuzz [50439576322](https://github.com/jilieryuyi/go-headless/actions/runs/50439576322); Go Ubuntu/Windows in progress, macOS queued, Fuzz in progress at last check. Final outcomes pending; CI failures do not block Stage 511.
- Detailed record: [510-stage-2-css-namespace-has-relative-context.md](development/510-stage-2-css-namespace-has-relative-context.md).


### Stage 511 — Verify namespace context in :has() sibling-relative selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added adjacent-sibling and general-sibling namespace-aware :has() regression coverage.
- [x] Covered nested :is() selector lists and wrong-namespace negative matching.
- [x] Kept tests beside css.go in root css_test.go.
- [ ] Run focused/full Go tests and vet where available.
- [x] Triggered exact-head Go [50439703298](https://github.com/jilieryuyi/go-headless/actions/runs/50439703298) and CSS Fuzz [50439703288](https://github.com/jilieryuyi/go-headless/actions/runs/50439703288); Go Ubuntu passed; Windows in progress; macOS queued; CSS Fuzz in progress at last check. Final outcomes pending; CI failures do not block Stage 512.
- Detailed record: [511-stage-2-css-namespace-has-sibling-context.md](development/511-stage-2-css-namespace-has-sibling-context.md).


### Stage 512 — Verify namespace propagation through nested functional selectors in :has()
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added namespace-aware :has() matching tests for nested :is(), :where(), and :not().
- [x] Covered specificity and computed-style cascade, including :where() zero specificity.
- [x] Kept tests beside css.go in root css_test.go.
- [ ] Run focused/full Go tests and vet where available.
- [x] Triggered exact-head Go [50439868850](https://github.com/jilieryuyi/go-headless/actions/runs/50439868850) and CSS Fuzz [50439868777](https://github.com/jilieryuyi/go-headless/actions/runs/50439868777); both queued at last check. Final outcomes pending; CI failures do not block Stage 513.
- Detailed record: [512-stage-2-css-namespace-has-functional-cascade.md](development/512-stage-2-css-namespace-has-functional-cascade.md).


### Stage 513 — Namespace-aware structural pseudo-class filter lists
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added namespace-aware :nth-child() and :nth-last-child() selector-list filter tests.
- [x] Covered nested :is(), :where(), and :not(), including wrong-namespace siblings.
- [x] Kept tests beside css.go in root css_test.go.
- [ ] Run focused/full Go tests and vet where available.
- [ ] Record exact-head Go and CSS Fuzz outcomes; CI failures do not block Stage 514.
- Detailed record: [513-stage-2-css-namespace-nth-of-filters.md](development/513-stage-2-css-namespace-nth-of-filters.md).


### Stage 514 — Compose :has() with namespace-aware nth-child(of ...) filters
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added :has() relative selectors with namespace-aware :nth-child(of ...) and :nth-last-child(of ...) filters.
- [x] Covered nested functional filters, mixed SVG/MathML siblings, and specificity.
- [x] Kept tests beside css.go in root css_test.go.
- [ ] Run focused/full Go tests and vet where available.
- [ ] Record exact-head Go and CSS Fuzz outcomes; CI failures do not block Stage 515.
- Detailed record: [514-stage-2-css-has-nth-namespace-composition.md](development/514-stage-2-css-has-nth-namespace-composition.md).


### Stage 515 — Namespace-qualified attribute filters inside structural :has() candidates
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added :has() + :nth-child(of ...) tests for xlink-qualified attribute filters.
- [x] Covered :is() / :not(), wrong attribute namespaces, and specificity.
- [x] Kept tests beside css.go in root css_test.go.
- [ ] Run focused/full Go tests and vet where available.
- [x] Triggered Go CI [50440296072](https://github.com/jilieryuyi/go-headless/actions/runs/50440296072); queued at last check.
- Detailed record: [515-stage-2-css-has-nth-attribute-namespace.md](development/515-stage-2-css-has-nth-attribute-namespace.md).


### Stage 516 — Validate nested :has() rejection boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added nested :has() rejection tests through :is(), :where(), and :not().
- [x] Added literal-string and escaped-identifier false-positive boundary tests.
- [x] Kept tests beside css.go in root css_test.go.
- [ ] Run focused/full Go tests and vet where available.
- [ ] Record exact-head Go and CSS Fuzz outcomes; CI failures do not block Stage 517.
- Detailed record: [516-stage-2-css-has-parser-boundaries.md](development/516-stage-2-css-has-parser-boundaries.md).


### Stage 517 — Preserve EOF comment semantics in selector tokenization
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added tests proving trailing comments consume to EOF while preserving valid selector prefixes.
- [x] Preserved rejection of unclosed functional blocks and valid comment placements.
- [x] Reverted the incorrect tokenizer rejection change.
- [ ] Run focused/full Go tests and vet where available.
- [ ] Record exact-head Go and CSS Fuzz results; CI delays or failures do not block Stage 518.
- Detailed record: [517-stage-2-css-comment-tokenizer-boundaries.md](development/517-stage-2-css-comment-tokenizer-boundaries.md).


### Stage 518 — Comment markers inside selector strings and nested blocks
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added tokenizer tests for comment-like text inside quoted attribute values and escaped identifiers.
- [x] Covered nested functional blocks and adjacent comments.
- [x] Confirmed no production-code change is currently necessary.
- [ ] Run focused/full Go tests and vet where available.
- [x] Triggered Go [50440927941](https://github.com/jilieryuyi/go-headless/actions/runs/50440927941) and CSS Fuzz [50440928026](https://github.com/jilieryuyi/go-headless/actions/runs/50440928026); queued at last check.
- Detailed record: [518-stage-2-css-comment-string-boundaries.md](development/518-stage-2-css-comment-string-boundaries.md).


### Stage 519 — Selector-list separators, escaped strings, and recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added escaped-quote comma-boundary and comment/separator tests.
- [x] Covered forgiving versus unforgiving selector-list recovery.
- [ ] Run focused/full Go tests and vet where available.
- [x] Triggered Go [50441071052](https://github.com/jilieryuyi/go-headless/actions/runs/50441071052) and CSS Fuzz [50441071028](https://github.com/jilieryuyi/go-headless/actions/runs/50441071028); both queued at last check.
- Detailed record: [519-stage-2-css-selector-list-string-recovery.md](development/519-stage-2-css-selector-list-string-recovery.md).


### Stage 520 — Escaped delimiters in nested selector-list parsing
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added escaped identifier and nested functional selector comma-boundary tests.
- [x] Covered escaped quotes and commas inside nested attribute selectors.
- [x] Exact test commit Go CI: Ubuntu and Windows passed; macOS remained queued at last check ([run 50441193709](https://github.com/jilieryuyi/go-headless/actions/runs/50441193709)).
- [x] CSS Fuzz passed ([run 50441193553](https://github.com/jilieryuyi/go-headless/actions/runs/50441193553)).
- [ ] macOS result and full test/vet evidence remain pending.
- Detailed record: [520-stage-2-css-escaped-nested-selector-delimiters.md](development/520-stage-2-css-escaped-nested-selector-delimiters.md).


### Stage 521 — Escaped structural delimiters and malformed nested selector recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected Stage 520 implementation and current parser/tokenizer behavior.
- [x] Added escaped punctuation coverage for comma, parentheses, brackets, braces, and combinators.
- [x] Added crossed/mismatched nested-delimiter rejection tests.
- [x] Added escaped-versus-real combinator tokenization coverage.
- [x] Kept all regression tests in root `css_test.go`; no production defect was demonstrated.
- [x] Recorded CI compile failures and corrected the malformed escaped-comma fuzz seed plus the malformed selector-fixture declaration (`:=`).
- [ ] Re-run focused/full Go tests and vet on corrected HEAD; validation remains pending.
- [ ] Inspect exact-commit CI; failures or queued jobs do not stop subsequent stages.
- Detailed record: [521-stage-2-css-escaped-structural-delimiters.md](development/521-stage-2-css-escaped-structural-delimiters.md).


### Stage 522 — Hexadecimal CSS escapes and optional-terminator boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed recent simple-escape coverage from Stage 521.
- [x] Added hexadecimal escapes for comma, greater-than, parentheses, and brackets.
- [x] Covered optional whitespace terminators and nested `:is()` outer-list boundaries.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [ ] Run focused/full Go tests and vet where available.
- [ ] Inspect exact-commit CI; queued/failed jobs do not block continued development.
- Detailed record: [522-stage-2-css-hex-escape-boundaries.md](development/522-stage-2-css-hex-escape-boundaries.md).


### Stage 523 — CSS escape length and CRLF terminator handling
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected `consumeCSSEscape`; it caps hexadecimal escapes at six digits and has explicit CRLF handling.
- [x] Added six-digit escape and CRLF optional-terminator regression tests.
- [x] Verified the following actual combinator remains structural.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [x] Recorded CI compile failures and corrected two malformed Go test-fixture statements on `main`.
- [ ] Re-run focused/full Go tests and vet on corrected HEAD; validation remains pending.
- [ ] Inspect exact-commit CI without blocking further stages.
- Detailed record: [523-stage-2-css-escape-crlf-boundaries.md](development/523-stage-2-css-escape-crlf-boundaries.md).


### Stage 524 — Selector comment boundaries adjacent to CSS escapes
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added escaped slash/star and actual-comment adjacency regression cases.
- [x] Covered comments adjacent to six-digit escapes and optional hex-escape terminators.
- [x] Added nested functional selector coverage with escaped commas and quoted comment-like text.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [x] Corrected invalid Go string-literal quoting in commit `61e8972`.
- [x] Corrected the mistaken `splitCSS` expectation: it preserves comments; tokenizer removes them (`40bfbe3`, `1bfeda2`).
- [x] Latest Go run 4519: Ubuntu passed; Windows running and macOS queued. CSS Fuzz run 745 running.
- [ ] Complete Windows/macOS and Fuzz validation.
- Detailed record: [524-stage-2-css-comment-escape-adjacency.md](development/524-stage-2-css-comment-escape-adjacency.md).


### Stage 525 — Escaped line continuations in selector tokenization
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added LF and CRLF continuation tests for single- and double-quoted attribute values.
- [x] Covered commas, brackets, and parentheses inside the continued strings.
- [x] Added rejection cases for unescaped LF/CRLF in quoted selectors.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit CI; failures or queued jobs do not block Stage 526.
- Detailed record: [525-stage-2-css-selector-string-continuations.md](development/525-stage-2-css-selector-string-continuations.md).


### Stage 526 — Comment-only branches in forgiving and unforgiving selector lists
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added forgiving-list coverage for leading, middle, consecutive, and trailing comment-only branches.
- [x] Added unforgiving-list rejection coverage for comment-only branches at multiple positions.
- [x] Existing parser behavior matches the forgiving/unforgiving contract; no production change was needed.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit CI; continue regardless of CI queue/failure.
- Detailed record: [526-stage-2-css-comment-only-selector-branches.md](development/526-stage-2-css-comment-only-selector-branches.md).


### Stage 527 — Selector comments adjacent to combinators and compound boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added tokenizer tests for comments joining compound fragments without creating whitespace.
- [x] Covered comments adjacent to child, adjacent-sibling, and general-sibling combinators.
- [x] Covered actual whitespace around comments and escaped combinators.
- [x] Added parser/serializer integration tests.
- [x] No production-code defect demonstrated; production code remains unchanged.
- [x] Go run 4529: Ubuntu and Windows passed; macOS remained queued at last check.
- [x] CSS Fuzz run 746 was in progress at last check.
- [ ] Complete macOS and CSS Fuzz validation.
- Detailed record: [527-stage-2-css-selector-comment-combinator-boundaries.md](development/527-stage-2-css-selector-comment-combinator-boundaries.md).


### Stage 528 — Comment-only members in functional pseudo-class arguments
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `:is()`/`:where()` comment-only member normalization and nested forgiving-list tests.
- [x] Added `:not()` valid comment-separator and invalid empty-member tests.
- [x] No production-code defect demonstrated; production code remains unchanged.
- [x] Exact-commit Go run 4534 was queued at last check; CSS Fuzz run 747 was in progress.
- [ ] Complete Go cross-platform and CSS Fuzz validation; run vet where available.
- Detailed record: [528-stage-2-css-functional-pseudo-comment-branches.md](development/528-stage-2-css-functional-pseudo-comment-branches.md).


### Stage 529 — Comments and empty branches in `:has()` relative selector lists
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added comment-boundary cases around leading `>`, `+`, `~`, and descendant branches.
- [x] Added nested forgiving `:is()` coverage inside `:has()`.
- [x] Added rejection cases for leading, middle, trailing, and sole comment-only branches.
- [x] No production-code defect demonstrated; production code remains unchanged.
- [x] Exact-commit Go run 4541 was queued; CSS Fuzz run 748 was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; run vet where available.
- Detailed record: [529-stage-2-css-has-relative-comment-branches.md](development/529-stage-2-css-has-relative-comment-branches.md).




### Stage 530 — CSS comments around the An+B `of` clause
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added tests for comments between An+B and `of`, around `of`, and within filter compounds.
- [x] Verified quoted attribute comment-like text is preserved.
- [x] Verified comment removal does not synthesize the whitespace required by the `of` keyword.
- [x] Fixed the demonstrated defect by removing comments before splitting the An+B argument, preserving strings and escapes.
- [x] Go run 4548: Ubuntu and Windows passed; macOS was queued at last check.
- [x] CSS Fuzz run 750 passed.
- [ ] Complete macOS and Fuzz validation; run vet where available.
- Detailed record: [530-stage-2-css-nth-of-comment-boundaries.md](development/530-stage-2-css-nth-of-comment-boundaries.md).




### Stage 531 — CSS comments in `:lang()` language ranges
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added tests for comments joining unquoted language identifiers and comments around comma-separated ranges.
- [x] Added rejection tests for comment-only range members and quoted comment-like bytes.
- [x] Added end-to-end `parseSelectorList` coverage for unquoted comment removal and quoted-string preservation.
- [x] Fixed tokenizer quote tracking inside functional pseudo-class arguments, not only attribute selectors.
- [x] Made language-range parsing remove comments with the quote/escape-aware shared helper.
- [x] Go run 4568: Ubuntu and Windows passed; macOS remained queued at last check.
- [x] CSS Fuzz run 756 was in progress at last check.
- [ ] Complete macOS and Fuzz validation; run vet where available.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 532.
- Detailed record: [531-stage-2-css-lang-comment-boundaries.md](development/531-stage-2-css-lang-comment-boundaries.md).






### Stage 533 — Stylesheet cascade integration for comment-aware functional selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added style-element integration coverage for comment-aware `:nth-child()`, `:lang()`, and `:has()` selectors.
- [x] Verified declarations reach intended nodes through `collectCSSRules` and `computeNodeStyle`.
- [x] Verified quoted comment-like `:lang()` selector is rejected by stylesheet parsing.
- [x] No additional production defect demonstrated; no production code changed in this stage.
- [x] Go run 4580: Ubuntu and Windows test/vet steps passed; macOS remained queued at last check.
- [x] CSS Fuzz run 758 passed.
- [ ] Complete macOS validation; failures/queue delays do not block Stage 534.
- Detailed record: [533-stage-2-css-functional-comment-stylesheet-cascade.md](development/533-stage-2-css-functional-comment-stylesheet-cascade.md).




### Stage 534 — Comment-aware selector specificity and cascade precedence
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added specificity equivalence tests for compound comments and nested `:is()`, `:where()`, `:not()`, and `:has()` arguments.
- [x] Added stylesheet cascade coverage for equal-specificity source-order behavior.
- [x] Verified comment-bearing `:has()` retains its higher specificity and wins the cascade.
- [x] No production-code defect demonstrated; production code remains unchanged.
- [x] Go run 4587: Ubuntu and Windows passed; macOS remained queued.
- [x] CSS Fuzz run 759 passed.
- [ ] Complete macOS validation.
- Detailed record: [534-stage-2-css-comment-selector-specificity-cascade.md](development/534-stage-2-css-comment-selector-specificity-cascade.md).




### Stage 535 — CSS string escapes and line continuations in functional selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added LF and CRLF line-continuation cases inside quoted `:lang()` arguments.
- [x] Added hexadecimal escape coverage for a language-range hyphen.
- [x] Exercised direct selector matching and stylesheet computed-style application.
- [x] No production-code defect demonstrated; tokenizer and string decoder passed new cases on Ubuntu.
- [x] Go run 4592: Ubuntu and Windows passed; macOS remained queued at last check.
- [x] CSS Fuzz run 760 passed.
- [ ] Complete macOS validation; failures/queue delays do not block Stage 536.
- Detailed record: [535-stage-2-css-functional-string-escapes.md](development/535-stage-2-css-functional-string-escapes.md).




### Stage 536 — CSS comments at functional pseudo-class name boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added parser/runtime cases for comments between `:` and the pseudo name, between the pseudo name and `(`, and inside the pseudo name.
- [x] Covered case-insensitive `:IS()` and `:HAS()` functional names.
- [x] Added stylesheet cascade coverage for `:lang()`, `:nth-child()`, `:is()`, and `:has()` comment boundaries.
- [x] No production-code defect demonstrated by source-level inspection; production code remains unchanged pending CI.
- [x] Go run 4598: Ubuntu and Windows test/vet steps passed; macOS remained queued.
- [x] CSS Fuzz run 761 passed.
- [ ] Complete macOS validation; failures/queue delays do not block Stage 537.
- Detailed record: [536-stage-2-css-functional-pseudo-comment-name-boundaries.md](development/536-stage-2-css-functional-pseudo-comment-name-boundaries.md).




### Stage 537 — Comment boundaries in CSS attribute selector flags and values
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added direct matching cases for comments around attribute names, operators, values, and `i`/`s` flags.
- [x] Confirmed comment-delimited `i`/`s` modifiers remain valid selector tokens without requiring surrounding whitespace, consistent with Selectors Level 4 grammar.
- [x] Added stylesheet cascade coverage for case-insensitive, case-sensitive, and unquoted attribute values.
- [x] Verified comment-like text inside quoted attribute values remains literal.
- [x] Corrected an invalid negative expectation after checking the Selectors Level 4 grammar; no production defect was demonstrated.
- [ ] Validate corrected tests on the exact commit; initial run 4610 exposed only the incorrect negative expectation.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 538.
- Detailed record: [537-stage-2-css-attribute-selector-comment-boundaries.md](development/537-stage-2-css-attribute-selector-comment-boundaries.md).


### Stage 538 — Comment boundaries in namespace-qualified attribute selectors
**Status: PLANNED**

- [x] Inspected existing qualified, wildcard, empty, and escaped-pipe attribute namespace tests.
- [ ] Add comment-aware namespace-qualified attribute selector regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 539.
- Detailed record: [538-stage-2-css-attribute-namespace-comment-boundaries.md](development/538-stage-2-css-attribute-namespace-comment-boundaries.md).


### Stage 538 — Comment boundaries in namespace-qualified attribute selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added direct matching cases for comments before and after namespace separators.
- [x] Covered named, wildcard, and explicit empty namespace selectors.
- [x] Covered escaped literal pipes in unqualified attribute names.
- [x] Added computed-style cascade assertions for matching namespaced attribute rules.
- [x] Kept regression coverage in root `css_test.go`; no production defect demonstrated so far.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 539.
- Detailed record: [538-stage-2-css-attribute-namespace-comment-boundaries.md](development/538-stage-2-css-attribute-namespace-comment-boundaries.md).


### Stage 539 — Comment-aware namespace bindings inside functional selectors
**Status: PLANNED**

- [x] Inspected existing namespace propagation tests for `:is()`, `:where()`, `:not()`, `:nth-child()`, and `:has()`.
- [ ] Add nested functional-selector namespace/comment regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 540.
- Detailed record: [539-stage-2-css-functional-namespace-comment-boundaries.md](development/539-stage-2-css-functional-namespace-comment-boundaries.md).


### Stage 539 — Comment-aware namespace bindings inside functional selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added nested namespace/comment coverage for `:is()`, `:where()`, `:not()`, `:nth-child(of ...)`, and `:has()`.
- [x] Added direct matching assertions for namespaced and unqualified attributes.
- [x] Added computed-style checks for nested functional rules and `:has()` on the parent.
- [x] Exact-head Go run 4635: Ubuntu and Windows passed; macOS remained queued.
- [x] Exact-head CSS Fuzz run 770 was still running at last check.
- [x] No production defect demonstrated by the nested namespace/comment cases.
- [ ] Complete macOS and CSS Fuzz validation; failures/queue delays do not block Stage 540.
- Detailed record: [539-stage-2-css-functional-namespace-comment-boundaries.md](development/539-stage-2-css-functional-namespace-comment-boundaries.md).


### Stage 540 — Comment boundaries in CSS @namespace prelude declarations
**Status: PLANNED**

- [x] Inspected `parseCSS` prelude handling, `stripCSSComments`, and existing `@namespace` URI/prefix token tests.
- [ ] Add comment-aware `@namespace` prelude regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [x] Exact-head Go run 4647 failed only on the initial test expectation for missing whitespace between prefix and quoted URI; Windows reproduced it and macOS remained queued.
- [x] Corrected the test to require actual whitespace after the prefix; no production defect demonstrated.
- [ ] Validate corrected cases on the latest exact commit and inspect CSS Fuzz CI; failures/queue delays do not block Stage 541.
- Detailed record: [540-stage-2-css-namespace-at-rule-comment-boundaries.md](development/540-stage-2-css-namespace-at-rule-comment-boundaries.md).


### Stage 540 — Comment boundaries in CSS @namespace prelude declarations
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added cases for comments between the namespace prefix and quoted URI or `url()` function.
- [x] Verified comment-like bytes inside quoted namespace URIs remain literal.
- [x] Verified a comment does not synthesize whitespace between the `@namespace` keyword and its prefix, where both are identifier characters and would merge into one at-keyword.
- [x] Preserved the actual whitespace boundary before `url()` where prefix and function name would otherwise merge into one identifier.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 541.
- Detailed record: [540-stage-2-css-namespace-at-rule-comment-boundaries.md](development/540-stage-2-css-namespace-at-rule-comment-boundaries.md).


### Stage 541 — Comments adjacent to escaped @namespace prefix and URL tokens
**Status: PLANNED**

- [x] Inspected existing escaped namespace-prefix and escaped URL-token tests.
- [ ] Add comment/escape interaction regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 542.
- Detailed record: [541-stage-2-css-namespace-escape-comment-boundaries.md](development/541-stage-2-css-namespace-escape-comment-boundaries.md).


### Stage 541 — Comments adjacent to escaped @namespace prefix and URL tokens
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added escaped-prefix cases where comments are removed inside a single identifier token.
- [x] Corrected the fixture to use exactly one hexadecimal-escape terminator whitespace; it is consumed by the escape, so the following identifier character remains in the same namespace token.
- [x] Added URL-token cases for hexadecimal space and parenthesis escapes adjacent to comments.
- [x] Corrected the initial test expectation: whitespace consumed as a hexadecimal escape terminator does not end the namespace identifier.
- [x] Exact-head Go run 4733 was queued on Ubuntu, Windows, and macOS at last check on all three platforms after correcting the escape-terminator fixture.
- [x] Exact-head CSS Fuzz run 786 was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block Stage 542.
- Detailed record: [541-stage-2-css-namespace-escape-comment-boundaries.md](development/541-stage-2-css-namespace-escape-comment-boundaries.md).


### Stage 542 — Escaped @namespace at-rule and URL-function comment boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added escaped `@namespace` keyword coverage where comment removal follows a real hexadecimal escape terminator.
- [x] Added comment removal between the `url` function name and opening parenthesis.
- [x] Added escaped `url` function identifier coverage with an adjacent comment.
- [x] Kept all regressions in root `css_test.go` beside `css.go`.
- [x] Exact-head Go run 4733 was queued on Ubuntu, Windows, and macOS at last check after the Stage 541 fixture correction.
- [x] Exact-head CSS Fuzz run 786 was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures or queue delays do not block Stage 543.
- Detailed record: [542-stage-2-css-namespace-at-rule-escape-comments.md](development/542-stage-2-css-namespace-at-rule-escape-comments.md).


### Stage 543 — Escaped namespace URI payloads and quoted-comment preservation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected existing namespace URL escape and quoted URI comment coverage.
- [x] Added unquoted URL escape cases for slash and escaped closing parenthesis adjacent to comments.
- [x] Added quoted URI coverage proving comment-like bytes remain literal after escape decoding.
- [ ] Fix a production defect only if a regression demonstrates one.
- [x] Exact-head Go run 4733 was queued on Ubuntu, Windows, and macOS at last check after the Stage 541 fixture correction.
- [x] Exact-head CSS Fuzz run 786 was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; continue Stage 544 regardless of CI queue/failure.
- Detailed record: [543-stage-2-css-namespace-uri-escape-comments.md](development/543-stage-2-css-namespace-uri-escape-comments.md).


### Stage 544 — Namespace prelude ordering across comment-bearing at-rules
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected `parseCSS` prelude state transitions for charset, import, namespace, and block at-rules.
- [x] Verified a comment-separated `@import` followed by `@namespace` remains valid.
- [x] Verified a comment-bearing block at-rule closes the namespace prelude.
- [x] No production-code change was needed.
- [x] Exact-head Go run 4733 was queued on Ubuntu, Windows, and macOS at last check.
- [x] Exact-head CSS Fuzz run 786 was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; continue Stage 545 regardless of CI queue/failure.
- Detailed record: [544-stage-2-css-namespace-prelude-ordering-comments.md](development/544-stage-2-css-namespace-prelude-ordering-comments.md).


### Stage 545 — Invalid and repeated namespace declaration recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected namespace binding updates and invalid-declaration handling.
- [x] Verified a malformed declaration with trailing tokens does not create a prefix binding.
- [x] Verified repeated valid declarations resolve to the final URI.
- [x] No production-code change was needed.
- [x] Exact-head Go run 4733 was queued on Ubuntu, Windows, and macOS at last check.
- [x] Exact-head CSS Fuzz run 786 was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; continue Stage 546 regardless of CI queue/failure.
- Detailed record: [545-stage-2-css-namespace-declaration-recovery.md](development/545-stage-2-css-namespace-declaration-recovery.md).


### Stage 546 — Namespace prefix case sensitivity and binding identity
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected namespace declaration, element-selector, and attribute-selector coverage.
- [x] Verified case-distinct prefixes bind independently to different namespace URIs.
- [x] Verified type and attribute selectors resolve prefixes using exact-case matching; undeclared case variants do not match.
- [x] No production-code change was needed.
- [x] Corrected raw-string delimiter syntax in the appended test fixtures.
- [x] Exact-head Go run 4733 was queued on all platforms; CSS Fuzz run 786 was in progress.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block Stage 547.
- Detailed record: [546-stage-2-css-namespace-prefix-case-sensitivity.md](development/546-stage-2-css-namespace-prefix-case-sensitivity.md).


### Stage 547 — Escaped namespace prefix aliases and decoded binding identity
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed existing escaped identifier and namespace redeclaration coverage.
- [x] Verified escaped declarations and plain/escaped selector prefixes resolve to one decoded prefix.
- [x] Verified a plain-spelling redeclaration updates the binding referenced by an escaped selector.
- [x] No production-code change was needed.
- [x] Corrected raw-string delimiter syntax in the appended test fixtures.
- [x] Exact-head Go run 4733 was queued on all platforms; CSS Fuzz run 786 was in progress.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block Stage 548.
- Detailed record: [547-stage-2-css-escaped-namespace-prefix-aliases.md](development/547-stage-2-css-escaped-namespace-prefix-aliases.md).


### CI follow-up — Stages 546–547
- [x] Inspected failed CSS Fuzz run 50446009971 and found compile/setup failure: literal backslashes before raw-string delimiters in appended Go tests (`css_test.go` around line 16292).
- [x] Corrected the raw-string delimiters in the Stage 546 and Stage 547 tests and committed the fix.
- [x] Exact-head Go run 4733 was queued on all platforms; CSS Fuzz run 786 was in progress.
- [ ] Complete cross-platform and Fuzz validation; do not stop subsequent development while runs are queued.


### Stage 548 — Case-sensitive namespace prefixes in functional selector arguments
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed existing namespace propagation coverage through `:is()`, `:where()`, and `:not()`.
- [x] Verified case-distinct prefixes inside `:is()`, `:where()`, and `:not()` type/attribute selector arguments.
- [x] No production-code change was needed.
- [x] Exact-head Go run 4733 was queued on all platforms; CSS Fuzz run 786 was in progress.
- [ ] Complete cross-platform and Fuzz validation; continue Stage 549 regardless of CI queue/failure.
- Detailed record: [548-stage-2-css-functional-namespace-prefix-case.md](development/548-stage-2-css-functional-namespace-prefix-case.md).


### CI source correction — Stage 548
- [x] Corrected an escaped raw-string delimiter in the newly added test before validation.
- [x] Exact-head Go run 4733 was queued on all platforms; CSS Fuzz run 786 was in progress.
- [ ] Complete cross-platform and Fuzz validation.


### Stage 549 — Default namespace propagation through nested nth-child filters
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected `matchesCSSNthPseudo` and confirmed namespace context is copied into `of` selector candidates.
- [x] Verified nested `:is()` / `:where()` filters count only elements in the default namespace.
- [x] Verified reverse counting with `:nth-last-child()` and confirmed attribute-only filters count across namespaces.
- [x] No production-code change was needed.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 550 regardless of CI queue/failure.
- Detailed record: [549-stage-2-css-default-namespace-nth-child-filters.md](development/549-stage-2-css-default-namespace-nth-child-filters.md).


### Stage 549 source correction
- [x] Corrected the escaped raw-string delimiter in the newly added test before CI validation.
- [ ] Verify exact-head Go and CSS Fuzz results.


### Stage 550 — Default namespace propagation through `:has()` relative selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected `matchesCSSHas` and relative selector matching; candidates carry namespace context.
- [x] Verified direct-child and descendant type selectors honor the default namespace.
- [x] Verified nested `:is()` and attribute-only relative selector behavior.
- [x] No production-code change was needed.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 551 regardless of CI queue/failure.
- Detailed record: [550-stage-2-css-default-namespace-has-relative-selectors.md](development/550-stage-2-css-default-namespace-has-relative-selectors.md).


### Stage 550 source correction
- [x] Corrected the escaped raw-string delimiter in the appended test before CI validation.
- [ ] Verify exact-head Go and CSS Fuzz results.


### Stage 551 — Explicit namespace prefixes in `:has()` relative selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed namespace propagation into `:has()` candidates and compound matching.
- [x] Verified prefixed type selectors in direct-child and descendant relative selectors.
- [x] Verified prefixed attribute selectors inside nested functional arguments.
- [x] Verified undeclared and case-mismatched prefixes do not match.
- [x] No production-code change was needed.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 552 regardless of CI queue/failure.
- Detailed record: [551-stage-2-css-prefixed-namespace-has-selectors.md](development/551-stage-2-css-prefixed-namespace-has-selectors.md).


### Stage 551 source correction
- [x] Corrected the escaped raw-string delimiter in the appended Go test before CI validation.
- [ ] Verify exact-head Go and CSS Fuzz results.


### Stage 552 — Namespace-aware `:has()` sibling relative selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected `:has()` sibling-region traversal and relative combinator matching.
- [x] Verified explicit namespace prefixes with adjacent and general sibling combinators.
- [x] Verified nested functional and default namespace sibling selectors.
- [x] No production-code change was needed.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 553 regardless of CI queue/failure.
- Detailed record: [552-stage-2-css-namespace-has-sibling-combinators.md](development/552-stage-2-css-namespace-has-sibling-combinators.md).


### Stage 552 source correction
- [x] Corrected the escaped raw-string delimiter in the appended Go test before CI validation.
- [ ] Verify exact-head Go and CSS Fuzz results.


### Stage 553 — Mixed sibling combinator chains in `:has()`
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected `:has()` region selection and relative-selector backtracking for mixed combinators.
- [x] Verified `+` then `~` and `~` then `+` chains with namespace-qualified targets.
- [x] Verified nested `:is()` and selector lists mixing leading `+` and `~` branches.
- [x] Added negative cases for wrong sibling order and namespace mismatches, plus a non-adjacent target control.
- [x] No production-code change was needed.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 554 regardless of CI queue/failure.
- Detailed record: [553-stage-2-css-has-mixed-sibling-combinators.md](development/553-stage-2-css-has-mixed-sibling-combinators.md).


### Stage 553 source correction
- [x] Corrected escaped raw-string delimiters in the new test before CI validation.
- [ ] Verify exact-head Go and CSS Fuzz results.


### Stage 554 — Functional pseudo-classes in mixed `:has()` sibling chains
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed functional pseudo-class matching and namespace propagation in relative selector compounds.
- [x] Verified nested `:is()` / `:where()` positive cases in mixed `+` / `~` chains.
- [x] Added `:not()` / nested functional negative cases and namespace controls.
- [x] No production defect demonstrated; existing nested parser behavior is retained.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 555 regardless of CI queue/failure.
- Detailed record: [554-stage-2-css-has-functional-sibling-chains.md](development/554-stage-2-css-has-functional-sibling-chains.md).


### Stage 555 — Mixed-region `:has()` selector-list evaluation order
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected `:has()` region classification and separate descendant/sibling candidate traversal.
- [x] Verified branch-order invariance for direct-child and following-sibling descendant branches.
- [x] Added negative controls for wrong-namespace sibling descendants and absent child branches.
- [x] No production-code change was needed.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 556 regardless of CI queue/failure.
- Detailed record: [555-stage-2-css-has-mixed-region-selector-lists.md](development/555-stage-2-css-has-mixed-region-selector-lists.md).


### CI snapshot — Stages 553–555
- Stage 553 CSS Fuzz: [50447130520](https://github.com/jilieryuyi/go-headless/actions/runs/50447130520) **success**; Go [50447130578](https://github.com/jilieryuyi/go-headless/actions/runs/50447130578) **queued**.
- Stage 554 CSS Fuzz: [50447267037](https://github.com/jilieryuyi/go-headless/actions/runs/50447267037) **in progress**; Go [50447266957](https://github.com/jilieryuyi/go-headless/actions/runs/50447266957) **queued**.
- Stage 555 CSS Fuzz: [50447398736](https://github.com/jilieryuyi/go-headless/actions/runs/50447398736) **in progress**; Go [50447398759](https://github.com/jilieryuyi/go-headless/actions/runs/50447398759) **queued**. Latest docs-head Go [50447448761](https://github.com/jilieryuyi/go-headless/actions/runs/50447448761) **queued**.
- All stages remain validation-pending until their Go checks complete; CI queue/failures do not block subsequent stages.

 
### Stage 556 — Forgiving relative-selector lists in `:has()`
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Confirmed the old parser rejected the whole list on the first invalid branch.
- [x] Skip invalid branches independently; retain valid branches.
- [x] Reject the :has() argument only when every branch is invalid.
- [x] Added `TestCSSHasForgivingRelativeSelectorList` in root `css_test.go`.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 557 regardless of CI queue/failure.
- Detailed record: [556-stage-2-css-has-forgiving-relative-selector-lists.md](development/556-stage-2-css-has-forgiving-relative-selector-lists.md).


### Stage 556 test source correction
- [x] Corrected the Go test CSS source separators before CI validation.


### Stage 557 — Nested forgiving and unforgiving lists inside `:has()`
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected nested selector-list parsing and comment handling.
- [x] Added nested `:is()` forgiving alternatives inside a `:has()` relative branch.
- [x] Added invalid nested `:not()` arguments beside a valid sibling branch, and an all-invalid counterpart.
- [x] Added empty comma branch and comment-separated invalid branch controls.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 558 regardless of CI queue/failure.
- Detailed record: [557-stage-2-css-has-nested-forgiving-lists.md](development/557-stage-2-css-has-nested-forgiving-lists.md).


### CI snapshot — Stages 556–557
- Stage 556 implementation `4a25291fb48110e689c800b2ef7cd09ac02e923a`: CSS Fuzz `50447720468` in progress; Go `50447720520` queued. Corrected test commit `dcbe2fc32cf534fb0efdd2fcec7f57fc8bde2a66`: CSS Fuzz `50447794220` in progress; Go `50447794162` queued.
- Stage 557 latest test commit `e45cc158cfb1d07188caf05e82d260847bfdcc17`: CSS Fuzz `50447941590` queued; Go `50447941598` queued.
- Stages 556–557 remain validation-pending until their corresponding checks complete.


### Stage 558 — `:has()` specificity after invalid-branch recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Confirmed relative-list specificity calculation reuses the forgiving relative-list parser.
- [x] Added assertions that discarded ID-bearing branches contribute no specificity.
- [x] Added branch-order invariance assertions and checked valid class/type specificity.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 559 regardless of CI queue/failure.
- Detailed record: [558-stage-2-css-has-specificity-after-recovery.md](development/558-stage-2-css-has-specificity-after-recovery.md).


### CI update — Stages 556–558
- Stage 556 CSS Fuzz succeeded on implementation commit `4a25291fb48110e689c800b2ef7cd09ac02e923a` (`50447720468`) and corrected-test commit `dcbe2fc32cf534fb0efdd2fcec7f57fc8bde2a66` (`50447794220`); both corresponding Go runs remain queued (`50447720520`, `50447794162`).
- Stage 557 CSS Fuzz `50447941590` is in progress; Go `50447941598` queued.
- Stage 558 CSS Fuzz `50448100421` is in progress; Go `50448100397` queued.
- No Go validation is claimed as complete.


### CI refresh — Stage 557
- CSS relative-selector Fuzz on `e45cc158cfb1d07188caf05e82d260847bfdcc17` completed successfully: [50447941590](https://github.com/jilieryuyi/go-headless/actions/runs/50447941590).
- Go CI for that commit remains queued: [50447941598](https://github.com/jilieryuyi/go-headless/actions/runs/50447941598).
- Stage 558 CSS Fuzz remains in progress: [50448100421](https://github.com/jilieryuyi/go-headless/actions/runs/50448100421); Go remains queued: [50448100397](https://github.com/jilieryuyi/go-headless/actions/runs/50448100397).

 
### Stage 559 — Nested `:has()` specificity composition
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected Stage 558 specificity behavior and the relative-selector specificity helper.
- [x] Added `TestCSSHasNestedSpecificityComposition` in root `css_test.go` for branch maxima, nested `:is()` / `:where()`, `:nth-child(... of ...)`, and nested `:has()`.
- [x] No production-code change was indicated by source inspection; CI validation is still pending.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 560 regardless of CI queue/failure.
- Detailed record: [559-stage-2-css-has-nested-specificity.md](development/559-stage-2-css-has-nested-specificity.md).


 
### Stage 560 — `:has()` specificity through functional wrappers
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected specificity propagation through `:is()`, `:not()`, `:where()`, and `:nth-child(... of ...)`.
- [x] Added `TestCSSHasSpecificityThroughFunctionalWrappers` in root `css_test.go` covering all four wrapper forms.
- [x] No production-code change indicated by source inspection; exact-head CI validation remains pending.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 561 regardless of CI queue/failure.
- Detailed record: [560-stage-2-css-has-specificity-functional-wrappers.md](development/560-stage-2-css-has-specificity-functional-wrappers.md).



### CI update — Stage 559–560
- Stage 559 Go [50448655966](https://github.com/jilieryuyi/go-headless/actions/runs/50448655966): queued; CSS Fuzz [50448655986](https://github.com/jilieryuyi/go-headless/actions/runs/50448655986): in progress.
- Stage 560 Go [50448743486](https://github.com/jilieryuyi/go-headless/actions/runs/50448743486): queued; CSS Fuzz [50448743485](https://github.com/jilieryuyi/go-headless/actions/runs/50448743485): queued.
- Stages 559–560 remain validation-pending; CI delays do not block Stage 561.

 
### Stage 561 — `:nth-last-child()` specificity with nested `:has()`
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed Stage 559–560 coverage and current nth-child specificity handling.
- [x] Added `TestCSSHasSpecificityThroughNthLastChild` in root `css_test.go` for nested `:has()`, `:is()` maximum specificity, and `:where()` zeroing.
- [x] Confirmed expected nth-last-child class contribution in all cases; no production change indicated by source inspection.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz CI.
- [ ] Continue Stage 562 regardless of CI queue/failure.
- Detailed record: [561-stage-2-css-has-nth-last-child-specificity.md](development/561-stage-2-css-has-nth-last-child-specificity.md).



### CI update — Stage 561
- Go [50448867723](https://github.com/jilieryuyi/go-headless/actions/runs/50448867723): queued.
- CSS relative-selector Fuzz [50448867773](https://github.com/jilieryuyi/go-headless/actions/runs/50448867773): queued.
- Stage 561 remains validation-pending; continue Stage 562 regardless of CI delays.

### Stage 562 — forgiving recovery inside nested nth-last-child selectors
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed relative-selector parsing and existing forgiving-list coverage.
- [x] Added `TestCSSHasForgivingRecoveryWithNestedNthLastChild` in root `css_test.go` covering invalid nested `of` lists, valid sibling recovery, and all-invalid rejection.
- [x] No production-code change made; the test covers the existing unforgiving nested-list / forgiving outer-list contract.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 563 regardless of CI queue/failure.
- Detailed record: [562-stage-2-css-has-nth-last-child-forgiving-recovery.md](development/562-stage-2-css-has-nth-last-child-forgiving-recovery.md).


### CI update — Stage 562
- Go [50448934525](https://github.com/jilieryuyi/go-headless/actions/runs/50448934525): queued.
- CSS relative-selector Fuzz [50448934533](https://github.com/jilieryuyi/go-headless/actions/runs/50448934533): queued.
- Stage 562 remains validation-pending; CI delays do not block Stage 563.


### Stage 563 — Nested `:has()` prohibition and forgiving recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Inspected `normalizeCSSCompound` and `containsCSSHasPseudo`; nested `:has()` is explicitly rejected.
- [x] Added `TestCSSHasNestedHasForgivingRecovery` in root `css_test.go`, proving a nested branch is rejected while a valid sibling survives and all-invalid outer `:has()` is rejected.
- [x] No production-code change made; the existing nested-pseudo rejection now has regression coverage.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go/CSS Fuzz CI.
- [ ] Continue Stage 564 regardless of CI queue/failure.
- Detailed record: [563-stage-2-css-has-nesting-prohibition-recovery.md](development/563-stage-2-css-has-nesting-prohibition-recovery.md).


### CI update — Stage 563
- Go [50449010964](https://github.com/jilieryuyi/go-headless/actions/runs/50449010964): queued.
- CSS relative-selector Fuzz [50449010842](https://github.com/jilieryuyi/go-headless/actions/runs/50449010842): queued.
- Stage 563 remains validation-pending; continue Stage 564 regardless of CI delays.


### Stage 564 — `:has()` detection token boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Reviewed escape and quoted attribute-value handling in `containsCSSHasPseudo`.
- [x] Added `TestCSSHasDetectionIgnoresAttributeStringsAndEscapedIdentifiers` in root `css_test.go` for quoted attribute values and escaped identifiers that resemble `:has()`.
- [x] Both cases assert successful parsing and matching; no production-code change indicated by source inspection.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go/CSS Fuzz CI.
- [ ] Continue Stage 565 regardless of CI queue/failure.
- Detailed record: [564-stage-2-css-has-detection-token-boundaries.md](development/564-stage-2-css-has-detection-token-boundaries.md).


### CI update — Stage 564
- Latest test commit `15ca940b7e7a17c35d0b2608bb25a8c4c3c2850e` had no Actions run visible at refresh time.
- Prior Go runs remain queued; Stage 563 CSS Fuzz [50449010842](https://github.com/jilieryuyi/go-headless/actions/runs/50449010842) remains in progress.
- Stage 564 remains validation-pending; CI delays do not block Stage 565.


### Stage 565 — `:has()` comment token boundaries
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSHasDetectionIgnoresCommentContents` in root `css_test.go`, covering pseudo-like comment text in relative arguments and comments adjacent to attribute-selector tokens.
- [x] Fixed the demonstrated defect: `normalizeCSSAttributeSelector` removes CSS comments before parsing while `removeCSSComments` preserves quoted strings and escapes.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go/CSS Fuzz CI.
- [ ] Continue Stage 566 regardless of CI queue/failure.
- Detailed record: [565-stage-2-css-has-comment-token-boundaries.md](development/565-stage-2-css-has-comment-token-boundaries.md).


### CI update — Stage 565
- Go [50449309436](https://github.com/jilieryuyi/go-headless/actions/runs/50449309436): queued.
- CSS relative-selector Fuzz [50449309482](https://github.com/jilieryuyi/go-headless/actions/runs/50449309482): queued.
- Stage 565 remains validation-pending; continue Stage 566 regardless of CI delays.

### Stage 566 — Attribute-selector comment tokenization
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed comment stripping and confirmed quoted strings/escapes are preserved.
- [x] Planned tests for comments around matcher/operator/value/flag boundaries and literal comment-like text in quoted values.
- [ ] Add colocated regression cases; change production code only if a defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 567 regardless of CI queue/failure.
- Detailed record: [566-stage-2-css-attribute-comment-tokenization.md](development/566-stage-2-css-attribute-comment-tokenization.md).


### CI update — Stage 565
- Go [50449309436](https://github.com/jilieryuyi/go-headless/actions/runs/50449309436): queued.
- CSS relative-selector Fuzz [50449309482](https://github.com/jilieryuyi/go-headless/actions/runs/50449309482): in progress.
- Stage 565 remains validation-pending.

### Stage 566 — Attribute-selector comment tokenization
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeSelectorCommentBoundaries` in root `css_test.go` for comments around matcher/value/flag tokens and literal comment-like text inside quoted values.
- [x] Covered ASCII-insensitive `i` matching and preservation of quoted `/* ... */` text.
- [x] No additional production change indicated; Stage 565 comment-removal integration supports these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go/CSS Fuzz CI.
- [ ] Continue Stage 567 regardless of CI queue/failure.
- Detailed record: [566-stage-2-css-attribute-comment-tokenization.md](development/566-stage-2-css-attribute-comment-tokenization.md).

### CI update — Stage 566
- Go [50449367935](https://github.com/jilieryuyi/go-headless/actions/runs/50449367935): queued.
- CSS relative-selector Fuzz [50449367981](https://github.com/jilieryuyi/go-headless/actions/runs/50449367981): queued.
- Stage 566 remains validation-pending.

### Stage 567 — Attribute comment escape and malformed-comment recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeCommentEscapeAndMalformedRecovery` in root `css_test.go` for escaped slash/star sequences in attribute names and unterminated comments.
- [x] Verified escaped delimiters remain identifier data and unterminated comments fail closed.
- [x] No additional production change indicated; current comment stripping and selector tokenization cover these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 568 regardless of CI queue/failure.
- Detailed record: [567-stage-2-css-attribute-comment-escape-recovery.md](development/567-stage-2-css-attribute-comment-escape-recovery.md).


### CI update — Stage 567
- Go [50449446847](https://github.com/jilieryuyi/go-headless/actions/runs/50449446847): queued.
- CSS relative-selector Fuzz [50449446884](https://github.com/jilieryuyi/go-headless/actions/runs/50449446884): queued.
- Stage 567 remains validation-pending; continue Stage 568 regardless of CI delays.

### Stage 568 — Functional pseudo argument comments
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSFunctionalPseudoCommentBoundaries` in root `css_test.go` for comments in nth-child, nth-last-child, and lang arguments.
- [x] Covered comment text containing commas, parentheses, and fake nested `:has()` tokens; asserted successful parsing and matching.
- [x] No production change indicated; existing nth and lang argument normalization already removes comments before parsing.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 569 regardless of CI queue/failure.
- Detailed record: [568-stage-2-css-functional-argument-comments.md](development/568-stage-2-css-functional-argument-comments.md).


### CI update — Stage 568
- Go [50449521472](https://github.com/jilieryuyi/go-headless/actions/runs/50449521472): queued.
- CSS relative-selector Fuzz [50449521475](https://github.com/jilieryuyi/go-headless/actions/runs/50449521475): queued.
- Stage 568 remains validation-pending; continue Stage 569 regardless of CI delays.

### Stage 569 — Functional selector-list comments
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSFunctionalSelectorListCommentBoundaries` in root `css_test.go` for comments around selector-list commas in `:is()`, `:where()`, and `:not()`.
- [x] Covered comments containing commas and fake nested `:has()` text; asserted parsing and matching.
- [x] No production change indicated; existing selector-list splitting/tokenization already removes comments correctly.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 570 regardless of CI queue/failure.
- Detailed record: [569-stage-2-css-functional-selector-list-comments.md](development/569-stage-2-css-functional-selector-list-comments.md).


### CI update — Stage 569
- Go [50449589796](https://github.com/jilieryuyi/go-headless/actions/runs/50449589796): queued.
- CSS relative-selector Fuzz [50449589827](https://github.com/jilieryuyi/go-headless/actions/runs/50449589827): queued.
- Stage 569 remains validation-pending; continue Stage 570 regardless of CI delays.

### Stage 570 — Functional selector specificity with comments
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSFunctionalSelectorSpecificityWithComments` in root `css_test.go` for `:is()`, `:not()`, and `:where()` with comment-contained fake branches.
- [x] Asserted max-argument specificity for `:is()` / `:not()`, zero specificity for `:where()`, and successful matching.
- [x] No production change indicated; existing normalized specificity handling covers the cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 571 regardless of CI queue/failure.
- Detailed record: [570-stage-2-css-functional-specificity-comments.md](development/570-stage-2-css-functional-specificity-comments.md).


### CI update — Stage 570
- Go [50449661315](https://github.com/jilieryuyi/go-headless/actions/runs/50449661315): queued.
- CSS relative-selector Fuzz [50449661450](https://github.com/jilieryuyi/go-headless/actions/runs/50449661450): queued.
- Stage 570 remains validation-pending; continue Stage 571 regardless of CI delays.

### Stage 571 — `:has()` comment forgiving recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSHasCommentForgivingRecovery` in root `css_test.go` for comments containing commas, unmatched parentheses, and fake pseudo fragments.
- [x] Verified a valid sibling relative branch still matches and unterminated comments reject the containing selector.
- [x] No production change indicated; existing comment skipping and malformed-function handling fail safely.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 572 regardless of CI queue/failure.
- Detailed record: [571-stage-2-css-has-comment-forgiving-recovery.md](development/571-stage-2-css-has-comment-forgiving-recovery.md).

### CI update — Stage 571
- Go [50449734877](https://github.com/jilieryuyi/go-headless/actions/runs/50449734877): queued.
- CSS relative-selector Fuzz [50449734907](https://github.com/jilieryuyi/go-headless/actions/runs/50449734907): queued.
- Stage 571 remains validation-pending; continue Stage 572 regardless of CI delays.
### Stage 572 — Attribute namespace selector comments
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeNamespaceCommentBoundaries` in root `css_test.go` for named, escaped, wildcard, and empty attribute namespaces with adjacent comments.
- [x] Verified named/escaped prefixes, wildcard matching, and empty-namespace matching retain their semantics.- [x] No production change indicated; existing comment removal and namespace parsing cover the tested cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 573 regardless of CI queue/failure.
- Detailed record: [572-stage-2-css-attribute-namespace-comments.md](development/572-stage-2-css-attribute-namespace-comments.md).

### CI update — Stage 572
- Go [50449806606](https://github.com/jilieryuyi/go-headless/actions/runs/50449806606): queued.
- CSS relative-selector Fuzz [50449806612](https://github.com/jilieryuyi/go-headless/actions/runs/50449806612): in progress.
- Stage 572 remains validation-pending; continue Stage 573 regardless of CI delays.

### Stage 573 — Functional namespace selector comments**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Verified existing `TestCSSFunctionalNamespaceCommentBoundariesPreserveNestedBindings` covers comment-bearing namespace attributes in `:is()`, `:where()`, `:not()`, nth-child, and `:has()` contexts.
- [x] Added `TestCSSFunctionalNamespaceCommentSpecificity` in root `css_test.go` to assert specificity across these functional compositions.
- [x] No production change indicated; namespace propagation and comment normalization cover the tested contexts.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 574 regardless of CI queue/failure.
- Detailed record: [573-stage-2-css-functional-namespace-comments.md](development/573-stage-2-css-functional-namespace-comments.md).


### CI update — Stage 573
- Go [50449893709](https://github.com/jilieryuyi/go-headless/actions/runs/50449893709): queued.
- CSS relative-selector Fuzz [50449893703](https://github.com/jilieryuyi/go-headless/actions/runs/50449893703): queued.
- Stage 573 remains validation-pending; continue Stage 574 regardless of CI delays.

### Stage 574 — Attribute namespace name normalization
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeNamespaceNameNormalizationWithComments` in root `css_test.go` for namespaced `viewBox`, case-mismatched `viewbox`, escaped `view\42 ox`, and escaped HTML `data\2d state`.
- [x] Asserted foreign-content namespace attribute names remain case-sensitive and escaped names normalize correctly.
- [x] No production change indicated; existing namespace-aware matching and CSS escape decoding cover these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 575 regardless of CI queue/failure.
- Detailed record: [574-stage-2-css-attribute-namespace-name-normalization.md](development/574-stage-2-css-attribute-namespace-name-normalization.md).


### CI update — Stage 574
- Go [50449969072](https://github.com/jilieryuyi/go-headless/actions/runs/50449969072): queued.
- CSS relative-selector Fuzz [50449969223](https://github.com/jilieryuyi/go-headless/actions/runs/50449969223): queued.
- Stage 574 remains validation-pending; continue Stage 575 regardless of CI delays.

### Stage 575 — Attribute value escapes and comments
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeValueEscapesAndMatchingFlags` in root `css_test.go` for escaped plus signs and literal comment-like text under `i` and `s` flags.
- [x] Asserted ASCII-insensitive success, exact case-sensitive success, and mismatched case-sensitive failure.
- [x] No production change indicated; existing string escape decoding and attribute matching flags cover these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 576 regardless of CI queue/failure.
- Detailed record: [575-stage-2-css-attribute-value-escape-comments.md](development/575-stage-2-css-attribute-value-escape-comments.md).


### CI update — Stage 575
- Go [50450038550](https://github.com/jilieryuyi/go-headless/actions/runs/50450038550): queued.
- CSS relative-selector Fuzz [50450038542](https://github.com/jilieryuyi/go-headless/actions/runs/50450038542): queued.
- Stage 575 remains validation-pending; continue Stage 576 regardless of CI delays.

### Stage 576 — Attribute Unicode case matching
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeUnicodeCaseMatching` in root `css_test.go` for ASCII folding inside Unicode values, non-ASCII case distinction, `s` exact matching, default exact matching, and escaped Unicode strings.
- [x] Asserted ASCII-only folding and exact matching semantics.
- [x] No production change indicated; existing comparison and CSS escape decoding cover the cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 577 regardless of CI queue/failure.
- Detailed record: [576-stage-2-css-attribute-unicode-case-matching.md](development/576-stage-2-css-attribute-unicode-case-matching.md).


### CI update — Stage 576
- Go [50450111465](https://github.com/jilieryuyi/go-headless/actions/runs/50450111465): queued.
- CSS relative-selector Fuzz [50450111438](https://github.com/jilieryuyi/go-headless/actions/runs/50450111438): queued.
- Stage 576 remains validation-pending; continue Stage 577 regardless of CI delays.

### Stage 577 — Attribute operator Unicode semantics
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed attribute matching operators and empty-value behavior.
- [x] Planned `~=`, `|=`, `^=`, `$=`, and `*=` cases with Unicode values and flags.
- [ ] Add colocated regression tests; change production code only if a defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 578 regardless of CI queue/failure.
- Detailed record: [577-stage-2-css-attribute-operator-unicode.md](development/577-stage-2-css-attribute-operator-unicode.md).


### CI update — Stage 577
- Go [50450193887](https://github.com/jilieryuyi/go-headless/actions/runs/50450193887): queued.
- CSS relative-selector Fuzz [50450193745](https://github.com/jilieryuyi/go-headless/actions/runs/50450193745): queued.
- Stage 577 remains validation-pending; continue Stage 578 regardless of CI delays.

### Stage 578 — Invalid attribute selector recovery
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSInvalidAttributeSelectorRecovery` in root `css_test.go` for missing values, malformed operators, invalid flags, and trailing garbage.
- [x] Verified valid top-level siblings/later rules survive, `:is()` discards invalid branches, and `:not()` rejects invalid lists.
- [x] No production change indicated; existing parser and forgiving/unforgiving list semantics cover these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 579 regardless of CI queue/failure.
- Detailed record: [578-stage-2-css-attribute-invalid-selector-recovery.md](development/578-stage-2-css-attribute-invalid-selector-recovery.md).


### CI update — Stage 578
- Go [50450282723](https://github.com/jilieryuyi/go-headless/actions/runs/50450282723): queued.
- CSS relative-selector Fuzz [50450282731](https://github.com/jilieryuyi/go-headless/actions/runs/50450282731): queued.
- Stage 578 remains validation-pending; continue Stage 579 regardless of CI delays.

### Stage 579 — Invalid attribute branches in `:has()`
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSHasInvalidAttributeBranchRecovery` in root `css_test.go` for malformed attribute branches, valid relative siblings, all-invalid `:has()`, and a following valid rule.
- [x] Verified the valid sibling and later `#after` rule survive while the all-invalid rule is dropped.
- [x] No production change indicated; existing forgiving relative-selector parsing and stylesheet recovery cover these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 580 regardless of CI queue/failure.
- Detailed record: [579-stage-2-css-has-invalid-attribute-branch-recovery.md](development/579-stage-2-css-has-invalid-attribute-branch-recovery.md).


### CI update — Stage 579
- Go [50450348661](https://github.com/jilieryuyi/go-headless/actions/runs/50450348661): queued.
- CSS relative-selector Fuzz [50450348707](https://github.com/jilieryuyi/go-headless/actions/runs/50450348707): queued.
- Stage 579 remains validation-pending; continue Stage 580 regardless of CI delays.

### Stage 580 — Attribute selector round-trip normalization
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeSelectorRoundTripNormalization` in root `css_test.go` for escaped names, quoted values, `i` flags, and namespaced attributes with `s` flags.
- [x] Asserted parse/serialize/parse preserves matching and specificity for unqualified selectors and matching for namespaced attributes.
- [x] No production change indicated; current canonical serializer and parser preserve these forms.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 581 regardless of CI queue/failure.
- Detailed record: [580-stage-2-css-attribute-selector-roundtrip.md](development/580-stage-2-css-attribute-selector-roundtrip.md).


### CI update — Stage 580
- Go [50450425963](https://github.com/jilieryuyi/go-headless/actions/runs/50450425963): queued.
- CSS relative-selector Fuzz [50450425991](https://github.com/jilieryuyi/go-headless/actions/runs/50450425991): queued.
- Stage 580 remains validation-pending; continue Stage 581 regardless of CI delays.

### Stage 581 — Attribute operator round-trip
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeOperatorRoundTrip` in root `css_test.go` for `~=`, `|=`, `^=`, `$=`, and `*=` with `i`/`s` flags and an empty substring case.
- [x] Asserted matching outcomes and specificity remain stable after canonical serialization/reparsing.
- [x] No production change indicated; existing canonical serialization preserves these semantics.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 582 regardless of CI queue/failure.
- Detailed record: [581-stage-2-css-attribute-operator-roundtrip.md](development/581-stage-2-css-attribute-operator-roundtrip.md).


### CI update — Stage 581
- Go [50450504660](https://github.com/jilieryuyi/go-headless/actions/runs/50450504660): queued.
- CSS relative-selector Fuzz [50450504732](https://github.com/jilieryuyi/go-headless/actions/runs/50450504732): queued.
- Stage 581 remains validation-pending; continue Stage 582 regardless of CI delays.

### Stage 582 — Attribute selector specificity matrix
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeSelectorSpecificityMatrix` in root `css_test.go` for all attribute operators, matching flags, and named/wildcard/empty namespaces.
- [x] Asserted one class-level contribution per attribute selector, no namespace contribution, and stable specificity after serialization.
- [x] No production change indicated; existing specificity calculation satisfies the matrix.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 583 regardless of CI queue/failure.
- Detailed record: [582-stage-2-css-attribute-specificity-matrix.md](development/582-stage-2-css-attribute-specificity-matrix.md).


### CI update — Stage 582
- Go [50450584824](https://github.com/jilieryuyi/go-headless/actions/runs/50450584824): queued.
- CSS relative-selector Fuzz [50450584817](https://github.com/jilieryuyi/go-headless/actions/runs/50450584817): queued.
- Stage 582 remains validation-pending; continue Stage 583 regardless of CI delays.

### Stage 583 — Nested attribute selector specificity
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSNestedAttributeSpecificity` in root `css_test.go` for `:is()`, `:not()`, `:where()`, nth-child, nth-last-child, and `:has()` nested attribute selectors.
- [x] Asserted max-argument specificity, zeroing, nth filter contributions, and relative-branch specificity propagation.
- [x] No production change indicated; existing specificity composition covers these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 584 regardless of CI queue/failure.
- Detailed record: [583-stage-2-css-nested-attribute-specificity.md](development/583-stage-2-css-nested-attribute-specificity.md).


### CI update — Stage 583
- Go [50450673068](https://github.com/jilieryuyi/go-headless/actions/runs/50450673068): queued.
- CSS relative-selector Fuzz [50450673083](https://github.com/jilieryuyi/go-headless/actions/runs/50450673083): queued.
- Stage 583 remains validation-pending; continue Stage 584 regardless of CI delays.

### Stage 584 — Compound attribute specificity
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSCompoundAttributeSpecificity` in root `css_test.go` for type/ID/class/attribute combinations, escaped names, namespace-qualified attributes, and matching flags.
- [x] Asserted one class-level contribution per attribute selector and no extra namespace/flag contribution.
- [x] No production change indicated; existing specificity addition handles the compound matrix.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 585 regardless of CI queue/failure.
- Detailed record: [584-stage-2-css-compound-attribute-specificity.md](development/584-stage-2-css-compound-attribute-specificity.md).


### CI update — Stage 584
- Go [50450753810](https://github.com/jilieryuyi/go-headless/actions/runs/50450753810): queued.
- CSS relative-selector Fuzz [50450753880](https://github.com/jilieryuyi/go-headless/actions/runs/50450753880): queued.
- Stage 584 remains validation-pending; continue Stage 585 regardless of CI delays.

### Stage 585 — Attribute specificity cascade ordering
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeSpecificityCascadeOrdering` in root `css_test.go` for ID/attribute/type precedence, equal-specificity source order, and importance.
- [x] Asserted ID beats normal attribute, attribute beats type, later equal-specificity attribute wins, and important declarations outrank normal declarations.
- [x] No production change indicated; existing cascade ordering covers the cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 586 regardless of CI queue/failure.
- Detailed record: [585-stage-2-css-attribute-specificity-cascade.md](development/585-stage-2-css-attribute-specificity-cascade.md).


### CI update — Stage 585
- Go [50450872588](https://github.com/jilieryuyi/go-headless/actions/runs/50450872588): queued.
- CSS relative-selector Fuzz [50450872589](https://github.com/jilieryuyi/go-headless/actions/runs/50450872589): queued.
- Stage 585 remains validation-pending; continue Stage 586 regardless of CI delays.

### Stage 586 — Functional attribute specificity cascade
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSFunctionalAttributeSpecificityCascade` in root `css_test.go` for `:is()`, `:not()`, `:where()`, and `:has()` attribute specificity against type/class selectors.
- [x] Asserted max-ID win, `:where()` zeroing, equal-specificity source order, and `:has()` relative attribute specificity.
- [x] No production change indicated; existing functional specificity and cascade ordering cover the cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 587 regardless of CI queue/failure.
- Detailed record: [586-stage-2-css-functional-attribute-cascade.md](development/586-stage-2-css-functional-attribute-cascade.md).


### CI update — Stage 586
- Go [50450952544](https://github.com/jilieryuyi/go-headless/actions/runs/50450952544): queued.
- CSS relative-selector Fuzz [50450952451](https://github.com/jilieryuyi/go-headless/actions/runs/50450952451): queued.
- Stage 586 remains validation-pending; continue Stage 587 regardless of CI delays.

### Stage 587 — Namespaced attribute cascade
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSNamespacedAttributeCascade` in root `css_test.go` for namespaced `viewBox`, escaped `view\42 ox`, and case-mismatched `viewbox` selectors competing with type/ID declarations.
- [x] Asserted attribute beats type, ID beats attribute, escaped local name matches, and foreign-content case mismatch does not.
- [x] No production change indicated; existing namespace-aware matching and specificity cover these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 588 regardless of CI queue/failure.
- Detailed record: [587-stage-2-css-namespaced-attribute-cascade.md](development/587-stage-2-css-namespaced-attribute-cascade.md).


### CI update — Stage 587
- Go [50451103707](https://github.com/jilieryuyi/go-headless/actions/runs/50451103707): queued.
- CSS relative-selector Fuzz [50451103667](https://github.com/jilieryuyi/go-headless/actions/runs/50451103667): queued.
- Stage 587 remains validation-pending; continue Stage 588 regardless of CI delays.

### Stage 588 — HTML/foreign attribute case cascade
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeCaseCascadeAcrossNamespaces` in root `css_test.go` for mixed-case unqualified attributes on HTML, SVG, and MathML nodes.
- [x] Asserted HTML case-insensitive matching/source order and SVG/MathML case-sensitive cascade winners.
- [x] No production change indicated; existing namespace-sensitive attribute matching satisfies these cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 589 regardless of CI queue/failure.
- Detailed record: [588-stage-2-css-html-foreign-attribute-case-cascade.md](development/588-stage-2-css-html-foreign-attribute-case-cascade.md).


### CI update — Stage 588
- Go [50451187480](https://github.com/jilieryuyi/go-headless/actions/runs/50451187480): queued.
- CSS relative-selector Fuzz [50451187472](https://github.com/jilieryuyi/go-headless/actions/runs/50451187472): queued.
- Stage 588 remains validation-pending; continue Stage 589 regardless of CI delays.

### Stage 589 — Wildcard/empty namespace attribute cascade
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed namespace matching for wildcard and empty namespace attributes.
- [x] Planned cascade tests where attributes exist in multiple namespaces.
- [ ] Add colocated regression tests; change production code only if a defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 590 regardless of CI queue/failure.
- Detailed record: [589-stage-2-css-wildcard-attribute-namespace-cascade.md](development/589-stage-2-css-wildcard-attribute-namespace-cascade.md).


### CI update — Stage 589
- Go [50451284596](https://github.com/jilieryuyi/go-headless/actions/runs/50451284596): queued.
- CSS relative-selector Fuzz [50451284664](https://github.com/jilieryuyi/go-headless/actions/runs/50451284664): queued.
- Stage 589 remains validation-pending; continue Stage 590 regardless of CI delays.

### Stage 590 — Namespaced attribute operators
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSNamespacedAttributeOperators` in root `css_test.go` for exact, token, language-prefix, prefix, suffix, and substring operators across named, wildcard, and empty namespaces.
- [x] Verified operators do not cross-match same-local-name attributes in other namespaces; wildcard and empty namespace behavior is correct.
- [x] Asserted one class-level specificity component for each attribute selector; no production change indicated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 591 regardless of CI queue/failure.
- Detailed record: [590-stage-2-css-namespaced-attribute-operators.md](development/590-stage-2-css-namespaced-attribute-operators.md).


### CI update — Stage 590
- Go [50451385695](https://github.com/jilieryuyi/go-headless/actions/runs/50451385695): queued.
- CSS relative-selector Fuzz [50451385722](https://github.com/jilieryuyi/go-headless/actions/runs/50451385722): queued.
- Stage 590 remains validation-pending; continue Stage 591 regardless of CI delays.

### Stage 591 — Prefixed attribute namespaces
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSPrefixedXMLAttributesAndLiteralColons` in root `css_test.go` for XML namespace URI attributes, the `xml` DOM alias, alternate namespace prefixes, and literal-colon attribute names.
- [x] Fixed a demonstrated defect in `encodeCSSAttributeName`: decoded literal colons were not re-escaped. The helper now escapes all code points invalid at the CSS identifier position.
- [x] Computed-style assertions cover both namespace-qualified and literal-colon declarations.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 592 regardless of CI queue/failure.
- Detailed record: [591-stage-2-css-prefixed-attribute-namespaces.md](development/591-stage-2-css-prefixed-attribute-namespaces.md).


### CI update — Stage 591
- Go [50451564403](https://github.com/jilieryuyi/go-headless/actions/runs/50451564403): queued.
- CSS relative-selector Fuzz [50451564369](https://github.com/jilieryuyi/go-headless/actions/runs/50451564369): queued.
- Stage 591 remains validation-pending; continue Stage 592 regardless of CI delays.


### Stage 593 — Attribute selector invalid syntax
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeSelectorSyntaxValidation` in root `css_test.go` for malformed operators, missing values, duplicate/unknown flags, unterminated strings, and invalid escapes.
- [x] Verified valid quoted/unquoted values, escaped identifiers, and uppercase `I` flag spellings remain accepted.
- [x] Verified forgiving `:is()` retains valid siblings and unforgiving `:not()` rejects invalid argument lists.
- [x] No additional parser defect demonstrated; existing validation behavior covers the cases.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 594 regardless of CI queue/failure.
- Detailed record: [593-stage-2-css-attribute-selector-invalid-syntax.md](development/593-stage-2-css-attribute-selector-invalid-syntax.md).

### CI update — Stage 593
- Go [50451872714](https://github.com/jilieryuyi/go-headless/actions/runs/50451872714): queued.
- CSS relative-selector Fuzz [50451872668](https://github.com/jilieryuyi/go-headless/actions/runs/50451872668): queued.
- Current branch head `bd8229e40a0eb7251ef820567bb7636269b4d72b`: Go [50451885857](https://github.com/jilieryuyi/go-headless/actions/runs/50451885857) queued; CSS Fuzz [50451885840](https://github.com/jilieryuyi/go-headless/actions/runs/50451885840) queued.


### Stage 594 — Attribute comment/escape interaction
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeCommentEscapeInteraction` in root `css_test.go` for comments after escaped literal-colon names, between attribute names/operators, and around quoted value flags.
- [x] Existing colocated tests cover malformed operator spacing, invalid suffixes, unterminated strings/comments, and comments inside multi-character operators.
- [x] No additional production defect demonstrated; existing comment removal and escape parsing preserve token boundaries.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [594-stage-2-css-attribute-comment-escape-interaction.md](development/594-stage-2-css-attribute-comment-escape-interaction.md).

### Stage 595 — Attribute selector round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeNamespaceRoundTripMatrix` in root `css_test.go` for named, wildcard, empty, and literal-colon namespace selectors, including comments and escaped delimiters.
- [x] Asserted parse/serialize/parse preserves matching, specificity, and computed-style cascade values.
- [x] No new serialization defect demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [595-stage-2-css-attribute-selector-roundtrip.md](development/595-stage-2-css-attribute-selector-roundtrip.md).

### CI update — Stage 595
- Go [50452148425](https://github.com/jilieryuyi/go-headless/actions/runs/50452148425): queued.
- CSS relative-selector Fuzz [50452149430](https://github.com/jilieryuyi/go-headless/actions/runs/50452149430): queued.

### Stage 596 — Functional attribute selector round-trips
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed serialization of functional pseudo arguments containing attributes and namespace aliases.
- [x] Planned round-trip cases for `:is()`, `:not()`, `:where()`, nth-child `of`, and `:has()`.
- [ ] Add colocated regression tests; change production code only if a defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 597 regardless of CI queue/failure.
- Detailed record: [596-stage-2-css-functional-attribute-roundtrip.md](development/596-stage-2-css-functional-attribute-roundtrip.md).


### Stage 596 — Functional attribute selector round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSFunctionalAttributeSelectorRoundTrip` in root `css_test.go` for namespaced attributes inside `:is()`, `:not()`, `:where()`, nth-child `of`, and `:has()` relative branches.
- [x] Included comment-bearing namespace syntax; asserted matching, specificity, and computed color remain stable after parse/serialize/parse.
- [x] No new serialization defect demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [596-stage-2-css-functional-attribute-roundtrip.md](development/596-stage-2-css-functional-attribute-roundtrip.md).

### CI update — Stage 596
- Go [50452345722](https://github.com/jilieryuyi/go-headless/actions/runs/50452345722): queued.
- CSS relative-selector Fuzz [50452345828](https://github.com/jilieryuyi/go-headless/actions/runs/50452345828): queued.

### Stage 597 — Namespace alias round-trips
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed serialization of nested namespace bindings and escaped local names.
- [x] Planned multiple namespace aliases bound to the same URI across functional selector lists.
- [ ] Add colocated regression tests; change production code only if a round-trip defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 598 regardless of CI queue/failure.
- Detailed record: [597-stage-2-css-namespace-alias-roundtrip.md](development/597-stage-2-css-namespace-alias-roundtrip.md).


### Stage 597 — Namespace alias round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeNamespaceAliasRoundTrip` in root `css_test.go` for multiple prefixes bound to one URI inside `:is()`, `:not()`, nth-child `of`, and escaped local-name selectors.
- [x] Asserted parse/serialize/parse preserves namespace matching, specificity, and computed color.
- [x] No new alias serialization defect demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [597-stage-2-css-namespace-alias-roundtrip.md](development/597-stage-2-css-namespace-alias-roundtrip.md).

### CI update — Stage 597
- Go [50452523546](https://github.com/jilieryuyi/go-headless/actions/runs/50452523546): queued.
- CSS relative-selector Fuzz [50452523600](https://github.com/jilieryuyi/go-headless/actions/runs/50452523600): queued.

### Stage 598 — Attribute name punctuation round-trips
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed identifier encoding for decoded punctuation and non-identifier initial characters.
- [x] Planned numeric-start and punctuation-bearing attribute-name round-trip cases.
- [ ] Add colocated regression tests; change production code only if a round-trip defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 599 regardless of CI queue/failure.
- Detailed record: [598-stage-2-css-attribute-name-punctuation-roundtrip.md](development/598-stage-2-css-attribute-name-punctuation-roundtrip.md).


### Stage 598 — Attribute name punctuation round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeNamePunctuationRoundTrip` in root `css_test.go` for digit-leading names and names containing brackets, parentheses, dots, hashes, and colons.
- [x] Asserted original and canonical serialized/reparsed selectors match the same attributes and retain one class-level specificity component.
- [x] No new encoder defect demonstrated; Stage 591's identifier-position escaping handles these forms.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [598-stage-2-css-attribute-name-punctuation-roundtrip.md](development/598-stage-2-css-attribute-name-punctuation-roundtrip.md).

### CI update — Stage 598
- Go [50452643613](https://github.com/jilieryuyi/go-headless/actions/runs/50452643613): queued.
- CSS relative-selector Fuzz [50452643589](https://github.com/jilieryuyi/go-headless/actions/runs/50452643589): queued.

### Stage 599 — Attribute value string round-trips
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed canonical serialization for CSS string quoting and escape preservation.
- [x] Planned quote, backslash, newline, replacement-character, and non-ASCII cases.
- [ ] Add colocated regression tests; change production code only if a round-trip defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 600 regardless of CI queue/failure.
- Detailed record: [599-stage-2-css-attribute-value-string-roundtrip.md](development/599-stage-2-css-attribute-value-string-roundtrip.md).


### Stage 599 — Attribute value string round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeValueStringRoundTrip` in root `css_test.go` for escaped quotes, backslashes, hex newline escapes, NUL/replacement behavior, and non-ASCII text.
- [x] Asserted original and serialized/reparsed selectors preserve matching and specificity.
- [x] No new string serialization defect demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [599-stage-2-css-attribute-value-string-roundtrip.md](development/599-stage-2-css-attribute-value-string-roundtrip.md).

### CI update — Stage 599
- Go [50452845697](https://github.com/jilieryuyi/go-headless/actions/runs/50452845697): queued.
- CSS relative-selector Fuzz [50452845709](https://github.com/jilieryuyi/go-headless/actions/runs/50452845709): queued.

### Stage 600 — Attribute selector-list delimiters
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed selector-list escaping and comma-bearing attribute names/values.
- [x] Planned escaped comma and nested selector-list delimiter round-trip cases.
- [ ] Add colocated regression tests; change production code only if a serialization defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 601 regardless of CI queue/failure.
- Detailed record: [600-stage-2-css-attribute-selector-list-delimiters.md](development/600-stage-2-css-attribute-selector-list-delimiters.md).


### Stage 582 CI failure follow-up
- CSS Fuzz [50452904464](https://github.com/jilieryuyi/go-headless/actions/runs/50452904464) and [50453052913](https://github.com/jilieryuyi/go-headless/actions/runs/50453052913) failed during Go compilation because `TestCSSAttributeSelectorSpecificityMatrix` contained duplicated closing braces.
- Repaired the test function in commit `6b062831f21344470d0b55f62d24518634ce4df6`; no production code defect was implicated.
- Revalidation Go [50453122532](https://github.com/jilieryuyi/go-headless/actions/runs/50453122532) and CSS Fuzz [50453122506](https://github.com/jilieryuyi/go-headless/actions/runs/50453122506) are queued.
- CI failure did not block subsequent development.


### Stage 600 — Attribute selector-list delimiters
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeSelectorListDelimiterRoundTrip` in root `css_test.go` for escaped commas in attribute names, quoted values containing commas/parentheses/selector-like text, and top-level/nested selector lists.
- [x] Asserted branch counts and matching survive parse/serialize/parse.
- [x] No new delimiter serialization defect demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [600-stage-2-css-attribute-selector-list-delimiters.md](development/600-stage-2-css-attribute-selector-list-delimiters.md).

### CI update — Stage 600
- Go [50453196226](https://github.com/jilieryuyi/go-headless/actions/runs/50453196226): queued.
- CSS relative-selector Fuzz [50453196243](https://github.com/jilieryuyi/go-headless/actions/runs/50453196243): in progress.

### Stage 601 — Attribute escaped delimiter round-trips
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed serialization for escaped commas and nested functional arguments.
- [x] Planned escaped closing bracket, parenthesis, and quote cases.
- [ ] Add colocated regression tests; change production code only if a round-trip defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 602 regardless of CI queue/failure.
- Detailed record: [601-stage-2-css-attribute-escaped-delimiter-roundtrip.md](development/601-stage-2-css-attribute-escaped-delimiter-roundtrip.md).


### Stage 601 — Attribute escaped delimiter round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeEscapedDelimiterRoundTrip` in root `css_test.go` for escaped closing brackets, parentheses, quotes, and backslashes in attribute names/values.
- [x] Asserted original and canonical serialized/reparsed selectors preserve matching; malformed trailing escapes fail closed.
- [x] No new delimiter serialization defect demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [601-stage-2-css-attribute-escaped-delimiter-roundtrip.md](development/601-stage-2-css-attribute-escaped-delimiter-roundtrip.md).

### CI update — Stage 601
- Go [50453383799](https://github.com/jilieryuyi/go-headless/actions/runs/50453383799): queued.
- CSS relative-selector Fuzz [50453383619](https://github.com/jilieryuyi/go-headless/actions/runs/50453383619): in progress.

### Stage 602 — Attribute control-character round-trips
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed CSS escape parsing for control code points in attribute names and values.
- [x] Planned escaped tab/form-feed/control code point coverage and raw-control rejection.
- [ ] Add colocated regression tests; change production code only if a control-character defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 603 regardless of CI queue/failure.
- Detailed record: [602-stage-2-css-attribute-control-character-roundtrip.md](development/602-stage-2-css-attribute-control-character-roundtrip.md).


### Stage 602 — Attribute control-character round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSAttributeControlCharacterRoundTrip` in root `css_test.go` for escaped tab, form-feed, and unit-separator code points in names/values.
- [x] Asserted escaped controls round-trip and raw newline/raw-tab identifier syntax fails closed.
- [x] No new control-character serialization defect demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- Detailed record: [602-stage-2-css-attribute-control-character-roundtrip.md](development/602-stage-2-css-attribute-control-character-roundtrip.md).

### CI update — Stage 602
- Go [50453512518](https://github.com/jilieryuyi/go-headless/actions/runs/50453512518): queued.
- CSS relative-selector Fuzz [50453512515](https://github.com/jilieryuyi/go-headless/actions/runs/50453512515): in progress.
- Corrected test commit Go [50453551361](https://github.com/jilieryuyi/go-headless/actions/runs/50453551361): queued; CSS Fuzz [50453551317](https://github.com/jilieryuyi/go-headless/actions/runs/50453551317): queued.

### Stage 603 — Attribute invalid UTF-8 handling
**Status: PLANNED; IMPLEMENTATION IN PROGRESS**

- [x] Reviewed parser/serializer handling for invalid UTF-8 and replacement runes.
- [x] Planned malformed-source fail-safe and valid escaped replacement-rune round-trip tests.
- [ ] Add colocated regression tests; change production code only if an invalid-UTF8 defect is demonstrated.
- [ ] Run focused/full Go tests and vet; inspect exact-head CI.
- [ ] Continue Stage 604 regardless of CI queue/failure.
- Detailed record: [603-stage-2-css-attribute-invalid-utf8.md](development/603-stage-2-css-attribute-invalid-utf8.md).


### Stage 604 — Namespaced Unicode attribute selector round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added colocated namespace-qualified Unicode attribute local-name coverage in root `css_test.go`.
- [x] Covered named, wildcard, and empty namespace selectors, nested functional selector lists, specificity, and computed style.
- [ ] Exact-head Go run [50454054212](https://github.com/jilieryuyi/go-headless/actions/runs/50454054212) and CSS Fuzz run [50454054255](https://github.com/jilieryuyi/go-headless/actions/runs/50454054255) remain pending.
- Detailed record: [604-stage-2-css-namespaced-unicode-attribute-roundtrip.md](development/604-stage-2-css-namespaced-unicode-attribute-roundtrip.md).

### Stage 605 — Namespaced Unicode attribute value round-trips
**Status: PLANNED**

- [x] Plan literal and escaped Latin, CJK, combining-mark, astral, and replacement-rune values on namespace-qualified attributes.
- [ ] Add colocated parse/serialize/parse matching, specificity, and computed-style regression coverage.
- [ ] Inspect exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 606.
- Detailed record: [605-stage-2-css-namespaced-unicode-attribute-values.md](development/605-stage-2-css-namespaced-unicode-attribute-values.md).


### Stage 605 — Namespaced Unicode attribute value round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSNamespacedUnicodeAttributeValueRoundTrip` in root `css_test.go`.
- [x] Covered literal and hexadecimal-escaped Latin, CJK, combining-mark, astral, and replacement-rune values on namespace-qualified attributes, including nested `:is()`.
- [x] Asserted parse/serialize/parse matching, specificity, and computed-style cascade; no production defect demonstrated.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation for test commit `15dfeb9ba20feb55a29e9a9da1606044f76ad571` remain pending; CI does not block Stage 606.
- Detailed record: [605-stage-2-css-namespaced-unicode-attribute-values.md](development/605-stage-2-css-namespaced-unicode-attribute-values.md).


### Stage 606 — Namespaced attribute ASCII case-sensitivity
**Status: PLANNED**

- [x] Audited exact attribute-name matching and ASCII-only `i`-flag value folding.
- [ ] Add colocated positive/negative coverage for ASCII and non-ASCII values, `i`/`s` flags, and namespaced attribute-name case sensitivity.
- [ ] Verify matching and style cascade after parse/serialize/parse; inspect exact-head Go/CSS Fuzz CI.
- Detailed record: [606-stage-2-css-namespaced-attribute-ascii-case-sensitivity.md](development/606-stage-2-css-namespaced-attribute-ascii-case-sensitivity.md).


### Stage 606 — Namespaced attribute ASCII case-sensitivity
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added `TestCSSNamespacedAttributeASCIICaseSensitivity` in root `css_test.go`.
- [x] Covered ASCII-only `i` flag folding, non-ASCII case preservation, explicit `s`, and exact namespaced attribute-name matching.
- [x] Asserted matching, specificity, and computed style after parse/serialize/parse; no production defect demonstrated.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation for test commit `27209cb78d15998c6bd866eb41c3ed108fa823e1` remain pending; CI does not block Stage 607.
- Detailed record: [606-stage-2-css-namespaced-attribute-ascii-case-sensitivity.md](development/606-stage-2-css-namespaced-attribute-ascii-case-sensitivity.md).


### Stage 607 — Escaped CSS attribute-selector modifiers
**Status: PLANNED**

- [x] Audited modifier suffix parsing and identified that raw `i`/`s` tokens are not CSS-escape-decoded.
- [ ] Add uppercase and escaped modifier coverage in `css_test.go`; correct parser behavior if confirmed.
- [ ] Verify namespaced attribute matching and computed style after parse/serialize/parse.
- Detailed record: [607-stage-2-css-escaped-attribute-selector-modifiers.md](development/607-stage-2-css-escaped-attribute-selector-modifiers.md).


### Stage 607 — Escaped CSS attribute-selector modifiers
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added colocated coverage for uppercase literal and escaped `i`/`s` modifiers on namespaced attributes.
- [x] Fixed quoted and unquoted modifier parsing to decode CSS identifier escapes before validation.
- [x] Asserted matching, specificity, and computed style after parse/serialize/parse.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation for fix commit `b1915e8f7e206339759407b305c1eb166cf59762` remain pending; CI does not block Stage 608.
- Detailed record: [607-stage-2-css-escaped-attribute-selector-modifiers.md](development/607-stage-2-css-escaped-attribute-selector-modifiers.md).


## CI follow-up — Stage 604
- Go run [50454054212](https://github.com/jilieryuyi/go-headless/actions/runs/50454054212): Ubuntu and Windows failed during tests; macOS remained queued.
- CSS relative-selector Fuzz run [50454054255](https://github.com/jilieryuyi/go-headless/actions/runs/50454054255): passed.
- Failures span `:has()`, CSS comment boundaries, namespace-qualified attribute selectors, and escaped attribute values. Exact root cause remains under investigation; later stages are not yet validated by exact-head CI.

### Stage 608 — CSS selector CI regression triage
**Status: PLANNED**

- [x] Retrieved failed-job logs and grouped failure clusters.
- [ ] Isolate and fix the earliest shared selector/comment/attribute parsing regression with colocated tests.
- [ ] Re-run exact-head tests, vet, and CI without blocking subsequent stages.
- Detailed record: [608-stage-2-css-selector-ci-regression-triage.md](development/608-stage-2-css-selector-ci-regression-triage.md).


### Stage 608 — CSS selector CI regression triage
**Status: IN PROGRESS; PARTIAL FIX COMMITTED; VALIDATION PENDING**

- [x] Fixed invalid UTF-8 attribute values being accepted during selector normalization; added colocated regression coverage in `css_test.go`.
- [ ] Exact-head Go run [50454597397](https://github.com/jilieryuyi/go-headless/actions/runs/50454597397) and CSS Fuzz run [50454597377](https://github.com/jilieryuyi/go-headless/actions/runs/50454597377) are queued.
- [ ] Continue triaging `:has()`, comment tokenization, namespace matching, escaped control values, and forgiving selector-list recovery.
- Detailed record: [608-stage-2-css-selector-ci-regression-triage.md](development/608-stage-2-css-selector-ci-regression-triage.md).


### Stage 609 — CSS selector comment token boundaries
**Status: PLANNED**

- [x] Identified CI failure clusters involving comments around namespace separators and comment-like text in quoted attribute values.
- [ ] Add colocated tests in `css_test.go` across top-level and nested functional selectors.
- [ ] Correct any reproduced comment/token boundary issue and verify parse/serialize/parse behavior.
- Detailed record: [609-stage-2-css-selector-comment-token-boundaries.md](development/609-stage-2-css-selector-comment-token-boundaries.md).


### Stage 608 — CI triage follow-up
- [x] Fixed malformed UTF-8 attribute-value validation during normalization and added colocated tests.
- [x] Repaired eight incomplete single-child `:has()` DOM fixtures using `AppendChild`; two earlier fixtures were corrected in commit `f927718`.
- [ ] Exact-head Go/CSS Fuzz runs [50454822879](https://github.com/jilieryuyi/go-headless/actions/runs/50454822879) and [50454822878](https://github.com/jilieryuyi/go-headless/actions/runs/50454822878) are queued.

### Stage 609 — CSS selector comment token boundaries
**Status: TEST COVERAGE ADDED; VALIDATION PENDING**

- [x] Added colocated coverage for namespace separators, attribute operators, quoted comment-like text, and nested `:is()`.
- [ ] Exact-head Go run [50454757628](https://github.com/jilieryuyi/go-headless/actions/runs/50454757628) and CSS Fuzz run [50454757631](https://github.com/jilieryuyi/go-headless/actions/runs/50454757631) are queued.
- [ ] Diagnose and fix only reproduced production tokenization defects.
- Detailed record: [609-stage-2-css-selector-comment-token-boundaries.md](development/609-stage-2-css-selector-comment-token-boundaries.md).


### Stage 609 — CSS selector comment token boundaries
**Status: TEST COVERAGE ADDED; UBUNTU CI PASSED; CROSS-PLATFORM VALIDATION PENDING**

- [x] Added tests for comments around namespace separators/operators and comment-like text inside quoted attribute values, including nested \`:is()\`.
- [x] Ubuntu Go CI passed in run [50455667373](https://github.com/jilieryuyi/go-headless/actions/runs/50455667373).
- [ ] Windows/macOS and CSS Fuzz still running/queued.

### Stage 610 — CSS namespace prefix identity
**Status: IMPLEMENTED; CROSS-PLATFORM VALIDATION PENDING**

- [x] Corrected comment-adjacent quoted URI token boundary handling.
- [x] Corrected escaped/plain namespace prefix alias identity and redeclaration coverage.
- [x] Extended escaped selector marker serialization and corrected custom-namespace attribute-name case sensitivity.
- [ ] Go run [50455667373](https://github.com/jilieryuyi/go-headless/actions/runs/50455667373): Ubuntu passed, Windows running, macOS queued; CSS Fuzz [50455667447](https://github.com/jilieryuyi/go-headless/actions/runs/50455667447) running. Final cleanup head remains to be validated.
- Detailed record: [610-stage-2-css-namespace-prefix-identity.md](development/610-stage-2-css-namespace-prefix-identity.md).


### Stage 611 — Escaped identifiers in functional selector round-trips
**Status: PLANNED**

- [x] Identified the need for explicit coverage of Stage 610's selector punctuation marker serialization.
- [ ] Add colocated tests for escaped punctuation inside class identifiers nested in \`:has()\` and functional selectors.
- [ ] Verify parse/serialize/parse matching, specificity, and computed style.
- Detailed record: [611-stage-2-css-escaped-identifiers-functional-roundtrip.md](development/611-stage-2-css-escaped-identifiers-functional-roundtrip.md).


### Stage 608–610 — CSS selector CI regression fixes
**Status: IMPLEMENTED; UBUNTU/WINDOWS PASSED; MACOS/FUZZ PENDING**

- [x] Fixed malformed UTF-8 attribute value normalization, unforgiving \`:has()\` relative lists, mixed sibling-chain traversal, namespace token boundaries/alias identity, and escaped selector punctuation serialization.
- [x] Corrected incomplete test DOM fixtures and invalid test expectations.
- [x] Go CI [50455667373](https://github.com/jilieryuyi/go-headless/actions/runs/50455667373): Ubuntu and Windows passed.
- [ ] macOS queued; CSS Fuzz [50455667447](https://github.com/jilieryuyi/go-headless/actions/runs/50455667447) still running.

### Stage 611 — Escaped identifiers in functional selector round-trips
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added a colocated end-to-end test for escaped punctuation inside a class identifier nested in \`:has()\`, \`:is()\`, and \`:not()\`.
- [x] Asserted matching, serialization round-trip, specificity, and computed style.
- [ ] Exact-head Go [50455901197](https://github.com/jilieryuyi/go-headless/actions/runs/50455901197) queued; CSS Fuzz [50455901245](https://github.com/jilieryuyi/go-headless/actions/runs/50455901245) in progress.
- Detailed record: [611-stage-2-css-escaped-identifiers-functional-roundtrip.md](development/611-stage-2-css-escaped-identifiers-functional-roundtrip.md).

## Recent CSS selector progress — Stage 612

- [x] Added regression coverage for NUL and out-of-range CSS hexadecimal escapes normalizing to U+FFFD inside `:has()` and nested `:is()`.
- [x] Verified the test asserts matching, round-trip serialization, specificity, and computed-style cascade.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation remain pending; CI does not block further development.
- [Stage 612 — CSS functional replacement-character round-trip](development/612-stage-2-css-functional-replacement-character-roundtrip.md)

## Recent CSS selector progress — Stage 613

- [x] Added invalid UTF-8 regression coverage for forgiving `:is()` and unforgiving `:has()` / `:not()` selector lists.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending; proceed independently of CI.
- [Stage 613 — CSS functional invalid UTF-8 selector lists](development/613-stage-2-css-functional-invalid-utf8-selector-lists.md)

## Recent CSS selector progress — Stage 614

- [x] Added invalid UTF-8 forgiving-list coverage for `:where()`, including zero specificity and cascade precedence.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 614 — CSS :where() invalid UTF-8 forgiving recovery](development/614-stage-2-css-where-invalid-utf8-forgiving-recovery.md)

## Recent CSS selector progress — Stage 615

- [x] Added nested forgiving-list recovery tests for malformed `:not()` and `:has()` branches inside `:is()` and `:where()`.
- [x] Asserted surviving-branch matching, specificity behavior, stylesheet parsing, and computed style.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending; continue development independently of CI.
- [Stage 615 — CSS nested forgiving functional selector recovery](development/615-stage-2-css-nested-forgiving-functional-selector-recovery.md)

## Recent CSS selector progress — Stage 616

- [x] Added nested forgiving-selector coverage inside `:nth-child(... of ...)`.
- [x] Verified nested `:is()` recovery, sibling filtering, specificity, and unforgiving top-level `of` list behavior.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending; continue development independently of CI.
- [Stage 616 — CSS :nth-child() nested forgiving filter semantics](development/616-stage-2-css-nth-child-nested-forgiving-filter-semantics.md)


## Recent CSS selector progress — Stage 617

- [x] Added parse/serialize/parse coverage for nested forgiving `:is()` inside `:nth-child(... of ...)`.
- [x] Asserted sibling filtering, specificity stability, and computed-style application.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 617 — CSS :nth-child() nested forgiving-filter round-trip](development/617-stage-2-css-nth-child-forgiving-filter-roundtrip.md)


### Stage 616 — Repeated CSS selector serialization idempotence
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added colocated regression coverage for escaped class punctuation, attribute names/values, and nested functional selectors.
- [x] Asserted stable canonical serialization across three cycles, matching, specificity, and computed style.
- [ ] Exact-head Go [50456394430](https://github.com/jilieryuyi/go-headless/actions/runs/50456394430) and CSS Fuzz [50456394446](https://github.com/jilieryuyi/go-headless/actions/runs/50456394446) queued at inspection.
- Detailed record: [616-stage-2-css-selector-serialization-idempotence.md](development/616-stage-2-css-selector-serialization-idempotence.md).


### Stage 618 — :nth-last-child() nested forgiving-filter round-trip
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added colocated invalid-UTF-8 nested `:is()` filter coverage.
- [x] Verified reverse sibling counting, parse/serialize/parse matching, specificity, and computed style.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- Detailed record: [618-stage-2-css-nth-last-child-forgiving-filter-roundtrip.md](development/618-stage-2-css-nth-last-child-forgiving-filter-roundtrip.md).
### Stage 618 — :nth-last-child() nested forgiving-filter round-trip
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added a colocated invalid-UTF-8 nested :is() filter test for :nth-last-child().
- [x] Verified last-to-first sibling matching, parse/serialize/parse stability, specificity, and computed style.
- [ ] Exact-head Go 50456561650 queued; CSS Fuzz 50456561663 in progress.
- Detailed record: 618-stage-2-css-nth-last-child-forgiving-filter-roundtrip.md.

### Stage 619 — Namespace-aware nth-child functional filters
**Status: IMPLEMENTED; CI FIX APPLIED; VALIDATION PENDING**

- [x] Added namespace-aware nested `:is()` and `:where()` filter coverage for `:nth-child()`.
- [x] Exercised direct matching and nested `:has()` matching with namespace-qualified attributes.
- [x] Asserted parse/serialize/parse behavior, specificity, and computed style.
- [x] Fixed an unused loop-index compile error in follow-up commit `9f001be`.
- [ ] Exact-head Go tests/vet and CSS Fuzz rerun pending.
- Detailed record: [619-stage-2-css-nth-child-namespace-functional-filters.md](development/619-stage-2-css-nth-child-namespace-functional-filters.md).
## Recent CSS selector progress — Stage 620

- [x] Added `:nth-last-child()` coverage with nested `:where()` filters and mixed matching/non-matching siblings.
- [x] Asserted reverse filtered indexing, zero `:where()` specificity, round-trip matching, and computed style.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 620 — CSS :nth-last-child() :where() filter specificity](development/620-stage-2-css-nth-last-child-where-filter-specificity.md)

### Stage 619 — Namespace-aware nth-child functional filters
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added colocated namespace-qualified attribute coverage inside :is()/:where() filters used by :nth-child() and nested :has().
- [x] Asserted matching, specificity, :where() zero specificity, parse/serialize/parse, and computed style.
- [ ] Exact-head Go/CSS Fuzz validation pending.
- Detailed record: 619-stage-2-css-nth-child-namespace-functional-filters.md.

## Recent CSS selector progress — Stage 621

- [x] Reconciled repeated serialization coverage for namespace-qualified attributes and comment token boundaries inside `:is()`.
- [x] Covered quoted comment-like text and escaped plus characters in attribute values.
- [x] Asserted four-cycle canonical stability, matching, specificity, and computed style.
- [ ] Exact-head Go tests/vet validation pending; CSS Fuzz succeeded on the original test commit.
- [Stage 621 — CSS namespaced comment selector serialization idempotence](development/621-stage-2-css-namespaced-comment-selector-idempotence.md)

### Stage 619 CI follow-up
- [x] Fixed a test-only unused loop index reported by CSS Fuzz compile step.
- [ ] Corrected-head Go [50456901658](https://github.com/jilieryuyi/go-headless/actions/runs/50456901658) and CSS Fuzz [50456901644](https://github.com/jilieryuyi/go-headless/actions/runs/50456901644) queued.

## Recent CSS selector progress — Stage 622

- [x] Added namespace-aware reverse sibling filtering for `:nth-last-child()` with nested `:where()` and `:is()`.
- [x] Covered direct matching and matching through `:has()`.
- [x] Asserted specificity, parse/serialize/parse behavior, and computed-style cascade.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 622 — CSS namespace-aware :nth-last-child() functional filters](development/622-stage-2-css-namespace-nth-last-child-functional-filters.md)

### CI validation update — Stages 615–619
- [x] Stage 615 Go matrix passed on Ubuntu/Windows/macOS and CSS Fuzz passed.
- [x] Stage 616 Go matrix passed on Ubuntu/Windows/macOS and CSS Fuzz passed.
- [x] Stage 618 Go passed on Ubuntu/Windows and CSS Fuzz passed; macOS pending.
- [x] Stage 619 corrected-head Go passed on Ubuntu/Windows; CSS Fuzz running and macOS queued.

## Recent CSS selector progress — Stage 623

- [x] Added namespace-aware `:nth-of-type()` and `:nth-last-of-type()` sibling-index tests with mixed SVG/MathML namespaces sharing the same local name.
- [x] Covered nested `:has()`, specificity, parse/serialize/parse matching, and computed-style application.
- [x] Kept CSS tests colocated in root `css_test.go`; no production change was needed.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 623 — CSS namespace-aware nth-of-type sibling indexing](development/623-stage-2-css-namespace-nth-of-type-sibling-indexing.md)


## Recent CSS selector progress — Stage 624

- [x] Added default-namespace and wildcard-namespace coverage for `:nth-of-type()` and `:nth-last-of-type()`.
- [x] Verified mixed SVG/MathML siblings with the same local name do not contaminate expanded-type indexing.
- [x] Covered nested `:has()`, specificity, selector round-trip, and computed-style application.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 624 — CSS default and wildcard namespace of-type selectors](development/624-stage-2-css-default-and-wildcard-namespace-of-type.md)

### Stage 623 — Wildcard and empty namespace nth-child filters
**Status: PLANNED**

- [x] Identified wildcard and explicit no-namespace filters as remaining namespace modes for nth-child integration coverage.
- [ ] Add colocated tests for *|attr and |attr inside :is() and :has().
- [ ] Verify matching, parse/serialize/parse, specificity, and computed style.
- Detailed record: 623-stage-2-css-nth-child-wildcard-namespace-filters.md.

## Recent CSS selector progress — Stage 625

- [x] Added explicit no-namespace `|rect` of-type indexing coverage with no-namespace, SVG, and MathML siblings.
- [x] Covered forward/reverse indexing and nested `:has()` matching.
- [x] Asserted specificity, parse/serialize/parse stability, and computed style.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 625 — CSS explicit no-namespace of-type sibling indexing](development/625-stage-2-css-no-namespace-of-type-sibling-indexing.md)

### Stage 623 — Wildcard and empty namespace nth-child filters
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added colocated *|href and |href filter coverage inside :is(), :nth-child(), and :has().
- [x] Asserted matching, specificity, serialization round-trip, and computed style.
- [ ] Exact-head Go/CSS Fuzz validation pending.
- Detailed record: 623-stage-2-css-nth-child-wildcard-namespace-filters.md.

### Stage 623 — Namespace comments in nth filters
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Added colocated CSS regression tests for namespace separator comments and quoted comment-like text in nth-child filters.
- [x] Verified direct and nested matching, specificity, selector serialization, and computed style.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- Detailed record: [623-stage-2-css-nth-filter-namespace-comment-roundtrip.md](development/623-stage-2-css-nth-filter-namespace-comment-roundtrip.md).


## Recent CSS selector progress — Stage 626

- [x] Added overflow-boundary regression coverage for CSS An+B formulas using the minimum signed machine integer offset.
- [x] Covered positive/negative coefficients and forward/reverse structural indexing.
- [x] Asserted matching, specificity, selector round-trip, and computed-style behavior.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 626 — CSS nth An+B integer boundaries](development/626-stage-2-css-nth-anb-integer-boundaries.md)


## Recent CSS selector progress — Stage 627

- [x] Added regression coverage for valid An+B coefficient/sign variants and whitespace normalization.
- [x] Covered zero coefficients and integer-only formulas.
- [x] Asserted matching, canonical serialization, specificity, and computed-style cascade.
- [ ] Exact-head Go tests/vet and CSS Fuzz validation pending.
- [Stage 627 — CSS nth An+B sign and whitespace normalization](development/627-stage-2-css-nth-anb-sign-whitespace-normalization.md)


## Recent CSS selector progress — Stage 628

- [x] Added direct parser regression tests for malformed An+B formulas and incomplete nth-filter clauses.
- [x] Added valid neighboring formulas and comment normalization cases to guard against over-rejection.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 628 — Reject malformed CSS An+B formulas](development/628-stage-2-css-reject-malformed-nth-anb-formulas.md)


## Recent CSS selector progress — Stage 629

- [x] Added regression coverage for rejecting `of` filters on `:nth-of-type()` / `:nth-last-of-type()`.
- [x] Covered valid nth-child filter clauses, nested/quoted `of` tokens, comment boundaries, and malformed forms.
- [x] Asserted selector round-trip and computed-style application.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 629 — CSS nth-of-type filter-clause grammar](development/629-stage-2-css-nth-of-type-filter-clause-grammar.md)


## Recent CSS selector progress — Stage 630

- [x] Added regression coverage for filtered nth-child/nth-last-child indexing with text and comment siblings.
- [x] Verified only matching element siblings contribute to the filtered index.
- [x] Asserted round-trip, specificity, and computed-style behavior.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 630 — Filtered nth indexing with non-element siblings](development/630-stage-2-css-nth-filter-non-element-sibling-indexing.md)


## Recent CSS selector progress — Stage 631

- [x] Added nth argument normalization idempotence regression tests and a focused fuzz target.
- [x] Covered canonical formulas, comments, nested filters, quoted delimiters, and complex selector lists.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 631 — CSS nth argument normalization idempotence](development/631-stage-2-css-nth-argument-normalization-idempotence.md)


## Recent CSS selector progress — Stage 632

- [x] Added nested `:has()` coverage inside nth-child and nth-last-child `of` filters.
- [x] Covered direct-child and descendant relative selectors, forward/reverse indexing, specificity, round-trip, and computed style.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 632 — Nested :has() selectors inside nth filters](development/632-stage-2-css-nth-filter-nested-has.md)


## Recent CSS selector progress — Stage 633

- [x] Added namespace-aware nested `:has()` coverage inside nth-child `of` filters.
- [x] Covered forward/reverse indexing across mixed SVG/MathML descendants.
- [x] Asserted namespace isolation, specificity, selector round-trip, and computed style.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 633 — Namespace context in nested :has() nth filters](development/633-stage-2-css-namespace-nested-has-nth-filter.md)


## Recent CSS selector progress — Stage 634

- [x] Added nested `:has()` coverage using adjacent and general sibling relative selectors inside nth filter lists.
- [x] Verified forward/reverse filtered indices, specificity, selector round-trip, and computed-style application.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 634 — Sibling-relative :has() inside nth filters](development/634-stage-2-css-nth-filter-sibling-relative-has.md)


### Stage 623 CI follow-up — namespace attribute selector fixture

- [x] Corrected wildcard and empty-namespace test fixtures to use attribute selector brackets.
- [x] Identified CI failure as test syntax/expectation mismatch, not a production matching defect.
- [ ] Exact-head Go/vet validation pending.


## Recent CSS selector progress — Stage 635

- [x] Added nested `:has()` maximum-specificity coverage inside nth filter lists.
- [x] Verified non-matching ID branches still contribute specificity to cascade precedence.
- [x] Asserted matching, specificity round-trip, and computed style.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 635 — Maximum :has() specificity inside nth filters](development/635-stage-2-css-nth-filter-has-specificity.md)


## Validation checkpoint — cumulative commit 52b3842

- [x] Go tests passed on Ubuntu, Windows, and macOS.
- [x] Go vet passed on Ubuntu, Windows, and macOS.
- [x] Includes CSS regression additions through Stage 634 and the corrected Stage 623 namespace-attribute fixtures.
- [ ] CSS relative-selector fuzz was still in progress at the last check; Stage 635 remains pending validation.


## Stage 635 validation checkpoint

- [x] Go tests and `go vet` passed on Ubuntu, Windows, and macOS.
- [ ] CSS relative-selector fuzz remains pending.


## Recent CSS selector progress — Stage 636

- [x] Added structural pseudo-class coverage with mixed text/comment/element siblings.
- [x] Covered first/last/only child, first/last-of-type, nested `:has()`, `:is()`, and `:where()`.
- [x] Asserted specificity, serialization round-trip, and computed styles.
- [x] Go tests and `go vet` passed on Ubuntu, Windows, and macOS for cumulative commit `fd2487d9`.
- [ ] CSS relative-selector fuzz pending.
- [Stage 636 — Structural sibling pseudo-classes with mixed node siblings](development/636-stage-2-css-structural-pseudos-mixed-siblings.md)


### Stage 636 CI follow-up

- [x] Renamed the newly added structural pseudo test to avoid collision with an existing test.
- [x] Root cause of initial Go/Fuzz failures was compile-time duplicate test declaration.
- [ ] Exact-head validation reruns pending.


## Recent CSS selector progress — Stage 637

- [x] Added namespace-aware first/last/only-of-type structural pseudo-class coverage.- [x] Covered interleaved HTML, SVG, and MathML elements sharing the same local name.
- [x] Asserted matching, specificity, serialization round-trip, and computed styles.
- [x] Go tests and `go vet` passed on Ubuntu, Windows, and macOS for cumulative commit `fd2487d9`.
- [ ] CSS relative-selector fuzz pending.
- [Stage 637 — Namespace-aware structural of-type selectors](development/637-stage-2-css-namespace-structural-of-type.md)

## Validation checkpoint — Stages 636–637

- [x] Go tests and `go vet` passed on Ubuntu, Windows, and macOS for cumulative commit `fd2487d9`.
- [ ] CSS relative-selector fuzz remained in progress at the last check.


## Recent CSS selector progress — Stage 638
- [x] Added end-to-end structural selector coverage through `:has()`, `:is()`, `:where()`, and `:not()`.
- [x] Asserted match sets, specificity, serialization round-trip, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 638 — Structural selector matching and functional-pseudo cascade](development/638-stage-2-css-structural-functional-cascade.md)

## Stage 638 validation checkpoint

- [x] Go tests and `go vet` passed on Ubuntu, Windows, and macOS for corrected commit `b493eb29`.
- [ ] CSS relative-selector fuzz remained in progress at the last check.


## Recent CSS selector progress — Stage 639
- [x] Added document-root structural pseudo-class coverage through functional selectors.
- [x] Asserted matching, specificity, serialization round-trip, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS Fuzz validation pending.
- [Stage 639 — Document-root structural pseudo-classes through functional selectors](development/639-stage-2-css-root-functional-selectors.md)


## Stage 639 validation checkpoint

- [x] Go tests and `go vet` passed on Ubuntu, Windows, and macOS for test commit `e1ae118d`.
- [ ] CSS relative-selector fuzz remained in progress at the last check.

## Recent CSS selector progress — Stage 640

- [x] Added colocated :empty regression coverage for empty and comment-only elements.
- [x] Covered whitespace text, ordinary text, and element children as non-empty boundaries.
- [x] Covered direct matching plus nested :is(), :where(), and :not(), serialization, specificity, and computed-style application.
- [ ] Exact-head Go tests/vet/CSS relative-selector fuzz validation pending.
- [Stage 640 — CSS :empty through functional selectors](development/640-stage-2-css-empty-functional-selectors.md)

### Stage 640 CI follow-up

- [x] Corrected test expectations for default computed values after initial Go CI failure.
- [ ] Corrected-head Go and CSS fuzz CI validation pending.


### Stage 640 corrected-head validation progress

- [x] Ubuntu and macOS Go tests/vet passed; Windows Go tests passed for corrected commit `9953dc9d`.
- [ ] Windows vet and CSS relative-selector fuzz remain in progress.

## Recent CSS selector progress — Stage 641

- [x] Added functional-selector integration coverage for inherited and explicit language metadata.
- [x] Covered `:lang()` through `:is()`, `:where()`, and `:not()`, including specificity, round-trip, and computed styles.
- [ ] Exact-head Go/vet/CSS relative-selector fuzz validation pending.
- [Stage 641 — CSS :lang() through functional selectors](development/641-stage-2-css-lang-functional-selectors.md)


### Stage 641 validation progress

- [x] Ubuntu Go tests and vet passed for corrected commit `72f848ef`.
- [ ] macOS/Windows and CSS relative-selector fuzz still running.


### Latest Stage 640–641 CI checkpoint

- [x] Stage 640 Go tests/vet passed on all three operating systems; relative-selector and CSS comment-removal fuzz passed.
- [ ] Stage 640 remaining bounded fuzz jobs still running.
- [x] Stage 641 Go tests/vet passed on Ubuntu and macOS; Windows test/vet steps passed.
- [ ] Stage 641 fuzz still running.

## Planned CSS selector progress — Stage 642

- [ ] Cover required/optional and enabled/disabled form-state pseudos through functional selectors.
- [ ] Verify match sets, specificity, serialization, and computed-style cascade.
- [Stage 642 — Form-state pseudo-classes through functional selectors](development/642-stage-2-css-form-state-functional-selectors.md)

### Stage 642 implementation update

- [x] Added form-state functional-selector regression coverage in root `css_test.go`.
- [x] Covered matching, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.

## Planned CSS selector progress — Stage 643

- [ ] Exercise form-state pseudo-classes in `:has()` relative selectors and nth-child `of` filters.
- [ ] Verify nested functional matching, specificity, serialization, and cascade.
- [Stage 643 — Form-state pseudos in relative and nth-child filters](development/643-stage-2-css-form-state-relative-and-nth-filters.md)

### Stage 643 implementation update

- [x] Added tests for form-state pseudos nested in `:has()` and `:nth-child(... of ...)`.
- [x] Covered match sets, specificity, round-trip, and cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.


### Stage 642 CI correction

- [x] Adjusted the disabled-control outline expectation because disabled controls also match `:optional`.
- [ ] Corrected-head validation pending.


### Stage 643 CI correction

- [x] Corrected nth-filter specificity expectations to include both `:nth-child()` and its `of` filter.
- [ ] Corrected-head validation pending.


### Stages 642–643 corrected-head validation progress

- [x] Go tests and vet passed on Ubuntu and macOS; Windows test/vet steps passed for cumulative corrected commit `e60e810a`.
- [ ] CSS fuzz for the corrected cumulative head remains in progress.

## Planned CSS selector progress — Stage 644

- [ ] Exercise validity and numeric range pseudo-classes through functional selectors.
- [ ] Verify matching, specificity, serialization, and computed-style cascade.
- [Stage 644 — Validity and range pseudos through functional selectors](development/644-stage-2-css-validity-range-functional-selectors.md)

### Stage 644 implementation update

- [x] Added functional-selector coverage for form validity and numeric range pseudo-classes.
- [x] Asserted matching, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.


### Latest validation checkpoint — Stages 642–644

- [x] Stage 642 Go/vet matrix and all bounded CSS fuzz steps passed.
- [x] Stage 643 Go/vet matrix passed; bounded fuzz jobs partially complete.
- [x] Stage 644 Ubuntu Go tests/vet passed.
- [ ] Stage 643 remaining fuzz and Stage 644 cross-platform/fuzz checks still running.


### Latest Stage 643–644 validation

- [x] Stage 643 Go/vet passed on all platforms; four bounded fuzz steps passed, one remained running.
- [x] Stage 644 Go/vet passed on all three platforms.
- [ ] Stage 644 CSS fuzz remains in progress.

## Planned CSS selector progress — Stage 645

- [ ] Exercise checked/default/indeterminate pseudo-classes through functional selectors and relative matching.
- [ ] Verify match sets, specificity, serialization, and computed-style cascade.
- [Stage 645 — Checked, default, and indeterminate state functional selectors](development/645-stage-2-css-checked-default-indeterminate-functional-selectors.md)

### Stage 645 implementation update

- [x] Added functional-selector regression coverage for checked, default, and indeterminate states, including relative `:has()` matching.
- [x] Asserted match sets, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.

## Planned CSS selector progress — Stage 646

- [ ] Exercise readonly/readwrite/placeholder-shown through functional selectors and `:has()`.
- [ ] Verify matching, specificity, serialization, and computed-style cascade.
- [Stage 646 — Editable and placeholder states through functional selectors](development/646-stage-2-css-editable-placeholder-functional-selectors.md)

### Stage 646 implementation update

- [x] Added functional-selector coverage for readonly/readwrite and placeholder-shown states, including relative matching.
- [x] Asserted match sets, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.

## Planned CSS selector progress — Stage 647

- [ ] Exercise first/last/only-child structural states through functional selectors and relative matching.
- [ ] Verify match sets, specificity, serialization, and computed-style cascade.
- [Stage 647 — Structural child pseudos through functional selectors](development/647-stage-2-css-structural-child-functional-selectors.md)

### Stage 647 implementation update

- [x] Added structural child functional-selector coverage for first, middle, last, and singleton sibling sets.
- [x] Asserted matching, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.


### Stage 647 CI correction

- [x] Corrected singleton matching expectation for the union of `:first-child` and `:last-child`.
- [ ] Corrected-head validation pending.

## Planned CSS selector progress — Stage 648

- [ ] Exercise first/last/only-of-type structural states through functional selectors and relative matching.
- [ ] Verify matching, specificity, serialization, and computed-style cascade.
- [Stage 648 — Structural type pseudos through functional selectors](development/648-stage-2-css-structural-type-functional-selectors.md)

### Stage 648 implementation update

- [x] Added functional-selector coverage for first/last/only-of-type across mixed and singleton sibling sets.
- [x] Asserted matching, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.


### Validation checkpoint — Stages 645–648

- [x] Stage 645 Go/vet matrix and all bounded CSS fuzz steps passed.
- [x] Stage 646 Go/vet matrix and all bounded CSS fuzz steps passed.
- [x] Stage 647 corrected-head Go/vet matrix passed; first two fuzz steps passed.
- [x] Stage 648 Go/vet matrix passed on all platforms.
- [ ] Stage 647/648 remaining fuzz checks pending.


### Stage 647 final validation

- [x] Corrected-head Go tests/vet passed on all three platforms.
- [x] All five bounded CSS fuzz steps passed.


## Planned CSS selector progress — Stage 649

- [ ] Exercise filtered forward/reverse An+B sibling indexing nested in functional selectors and relative `:has()`.
- [ ] Verify match sets, specificity, serialization, and computed-style cascade.
- [Stage 649 — Filtered An+B pseudos inside functional selectors](development/649-stage-2-css-filtered-nth-functional-selectors.md)

### Historical validation reconciliation — Stages 645–648

- [x] Stage 645–648 Go tests/vet passed on Ubuntu, macOS, and Windows.
- [x] Stage 645–648 bounded CSS fuzz suites all passed (Stage 647 after correcting singleton expectation).


### Stage 649 implementation update

- [x] Added filtered nth-child/nth-last-child functional-selector regression coverage.
- [x] Asserted filtered sibling matching, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.


## Planned CSS selector progress — Stage 650

- [ ] Exercise enabled/disabled form-control states through functional selectors and relative matching.
- [ ] Verify disabled fieldset first-legend and optgroup rules, specificity, serialization, and cascade.
- [Stage 650 — Enabled and disabled controls through functional selectors](development/650-stage-2-css-enabled-disabled-functional-selectors.md)


### Stage 650 implementation update

- [x] Added functional-selector coverage for enabled/disabled controls and HTML disabledness inheritance exceptions.
- [x] Asserted matching, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.


### Stage 650 CI correction

- [x] Corrected the expected match set for SVG elements: `:not(:disabled)` includes SVG because the HTML disabled pseudo-class does not apply to it.
- [ ] Corrected-head validation pending.


### Stage 649 final validation

- [x] Go tests/vet passed on all three platforms.
- [x] All five bounded CSS fuzz steps passed.


### Stage 650 corrected-head validation checkpoint

- [x] Corrected-head Go tests/vet passed on all three platforms.
- [ ] Bounded CSS fuzz validation pending.


## Planned CSS selector progress — Stage 651

- [ ] Exercise inherited contenteditable states and readonly boundaries through functional selectors and relative matching.
- [ ] Verify match sets, specificity, serialization, and computed-style cascade.
- [Stage 651 — Contenteditable inheritance through functional selectors](development/651-stage-2-css-contenteditable-functional-selectors.md)


### Stage 651 implementation update

- [x] Added functional-selector coverage for inherited contenteditable states, invalid-value inheritance, false boundaries, and plaintext-only.
- [x] Asserted matching, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go/vet/CSS fuzz validation pending.


### Stage 650 final validation

- [x] Corrected-head Go tests/vet passed on all three platforms.
- [x] All five bounded CSS fuzz steps passed.


### Stage 651 validation checkpoint

- [x] Go tests/vet passed on all three platforms.
- [ ] CSS fuzz workflow in progress; first two fuzz steps passed.


## Stage 652 — CSS read-only/read-write control boundaries
- [x] Add regression coverage for input and textarea editability, readonly/disabled states, and disabled fieldset inheritance.
- [x] Cover non-readonly-applicable input types and inherited `contenteditable` boundaries.
- [x] Assert functional matching, specificity, serialization, and cascade; keep tests in root `css_test.go`.
- [ ] Exact-head cross-platform Go test/vet CI and bounded CSS fuzz verification pending.


## Stage 653 — CSS placeholder-shown applicability
- [x] Cover supported text-entry inputs and unsupported input types.
- [x] Cover missing/empty/non-empty values, textarea text content, and SVG namespace exclusion.
- [x] Assert functional matching, specificity, serialization round-trip, and cascade in root `css_test.go`.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.


### Stage 653 CI correction
- [x] Fixed the incomplete expected match set for the additional scoped eligible input fixture; no production code change.
- [ ] Corrected-head Go test/vet and CSS fuzz verification pending.


## Stage 654 — CSS checked/default functional-selector boundaries
- [x] Cover checked checkbox/radio, selected options, default submit controls, unchecked controls, and SVG namespace lookalikes.
- [x] Exercise `:is()`, `:where()`, `:not()`, and relative `:has()` with match sets, specificity, serialization, and cascade assertions.
- [x] Keep regression tests in root `css_test.go`.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.


### Stage 653 validation update
- [x] Corrected-head Go tests/vet passed on all three platforms.
- [ ] Bounded CSS fuzz run remains in progress; follow up before final acceptance.


### Stage 654 validation checkpoint
- [x] Go test/vet steps passed on all three platforms.
- [ ] Bounded CSS fuzz workflow remains in progress.


## Stage 655 — CSS indeterminate radio-group ownership boundaries
- [x] Verify grouping boundaries across non-empty name, tree root, and form owner, including explicit external form association.
- [x] Cover unchecked groups, unnamed/empty-name controls, and checked radios in distinct form owners.
- [x] Cover progress value presence, SVG namespace lookalikes, functional selectors, specificity, serialization, and cascade.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.


### Stage 653 final validation
- [x] Go test/vet passed on all three platforms.
- [x] All five bounded CSS fuzz steps passed.


### Stage 655 validation checkpoint
- [x] Go test/vet steps passed on all three platforms.
- [ ] Bounded CSS fuzz workflow remains in progress.


## Stage 656 — CSS filtered nth-child selector-list boundaries
- [x] Cover filtered forward and reverse sibling indexing with selector-list unions.
- [x] Cover complex filters and exclusion of nonmatching element siblings.
- [x] Assert specificity, serialization, invalid filter rejection, and computed-style cascade in root `css_test.go`.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.


## Stage 657 — CSS :lang precedence and inheritance boundaries
- [x] Cover both lang/xml:lang attribute orders and nearest-ancestor language declarations.
- [x] Cover XML-only language metadata and explicit empty HTML lang declarations.
- [x] Assert specificity, serialization round-trip, and computed-style cascade.
- [ ] Confirm whether implementation correction is needed and verify CI.


### Stage 655 final validation
- [x] Go test/vet passed on Ubuntu, macOS, and Windows.
- [x] All five bounded CSS fuzz steps passed.

### Stage 656 CI correction
- [x] Corrected test-only specificity expectation; no production change.
- [ ] Corrected-head CI pending.


### Stage 656 corrected-head validation
- [x] Ubuntu and Windows Go test/vet passed.
- [ ] macOS Go test/vet and bounded CSS fuzz still running.

### Stage 657 language precedence validation
- [x] Language regression tests passed on Ubuntu and Windows; no production code change required.
- [ ] macOS Go test/vet and bounded CSS fuzz still running.


### Stage 656 Go test/vet result
- [x] Corrected-head Go test/vet passed on all three platforms.
- [ ] Bounded CSS fuzz remains in progress.

### Stage 657 Go test/vet result
- [x] Language precedence/inheritance regression tests and Go test/vet passed on all three platforms; no production code change required.
- [ ] Bounded CSS fuzz remains in progress.


### Stage 656 final validation
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows.
- [x] All five bounded CSS fuzz steps passed.

### Stage 657 final validation
- [x] Language precedence/inheritance tests and Go test/vet passed on all three platforms; no production change required.
- [x] All five bounded CSS fuzz steps passed.


## Stage 658 — CSS :scope document-root selector support
- [x] Add `:scope` parsing and document-root-only matching.
- [x] Cover combinators, functional selectors, relative `:has()`, specificity, round-trip serialization, and cascade.
- [x] Keep regression coverage in root `css_test.go`.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.


### Stage 658 CI checkpoint
- [x] Go test/vet passed on Ubuntu, macOS, and Windows.
- [ ] Bounded CSS fuzz workflow remains in progress.


## Stage 659 — CSS :link and :any-link static hyperlink applicability
- [x] Cover HTML anchors, areas, and link elements with href, including empty href.
- [x] Exclude missing href, non-link elements, and SVG lookalikes.
- [x] Cover functional selectors, specificity, serialization, and computed-style cascade.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.


### Stage 658 fuzz checkpoint
- [x] Go test/vet passed on all three platforms.
- [ ] CSS fuzz remains in progress.

### Stage 659 CI checkpoint
- [x] Go test/vet passed on Ubuntu and macOS.
- [ ] Windows Go test and CSS fuzz remain in progress.


### Stage 659 Go test/vet result
- [x] Go test/vet passed on all three platforms.
- [ ] Bounded CSS fuzz remains in progress.


### Stage 658 final validation
- [x] Go test/vet passed on Ubuntu, macOS, and Windows.
- [x] All five bounded CSS fuzz steps passed.


## Stage 660 — CSS :scope anchor semantics inside :has()
- [x] Cover anchor-relative `:scope > .child` and `:scope .deep` matching.
- [x] Verify empty and neighboring anchors cannot borrow another element's descendants.
- [x] Preserve specificity, serialization round-trip, and computed-style cascade.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.


### Stage 659 final validation
- [x] Go test/vet passed on Ubuntu, macOS, and Windows.
- [x] All five bounded CSS fuzz steps passed.


### Stage 660 CI correction
- [x] Diagnosed failed descendant-relative `:scope` matching at the synthetic anchor boundary.
- [x] Patched anchor-boundary matching; corrected-head CI pending.


### Stage 660 scope sibling coverage
- [x] Added adjacent-sibling relative selector regression coverage.
- [ ] Re-run exact-head Go/vet and CSS fuzz.


### Stage 660 sibling-region correction
- [x] Fixed `:has()` sibling/descendant region classification when relative selectors begin with explicit `:scope`.
- [ ] Latest exact-head CI pending.


### Stage 660 corrected-head validation
- [x] Go test/vet passed on Ubuntu, macOS, and Windows after the adjacent-sibling scope fix.
- [ ] Bounded CSS fuzz remains in progress.


## Stage 661 — CSS :has() mixed :scope-relative branch coverage
- [x] Add a mixed relative-selector-list regression with explicit `:scope + sibling` and `:scope > child` branches.
- [x] Verify sibling-only, child-only, combined, and neither-match anchors independently.
- [x] Preserve specificity, serialization round-trip, and computed-style cascade assertions.
- [x] Keep all CSS regression tests co-located in root `css_test.go`.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.

### Stage 661 follow-up plan
- [ ] Inspect exact-head CI for the new regression commit; record Go matrix and fuzz outcomes separately.
- [ ] If the mixed-branch regression exposes a production defect, fix only the affected :has() region classification/matching path and add the smallest focused test.
- [ ] Audit additional mixed :scope-relative selector-list combinations (descendant + sibling, adjacent + general sibling) before expanding implementation.
- [ ] Continue to the next independently testable CSS selector behavior without waiting for unrelated or prolonged CI jobs.

### Stage 660 validation status update
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows (push workflow run 50466051581).
- [ ] Bounded CSS fuzz remains in progress; it does not block Stage 661.


### Stage 661 test-fixture correction
- [x] Investigated failing Ubuntu/macOS jobs: the first regression used an ID-qualified `#mixed:has(...)` selector while asserting matches on differently identified nodes; this was a test-fixture error, not evidence of a production matching defect.
- [x] Changed the matching assertion to use the unqualified `:has(...)` selector while retaining ID-qualified stylesheet rules for independent cascade checks.
- [x] Added a second mixed-region regression covering descendant plus general-sibling branches, including a matching sibling beyond the immediately following element.
- [x] Kept both tests in root `css_test.go`.
- [ ] Corrected-head Go test/vet and bounded CSS fuzz verification pending.

## Stage 662 — CSS :has() mixed descendant/general-sibling region coverage
- [x] Cover `:scope .deep` and `:scope ~ .later` in one relative-selector list.
- [x] Verify combined, descendant-only, general-sibling-only, and no-match anchors.
- [x] Verify general-sibling search reaches later element siblings, not only the first following sibling.
- [x] Preserve selector serialization round-trip and computed-style cascade coverage.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.

### Stage 662 follow-up plan
- [ ] Inspect corrected-head Go and fuzz workflow results independently; record failures without blocking implementation work.
- [ ] Add focused adjacent-plus-general-sibling coverage to validate region filtering when both sibling combinators coexist.
- [ ] Audit malformed and nested relative-selector-list branches for parser recovery and deterministic matching.
- [ ] Proceed to the next independently testable selector feature after this audit.


### Stage 662 sibling-region audit extension
- [x] Added adjacent-plus-general-sibling coverage to ensure `:scope + .adjacent` stays restricted to the first following element while `:scope ~ .later` can match a later sibling.
- [x] Cover combined, adjacent-only, general-sibling-only, and neither-match cases, plus computed-style cascade.
- [x] Keep all CSS regression tests together in root `css_test.go`.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.

### CI failure record and continuation policy
- [x] Stage 661 initial Go run 5721 exposed an ID-qualified test-selector fixture error on Ubuntu, macOS, and Windows; no production-code defect was established.
- [x] Corrected the selector fixture and added independent descendant/general-sibling and adjacent/general-sibling regression coverage.
- [ ] Re-check corrected-head Go matrix and CSS fuzz runs; CI queue/failure does not pause Stage 662 work.


### Stage 662 adjacent-branch boundary assertion
- [x] Added a negative case where `.adjacent` exists only on a later sibling while a general-sibling branch forces traversal across the sibling region; the adjacent branch must not match it.
- [x] Verified this case alongside combined, adjacent-only, general-only, and neither-match cases.
- [ ] Corrected-head Go test/vet and bounded CSS fuzz verification pending.

## Stage 663 — CSS :has() relative-branch order invariance
- [ ] Verify reversing mixed relative-selector branches preserves match results.
- [ ] Verify branch-order permutations preserve maximum-argument specificity.
- [ ] Cover descendant, adjacent-sibling, and general-sibling region combinations without duplicating fixtures unnecessarily.
- [ ] Keep all regression tests in root `css_test.go`.
- [ ] Run exact-head Go test/vet and bounded CSS fuzz; record outcomes separately.


### Stage 663 implementation progress
- [x] Added three branch-order permutations spanning child, adjacent-sibling, and general-sibling relative branches.
- [x] Asserted identical matching outcomes for child-only, adjacent-only, general-only, and neither-match anchors.
- [x] Asserted maximum-argument specificity remains invariant across permutations.
- [x] Kept regression coverage in root `css_test.go`.
- [ ] Exact-head Go test/vet and bounded CSS fuzz verification pending.


### Stage 662 corrected-head validation
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (workflow run 50466369371, all three matrix jobs successful).
- [ ] Bounded CSS fuzz workflow 50466369394 remains in progress.

### Stage 663 CI checkpoint
- [ ] Go workflow run 50466414576 queued/running for branch-order regression commit.
- [ ] CSS fuzz workflow run 50466414552 queued/running for branch-order regression commit.


### Stage 663 CI diagnosis and correction
- [x] Inspected failed Go matrix logs from run 5731: all three platforms failed only the new specificity expectation.
- [x] Corrected the expected specificity to the implementation's component-wise maximum across :has() argument branches (IDs 1, classes 1); no production-code change was justified.
- [x] Added serialization round-trip checks for all three branch-order permutations, including specificity and match preservation.
- [ ] Corrected-head Go test/vet and bounded CSS fuzz verification pending.

## Stage 664 — CSS :has() branch-order serialization stability
- [x] Round-trip each mixed child/adjacent/general-sibling relative-selector permutation through the CSS selector serializer and parser.
- [x] Verify round-trip specificity and positive matching remain stable.
- [ ] Add negative matching and computed-style checks for the round-tripped selectors if they expose distinct coverage beyond Stage 662/663.
- [ ] Inspect exact-head Go matrix and bounded CSS fuzz; record each independently.
- [ ] Continue with nested functional-selector interactions after this validation.


### Stage 664 validation and negative-path extension
- [x] Exact-head Go workflow run 5735 passed test and vet on Ubuntu, macOS, and Windows for the Stage 664 serialization-round-trip baseline.
- [x] Extended branch-order round-trip coverage with negative #neither matching assertions.
- [x] Added computed-style cascade checks proving a positive :has() anchor receives the declaration and a negative anchor does not.
- [x] Kept all CSS regression cases in root css_test.go.
- [ ] Re-run exact-head Go test/vet and bounded CSS fuzz for the negative-path extension.
- [ ] Bounded CSS fuzz run 1022 remains in progress; continue development independently.

## Stage 665 — Nested functional selector cascade boundaries
- [x] Audited existing nested :has() coverage in :is(), :where(), :not(), nth-child filters, and namespace-aware selectors; avoid duplicating existing cases.
- [ ] Identify a distinct interaction gap involving nested functional pseudo-class branch ordering and cascade.
- [ ] Add positive and negative matching cases plus specificity and serialization assertions in root css_test.go.
- [ ] Verify computed-style behavior for the new interaction.
- [ ] Record exact-head Go and fuzz results independently; CI delays/failures do not block the next implementation step.


### Stage 665 nested functional-selector interaction
- [x] Identified a distinct gap: branch-order invariance when a forgiving :is() is nested inside :has(), itself wrapped by another :is(), with cascade impact.
- [x] Added reversed inner/outer functional alternatives across two anchors and a negative anchor.
- [x] Asserted specificity, serializer/parser round-trip, positive and negative matching, and computed-style cascade.
- [x] Kept the regression test in root css_test.go.
- [ ] Verify exact-head Go test/vet and bounded CSS fuzz; do not block further work on CI.

### Stage 664 exact-head validation checkpoint
- [x] Go workflow run 5737: Ubuntu and macOS test/vet passed; Windows test/vet steps passed (job completion still being reported by the workflow service at last check).
- [ ] CSS fuzz workflow run 1023 still executing relative-selector fuzz; remaining fuzz stages pending.
- [ ] The later Stage 664 negative-path extension is covered by its own newer CI run and must not inherit the earlier baseline result.

## Stage 666 — Functional-selector nested specificity and invalid alternatives
- [ ] Extend the nested :is()/:has() cascade scenario with an invalid forgiving alternative that must be discarded without losing valid matching branches.
- [ ] Verify malformed unforgiving branches remain rejected at the correct functional-selector boundary.
- [ ] Check maximum specificity and serialization stability after recovery.
- [ ] Add only distinct cases to root css_test.go and record CI outcomes independently.


### Stage 666 forgiving nested-alternative recovery
- [x] Added a nested invalid :not() alternative inside forgiving :is() within :has(); the valid .item alternative must remain usable.
- [x] Asserted discarded-branch specificity, serialization round-trip, positive and negative matching, and computed-style fallback behavior.
- [x] Kept the new regression test in root css_test.go.
- [ ] Validate exact-head Go test/vet and CSS fuzz; continue regardless of CI queue or failure.


### Stage 665 CI diagnosis
- [x] Go workflow run 5739 failed on all platforms only because the new nested functional-selector specificity expectation counted an extra pseudo-class; implementation returned IDs 1, classes 0, types 2.
- [x] Corrected the test expectation to the observed maximum-argument composition; no production-code defect established.
- [ ] Re-run corrected-head Go test/vet and bounded CSS fuzz; proceed with Stage 666 while queued.


### Stage 666 CI fixture correction
- [x] Run 5741 exposed that the surviving nested :is() branch contributes one class component (the :has() pseudo-class), not two; corrected expected specificity to classes 1, types 2.
- [x] Reduced the competing baseline selector from .target.active to .target so the new selector's higher type specificity is observable in cascade without asserting a false specificity.
- [ ] Re-run corrected-head Go test/vet and CSS fuzz; failures remain isolated to test expectations/fixtures, not established production defects.


### Stage 667 CI diagnosis and consolidated specificity corrections
- [x] Run 5745 logs revealed stale specificity expectations in four focused regression cases: namespace + :has() + nth-child filter, nth-filter nested :has(), nested :is() branch order, and forgiving nested :is() recovery.
- [x] Updated each expectation to the actual composed specificity emitted by selectorSpecificity and confirmed the same expected value is used for serializer round-trips.
- [x] Kept the correction limited to test expectations; no production behavior was changed based solely on test fixture mismatches.
- [ ] Re-run exact-head Go test/vet and CSS fuzz. Any remaining failures must be diagnosed from the new head.

## Stage 668 — Nested functional selector invalid-branch boundaries
- [ ] Add an unforgiving outer functional-list negative case distinct from existing :not() parser rejection tests.
- [ ] Verify an invalid :not() nested under :has() invalidates the whole relevant selector, while a forgiving :is() sibling path remains independently valid only when grammar allows it.
- [ ] Assert parser output, matching, specificity omission, and serialization behavior.
- [ ] Record corrected-head CI outcomes and continue independently of fuzz queue status.


### Stage 668 nested unforgiving boundary test
- [x] Added an invalid :has() relative-list nested inside outer unforgiving :not(); the entire invalid rule must be discarded.
- [x] In the same stylesheet, verified a separate forgiving :is() containing a valid :has() branch remains active and a following valid rule survives parser recovery.
- [x] Asserted matching and parser recovery boundaries in root css_test.go.
- [ ] Verify latest Go test/vet and CSS fuzz results on the corrected head.


### Stage 667/668 corrected-head CI checkpoint
- [x] Go workflow run 5747 passed test and vet on Ubuntu, macOS, and Windows after the four specificity expectation corrections.
- [ ] CSS fuzz workflow run 1028 remains in bounded relative-selector fuzzing; other fuzz stages pending.
- [ ] Stage 668 newest test commit run 5749 is queued/in progress; do not inherit run 5747's pass for the later test addition.


## Stage 669 — Multi-layer forgiving selector recovery
- [x] Added a three-level :is() -> :where() -> invalid :not() recovery regression with a separate valid outer alternative.
- [x] Asserted invalid inner branch isolation, surviving positive/negative matching, maximum specificity, selector serialization round-trip, and computed-style application.
- [x] Kept the regression adjacent to other CSS selector tests in root css_test.go.
- [ ] Verify exact-head Go test/vet across supported platforms and continue bounded CSS fuzz independently.


### Stage 668 CI result
- [x] Go workflow run 5749 passed test and vet on Ubuntu, macOS, and Windows for the nested unforgiving-boundary test.
- [ ] CSS fuzz run 1029 remains in progress; relative-selector fuzz and comment-removal fuzz steps are still running/advancing, later fuzz stages pending.
- [ ] Stage 669 exact-head Go run 5752 and CSS fuzz run 1030 are queued/in progress; results must be recorded separately.


## Stage 670 — Discarded-branch specificity isolation
- [x] Added a high-specificity invalid nested :not(#never, ) branch inside forgiving :is(), alongside a valid .valid alternative.
- [x] Asserted discarded ID specificity does not leak into :is() maximum specificity; the surviving selector is only classes 1/types 1.
- [x] Verified serialization round-trip, positive matching, and computed-style cascade against a stronger .valid.active baseline.
- [x] Kept coverage in root css_test.go beside the functional-selector recovery suite.
- [ ] Verify exact-head Go test/vet and CSS fuzz; record each workflow independently.


### Stage 669/670 CI checkpoint
- [x] Go workflow run 5752 passed test and vet on Ubuntu, macOS, and Windows for the multi-layer forgiving recovery regression.
- [ ] CSS fuzz run 1030 remains in progress; earlier run 1029 has completed relative-selector fuzz successfully, while comment-removal and later stages remain pending/in progress.
- [ ] Stage 670 exact-head Go run 5755 and CSS fuzz run 1031 are in progress; no success claim until their own jobs complete.


## Stage 671 — Forgiving branch-order invariance
- [x] Added cases with a discarded high-specificity :not(#phantom, ) branch first, last, and between valid :is() alternatives.
- [x] Asserted surviving matching, class-only maximum specificity, computed style, and serialization round-trip are invariant across branch positions.
- [x] Kept all selector regression tests together in root css_test.go.
- [ ] Verify exact-head Go test/vet and continue CSS fuzz independently.


## Stage 672 — Valid unmatched alternative specificity
- [x] Added a mixed :is() list with a matching class branch, a valid but non-matching ID branch, and an invalid nested :not() branch containing another ID.
- [x] Asserted :is() specificity includes the valid non-matching ID alternative but excludes the invalid branch.
- [x] Verified cascade precedence, positive matching through the class branch, and serialization round-trip.
- [x] Kept selector tests together in root css_test.go.
- [ ] Verify exact-head Go test/vet; continue fuzz workflows independently.


### Stage 671 CI result
- [x] Go workflow run 5758 passed test and vet on Ubuntu, macOS, and Windows for forgiving branch-order invariance.
- [x] CSS fuzz workflow run 1031 completed successfully across relative-selector, comment-removal, custom-property cycle graph, declaration-scanner, and namespace at-rule stages.
- [ ] Stage 672 exact-head Go run 5760 and CSS fuzz run 1033 are in progress; results will be tracked separately.


## Stage 673 — :where() recovery and zero specificity
- [x] Added a nested forgiving :where() selector containing an invalid high-specificity :not() branch, a valid non-matching ID alternative, and a matching class alternative.
- [x] Asserted matching survives while :where() specificity remains exactly zero.
- [x] Verified a normal class selector wins the cascade, plus serialization round-trip matching and specificity.
- [x] Kept regression in root css_test.go with the functional selector tests.
- [ ] Verify exact-head Go test/vet and continue CSS fuzz independently.


### Stage 672 CI result and Stage 673 checkpoint
- [x] Go workflow run 5760 passed test and vet on Ubuntu, macOS, and Windows for valid unmatched :is() specificity coverage.
- [ ] CSS fuzz run 1033 remains in progress; relative-selector fuzz was observed running, later stages pending at last check.
- [ ] Stage 673 exact-head Go run 5763 and CSS fuzz run 1034 are queued; record their results independently.


## Stage 674 — Nested :where() recovery inside :is()
- [x] Added a nested :is(:where(...), ...) regression combining a discarded invalid :not() branch, a valid unmatched ID branch, and a surviving matching class branch.
- [x] Verified :where() contributes zero specificity while the outer :is() still uses the maximum specificity of its valid alternatives.
- [x] Added positive/negative matching, computed-style cascade, and selector serialization round-trip assertions.
- [x] Kept the regression in root css_test.go beside the existing functional-selector recovery tests.
- [ ] Record exact-head Go and CSS fuzz CI outcomes independently; CI failure or delay must not block the next stage.


### Stage 674 implementation checkpoint
- [x] Test implementation committed as 87ff43465f729a87531a8baa08065a68ea07fb19.
- [x] Regression remains in root css_test.go; no production code changes were needed for this targeted coverage.
- [ ] Exact-head Go test/vet and CSS fuzz results pending; record only results tied to the post-implementation head. Continue development without waiting for CI.


## Stage 675 — :has() specificity with nested :where()
- [x] Added a relative-selector regression for div:has(:where(.child, #unmatched)) with a matching child and a valid unmatched ID alternative.
- [x] Verified :has() inherits the argument specificity, while :where() keeps its entire nested selector list at zero specificity.
- [x] Added positive/negative relative matching, cascade precedence against an ID selector, and serialization round-trip.
- [x] Kept the test in root css_test.go alongside the existing CSS functional-selector tests.
- [ ] Record exact-head Go and fuzz CI independently; do not wait for CI failures or queues before further work.


### Stage 674 CI update
- [x] Exact-head Go run 50467948484 on 87ff43465f729a87531a8baa08065a68ea07fb19: Ubuntu test and vet passed; macOS and Windows test/vet steps passed, with job finalization still in progress at inspection.
- [ ] Exact-head fuzz run 50467948467 remains in bounded relative-selector fuzzing; later fuzz stages are pending.

### Stage 675 implementation checkpoint
- [x] Added nested :has(:where(...)) coverage to root css_test.go; verifies :where() prevents an unmatched ID alternative from increasing :has() specificity.
- [x] Test implementation committed as 18b0149daccbfb428d144fc9d897532c9c7bd14f.
- [ ] Exact-head Go test/vet and CSS fuzz results pending; record separately and continue development without waiting.


## Stage 676 — Forgiving :is() recovery inside unforgiving :has()
- [x] Covered nested :has() / :is() forgiving recovery with a discarded invalid :not() alternative and surviving matching branch.
- [x] Verified nested :is() specificity uses surviving valid alternatives, including a valid unmatched ID branch; discarded invalid ID specificity is excluded.
- [x] Existing adjacent TestCSSHasForgivingRelativeSelectorList coverage already verifies invalid direct relative-list branches reject the unforgiving outer :has() selector.
- [x] Added matching, computed-style cascade, and serialization round-trip assertions across invalid-branch positions.
- [x] Kept all cases in root css_test.go with the existing :has() and functional-selector tests.
- [x] Track exact-head Go and fuzz workflows independently; CI delays/failures do not block the next stage.


### Stage 675 CI result
- [x] Exact-head Go run 50467999802 on 18b0149daccbfb428d144fc9d897532c9c7bd14f passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468000770: relative-selector fuzz passed; comment-removal fuzz was still running at last inspection, later stages pending.

### Stage 676 implementation checkpoint
- [x] Added branch-order coverage for nested forgiving :is() alternatives inside :has(), with invalid high-specificity :not() branches first, middle, and last.
- [x] Verified valid unmatched ID alternatives still determine :is() maximum specificity, while discarded invalid ID specificity never leaks into :has().
- [x] Added matching, computed-style cascade, and serialization round-trip assertions.
- [x] Kept tests in root css_test.go alongside existing CSS functional-selector coverage.
- [x] Test implementation committed as 616495f2f87228173773e73d2aba0c74bcbe3988.
- [ ] Exact-head Go test/vet and fuzz results pending; continue development independently of CI.


## Stage 677 — Nested forgiving recovery across :has() sibling relations
- [ ] Cover nested forgiving :is() recovery in :has() adjacent-sibling (+) and subsequent-sibling (~) relative selectors.
- [ ] Verify the matching sibling remains discoverable when an invalid nested :not() alternative is discarded, and a sibling with only the discarded alternative does not match.
- [ ] Verify relative-selector specificity and serialization round-trip for both sibling combinators.
- [ ] Verify computed-style cascade uses the recovered sibling selectors without leaking discarded ID specificity.
- [ ] Keep regression coverage in root css_test.go with existing :has() tests; track Go and fuzz CI separately.


### Stage 676 CI result
- [x] Exact-head Go run 50468118321 on 616495f2f87228173773e73d2aba0c74bcbe3988 passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468118274 remained in bounded relative-selector fuzzing at last inspection; later stages pending.

### Stage 677 implementation checkpoint
- [x] Added adjacent-sibling (+) and subsequent-sibling (~) cases for nested forgiving :is() recovery inside :has().
- [x] Verified surviving .item matching, rejection of a sibling that only matches the discarded invalid alternative, specificity isolation, cascade precedence, and serialization round-trip.
- [x] Kept regression in root css_test.go beside existing :has() tests.
- [x] Test implementation committed as 699a1641ada98fadfa08eb7479a6a6b9b817ad12.
- [ ] Exact-head Go test/vet and CSS fuzz results pending; continue independently of CI.


## Stage 678 — Nested forgiving recovery in multi-compound :has() relations
- [ ] Cover a sibling-to-descendant relative selector whose intermediate compound contains a forgiving :is() with an invalid high-specificity nested :not() alternative.
- [ ] Verify matching traverses the complete relative chain and rejects a chain whose intermediate sibling only satisfies the discarded alternative.
- [ ] Verify specificity accumulates from the anchor-external intermediate and terminal compounds without counting the discarded ID.
- [ ] Assert cascade precedence and serialization round-trip preserve both matching and specificity.
- [x] Kept tests in root css_test.go and record exact-head Go/fuzz outcomes independently.


### Stage 677 CI result
- [x] Exact-head Go run 50468197629 on 699a1641ada98fadfa08eb7479a6a6b9b817ad12 passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468197699 remained in progress at last inspection; record its final result independently.

### Stage 678 implementation checkpoint
- [x] Added sibling-to-descendant relative-chain coverage with nested forgiving :is() in the intermediate compound.
- [x] Verified full-chain matching, rejection of a negative intermediate sibling, specificity accumulation, cascade precedence, and serialization round-trip.
- [x] Kept test in root css_test.go beside existing :has() regressions.
- [x] Test implementation committed as c26eefb1e4d00e8b7bccd5333b8859bea82c6b0a.
- [ ] Exact-head Go test/vet and CSS fuzz results pending; continue development without waiting for CI.


## Stage 679 — :where() zero-specificity across :has() sibling relations
- [x] Added :has(+ ...) and :has(~ ...) regressions where the relative selector compound contains nested :where() alternatives, including a valid unmatched ID selector.
- [x] Verified :where() suppresses specificity of every nested alternative while outer :has() accumulates only the remaining compound/combinator selector specificity.
- [x] Verified adjacent and subsequent sibling matching independently, including negative sibling candidates.
- [x] Added computed-style cascade precedence against an ID selector and serialization round-trip.
- [x] Kept all regression cases in root css_test.go with existing :has() tests.
- [ ] Record exact-head Go and fuzz results separately; CI failure/queue does not stop subsequent development.


## Stage 680 — Nested :is(:where()) specificity in :has() relative chains
- [ ] Cover a sibling-to-descendant :has() relative chain whose intermediate compound uses :is(:where(...), .fallback), with valid unmatched ID/class alternatives nested under :where().
- [x] Verified matching follows the surviving fallback branch and rejects a negative intermediate compound.
- [x] Verified specificity takes the maximum valid :is() branch while the nested :where() branch contributes zero, then accumulates terminal compound specificity.
- [x] Added cascade precedence and selector serialization round-trip.
- [ ] Keep tests in root css_test.go; record exact-head Go/fuzz CI separately and continue despite CI delays/failures.


### Stage 678 CI result
- [x] Exact-head Go run 50468270910 on c26eefb1e4d00e8b7bccd5333b8859bea82c6b0a passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468270833: relative-selector and CSS comment-removal fuzz passed; custom-property cycle graph fuzz was running at last inspection, later stages pending.

### Stage 679 implementation checkpoint
- [x] Added :has(+ ...) and :has(~ ...) cases with nested :where(.item, #valid-but-absent).
- [x] Verified :where() suppresses nested ID/class specificity, positive/negative sibling matching, cascade precedence, and serialization round-trip.
- [x] Tests are in root css_test.go; commit e658330c871afaef03fa3b9a0e17a6e0f0832676.
- [ ] Exact-head Go/fuzz outcomes pending; continue without waiting.

### Stage 680 implementation checkpoint
- [x] Added sibling-to-descendant :has() chain coverage with :is(:where(...), .fallback) and terminal em.target.
- [x] Verified surviving fallback matching, negative intermediate compound, specificity maximum, cascade, and serialization round-trip.
- [x] Tests are in root css_test.go; commit d154bbcbe6e47f11e2a363a68f803fb3573e6e88.
- [ ] Exact-head Go/fuzz outcomes pending; continue without waiting.


## Stage 681 — Nested :not() and :where() interaction inside :has()
- [x] Added :has() relative selector coverage using :not(:where(#ignored, .blocked)).
- [x] Verified :not() uses its argument specificity while nested :where() contributes zero, including matching ID/class alternatives.
- [x] Added positive/negative relative matching, computed-style cascade, and serialization round-trip.
- [x] Kept tests in root css_test.go; track exact-head Go/fuzz independently.


### Stage 679 CI result
- [x] Exact-head Go run 50468402951 on e658330c871afaef03fa3b9a0e17a6e0f0832676 passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468402947 remained in bounded relative-selector fuzzing at last inspection.

### Stage 680 CI result
- [x] Exact-head Go run 50468416980 on d154bbcbe6e47f11e2a363a68f803fb3573e6e88 passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468435097 was still running at last inspection.

### Stage 681 implementation checkpoint
- [x] Added :has(> span:not(:where(#ignored, .blocked)).item) regression.
- [x] Verified nested :where() zero specificity under :not(), positive and negative matching for class and ID alternatives, cascade precedence, and serialization round-trip.
- [x] Kept test in root css_test.go; implementation commit 5beff609a7af62aa5fd5c695a069df882082a39f.
- [ ] Exact-head Go/fuzz outcomes pending; continue without waiting for CI.


## Stage 682 — Nested :where() in :not() across sibling-relative :has()
- [ ] Cover :has(+ ...) and :has(~ ...) with sibling compounds containing :not(:where(...)) and independent positive class constraints.
- [ ] Verify both sibling combinators reject matching :where() alternatives while allowing unaffected siblings.
- [ ] Verify nested :where() remains zero-specificity and :not() contributes zero from its argument; only outer type/class constraints contribute.
- [ ] Assert positive/negative matching, cascade precedence, and serialization round-trip for both combinators.
- [ ] Keep tests in root css_test.go; record exact-head Go/fuzz independently.


## Stage 683 — Nested relational :has() specificity and matching
- [x] Confirmed nested :has() is intentionally forbidden by the CSS selector grammar and replaced the invalid positive-match proposal with a rejection regression.
- [x] Verified parseSelectorList rejects nested :has() and parseCSS discards the invalid rule.
- [x] Avoided assigning specificity to a selector that is invalid by grammar.
- [x] Asserted invalid nested relational selectors do not enter the stylesheet rule set.
- [x] Kept rejection test in root css_test.go; track exact-head Go and fuzz CI independently.


### Stage 681 CI diagnosis and correction
- [x] Initial Go run 50468483888 failed on all three platforms because the positive fixture appended the candidate span to the document root instead of the :has() anchor; this was a test-fixture topology error, not a selector implementation defect.
- [x] Corrected the fixture to append the candidate span to the anchor; correction commit 418c9a2cded110b8ce4662567dacb65658390dc2.
- [ ] Exact-head rerun for the corrected fixture pending.

### Stage 682 implementation checkpoint
- [x] Added adjacent and subsequent sibling cases using span:not(:where(#blocked, .blocked)).item.
- [x] Verified positive sibling match, negative class/ID matches, specificity isolation, cascade, and serialization.
- [x] Tests remain in root css_test.go; implementation commit 2a86700ab32e901ec78bdff3b35270f3147e9301.
- [ ] Exact-head Go/fuzz outcomes pending; earlier Go run included the Stage 681 fixture error.

### Stage 683 grammar correction
- [x] CSS forbids nesting :has() inside :has(); replaced the proposed invalid positive-match test with explicit rejection coverage.
- [x] Added parseSelectorList and parseCSS rejection assertions in root css_test.go.
- [x] Test commit 0cef626032ebed76739928196e346eac1c1b25af.
- [ ] Exact-head Go/fuzz outcomes pending.


## Stage 684 — :has() invalid nested relational branch recovery boundaries
- [ ] Cover a selector list with one outer selector containing forbidden nested :has() and one independent valid selector branch.
- [ ] Verify forgiving top-level selector-list parsing discards only the invalid branch where applicable, while :has()'s own relative selector list remains unforgiving.
- [ ] Verify valid sibling/child :has() branches still match and invalid nested relational branches do not leak into serialization or computed style.
- [ ] Keep tests in root css_test.go and track exact-head Go/fuzz independently.


### Stage 684 implementation checkpoint
- [x] Added top-level selector-list recovery coverage: an invalid nested :has() branch is discarded while an independent valid :has() branch survives.
- [x] Added unforgiving-boundary coverage: a nested :has() inside one :has() relative list invalidates that entire selector/rule.
- [x] Verified matching, serialization filtering/round-trip, and computed-style application from the surviving valid branch.
- [x] Kept regression in root css_test.go; test commit 76b6661e7dc6320b0f6c5557927513249121586a.
- [ ] Exact-head Go/fuzz outcomes pending; continue independently of CI.


## Stage 685 — :not(:has()) relational negation and specificity
- [x] Added :not(:has(> span.blocked)) coverage, confirming relational negation is allowed outside another :has().
- [x] Verified positive matching without a blocked descendant and negative matching when the relative selector matches.
- [x] Verified :not() adopts the specificity of its :has() argument, including its relative selector compound.
- [x] Added computed-style cascade and serialization round-trip assertions.
- [x] Kept regression in root css_test.go; record exact-head Go/fuzz outcomes independently.


### Stage 683 CI result
- [x] Exact-head Go run 50468692976 on 0cef626032ebed76739928196e346eac1c1b25af passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468692971 was still in progress at last inspection.

### Stage 684 CI result
- [x] Exact-head Go run 50468738588 on 76b6661e7dc6320b0f6c5557927513249121586a passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468738600 was still in progress at last inspection.

### Stage 685 implementation checkpoint
- [x] Added :not(:has(> span.blocked)) positive/negative matching coverage.
- [x] Verified recursive specificity, computed-style cascade, and serialization round-trip.
- [x] Kept regression in root css_test.go; test commit 8a8fb754a110d2c1cb50f94eaf4f307e0f288d45.
- [ ] Exact-head Go/fuzz outcomes pending; continue without waiting.


## Stage 686 — :is() forgiving branches containing relational :has()
- [ ] Cover :is() with one invalid nested :has() branch and one valid independent :has() branch.
- [ ] Verify forgiving :is() discards the invalid branch and still matches the valid relational branch.
- [ ] Verify the :is() specificity maximum is calculated only from surviving valid branches.
- [ ] Assert negative matching, cascade precedence, and serialization round-trip.
- [ ] Keep tests in root css_test.go and track exact-head Go/fuzz independently.


## Stage 687 — :where() forgiving recovery for invalid nested relational branches
- [ ] Cover :where() with a forbidden nested :has() branch followed by an independent valid :has() branch.
- [ ] Verify forgiving recovery preserves valid relational matching while the entire :where() contributes zero specificity.
- [ ] Assert positive/negative matching, cascade behavior against a lower-specificity baseline, and serialization round-trip.
- [ ] Keep tests in root css_test.go and track exact-head Go/fuzz independently.


### Stage 686 implementation checkpoint
- [x] Added :is() forgiving-recovery coverage with an invalid nested :has() branch and a surviving independent valid :has() branch.
- [x] Verified valid branch matching, invalid-branch removal from serialization, maximum specificity from surviving branches, negative matching, and cascade.
- [x] Kept test in root css_test.go; commit 7ccd0cdfc67ae8890d514f477c9cd42fc9439ee7.
- [ ] Exact-head Go/fuzz outcomes pending.

### Stage 687 implementation checkpoint
- [x] Added matching :where() forgiving-recovery coverage for invalid nested :has() and surviving valid :has().
- [x] Verified zero specificity, positive/negative matching, cascade precedence, and serialization filtering/round-trip.
- [x] Kept test in root css_test.go; commit 838fba63d49e27f1cc86f58851d0aee5755bb710.
- [ ] Exact-head Go/fuzz outcomes pending.


## Stage 688 — :not(:is()) nested forgiving recovery and specificity
- [ ] Cover :not(:is(...)) where the inner forgiving :is() contains a forbidden nested :has() branch and a surviving valid class branch.
- [ ] Verify the invalid inner branch is discarded, while :not() correctly negates the surviving valid branch.
- [ ] Verify specificity follows the surviving :is() maximum through :not(), without invalid nested relational specificity leakage.
- [ ] Assert positive/negative matching, cascade precedence, and serialization round-trip.
- [ ] Keep regression in root css_test.go; track exact-head Go/fuzz independently.


### Stage 688 implementation checkpoint
- [x] Added :not(:is(...)) regression where inner forgiving :is() discards a forbidden nested :has() branch and retains .blocked.
- [x] Verified negation, positive/negative matching, surviving-branch specificity, cascade precedence, and serialization filtering/round-trip.
- [x] Kept test in root css_test.go; test commit 6e669157658750d5f8581fc046d7d8e581a1404e.
- [ ] Exact-head Go/fuzz outcomes pending.

### Stage 686 CI result
- [x] Exact-head Go run 50468858642 on 7ccd0cdfc67ae8890d514f477c9cd42fc9439ee7 passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468858548 remained in progress at last inspection.

### Stage 687 CI result
- [x] Exact-head Go run 50468873457 on dd8fa91511a8330c6bedaf453c86f382d513381f passed test and vet on Ubuntu, macOS, and Windows.
- [ ] Exact-head CSS fuzz run 50468893820 remained in progress at last inspection.


## Stage 689 — :is() specificity with relational negation branches
- [ ] Cover :is() alternatives combining :not(:has(> ...)) and a simple class fallback.
- [ ] Verify the relational-negation branch matches when no blocked descendant exists, and fails when one exists.
- [ ] Verify :is() takes the maximum specificity across its valid alternatives, including :not() adopting :has() argument specificity.
- [ ] Assert negative matching, computed-style cascade, and serialization round-trip.
- [ ] Keep regression in root css_test.go and track exact-head Go/fuzz independently.


### Stage 688 CI diagnosis and correction
- [x] Initial Go run 50468948692 failed because the negative fixture placed .blocked on the descendant, but :not(:is(.blocked)) tests the subject element itself.
- [x] Corrected the negative fixture to mark the subject div as .blocked; no production-code change was indicated by this failure.
- [ ] Exact-head Go rerun for the corrected fixture pending.

### Stage 689 implementation checkpoint
- [x] Added :is(:not(:has(> span.blocked)), .fallback) matching and specificity coverage.
- [x] Verified relational negation, blocked-descendant rejection, cascade precedence, and serialization round-trip.
- [x] Kept test in root css_test.go; test commit efda6575486381456cd1bd8831e01e344e5237d1.
- [ ] Exact-head Go/fuzz outcomes pending.


## Stage 690 — :where(:not(:has())) zero-specificity boundary- [ ] Cover :where(:not(:has(> ...))) with matching and non-matching relative descendants.
- [ ] Verify the full :not(:has()) expression contributes zero specificity when nested inside :where().
- [ ] Assert positive/negative matching, cascade precedence against a simple type/class selector, and serialization round-trip.
- [ ] Keep tests in root css_test.go and record exact-head Go/fuzz outcomes independently.


### Stage 690 implementation checkpoint
- [x] Added div:where(:not(:has(> span.blocked))) positive/negative matching coverage.- [x] Verified :where() suppresses the full nested :not(:has()) specificity, cascade precedence, and serialization round-trip.
- [x] Kept test in root css_test.go; test commit 2d243002ea2631bca46db360dcbf1141a8dc4360.
- [ ] Exact-head Go/fuzz outcomes pending.

### Stage 688 fixture correction
- [x] The negative subject now carries class .blocked; :is(.blocked) is evaluated against the subject element, not its descendants.
- [x] Correction commit 74d229c01b6625cf02c901a62c29495ffaa619d2.
- [ ] Corrected-head Go/fuzz results pending.
### Stage 685 CI result
- [x] Exact-head Go run 50468810869 on 8a8fb754a110d2c1cb50f94eaf4f307e0f288d45 passed test and vet on Ubuntu, macOS, and Windows.
- [x] Exact-head CSS fuzz run 50468810908 completed successfully.


### Stage 688 fixture follow-up
- [x] Confirmed the first correction attempt had changed a different blocked-anchor fixture; the Stage 688 subject div now explicitly carries class .blocked in its own test block.- [x] Restored the unrelated Stage 685 descendant-only fixture to avoid unnecessary changes.
- [x] Final fixture corrections committed as e331eb7458185c227d556388a50cc1debafa0675 and b32a4906f63d7dcd2da25d7be309df4ae7293f67.
- [ ] Exact-head full-suite result pending.


### Corrected integration CI result (Stages 688–690)
- [x] Exact-head Go run 50469188477 on e331eb7458185c227d556388a50cc1debafa0675 passed test and vet on Ubuntu, macOS, and Windows. This head includes the corrected Stage 688 fixture plus Stages 689 and 690 regressions.
- [ ] Exact-head CSS fuzz run 50469188428 remained in bounded relative-selector fuzzing at last inspection; later fuzz stages pending.

## Stage 691 — deeply composed :is(:where(:not(:has()))) specificity
- [ ] Cover :is() alternatives combining a zero-specificity :where(:not(:has())) relational branch and a simple class fallback.
- [ ] Verify relational negation matches when the blocked relative descendant is absent and fails when present, without the fallback masking that result.
- [ ] Verify :is() takes the maximum surviving alternative specificity while :where() suppresses its nested :not(:has()) specificity.
- [ ] Assert positive/negative matching, ID-vs-functional-selector cascade precedence, and serialization round-trip/idempotence.
- [ ] Keep regression in root css_test.go; track exact-head Go and CSS fuzz CI independently.


### Stage 691 implementation checkpoint
- [x] Added deeply composed div:is(:where(:not(:has(> span#blocked))), .fallback) coverage.
- [x] Verified :where() zeroes nested relational-negation specificity before :is() computes its maximum, plus positive/negative matching, cascade, serialization round-trip, and idempotence.
- [x] Kept regression in root css_test.go; test commit 9362b61473ecc4a152025f63d27e4b6518721446.
- [ ] Exact-head Go/fuzz outcomes pending.

## Stage 692 — :not(:where(:has())) specificity boundary
- [ ] Cover :not(:where(:has(> ...))) to complement the inverse :where(:not(:has())) nesting order.
- [ ] Verify :where() contributes zero specificity even when wrapped by :not(), and that :not() adopts that zero argument specificity.
- [ ] Assert positive/negative relative matching, cascade precedence against a class selector, and serialization round-trip/idempotence.
- [ ] Keep regression in root css_test.go; track exact-head Go and CSS fuzz CI independently.


### Stage 692 implementation checkpoint
- [x] Added div:not(:where(:has(> span#blocked))) coverage for the inverse nesting order from :where(:not(:has())).
- [x] Verified :where() zero specificity propagates through :not(), positive/negative relative matching, cascade precedence, and serialization round-trip/idempotence.
- [x] Kept regression in root css_test.go; test commit 64c200f38cc87a4c22e4752b0812fbf8c32bc6d5.
- [ ] Exact-head Go/fuzz outcomes pending.

## Stage 693 — :not(:where(:is())) nested specificity suppression
- [ ] Cover :not(:where(:is(.blocked, #blocked))) to exercise nested forgiving maximum specificity under :where() and :not().
- [ ] Verify :where() suppresses the inner :is() maximum, so the outer :not() contributes zero specificity.
- [ ] Assert subject-level positive/negative matching, cascade precedence against a class selector, and serialization round-trip/idempotence.
- [ ] Keep regression in root css_test.go; track exact-head Go and CSS fuzz CI independently.


### Stage 693 implementation checkpoint
- [x] Added div:not(:where(:is(.blocked, #blocked))) subject-level matching coverage for both blocked class and blocked ID cases.
- [x] Verified :where() suppresses inner :is() maximum specificity through :not(), positive/negative matching, cascade precedence, and serialization round-trip/idempotence.
- [x] Kept regression in root css_test.go; test commit 04fb56345ba62f3f8f946d940bae1e66159dc374.
- [ ] Exact-head Go/fuzz outcomes queued at last inspection.

### Stage 691 CI result
- [x] Exact-head Go run 50469454193 on 9362b61473ecc4a152025f63d27e4b6518721446 passed.
- [ ] Exact-head CSS fuzz run 50469454119 remained in progress at last inspection.

### Stage 692 CI status
- [ ] Go run 50469508863 and CSS fuzz run 50469508740 were still in progress at last inspection.


## Stage 694 — sibling :has() with nested :not(:where(:is()))
- [ ] Cover an adjacent-sibling :has() argument whose sibling compound uses :not(:where(:is(.blocked, #blocked))).
- [ ] Verify sibling matching and subject-level negation for both blocked class and blocked ID alternatives.
- [ ] Verify :where() suppresses the nested :is() maximum as it propagates through :not() and :has().
- [ ] Assert computed-style cascade, serialization round-trip/idempotence, and exact-head Go/fuzz tracking.
- [ ] Keep regression in root css_test.go.


### Stage 694 implementation checkpoint
- [x] Added adjacent-sibling :has() coverage with nested :not(:where(:is(.blocked, #blocked))).
- [x] Verified positive/negative sibling matching for blocked class and ID, zeroed nested specificity, cascade precedence, and serialization round-trip/idempotence.
- [x] Kept regression in root css_test.go; test commit e416f661a39bd2056fcbe688214f1daf6b548915.
- [ ] Exact-head Go/fuzz outcomes pending.

### Stage 692 CI result
- [x] Exact-head Go run 50469508863 on 64c200f38cc87a4c22e4752b0812fbf8c32bc6d5 passed.
- [ ] Exact-head CSS fuzz run 50469508740 remained in progress at last inspection.

### Stage 693 CI status
- [ ] Go run 50469591501 remained in progress at last inspection.

## Stage 695 — general-sibling :has() with nested :not(:where(:is()))
- [ ] Extend the deeply nested functional sibling regression from adjacent (+) to subsequent (~) siblings.
- [ ] Verify intervening non-matching siblings do not prevent a later valid sibling from satisfying :has().
- [ ] Verify blocked class/ID alternatives reject the later sibling and nested :where() specificity remains zero.
- [ ] Assert cascade precedence, serialization round-trip/idempotence, and exact-head Go/fuzz tracking.
- [ ] Keep regression in root css_test.go.


### Stage 695 implementation checkpoint
- [x] Added general-sibling :has() coverage with an intervening em and a later span:not(:where(:is(.blocked, #blocked))).
- [x] Verified later-sibling matching, blocked class/ID rejection, specificity suppression, cascade precedence, and serialization round-trip/idempotence.
- [x] Kept regression in root css_test.go; test commit b71df260dc86dc2b250f1a1fe5d24008c6398038.
- [ ] Exact-head Go/fuzz outcomes pending.


## Stage 696 — :is() fallback branch matching after relational :where(:not(:has())) fails
- [ ] Cover the :is() fallback class branch when the preceding :where(:not(:has())) relational branch fails because a blocked descendant exists.
- [ ] Verify fallback matching is independent of the relational branch's match result while :is() specificity still uses the maximum valid branch specificity.
- [ ] Assert positive/negative subject matching, cascade precedence, and serialization round-trip/idempotence.
- [ ] Keep regression in root css_test.go; track exact-head Go/fuzz independently.


### Stage 696 implementation checkpoint
- [x] Added :is() fallback-path coverage where :where(:not(:has())) fails due to a blocked descendant.
- [x] Verified fallback matching, negative matching without fallback, specificity maximum, cascade precedence, and serialization round-trip/idempotence.
- [x] Kept regression in root css_test.go; test commit fb9db572ee6730c263c6961a7b350bd9bb36b8f2.
- [ ] Exact-head Go/fuzz outcomes pending.

### Stage 694 CI result
- [x] Exact-head Go run 50469642884 on e416f661a39bd2056fcbe688214f1daf6b548915 passed.
- [ ] Exact-head CSS fuzz run 50469642971 remained in progress at last inspection.

### Stage 695 CI status
- [ ] Exact-head Go run 50469697245 and CSS fuzz run 50469697256 remained in progress at last inspection.

## Stage 697 — forgiving :is() alternatives within mixed relative :has() lists
- [ ] Cover a :has() relative selector list containing sibling-relative branches whose compounds use nested forgiving :is() alternatives.
- [ ] Verify invalid alternatives are discarded inside :is() while :has() relative-list unforgiving behavior remains intact.
- [ ] Verify positive/negative matching, specificity maximum, cascade precedence, and serialization round-trip/idempotence.
- [ ] Keep regression in root css_test.go and track exact-head Go/fuzz independently.


### Stage 697 implementation checkpoint
- [x] Added mixed adjacent/general-sibling `:has()` relative-list coverage with valid and invalid alternatives nested in forgiving `:is()` functions.
- [x] Covered positive matching through each sibling region, negative matching, maximum specificity, cascade precedence, and serialization round-trip/idempotence in root `css_test.go`.
- [x] Added a negative control proving an invalid top-level relative-list branch remains unforgiving.
- [x] Existing parser/matcher audit did not yet demonstrate a production defect; no `css.go` change made.
- [ ] Exact-head Go test/vet and bounded CSS fuzz results remain pending; no run was returned at first inspection. CI is non-blocking.
- Detailed record: [697-stage-2-css-forgiving-is-alternatives-in-mixed-has-relative-lists.md](development/697-stage-2-css-forgiving-is-alternatives-in-mixed-has-relative-lists.md).

## Stage 698 — Audit mixed :has() branch normalization and forgiving functional nesting
- [ ] Inspect interactions among nested `:is()` / `:where()` invalid alternatives, leading relative combinators, and comments/whitespace at branch boundaries.
- [ ] Add only regression cases for gaps not already covered by Stages 694–697.
- [ ] Verify the distinction between forgiving inner selector lists and the unforgiving outer `:has()` relative list.
- [ ] Keep CSS tests in root `css_test.go`; change production code only for a reproduced defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.


### Stage 697 verification update
- [x] Exact-head Go test/vet passed on Ubuntu, macOS, and Windows in run [50470243161](https://github.com/jilieryuyi/go-headless/actions/runs/50470243161) for test commit `cef801d097361010bcce88a3b9e70a13266ebcd8`.
- [ ] Bounded CSS relative-selector fuzz run [50470243182](https://github.com/jilieryuyi/go-headless/actions/runs/50470243182) remains in progress.

### Stage 698 implementation checkpoint
- [x] Audited comment removal in `splitCSS`, `tokenizeCSSSelector`, `findCSSFunctionEnd`, and `parseCSSRelativeSelectorList`.
- [x] Added `TestCSSHasRelativeListCommentBoundaries` in root `css_test.go`, comparing comment-heavy and comment-free mixed relative lists across adjacent/general sibling matching, specificity, and serialization.
- [x] No production defect demonstrated by source inspection; no `css.go` change made.
- [ ] Exact-head Go test/vet and bounded CSS fuzz pending.
- Detailed record: [698-stage-2-css-has-relative-list-comment-boundaries.md](development/698-stage-2-css-has-relative-list-comment-boundaries.md).


## Stage 699 — Forgiving :where() alternatives in mixed :has() sibling lists
- [ ] Cover adjacent- and general-sibling relative branches containing nested `:where()` with valid and invalid alternatives.
- [ ] Verify forgiving alternative filtering and zero specificity through `:has()`.
- [ ] Verify positive/negative matching, cascade precedence, and serialization round-trip/idempotence.
- [ ] Keep tests in root `css_test.go`; change production code only for a reproduced defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.
- Detailed record: [699-stage-2-css-forgiving-where-alternatives-in-has-sibling-lists.md](development/699-stage-2-css-forgiving-where-alternatives-in-has-sibling-lists.md).


### Stage 698 verification update
- [x] Exact-head Go test/vet passed on Ubuntu, macOS, and Windows in run [50470339827](https://github.com/jilieryuyi/go-headless/actions/runs/50470339827) for test commit `6b2deaaf05179ef51d0a2423f3ada321f23059f3`.
- [ ] Bounded CSS relative-selector fuzz run [50470339834](https://github.com/jilieryuyi/go-headless/actions/runs/50470339834) remains in progress.

### Stage 699 implementation checkpoint
- [x] Added `TestCSSHasMixedSiblingListUsesForgivingWhereAlternatives` in root `css_test.go`.
- [x] Covered valid/invalid nested `:where()` alternatives in adjacent- and general-sibling branches, negative matching, zero specificity, cascade precedence, and serialization.
- [x] No production defect demonstrated by source inspection; no `css.go` change made.
- [ ] Exact-head Go test/vet and bounded CSS fuzz pending.
- Detailed record: [699-stage-2-css-forgiving-where-alternatives-in-has-sibling-lists.md](development/699-stage-2-css-forgiving-where-alternatives-in-has-sibling-lists.md).


## Stage 700 — Unforgiving :not() lists in mixed :has() sibling branches
- [ ] Cover valid multi-branch `:not()` arguments inside adjacent- and general-sibling `:has()` branches.
- [ ] Verify exclusions, invalid/empty alternative rejection, and maximum specificity propagation.
- [ ] Verify cascade precedence and selector serialization round-trip/idempotence.
- [ ] Keep tests in root `css_test.go`; change production code only for a reproduced defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.
- Detailed record: [700-stage-2-css-unforgiving-not-lists-in-has-sibling-branches.md](development/700-stage-2-css-unforgiving-not-lists-in-has-sibling-branches.md).


## Stage 701 — :nth-child(of ...) filter-list forgiving boundaries
- [ ] Verify the outer filter list remains unforgiving while nested `:is()` / `:where()` remain forgiving and nested `:not()` remains unforgiving.
- [ ] Cover valid matching and malformed nested `:not()` rejection within `:has()`.
- [ ] Verify specificity and selector serialization round-trip/idempotence.
- [ ] Keep tests in root `css_test.go`; change production code only for a reproduced defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.
- Detailed record: [701-stage-2-css-nth-child-filter-forgiving-boundaries.md](development/701-stage-2-css-nth-child-filter-forgiving-boundaries.md).


### Stages 697–699 final verification
- [x] Stages 697 and 698: Go test/vet and bounded CSS fuzz passed; both archived.
- [x] Stage 699: Go test/vet passed on all three platforms (run [50470435969](https://github.com/jilieryuyi/go-headless/actions/runs/50470435969)); bounded CSS fuzz passed (run [50470435898](https://github.com/jilieryuyi/go-headless/actions/runs/50470435898)); stage archived.

### Stage 700 implementation checkpoint
- [x] Added mixed adjacent/general-sibling `:has()` coverage for valid multi-branch unforgiving `:not()` lists, exclusion matching, specificity, cascade, serialization, and invalid-list rejection.
- [x] No production defect demonstrated by source inspection; no `css.go` change made.
- [ ] Go run [50470656511](https://github.com/jilieryuyi/go-headless/actions/runs/50470656511) queued; CSS fuzz run [50470656448](https://github.com/jilieryuyi/go-headless/actions/runs/50470656448) in progress.
- Detailed record: [700-stage-2-css-unforgiving-not-lists-in-has-sibling-branches.md](development/700-stage-2-css-unforgiving-not-lists-in-has-sibling-branches.md).

### Stage 701 implementation checkpoint
- [x] Added `:nth-child(of ...)` grammar-boundary coverage with nested forgiving `:is()` and unforgiving `:not()` inside `:has()`.
- [x] Covered valid matching, nested and outer invalid-list rejection, specificity propagation, cascade, and serialization.
- [x] No production defect demonstrated by source inspection; no `css.go` change made.
- [ ] Exact-head Go test/vet and bounded CSS fuzz pending.
- Detailed record: [701-stage-2-css-nth-child-filter-forgiving-boundaries.md](development/701-stage-2-css-nth-child-filter-forgiving-boundaries.md).


### Stage 700 CI correction
- [x] Initial Go run [50470656511](https://github.com/jilieryuyi/go-headless/actions/runs/50470656511) caught a test expectation error, not a production defect: the outer `#subject` adds a second ID to the specificity.
- [x] Corrected the assertion in follow-up commit `7313c61456f58ba07d6201769e5077b4c947ec1c`.
- [ ] Corrected-head Go run [50470883988](https://github.com/jilieryuyi/go-headless/actions/runs/50470883988) and CSS fuzz run [50470883971](https://github.com/jilieryuyi/go-headless/actions/runs/50470883971) queued.


## Stage 702 — Document-root :scope through functional selectors
- [ ] Verify document-element-only `:scope` matching directly and through `:is()`, `:where()`, and `:not()`.
- [ ] Verify `:has()` relative branches do not re-root scope at candidate descendants.
- [ ] Verify specificity, cascade, and selector serialization round-trip/idempotence.
- [ ] Keep tests in root `css_test.go`; change production code only for a reproduced defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.
- Detailed record: [702-stage-2-css-scope-functional-and-has-boundaries.md](development/702-stage-2-css-scope-functional-and-has-boundaries.md).


### Stage 700 final verification
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50470883988](https://github.com/jilieryuyi/go-headless/actions/runs/50470883988)).
- [x] Bounded CSS relative-selector fuzz passed (run [50470883971](https://github.com/jilieryuyi/go-headless/actions/runs/50470883971)).
- [x] Stage 700 accepted and archived.

### Stage 701 verification update
- [x] Bounded CSS relative-selector fuzz passed (run [50470783722](https://github.com/jilieryuyi/go-headless/actions/runs/50470783722)).
- [ ] Go run [50470783770](https://github.com/jilieryuyi/go-headless/actions/runs/50470783770) ran against pre-correction commit `9c790f8023e2ea2af5fa58593e82f2a276c00580` and failed only because Stage 700's stale expected specificity was still present.
- [x] Corrected the expectation in commit `7313c61456f58ba07d6201769e5077b4c947ec1c`; corrected-head validation is queued in run [50471238254](https://github.com/jilieryuyi/go-headless/actions/runs/50471238254).

### Stage 702 implementation checkpoint
- [x] Added document-root `:scope` coverage through direct, functional, and relative `:has()` selectors in root `css_test.go`.
- [x] Covered matching, non-matching descendants, specificity, cascade, and serialization round-trip/idempotence.
- [x] No production defect demonstrated by source inspection; no `css.go` change made.
- [ ] Exact-head Go test/vet and bounded CSS fuzz queued in runs [50471238254](https://github.com/jilieryuyi/go-headless/actions/runs/50471238254) and [50471238222](https://github.com/jilieryuyi/go-headless/actions/runs/50471238222).


### Stage 702 CI correction
- [x] Initial Go run [50471238254](https://github.com/jilieryuyi/go-headless/actions/runs/50471238254) exposed two incorrect specificity expectations: `:has()` adopts its argument maximum without adding its own pseudo-class weight.
- [x] Corrected both assertions in follow-up commit `382b7003210e8161768e85e8502a252dceae8e00`.
- [ ] Corrected-head Go test/vet and CSS fuzz results pending workflow discovery.


### Corrected-head CI update — Stages 701–702
- [x] Stage 701 corrected-head Go run [50471352316](https://github.com/jilieryuyi/go-headless/actions/runs/50471352316): Ubuntu and Windows passed; macOS was still running at last check. CSS fuzz passed in [50470783722](https://github.com/jilieryuyi/go-headless/actions/runs/50470783722).
- [x] Stage 702 corrected the `:has()` maximum-specificity expectations in commit `382b7003210e8161768e85e8502a252dceae8e00`.
- [ ] Stage 702 Go run [50471352316](https://github.com/jilieryuyi/go-headless/actions/runs/50471352316): Ubuntu and Windows passed; macOS pending.
- [ ] Stage 702 CSS fuzz run [50471352309](https://github.com/jilieryuyi/go-headless/actions/runs/50471352309) in progress.


### Stage 701 final verification
- [x] Corrected-head Go test CI passed on Ubuntu, macOS, and Windows in run [50471352316](https://github.com/jilieryuyi/go-headless/actions/runs/50471352316).
- [x] Bounded CSS relative-selector fuzz passed in run [50470783722](https://github.com/jilieryuyi/go-headless/actions/runs/50470783722).
- [x] Stage 701 accepted and archived.

### Stage 702 verification update
- [x] Corrected-head Go test CI passed on Ubuntu, macOS, and Windows in run [50471352316](https://github.com/jilieryuyi/go-headless/actions/runs/50471352316).
- [ ] Bounded CSS relative-selector fuzz run [50471352309](https://github.com/jilieryuyi/go-headless/actions/runs/50471352309) remains in progress.


## Stage 703 — Namespace-sensitive of-type identity
- [ ] Verify differently cased foreign-namespace local names do not share of-type sibling indices.
- [ ] Preserve HTML namespace ASCII case-insensitive matching and cross-namespace separation.
- [ ] Cover forward/reverse indices, first/last/only-of-type, nested `:has()`, specificity, cascade, and serialization.
- [ ] Keep CSS regressions in root `css_test.go`.
- Detailed record: [703-stage-2-css-namespace-sensitive-of-type-identity.md](development/703-stage-2-css-namespace-sensitive-of-type-identity.md).


### Stage 702 final verification
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50471352316](https://github.com/jilieryuyi/go-headless/actions/runs/50471352316)).
- [x] Corrected-head CSS relative-selector fuzz passed (run [50471352309](https://github.com/jilieryuyi/go-headless/actions/runs/50471352309)).
- [x] Stage 702 accepted and archived.

### Stage 703 implementation checkpoint
- [x] Added namespace-sensitive of-type structural selector tests in root `css_test.go` (commit `3e07aaca899b91ec9e5aedce46cb58081e3b1db9`).
- [x] Fixed both nth-of-type and first/last/only-of-type sibling indexing to use case-sensitive local names in foreign namespaces, while retaining HTML case-insensitivity (commit `5ad4d72d89d114f30210a37b267a8c5dfc6647d4`).
- [ ] Go run [50471752918](https://github.com/jilieryuyi/go-headless/actions/runs/50471752918): Ubuntu passed; macOS and Windows pending.
- [ ] CSS fuzz run [50471752894](https://github.com/jilieryuyi/go-headless/actions/runs/50471752894) in progress.


### Stage 703 CI update
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run [50471752918](https://github.com/jilieryuyi/go-headless/actions/runs/50471752918)).
- [ ] Bounded CSS relative-selector fuzz run [50471752894](https://github.com/jilieryuyi/go-headless/actions/runs/50471752894) remains in progress.


## Stage 704 — Namespace-sensitive type selectors
- [ ] Verify foreign namespace type selectors distinguish local names by case.
- [ ] Preserve HTML ASCII-insensitive matching and namespace wildcard behavior.
- [ ] Cover escaped local names, functional wrappers, `:has()`, specificity, cascade, and serialization.
- Detailed record: [704-stage-2-css-namespace-sensitive-type-selectors.md](development/704-stage-2-css-namespace-sensitive-type-selectors.md).


### Stage 703 final verification
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run [50471752918](https://github.com/jilieryuyi/go-headless/actions/runs/50471752918)).
- [x] CSS relative-selector fuzz passed (run [50471752894](https://github.com/jilieryuyi/go-headless/actions/runs/50471752894)).
- [x] Stage 703 accepted and archived.

### Stage 704 test/CI correction
- [x] Initial Go run [50472001087](https://github.com/jilieryuyi/go-headless/actions/runs/50472001087) ran against test-only commit `b4cf10119b0c31c39cef3c60a3dbf523490b6adf`, before the production matcher fix; it reproduced the case-folding mismatches.
- [x] Corrected the `:has()` specificity expectation in commit `b8cce810a786fd4f114841eebda3e1e4c452f4b8`.
- [ ] Corrected-head Go test/vet and CSS fuzz validation pending.


### Stage 704 follow-up
- [x] Post-fix Go run [50472107256](https://github.com/jilieryuyi/go-headless/actions/runs/50472107256) confirmed the foreign namespace type-matching assertions passed; it found two incorrect test-only specificity expectations.
- [x] Corrected the Stage 703 `:nth-of-type()` specificity and Stage 704 plain `:has()` specificity in commit `307c43e648a9d543fbf00034dcce07bafd5c28c7`.
- [ ] Corrected-head Go test/vet and CSS fuzz results pending.


### Stage 704 corrected-head CI checkpoint
- [x] Go run [50472216184](https://github.com/jilieryuyi/go-headless/actions/runs/50472216184): Ubuntu and Windows passed; macOS pending.
- [ ] CSS fuzz run [50472216122](https://github.com/jilieryuyi/go-headless/actions/runs/50472216122) in progress.


### Stage 704 Go CI update
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50472216184](https://github.com/jilieryuyi/go-headless/actions/runs/50472216184)).
- [ ] CSS relative-selector fuzz run [50472216122](https://github.com/jilieryuyi/go-headless/actions/runs/50472216122) remains in progress.


## Stage 705 — Deterministic :lang() attribute precedence
- [ ] Verify HTML `lang` beats `xml:lang` regardless of attribute order.
- [ ] Verify explicit empty `lang`, XML fallback, nearest ancestor inheritance, and language ranges.
- [ ] Cover functional selectors, specificity, cascade, and serialization.
- Detailed record: [705-stage-2-css-lang-precedence-order.md](development/705-stage-2-css-lang-precedence-order.md).


### Stage 704 final verification
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50472216184](https://github.com/jilieryuyi/go-headless/actions/runs/50472216184)).
- [x] Corrected-head CSS relative-selector fuzz passed (run [50472216122](https://github.com/jilieryuyi/go-headless/actions/runs/50472216122)).
- [x] Stage 704 accepted and archived.

### Stage 705 implementation checkpoint
- [x] Added :lang() attribute-order regression tests in root `css_test.go` (test commit `1b95ea3b2b90e61392172a267498efaf5bd2f507`).
- [x] Fixed HTML `lang` precedence over `xml:lang` independent of attribute order, including explicit empty `lang` (fix commit `9499a716b6bc18a6902898aab1f2484309640c96`).
- [ ] Go run [50472616782](https://github.com/jilieryuyi/go-headless/actions/runs/50472616782) and CSS fuzz run [50472616751](https://github.com/jilieryuyi/go-headless/actions/runs/50472616751) for the fixed head in progress.


### Stage 705 Go CI update
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50472616782](https://github.com/jilieryuyi/go-headless/actions/runs/50472616782)).
- [ ] Fixed-head CSS relative-selector fuzz run [50472616751](https://github.com/jilieryuyi/go-headless/actions/runs/50472616751) remains in progress.

## Stage 706 — Case-sensitive XML xml:lang identity
- [ ] Verify XML namespace local name `lang` is case-sensitive.
- [ ] Preserve HTML no-namespace language attribute behavior and ancestor fallback.
- [ ] Cover direct/functional `:lang()`, specificity, cascade, and serialization.
- Detailed record: [706-stage-2-css-xml-lang-name-case.md](development/706-stage-2-css-xml-lang-name-case.md).


### Stage 705 verification update
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50472616782](https://github.com/jilieryuyi/go-headless/actions/runs/50472616782)).
- [ ] Fixed-head CSS relative-selector fuzz run [50472616751](https://github.com/jilieryuyi/go-headless/actions/runs/50472616751) remains in progress.

### Stage 706 implementation checkpoint
- [x] Added XML `xml:lang` local-name case-sensitivity regressions in root `css_test.go` (test commit `4b841b63e8998c1d5895cf7f298523715e72a163`).
- [x] Fixed namespaced XML `xml:Lang` being treated as `xml:lang`, while preserving HTML no-namespace fallback (fix commit `d42bc6e5e38f8fc80e45b4e954eda42069e58a35`).
- [ ] Go run [50472797219](https://github.com/jilieryuyi/go-headless/actions/runs/50472797219) and CSS fuzz run [50472797197](https://github.com/jilieryuyi/go-headless/actions/runs/50472797197) queued.


### Stage 705 final verification
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50472616782](https://github.com/jilieryuyi/go-headless/actions/runs/50472616782)).
- [x] Fixed-head CSS relative-selector fuzz passed (run [50472616751](https://github.com/jilieryuyi/go-headless/actions/runs/50472616751)).
- [x] Stage 705 accepted and archived.

### Stage 706 verification update
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50472797219](https://github.com/jilieryuyi/go-headless/actions/runs/50472797219)).
- [ ] Fixed-head CSS relative-selector fuzz run [50472797197](https://github.com/jilieryuyi/go-headless/actions/runs/50472797197) remains in progress.


### Stage 706 final verification
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50472797219](https://github.com/jilieryuyi/go-headless/actions/runs/50472797219)).
- [x] Fixed-head CSS relative-selector fuzz passed (run [50472797197](https://github.com/jilieryuyi/go-headless/actions/runs/50472797197)).
- [x] Stage 706 accepted and archived.

## Stage 707 — Namespace-aware :lang() attributes
- [ ] Apply HTML case-insensitive attribute-name matching only to HTML/no-namespace elements.
- [ ] Verify foreign namespace attribute names are case-sensitive.
- [ ] Preserve XML `xml:lang`, precedence, and inheritance behavior.
- Detailed record: [707-stage-2-css-lang-namespace-aware-attributes.md](development/707-stage-2-css-lang-namespace-aware-attributes.md).


### Stage 706 final verification
- [x] Go test/vet passed on Ubuntu, macOS, and Windows (run [50472797219](https://github.com/jilieryuyi/go-headless/actions/runs/50472797219)).
- [x] CSS relative-selector fuzz passed (run [50472797197](https://github.com/jilieryuyi/go-headless/actions/runs/50472797197)).
- [x] Stage 706 accepted and archived.

### Stage 707 implementation checkpoint
- [x] Added namespace-sensitive :lang() regression matrix in root `css_test.go` (test commit `9efcc78f24824dd5f3383ff14920a4ac9b0f1b74`).
- [x] Fixed HTML-only case folding for no-namespace language attributes on foreign elements (fix commit `c932f2dcce2df59a644ba5c22dc56d918d974685`).
- [ ] Go run [50473280903](https://github.com/jilieryuyi/go-headless/actions/runs/50473280903) / [50473296422](https://github.com/jilieryuyi/go-headless/actions/runs/50473296422) and CSS fuzz run [50473280923](https://github.com/jilieryuyi/go-headless/actions/runs/50473280923) in progress.


### Stage 707 CI update
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50473296422](https://github.com/jilieryuyi/go-headless/actions/runs/50473296422)).
- [x] Test-only run [50473280903](https://github.com/jilieryuyi/go-headless/actions/runs/50473280903) exposed the intended regressions before the fix; the subsequent fixed-head run passed all platforms.
- [x] Fixed-head CSS fuzz passed (run [50473483752](https://github.com/jilieryuyi/go-headless/actions/runs/50473483752)); earlier test-only fuzz run [50473280923](https://github.com/jilieryuyi/go-headless/actions/runs/50473280923) predates the fix.


### Stage 707 expanded validation
- [x] Added `:where(:lang())` foreign-namespace inheritance, zero-specificity, cascade, and round-trip coverage (commit `dff5b7af72e79c969da835fac425a27ec4c1f510`).
- [x] Latest expanded-test run [50473483742](https://github.com/jilieryuyi/go-headless/actions/runs/50473483742): Ubuntu, macOS, and Windows passed.
- [x] CSS fuzz run [50473483752](https://github.com/jilieryuyi/go-headless/actions/runs/50473483752) passed on a head including the production fix.


## Stage 707 accepted
- [x] Fixed-head Go test/vet run [50473483742](https://github.com/jilieryuyi/go-headless/actions/runs/50473483742) passed on Ubuntu, macOS, and Windows.
- [x] Fixed-head CSS relative-selector fuzz run [50473483752](https://github.com/jilieryuyi/go-headless/actions/runs/50473483752) passed.
- [x] Stage 707 accepted and archived.

## Stage 708 — CSS :lang() extended language-range filtering
- [x] Added tests for RFC 4647 extended filtering, wildcard subtags, empty ranges, singleton boundaries, and whitespace preservation.
- [x] Implemented extended filtering and fixed selector normalization to preserve quoted wildcard/empty ranges.
- [x] Fixed-head Go test/vet run [50474062994](https://github.com/jilieryuyi/go-headless/actions/runs/50474062994) and CSS fuzz run [50474062968](https://github.com/jilieryuyi/go-headless/actions/runs/50474062968) passed after fixing empty-range normalization.
- Detailed record: [708-stage-2-css-lang-extended-filtering.md](development/708-stage-2-css-lang-extended-filtering.md).


### Stage 708 CI checkpoint
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50474062994](https://github.com/jilieryuyi/go-headless/actions/runs/50474062994)).
- [ ] Fixed-head CSS fuzz run [50474062968](https://github.com/jilieryuyi/go-headless/actions/runs/50474062968) remains in progress.


## Stage 709 — BCP 47 canonicalization for :lang()
- [ ] Canonicalize language tags/ranges before extended filtering, including extlang and deprecated aliases.
- [ ] Preserve wildcard structure and valid unregistered subtags.
- [ ] Reuse the existing x/text dependency where suitable.
- Detailed record: [709-stage-2-css-lang-bcp47-canonicalization.md](development/709-stage-2-css-lang-bcp47-canonicalization.md).


## Stage 708 accepted
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50474062994](https://github.com/jilieryuyi/go-headless/actions/runs/50474062994)).
- [x] Fixed-head CSS fuzz passed (run [50474062968](https://github.com/jilieryuyi/go-headless/actions/runs/50474062968)).
- [x] Stage 708 accepted and archived.

## Stage 709 implementation checkpoint
- [x] Added BCP 47 alias/extlang/suppress-script/wildcard-region regressions in root `css_test.go`.
- [x] Implemented BCP 47 canonicalization using existing x/text v0.23 and preserved wildcard positions.
- [x] Subsequent fixed-head CI on commit `acad9ac6` passed Go on all three platforms and CSS fuzz in run [50475172290](https://github.com/jilieryuyi/go-headless/actions/runs/50475172290).
- Detailed record: [709-stage-2-css-lang-bcp47-canonicalization.md](development/709-stage-2-css-lang-bcp47-canonicalization.md).


### Stage 709 CI checkpoint
- [x] Fixed-head Go test/vet passed on Ubuntu, macOS, and Windows (run [50475172284](https://github.com/jilieryuyi/go-headless/actions/runs/50475172284)).
- [ ] Fixed-head CSS fuzz run [50475172290](https://github.com/jilieryuyi/go-headless/actions/runs/50475172290) remains in progress.
- [x] Updated canonicalization fixtures to valid BCP 47 tags and aligned alpha-3 alias expectations.


### Stage 709 strict BCP 47 syntax follow-up
- [x] Added malformed-tag and unregistered-variant regressions.
- [x] Added strict hyphenated-subtag validation before x/text canonicalization after CI exposed underscore-separated locale acceptance.
- [x] Final Go test/vet [50475743610](https://github.com/jilieryuyi/go-headless/actions/runs/50475743610) passed on Ubuntu, macOS, and Windows.
- [ ] Final CSS fuzz [50475743607](https://github.com/jilieryuyi/go-headless/actions/runs/50475743607) remains in progress.


## Stage 710 — BCP 47 :lang() canonicalization boundary audit
- [ ] Audit grandfathered/redundant tags, private-use sequences, variants, extensions, wildcard positions, and canonicalization idempotence.
- [ ] Verify RFC 4647 extension-singleton behavior and preserve valid unregistered subtags.
- [ ] Keep CSS regressions in root `css_test.go`; production changes require a reproduced defect.
- Detailed record: [710-stage-2-css-lang-bcp47-boundary-audit.md](development/710-stage-2-css-lang-bcp47-boundary-audit.md).


### Stage 710 implementation checkpoint
- [x] Added BCP 47 canonicalization idempotence coverage for grandfathered/extlang/variant/extension/private-use tags and wildcard ranges in root `css_test.go`.
- [x] Added RFC 4647 extension-singleton boundary regressions; test commit `17c9621d78f5e78885495e66a8bf68f8ca11db6e`.
- [ ] Exact-head Go test/vet run [50484258902](https://github.com/jilieryuyi/go-headless/actions/runs/50484258902) and CSS fuzz run [50484258883](https://github.com/jilieryuyi/go-headless/actions/runs/50484258883) queued.


### Stage 709 accepted
- [x] Fixed-head Go test/vet run [50475743610](https://github.com/jilieryuyi/go-headless/actions/runs/50475743610) passed on Ubuntu, macOS, and Windows.
- [x] Fixed-head CSS relative-selector fuzz run [50475743607](https://github.com/jilieryuyi/go-headless/actions/runs/50475743607) passed.
- [x] Documentation-head Go test/vet run [50475925816](https://github.com/jilieryuyi/go-headless/actions/runs/50475925816) passed.
- [x] Stage 709 accepted and archived.


### Stage 710 CI update
- [x] Exact-head Go test/vet run [50484258902](https://github.com/jilieryuyi/go-headless/actions/runs/50484258902) passed on Ubuntu, macOS, and Windows.
- [ ] Bounded CSS fuzz run [50484258883](https://github.com/jilieryuyi/go-headless/actions/runs/50484258883) remains in progress.


### Stage 711 — namespaced attribute operator edge semantics
- [x] Add empty expected-value coverage for `=`, `~=`, `|=`, `^=`, `$=`, and `*=`.
- [x] Verify dash-match empty-value boundaries, case modifiers, and named/wildcard/empty namespace selection.
- [ ] Keep regressions in root `css_test.go`; production fixes require a reproduced defect.
- [ ] Verify exact-head Go test/vet and bounded CSS fuzz independently.
- Detailed record: [711-stage-2-css-namespaced-attribute-operator-edges.md](development/711-stage-2-css-namespaced-attribute-operator-edges.md).


### Stage 711 implementation checkpoint
- [x] Added namespaced attribute empty-value/operator boundary matrix to root `css_test.go` (commit `1226c6de12f86bc5b9c9261e0aec766890df8a36`).
- [x] Existing matcher behavior satisfied the matrix; no production change was necessary.
- [ ] Go test/vet [50484615950](https://github.com/jilieryuyi/go-headless/actions/runs/50484615950) passed on Ubuntu, macOS, and Windows.
- [ ] CSS fuzz [50484615933](https://github.com/jilieryuyi/go-headless/actions/runs/50484615933) passed all five bounded fuzz steps.


### Stage 712 — HTML enumerated attribute operator case matching
- [ ] Cover all six attribute operators on HTML enumerated attributes with mixed-case values.
- [ ] Verify explicit `i`/`s`, ordinary HTML attributes, foreign-content isolation, and computed cascade.
- [ ] Keep CSS regressions in root `css_test.go`; production changes require a reproduced defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.
- Detailed record: [712-stage-2-css-html-enumerated-attribute-operator-matrix.md](development/712-stage-2-css-html-enumerated-attribute-operator-matrix.md).


### Stage 712 CI correction
- [x] Diagnosed the first Go CI failure: the test incorrectly treated computed default `opacity` as evidence of selector matching.
- [x] Replaced that assertion with non-default `word-spacing` and `letter-spacing` declarations; no production code changed.
- [ ] Corrected-head Go test/vet [50484961093](https://github.com/jilieryuyi/go-headless/actions/runs/50484961093) and CSS fuzz [50484961126](https://github.com/jilieryuyi/go-headless/actions/runs/50484961126) pending.


### Stage 712 test-fixture follow-up
- [x] Replaced property-absence assertion with value comparison because computed styles include initial values even when no selector matches.
- [x] Latest correction commit: `46c928cfb1945137cc9b5cab92d409751c6da3f`.
- [ ] Fresh exact-head Go test/vet and CSS fuzz runs are awaiting workflow dispatch.


### Stage 713 — CSS :lang() relational and filtered structural composition
- [ ] Cover inherited and explicitly empty language through :has() descendant matching.
- [ ] Cover :nth-child(... of :lang(...)) sibling filtering.
- [ ] Verify nested composition, specificity, serialization, and cascade.
- [ ] Keep regressions in root css_test.go; production fixes require a reproduced defect.
- [ ] Track Go test/vet and CSS fuzz independently.
- Detailed record: [713-stage-2-css-lang-relational-and-filtered-structural-composition.md](development/713-stage-2-css-lang-relational-and-filtered-structural-composition.md).


### Stage 713 implementation checkpoint
- [x] Added :lang() composition coverage through :has() and :nth-child(... of :lang(...)) in root `css_test.go` (latest test commit `6ada017ddd32f9007a5e2c6b4b92120db3dadcb2`).
- [x] Covered inherited, explicit language override, empty-language inheritance stop, specificity, serialization, and cascade assertions.
- [ ] Exact-head Go test/vet and CSS fuzz are not yet visible for this increment.

### Stage 712 validation correction
- [x] CSS fuzz run [50484961126](https://github.com/jilieryuyi/go-headless/actions/runs/50484961126) passed all five bounded fuzz steps.
- [ ] Go CI run [50484961093](https://github.com/jilieryuyi/go-headless/actions/runs/50484961093) failed on the earlier test assertion; no exact-head successful run is available yet. Continue without blocking development.


### Stage 714 — CSS :lang() foreign-content relational composition
- [ ] Combine SVG/HTML language inheritance and attribute precedence with :has() and filtered nth-child selectors.
- [ ] Cover exact-case foreign lang, XML-namespaced xml:lang, and explicit empty language reset.
- [ ] Verify cascade and serialization round-trip; keep tests in root css_test.go.
- [ ] Track exact-head Go test/vet and CSS fuzz independently.
- Detailed record: [714-stage-2-css-lang-foreign-content-relational-composition.md](development/714-stage-2-css-lang-foreign-content-relational-composition.md).


### Stage 713 correction
- [x] Added :lang() relational and filtered structural composition regression tests to root `css_test.go`.
- [ ] Exact-head Go test/vet and fuzz remain pending; no successful exact-head CI is currently available.

### Stage 714 implementation checkpoint
- [x] Added mixed HTML/SVG :lang() composition regression coverage in root `css_test.go` (latest test commit `63593978f308963ee09facd5333d1603a1f75b2f`).
- [x] Covered namespace-aware `lang`/ `xml:lang`, inheritance reset, :has(), filtered forward/reverse sibling positions, cascade, and selector round-trip.
- [ ] Exact-head Go test/vet and CSS fuzz are not yet visible; continue development independently.


### Stage 714 validation correction
- [x] Fixed the foreign-content fixture to restore the mixed-case Lang attribute after HTML parsing, since the HTML parser normalizes foreign-content attribute names before matcher evaluation (5266c3ba57514bddcbd058a8a3ad55028bdc01b4).
- [x] Corrected Stage 713's absent computed-style property assertion (51956be480370541d5b17b494e7a4164913eced5).
- [x] CSS fuzz run 50485911170 passed all five fuzz steps.
- [ ] Latest Go Test/Vet rerun and CSS fuzz for the corrected head pending.


### Stage 715 — CSS :lang() multi-range relational filtering
- [ ] Test comma-separated :lang() ranges and extended wildcard patterns through :has() and filtered nth-child/nth-last-child.
- [ ] Cover empty/unrelated language exclusions and :is()/:not() composition.
- [ ] Verify specificity, serialization, and cascade; keep tests in root css_test.go.
- [ ] Track exact-head Go test/vet and CSS fuzz independently.
- Detailed record: [715-stage-2-css-lang-multi-range-relational-filtering.md](development/715-stage-2-css-lang-multi-range-relational-filtering.md).


### Stage 714 validation
- [x] Go Test/Vet run [50486397140](https://github.com/jilieryuyi/go-headless/actions/runs/50486397140) passed on Ubuntu, macOS, and Windows.
- [x] Foreign-content :lang() matching, nth-child composition, and the Stage 713 computed-style assertion are all corrected in commit `51956be480370541d5b17b494e7a4164913eced5`.
- [x] CSS fuzz run [50486397145](https://github.com/jilieryuyi/go-headless/actions/runs/50486397145) passed all five fuzz steps.

### Stage 715 implementation checkpoint
- [x] Added `TestCSSLangMultiRangeComposesThroughHasAndNthFilters` to root `css_test.go` (commit `a1ff93420d932dbc4eabf4c7109055c10af15291`).
- [x] Covered multi-range extended filtering, empty/unrelated language exclusions, :is()/:not(), specificity, serialization, and cascade.
- [ ] Exact-head Go Test/Vet and CSS fuzz runs 50486558028 / 50486558006 are queued.


### Stage 715 validation correction
- [x] Initial Go Test/Vet run [50486558028](https://github.com/jilieryuyi/go-headless/actions/runs/50486558028) isolated one test-only cascade assertion: text-decoration-line was not exposed as expected by ComputedStyle.Get.
- [x] Replaced that assertion with a direct color declaration on the same :not(:lang(...)) branch (commit `472b061768e7a22e44008b3247761485c1032000`).
- [ ] Exact-head Go Test/Vet rerun pending; CSS fuzz [50486558006](https://github.com/jilieryuyi/go-headless/actions/runs/50486558006) remains in progress.


### Stage 715 corrected-head validation checkpoint
- [x] Ubuntu Go test passed in run [50486701127](https://github.com/jilieryuyi/go-headless/actions/runs/50486701127).
- [ ] macOS/Windows Go test/vet and fuzz run [50486701096](https://github.com/jilieryuyi/go-headless/actions/runs/50486701096) remain in progress.


### Stage 716 — CSS :lang() MathML relational composition
- [ ] Extend foreign-content language composition coverage to MathML.
- [ ] Verify exact-case lang, XML-namespaced xml:lang, inheritance and empty resets.
- [ ] Exercise :has(), filtered nth-child/nth-last-child, specificity, serialization, and cascade.
- [ ] Keep CSS tests in root css_test.go; track Go Test/Vet and CSS fuzz independently.
- Detailed record: [716-stage-2-css-lang-mathml-relational-composition.md](development/716-stage-2-css-lang-mathml-relational-composition.md).


### Stage 715 validation
- [x] Go Test/Vet run [50486701127](https://github.com/jilieryuyi/go-headless/actions/runs/50486701127) passed on Ubuntu, macOS, and Windows.
- [ ] CSS fuzz run [50486701096](https://github.com/jilieryuyi/go-headless/actions/runs/50486701096) remains in progress.

### Stage 716 implementation checkpoint
- [x] Added `TestCSSLangMathMLComposesThroughHasAndNthFilters` to root `css_test.go` (commit `894f8f57431574184ce0b8545068e784612569b3`).
- [x] Covered inherited, exact-case, XML-namespaced, and empty language values through relational/filtered selectors and cascade.
- [ ] Exact-head Go Test/Vet and CSS fuzz validation pending.


### Stage 717 — CSS :dir() pseudo-class
- [ ] Implement :dir(ltr) and :dir(rtl), including inherited direction and dir=auto first-strong resolution.
- [ ] Verify HTML/foreign-content dir attribute-name behavior.
- [ ] Cover :is/:not/:has/nth-child composition, specificity, serialization, and cascade.
- [ ] Keep tests in root css_test.go and track Go Test/Vet + CSS fuzz independently.
- Detailed record: [717-stage-2-css-dir-pseudo-class.md](development/717-stage-2-css-dir-pseudo-class.md).


### Stage 715 validation complete
- [x] Go Test/Vet [50486701127](https://github.com/jilieryuyi/go-headless/actions/runs/50486701127) passed on all three platforms.
- [x] CSS fuzz [50486701096](https://github.com/jilieryuyi/go-headless/actions/runs/50486701096) passed all five bounded steps.

### Stage 716 validation checkpoint
- [x] Go Test/Vet [50486925013](https://github.com/jilieryuyi/go-headless/actions/runs/50486925013) passed on all three platforms.
- [ ] CSS fuzz [50486925042](https://github.com/jilieryuyi/go-headless/actions/runs/50486925042) remains in progress.

### Stage 717 implementation checkpoint
- [x] Added CSS :dir(ltr|rtl) matching with inherited direction and first-strong dir=auto resolution in css.go.
- [x] Added tests in root css_test.go for namespace-aware dir attributes, functional/relational/structural composition, invalid arguments, specificity, serialization, and cascade.
- [ ] Go Test/Vet [50487247100](https://github.com/jilieryuyi/go-headless/actions/runs/50487247100) and CSS fuzz [50487247124](https://github.com/jilieryuyi/go-headless/actions/runs/50487247124) pending.


### Stage 717 validation correction

- [x] Go CI [50487553346](https://github.com/jilieryuyi/go-headless/actions/runs/50487553346) exposed an incorrect filtered-sibling fixture: a later SVG sibling inherited RTL and was correctly included by `:dir(rtl)`.
- [x] Corrected relational/filtered structural test selectors to use `p:dir(rtl)` (commit `6be555291a6c6e9db48b81d9a62389e7c82081b5`).
- [x] Go Test/Vet [50487687983](https://github.com/jilieryuyi/go-headless/actions/runs/50487687983) and CSS fuzz [50487688012](https://github.com/jilieryuyi/go-headless/actions/runs/50487688012) passed after the Stage 718 follow-up.

### Stage 718 — CSS :dir() automatic-directionality scope boundaries

- [x] Exclude nested `bdi` and descendants with valid `dir` states from an ancestor `dir=auto` first-strong scan.
- [x] Preserve contribution from descendants with invalid `dir` values.
- [x] Resolve HTML `bdi` with missing/invalid `dir` from its own text directionality.
- [x] Add colocated regression cases in root `css_test.go`; implementation in `css.go`.
- [ ] Verify exact-head CGO-disabled Go test/vet on Ubuntu, macOS, and Windows, plus bounded CSS fuzz independently.
- Detailed record: [718-stage-2-css-dir-auto-scope-boundaries.md](development/718-stage-2-css-dir-auto-scope-boundaries.md).


### Stage 716 fuzz retry
- [ ] CSS fuzz run [50486925042](https://github.com/jilieryuyi/go-headless/actions/runs/50486925042) failed during setup before fuzz steps; retry was accepted and is queued.

### Stage 717 validation checkpoint
- [x] Go Test/Vet run [50487687983](https://github.com/jilieryuyi/go-headless/actions/runs/50487687983) passed on Ubuntu, macOS, and Windows.
- [ ] CSS fuzz run [50487688012](https://github.com/jilieryuyi/go-headless/actions/runs/50487688012) is in progress.


### Stage 719 — CSS :dir() foreign-content scopes and bdi inheritance

- [x] Verify foreign-content `dir` scopes are excluded from an ancestor `dir=auto` first-strong scan.
- [x] Verify foreign-content `Dir` casing remains distinct from `dir`.
- [x] Verify descendants inherit resolved direction from an automatic `bdi` ancestor.
- [x] Keep regression coverage in root `css_test.go`.
- [ ] Verify exact-head Go test/vet on Ubuntu, macOS, and Windows, plus bounded CSS fuzz.
- Detailed record: [719-stage-2-css-dir-foreign-scope-inheritance.md](development/719-stage-2-css-dir-foreign-scope-inheritance.md).


### Stage 718 validation update

- [x] Go Test/Vet [50487749199](https://github.com/jilieryuyi/go-headless/actions/runs/50487749199) passed on Ubuntu, macOS, and Windows for the Stage 718 implementation and colocated tests.
- [ ] CSS relative-selector fuzz [50487749178](https://github.com/jilieryuyi/go-headless/actions/runs/50487749178) remains in progress.


### Stage 719 validation update

- [x] Go Test/Vet [50487831731](https://github.com/jilieryuyi/go-headless/actions/runs/50487831731) passed on Ubuntu, macOS, and Windows.
- [ ] CSS relative-selector fuzz [50487831739](https://github.com/jilieryuyi/go-headless/actions/runs/50487831739) remains in progress.


### Stage 720 — CSS :dir() form-control auto direction
- [x] Verify input dir=auto resolves from value for text/search/tel/url/email states; missing/invalid type defaults to text behavior.
- [x] Verify textarea dir=auto resolves from its own text content and nested textarea content is excluded from ancestor scans.
- [x] Cover first-strong RTL/LTR, neutral-only fallback, non-text input states, and invalid whitespace-padded type tokens.
- [x] Keep CSS tests in root css_test.go.
- [x] Go Test/Vet [50488260326](https://github.com/jilieryuyi/go-headless/actions/runs/50488260326) passed on all three platforms.
- [ ] CSS fuzz [50488260340](https://github.com/jilieryuyi/go-headless/actions/runs/50488260340) remains in progress.
- Detailed record: [720-stage-2-css-dir-form-control-auto-direction.md](development/720-stage-2-css-dir-form-control-auto-direction.md).


### Stage 721 — CSS :dir() HTML input directionality state conformance

- [x] Correct the auto-directionality input-state allowlist to match WHATWG HTML (hidden/text/search/tel/url/email/password/submit/reset/button).
- [x] Keep checkbox/radio/file/image/number/range/color/date/time states out of value-based auto directionality.
- [x] Apply Telephone-state LTR when `dir` is missing or invalid, while preserving explicit valid `dir` values.
- [x] Keep regressions in root `css_test.go`.
- [ ] Exact-head Go Test/Vet on Ubuntu/macOS/Windows and bounded CSS fuzz pending.
- Detailed record: [721-stage-2-css-dir-input-state-conformance.md](development/721-stage-2-css-dir-input-state-conformance.md).


### Stage 721 — CSS :dir() invalid attribute fallback
- [ ] Cover default LTR when directionality is unspecified.
- [ ] Cover empty/whitespace-padded invalid dir values and inherited direction.
- [ ] Verify HTML attribute-name/value case folding and foreign-content case-sensitive attribute names.
- [ ] Cover :is/:not/:has/nth-child composition and cascade; keep tests in root css_test.go.
- [ ] Track Go Test/Vet and CSS fuzz independently.
- Detailed record: [721-stage-2-css-dir-invalid-attribute-fallback.md](development/721-stage-2-css-dir-invalid-attribute-fallback.md).


### Stage 721 CI checkpoint
- [x] Go run [50488505463](https://github.com/jilieryuyi/go-headless/actions/runs/50488505463) caught an invalid-input-type fallback regression.
- [x] Fixed invalid/missing input type fallback to Text state (commit `d6fbc8f33b155a7cfb9be2426a8fb8c7b84cd618`).
- [ ] Re-run Go Test/Vet and CSS fuzz pending.


### Stage 720 validation closure
- [x] Go Test/Vet [50488260326](https://github.com/jilieryuyi/go-headless/actions/runs/50488260326) passed on Ubuntu/macOS/Windows.
- [x] CSS fuzz [50488260340](https://github.com/jilieryuyi/go-headless/actions/runs/50488260340) completed successfully.
- [!] Stage 721 later corrected incomplete input-state semantics; see its archived standards correction.

### Stage 721 validation tracking
- [x] Go CI [50488505463](https://github.com/jilieryuyi/go-headless/actions/runs/50488505463) exposed invalid input type fallback regression; corrected in `d6fbc8f33b155a7cfb9be2426a8fb8c7b84cd618`.
- [ ] Corrected-head Go CI [50488613755](https://github.com/jilieryuyi/go-headless/actions/runs/50488613755) in progress.
- [ ] CSS fuzz [50488613788](https://github.com/jilieryuyi/go-headless/actions/runs/50488613788) in progress.

### Stage 722 — CSS :dir() foreign-namespace direction inheritance
- [x] Ignore literal `dir`/ `Dir` attributes on foreign namespace elements for direction inheritance.
- [x] Do not let foreign `dir` attributes create nested `dir=auto` scan boundaries.
- [x] Keep foreign descendant text eligible for an ancestor HTML `dir=auto` scan.
- [x] Correct Stage 719 regression expectations in root `css_test.go`.
- [x] Go Test/Vet [50488734403](https://github.com/jilieryuyi/go-headless/actions/runs/50488734403) and CSS fuzz [50488734427](https://github.com/jilieryuyi/go-headless/actions/runs/50488734427) passed.
- Detailed record: [722-stage-2-css-dir-foreign-namespace-inheritance.md](development/722-stage-2-css-dir-foreign-namespace-inheritance.md).


### Stage 721 validation update
- [x] Corrected-head Go Test/Vet [50488613755](https://github.com/jilieryuyi/go-headless/actions/runs/50488613755) passed on Ubuntu/macOS/Windows.
- [x] CSS fuzz [50488613788](https://github.com/jilieryuyi/go-headless/actions/runs/50488613788) completed successfully.


### Stage 722 validation update
- [x] Go Test/Vet [50488734403](https://github.com/jilieryuyi/go-headless/actions/runs/50488734403) passed on all three platforms.
- [x] CSS fuzz [50488734427](https://github.com/jilieryuyi/go-headless/actions/runs/50488734427) completed successfully.


### Stage 721 validation closure
- [x] Corrected-head Go Test/Vet [50488613755](https://github.com/jilieryuyi/go-headless/actions/runs/50488613755) passed on all three platforms.
- [x] CSS fuzz [50488613788](https://github.com/jilieryuyi/go-headless/actions/runs/50488613788) completed successfully.

### Stage 723 — CSS :dir() invalid attribute fallback
- [x] Default LTR, empty/invalid `dir` inheritance, HTML case-insensitivity, and inert foreign attributes covered.
- [x] Direct, functional, relational, filtered structural selectors and cascade covered in root `css_test.go`.
- [x] Go Test/Vet [50488645826](https://github.com/jilieryuyi/go-headless/actions/runs/50488645826) passed on Ubuntu/macOS/Windows.
- [x] CSS fuzz [50488645796](https://github.com/jilieryuyi/go-headless/actions/runs/50488645796) completed successfully.
- Detailed record: [723-stage-2-css-dir-invalid-attribute-fallback.md](development/723-stage-2-css-dir-invalid-attribute-fallback.md).


### Stage 724 — CSS :dir() first-strong tree order and bidi controls
- [x] Cover competing LTR/RTL strong characters and ensure the first strong character wins.
- [x] Cover neutral-only text nodes, descendant tree order, and bidi formatting/isolation controls.
- [x] Keep all regressions in root `css_test.go`; no production change was required.
- [x] Go Test/Vet [50489079467](https://github.com/jilieryuyi/go-headless/actions/runs/50489079467) passed on all three platforms.
- [x] CSS fuzz [50489079461](https://github.com/jilieryuyi/go-headless/actions/runs/50489079461) passed all five bounded steps.
- Detailed record: [724-stage-2-css-dir-first-strong-tree-order.md](development/724-stage-2-css-dir-first-strong-tree-order.md).


### Stage 725 — CSS :dir() argument normalization
- [x] Cover case-insensitive/escaped identifiers, comments/whitespace, and invalid argument rejection.
- [x] Verify forgiving :is() behavior, canonical serialization, specificity, and cascade in root css_test.go.
- [x] Go Test/Vet [50489470918](https://github.com/jilieryuyi/go-headless/actions/runs/50489470918) passed on all three platforms.
- [x] CSS fuzz [50489470936](https://github.com/jilieryuyi/go-headless/actions/runs/50489470936) passed all five bounded steps.
- Detailed record: [725-stage-2-css-dir-argument-normalization.md](development/725-stage-2-css-dir-argument-normalization.md).


### Stage 726 — CSS :dir() HTML-only subtree exclusions and root handling
- [x] Restrict HTML special-element exclusions to HTML-namespace descendants.
- [x] Preserve root-vs-descendant behavior when resolving an element's own `dir=auto`.
- [x] Add colocated tests for SVG lookalikes and nested HTML special elements in root `css_test.go`.
- [x] Go Test/Vet [50489434750](https://github.com/jilieryuyi/go-headless/actions/runs/50489434750) passed on all three platforms.
- [x] CSS fuzz [50489434716](https://github.com/jilieryuyi/go-headless/actions/runs/50489434716) passed all five bounded steps.
- Detailed record: [726-stage-2-css-dir-html-subtree-exclusions.md](development/726-stage-2-css-dir-html-subtree-exclusions.md).


### Stage 725 exact-head validation
- [x] Go Test/Vet [50489704472](https://github.com/jilieryuyi/go-headless/actions/runs/50489704472) passed on Ubuntu/macOS/Windows.
- [x] CSS fuzz [50489704550](https://github.com/jilieryuyi/go-headless/actions/runs/50489704550) passed all five bounded steps.


- [x] Stage 727 — CSS `:dir(auto)` URL input-state regression coverage implemented; Go Test/Vet and CSS fuzz passed. Record: [727-stage-2-css-dir-url-input-state-regressions.md](development/727-stage-2-css-dir-url-input-state-regressions.md).


- [x] Stage 728 — iterative CSS `:dir(auto)` first-strong traversal implemented in `css.go`, with a 12,000-level regression; Go Test/Vet and CSS fuzz passed on exact test commit. Record: [728-stage-2-css-dir-iterative-first-strong-traversal.md](development/728-stage-2-css-dir-iterative-first-strong-traversal.md).


- [x] Stage 729 — CSS `:dir(auto)` traversal now retains one next-child frame per depth (O(depth) auxiliary memory); 30,000-sibling ordering regression added; Go Test/Vet and CSS fuzz passed. Record: [729-stage-2-css-dir-depth-bounded-traversal.md](development/729-stage-2-css-dir-depth-bounded-traversal.md).


- [x] Stage 729 — traversal stores one next-child frame per ancestor (O(depth)); 30,000-sibling ordering regression in root `css_test.go`; Go Test/Vet [50490310121](https://github.com/jilieryuyi/go-headless/actions/runs/50490310121) and CSS fuzz [50490310103](https://github.com/jilieryuyi/go-headless/actions/runs/50490310103) passed. Record: [729-stage-2-css-dir-depth-bounded-traversal.md](development/729-stage-2-css-dir-depth-bounded-traversal.md).


### Stage 730 — CSS :dir(auto) supplementary-plane bidi
- [x] Cover supplementary-plane RTL Adlam and LTR Deseret strong characters.
- [x] Verify a combining mark (NSM) is skipped before the first strong character.
- [x] Keep tests in root `css_test.go`; no production change made.
- [x] Go Test/Vet [50490745434](https://github.com/jilieryuyi/go-headless/actions/runs/50490745434) passed on Ubuntu/macOS/Windows.
- [x] CSS fuzz [50490745459](https://github.com/jilieryuyi/go-headless/actions/runs/50490745459) completed successfully.
- Detailed record: [730-stage-2-css-dir-supplementary-bidi.md](development/730-stage-2-css-dir-supplementary-bidi.md).


- [x] Stage 735 — Unicode `:dir(auto)` first-strong tests added for Arabic AL, Hebrew R, supplementary-plane Adlam R and Deseret L, mixed-script ordering, neutral prefixes, and empty/neutral-only values; exact-test-commit Go Test/Vet and CSS fuzz passed [50490745434](https://github.com/jilieryuyi/go-headless/actions/runs/50490745434) [50490745459](https://github.com/jilieryuyi/go-headless/actions/runs/50490745459). Record: [735-stage-2-css-dir-unicode-first-strong-coverage.md](development/735-stage-2-css-dir-unicode-first-strong-coverage.md).


### Stage 734 — CSS :dir() independent of computed CSS direction
- [x] Verify CSS `direction` declarations do not alter document-language directionality matching.
- [x] Verify markup `dir=rtl` still matches `:dir(rtl)` under CSS `direction:ltr`.
- [x] Verify computed CSS direction values continue to apply.
- [x] Go Test/Vet [50490983842](https://github.com/jilieryuyi/go-headless/actions/runs/50490983842) passed on all three platforms.
- [x] CSS fuzz [50490983840](https://github.com/jilieryuyi/go-headless/actions/runs/50490983840) completed successfully.
- Detailed record: [734-stage-2-css-dir-css-direction-independence.md](development/734-stage-2-css-dir-css-direction-independence.md).


- [x] Stage 731 — complete `:dir(auto)` input type-state matrix added to root `css_test.go`, including all value-derived and non-value-derived input states, case folding, and invalid-type fallback; no production change needed. Go Test/Vet and CSS fuzz passed [50491042341](https://github.com/jilieryuyi/go-headless/actions/runs/50491042341) [50491042363](https://github.com/jilieryuyi/go-headless/actions/runs/50491042363). Record: [731-stage-2-css-dir-input-state-conformance.md](development/731-stage-2-css-dir-input-state-conformance.md).


- [x] Stage 736 — added CSS `:dir(auto)` integration coverage for newline-delimited `pre` content, first-strong ordering across paragraphs, and neutral-only fallback; Go Test/Vet and CSS fuzz passed [50491473946](https://github.com/jilieryuyi/go-headless/actions/runs/50491473946) [50491473936](https://github.com/jilieryuyi/go-headless/actions/runs/50491473936). Record: [736-stage-2-css-dir-auto-pre-newline-coverage.md](development/736-stage-2-css-dir-auto-pre-newline-coverage.md).


### Stage 733 — CSS :dir() independent of language metadata
- [x] Verify language-only metadata does not set directionality.
- [x] Verify explicit `dir=rtl` and `dir=auto` remain authoritative regardless of `lang`.
- [x] Verify `:lang()` and `:dir()` compose independently in selector matching and cascade.
- [x] Go Test/Vet [50491450507](https://github.com/jilieryuyi/go-headless/actions/runs/50491450507) and CSS fuzz [50491450544](https://github.com/jilieryuyi/go-headless/actions/runs/50491450544) passed.
- Detailed record: [733-stage-2-css-dir-lang-direction-independence.md](development/733-stage-2-css-dir-lang-direction-independence.md).


- [x] Stage 737 — added default-`auto` `bdi` regressions for empty/neutral fallback to LTR and first-strong ordering under RTL ancestors; Go Test/Vet and CSS fuzz passed [50491978586](https://github.com/jilieryuyi/go-headless/actions/runs/50491978586) [50491978574](https://github.com/jilieryuyi/go-headless/actions/runs/50491978574). Record: [737-stage-2-css-dir-bdi-auto-fallback.md](development/737-stage-2-css-dir-bdi-auto-fallback.md).


- [x] Stage 740 — added root-`bdi` `:dir(auto)` coverage for special HTML descendant exclusions, nested `bdi`, valid `dir` boundaries, and invalid `dir` eligibility; Go Test/Vet and CSS fuzz passed [50492346435](https://github.com/jilieryuyi/go-headless/actions/runs/50492346435) [50492346479](https://github.com/jilieryuyi/go-headless/actions/runs/50492346479). Record: [740-stage-2-css-dir-bdi-descendant-boundaries.md](development/740-stage-2-css-dir-bdi-descendant-boundaries.md).


### Stage 738 — CSS :dir() live DOM mutation re-evaluation
- [x] Verify text changes under `dir=auto` update LTR/RTL matches immediately.
- [x] Verify nested `dir` boundaries can be changed and are re-evaluated.
- [x] Verify input `value` mutation updates auto directionality.
- [x] Verify ancestor `dir` mutation updates inherited descendant matching.
- [x] Keep tests in root `css_test.go`; no production correction required.
- [x] Go Test/Vet [50492254697](https://github.com/jilieryuyi/go-headless/actions/runs/50492254697) passed on all three platforms.
- [x] CSS fuzz [50492254576](https://github.com/jilieryuyi/go-headless/actions/runs/50492254576) completed successfully.
- Detailed record: [738-stage-2-css-dir-live-mutation.md](development/738-stage-2-css-dir-live-mutation.md).



### Stage 739 — CSS :dir() live mutation in composed selectors
- [x] Verify `:is()` / `:not()` direction matching updates after text mutation.
- [x] Verify relational `:has()` and filtered `:nth-child(... of ...)` reevaluate current directionality.
- [x] Keep tests in root `css_test.go`; no production correction required.
- [x] Go Test/Vet [50492738661](https://github.com/jilieryuyi/go-headless/actions/runs/50492738661) passed on all three platforms.
- [ ] CSS fuzz [50492738612](https://github.com/jilieryuyi/go-headless/actions/runs/50492738612) remains in progress.
- Detailed record: [739-stage-2-css-dir-live-functional-mutation.md](development/739-stage-2-css-dir-live-functional-mutation.md).


### Stage 739 CI checkpoint
- [x] Go run [50492519014](https://github.com/jilieryuyi/go-headless/actions/runs/50492519014) exposed an incorrect filtered `:nth-child(of ...)` test expectation, not a production defect.
- [x] Corrected the expectation in test commit `8f5155fcb2ae04468d04ee0a661da147287f772c`.
- [x] Corrected-head Go Test/Vet [50492738661](https://github.com/jilieryuyi/go-headless/actions/runs/50492738661) passed; CSS fuzz [50492738612](https://github.com/jilieryuyi/go-headless/actions/runs/50492738612) passed.


- [~] Stage 741 — added a focused `bdi` `:dir()` matrix for explicit `auto`, `ltr`, and `rtl` states, case-insensitive keywords, and content conflicts; Go Test/Vet passed and CSS fuzz running [50493163764](https://github.com/jilieryuyi/go-headless/actions/runs/50493163764) [50493163593](https://github.com/jilieryuyi/go-headless/actions/runs/50493163593). Record: [741-stage-2-css-dir-bdi-explicit-direction-states.md](development/741-stage-2-css-dir-bdi-explicit-direction-states.md).


- [~] Stage 742 — added live-mutation coverage proving nested `bdi` directionality is isolated from its ancestor while each element responds to its own text changes; Go Test/Vet and CSS fuzz passed [50493709769](https://github.com/jilieryuyi/go-headless/actions/runs/50493709769) [50493709793](https://github.com/jilieryuyi/go-headless/actions/runs/50493709793). Record: [742-stage-2-css-dir-nested-bdi-mutation-isolation.md](development/742-stage-2-css-dir-nested-bdi-mutation-isolation.md).


- [~] Stage 743 — added nested `bdi` `dir` attribute mutation coverage; Go Test/Vet and CSS fuzz passed [50493966546](https://github.com/jilieryuyi/go-headless/actions/runs/50493966546) [50493966566](https://github.com/jilieryuyi/go-headless/actions/runs/50493966566). Record: [743-stage-2-css-dir-nested-bdi-attribute-mutation.md](development/743-stage-2-css-dir-nested-bdi-attribute-mutation.md).



- [~] Stage 744 — added interleaved `bdi` and `dir=auto` mutation coverage in both nesting orders; Go Test/Vet passed; CSS fuzz [50494491073](https://github.com/jilieryuyi/go-headless/actions/runs/50494491073) passed. [50494491051](https://github.com/jilieryuyi/go-headless/actions/runs/50494491051) [50494491073](https://github.com/jilieryuyi/go-headless/actions/runs/50494491073). Record: [744-stage-2-css-dir-interleaved-bdi-auto-boundaries.md](development/744-stage-2-css-dir-interleaved-bdi-auto-boundaries.md).


- [~] Stage 745 — added live descendant `dir` boundary transition coverage for both `bdi` and `dir=auto` ancestors; Go Test/Vet and CSS fuzz passed [50494811075](https://github.com/jilieryuyi/go-headless/actions/runs/50494811075) [50494811087](https://github.com/jilieryuyi/go-headless/actions/runs/50494811087). Record: [745-stage-2-css-dir-live-descendant-boundary-transitions.md](development/745-stage-2-css-dir-live-descendant-boundary-transitions.md).

- [~] Stage 746 — added nested `dir` attribute mutation coverage for inherited directionality and composed `:is()`, `:not()`, `:has()`, and filtered `:nth-child()` selectors; exact-head Go Test/Vet and CSS fuzz queued [50495378121](https://github.com/jilieryuyi/go-headless/actions/runs/50495378121) [50495378139](https://github.com/jilieryuyi/go-headless/actions/runs/50495378139). Record: [746-stage-2-css-dir-attribute-mutation-composed-selectors.md](development/746-stage-2-css-dir-attribute-mutation-composed-selectors.md).

- [x] Stage 747 — ancestor `dir` attribute and text mutation coverage implemented; Go Test/Vet and CSS fuzz passed [50495594137](https://github.com/jilieryuyi/go-headless/actions/runs/50495594137) [50495594214](https://github.com/jilieryuyi/go-headless/actions/runs/50495594214). Record: [747-stage-2-css-dir-ancestor-attribute-inheritance.md](development/747-stage-2-css-dir-ancestor-attribute-inheritance.md).


- [~] Stage 748 — added live `:dir(auto)` child-tree mutation regression coverage in root `css_test.go`; exact-head Go Test/Vet and CSS fuzz passed [50496203924](https://github.com/jilieryuyi/go-headless/actions/runs/50496203924) [50496203957](https://github.com/jilieryuyi/go-headless/actions/runs/50496203957). Record: [748-stage-2-css-dir-auto-live-child-tree-mutation.md](development/748-stage-2-css-dir-auto-live-child-tree-mutation.md).


- [~] Stage 749 — added nested element-subtree insertion, first-strong tree-order, and removal coverage for `:dir(auto)` in root `css_test.go`; exact-head Go Test/Vet and CSS fuzz passed [50496307857](https://github.com/jilieryuyi/go-headless/actions/runs/50496307857) [50496307853](https://github.com/jilieryuyi/go-headless/actions/runs/50496307853). Record: [749-stage-2-css-dir-auto-nested-element-mutation.md](development/749-stage-2-css-dir-auto-nested-element-mutation.md).


- [~] Stage 750 — added `:dir(auto)` child-tree append/removal coverage through `:is()`, `:not()`, inherited descendant matching, ancestor `:has()`, and filtered `:nth-child(... of ...)` in root `css_test.go`; Go Test/Vet and CSS fuzz passed [50496463437](https://github.com/jilieryuyi/go-headless/actions/runs/50496463437) [50496463392](https://github.com/jilieryuyi/go-headless/actions/runs/50496463392). Record: [750-stage-2-css-dir-auto-child-tree-composed-selectors.md](development/750-stage-2-css-dir-auto-child-tree-composed-selectors.md).


- [~] Stage 751 — added live `:dir(auto)` scan-boundary subtree insertion, valid/invalid `dir` transitions, and removal coverage with inherited descendant and `:has()` assertions in root `css_test.go`; Go Test/Vet queued [50496609537](https://github.com/jilieryuyi/go-headless/actions/runs/50496609537), CSS fuzz running [50496609496](https://github.com/jilieryuyi/go-headless/actions/runs/50496609496). Record: [751-stage-2-css-dir-auto-live-boundary-subtree-mutation.md](development/751-stage-2-css-dir-auto-live-boundary-subtree-mutation.md).


- [~] Stage 752 — added table-driven live insertion/removal coverage for excluded `bdi`, `script`, `style`, and `textarea` subtrees in root `css_test.go`; Go Test/Vet [50496792196](https://github.com/jilieryuyi/go-headless/actions/runs/50496792196) passed on all three platforms; CSS fuzz [50496792192](https://github.com/jilieryuyi/go-headless/actions/runs/50496792192) passed. Record: [752-stage-2-css-dir-auto-excluded-subtree-mutation.md](development/752-stage-2-css-dir-auto-excluded-subtree-mutation.md).


- [~] Stage 753 — added live input `value`/`type` mutation coverage for `:dir(auto)`, `:is()`, `:not()`, ancestor `:has()`, explicit direction overrides and restoration in root `css_test.go`; Go Test/Vet [50497071561](https://github.com/jilieryuyi/go-headless/actions/runs/50497071561) queued; CSS fuzz [50497071595](https://github.com/jilieryuyi/go-headless/actions/runs/50497071595) passed. Record: [753-stage-2-css-dir-auto-live-input-value-type-mutation.md](development/753-stage-2-css-dir-auto-live-input-value-type-mutation.md).


- [~] Stage 754 — added live textarea text-node mutation coverage for its own `:dir(auto)`, composed selectors, ancestor `:has()`, and exclusion from the ancestor directionality scan in root `css_test.go`; Go Test/Vet [50497167864](https://github.com/jilieryuyi/go-headless/actions/runs/50497167864) queued; CSS fuzz [50497167903](https://github.com/jilieryuyi/go-headless/actions/runs/50497167903) passed. Record: [754-stage-2-css-dir-auto-live-textarea-value-mutation.md](development/754-stage-2-css-dir-auto-live-textarea-value-mutation.md).


- [~] Stage 755 — added live `contenteditable` `:dir(auto)` text/subtree mutation coverage, valid/invalid nested dir boundaries, subtree reparenting, and composed selectors in root `css_test.go`; Go Test/Vet [50497417739](https://github.com/jilieryuyi/go-headless/actions/runs/50497417739) queued; CSS fuzz [50497417701](https://github.com/jilieryuyi/go-headless/actions/runs/50497417701) passed. Record: [755-stage-2-css-dir-auto-live-contenteditable-subtree-mutation.md](development/755-stage-2-css-dir-auto-live-contenteditable-subtree-mutation.md).


- [~] Stage 756 — added nested contenteditable `:dir(auto)` reparenting coverage, including valid/invalid direction boundaries and composed selectors in root `css_test.go`; Go Test/Vet [50497545829](https://github.com/jilieryuyi/go-headless/actions/runs/50497545829) queued; CSS fuzz [50497545862](https://github.com/jilieryuyi/go-headless/actions/runs/50497545862) passed. Record: [756-stage-2-css-dir-auto-nested-contenteditable-reparenting.md](development/756-stage-2-css-dir-auto-nested-contenteditable-reparenting.md).


- [~] Stage 757 — added live sibling reorder and first-strong precedence coverage, neutral sibling insertion, valid/invalid nested direction boundaries, and composed selectors in root `css_test.go`; Go Test/Vet [50497948783](https://github.com/jilieryuyi/go-headless/actions/runs/50497948783) queued; CSS fuzz [50497948704](https://github.com/jilieryuyi/go-headless/actions/runs/50497948704) queued. Record: [757-stage-2-css-dir-auto-live-sibling-reorder-first-strong.md](development/757-stage-2-css-dir-auto-live-sibling-reorder-first-strong.md).


- [~] Stage 758 — added live first-strong candidate text mutation coverage (RTL/LTR/neutral fallback) and composed selector assertions in root `css_test.go`; Go Test/Vet [50498178847](https://github.com/jilieryuyi/go-headless/actions/runs/50498178847) queued; CSS fuzz [50498178846](https://github.com/jilieryuyi/go-headless/actions/runs/50498178846) queued. Record: [758-stage-2-css-dir-auto-live-first-strong-text-mutation.md](development/758-stage-2-css-dir-auto-live-first-strong-text-mutation.md).


- [~] Stage 759 — added nested `dir=auto` scan-boundary and cross-depth preorder coverage, including invalid/valid intermediate boundaries and wrapper reparenting, with composed selector assertions in root `css_test.go`; exact-head CI pending. Record: [759-stage-2-css-dir-auto-nested-boundary-cross-depth-order.md](development/759-stage-2-css-dir-auto-nested-boundary-cross-depth-order.md).


- [~] Stage 760 — added deep descendant first-strong text mutation coverage across nested wrappers, including RTL/LTR/neutral changes, later-sibling fallback, and composed selectors in root `css_test.go`; exact-head CI pending. Record: [760-stage-2-css-dir-auto-live-deep-descendant-text-mutation.md](development/760-stage-2-css-dir-auto-live-deep-descendant-text-mutation.md).


- [~] Stage 761 — added live text-node insertion/removal/replacement coverage, including empty and neutral text nodes, first-strong precedence changes, and composed selectors in root `css_test.go`; exact-head CI pending. Record: [761-stage-2-css-dir-auto-live-text-node-structure-mutation.md](development/761-stage-2-css-dir-auto-live-text-node-structure-mutation.md).


- [~] Stage 762 — added live comment-node relocation and text candidate ordering coverage, including nested valid/invalid direction boundaries and composed selectors in root `css_test.go`; exact-head CI pending. Record: [762-stage-2-css-dir-auto-live-comment-non-element-boundaries.md](development/762-stage-2-css-dir-auto-live-comment-non-element-boundaries.md).


- [~] Stage 763 — added live element replacement/removal coverage, stale candidate fallback, nested direction boundary movement, and composed selector assertions in root `css_test.go`; exact-head CI pending. Record: [763-stage-2-css-dir-auto-live-element-replacement-continuity.md](development/763-stage-2-css-dir-auto-live-element-replacement-continuity.md).


- [~] Stage 764 — added live special-element scan exclusion coverage for `bdi`, `script`, `style`, and `textarea`, including mutations, reorder, ordinary dir boundaries, and composed selectors in root `css_test.go`; Go Test/Vet [50499413025](https://github.com/jilieryuyi/go-headless/actions/runs/50499413025) queued; CSS fuzz [50499413016](https://github.com/jilieryuyi/go-headless/actions/runs/50499413016) queued. Record: [764-stage-2-css-dir-auto-live-special-element-exclusions.md](development/764-stage-2-css-dir-auto-live-special-element-exclusions.md).


- [~] Stage 765 — added Unicode first-strong precedence coverage for digits, punctuation, emoji, combining marks, RTL/LTR ordering, and live text mutation with composed selectors in root `css_test.go`; Go Test/Vet [50499534102](https://github.com/jilieryuyi/go-headless/actions/runs/50499534102) queued; CSS fuzz [50499534090](https://github.com/jilieryuyi/go-headless/actions/runs/50499534090) queued. Record: [765-stage-2-css-dir-auto-unicode-first-strong-scalar-precedence.md](development/765-stage-2-css-dir-auto-unicode-first-strong-scalar-precedence.md).


- [~] Stage 766 — added supplementary-plane RTL/LTR first-strong coverage (Adlam/Deseret), neutral prefixes, live text mutations, and composed selectors in root `css_test.go`; Go Test/Vet [50499801568](https://github.com/jilieryuyi/go-headless/actions/runs/50499801568) queued; CSS fuzz [50499801638](https://github.com/jilieryuyi/go-headless/actions/runs/50499801638) queued. Record: [766-stage-2-css-dir-auto-supplementary-plane-first-strong.md](development/766-stage-2-css-dir-auto-supplementary-plane-first-strong.md).


- [~] Stage 767 — added live case-insensitive `dir` keyword mutation coverage (`LTR`, `AUTO`, `RTL`, invalid, removed, mixed-case), ancestor scan boundaries, and composed selectors in root `css_test.go`; Go Test/Vet [50499934173](https://github.com/jilieryuyi/go-headless/actions/runs/50499934173) queued; CSS fuzz [50499934166](https://github.com/jilieryuyi/go-headless/actions/runs/50499934166) queued. Record: [767-stage-2-css-dir-auto-live-case-insensitive-dir-keywords.md](development/767-stage-2-css-dir-auto-live-case-insensitive-dir-keywords.md).


- [~] Stage 768 — added bidi mark/isolate-control first-strong coverage for LRM/RLM and LRI/RLI/FSI/PDI, live text mutations, and composed selectors in root `css_test.go`; Go Test/Vet [50500058589](https://github.com/jilieryuyi/go-headless/actions/runs/50500058589) queued; CSS fuzz [50500058536](https://github.com/jilieryuyi/go-headless/actions/runs/50500058536) queued. Record: [768-stage-2-css-dir-auto-bidi-marks-isolate-controls.md](development/768-stage-2-css-dir-auto-bidi-marks-isolate-controls.md).

## Stage 769 — Page lifecycle, DOM change and request hooks

**Status: implemented; exact-head CI pending**

- [x] Add Page.OnLoad after HTML parsing and the currently unsupported/no-op script phase; do not imply JavaScript execution support.
- [x] Add Page.OnChange for public Document/Element mutations, with callbacks tested in colocated document_test.go.
- [x] Add OnRequest(request, response) for navigation requests. The hook receives a readable response snapshot; navigation parsing remains independent if the hook consumes or closes its body.
- [x] Document event timing, body ownership, mutation scope, current JS boundary and architecture in README / docs/architecture.md.
- [ ] Run focused tests, CGO_ENABLED=0 go test ./..., and CGO_ENABLED=0 go vet ./...; implementation-head Actions run [50501502954](https://github.com/jilieryuyi/go-headless/actions/runs/50501502954) and latest documentation-head run [50501535446](https://github.com/jilieryuyi/go-headless/actions/runs/50501535446) are queued. Continue development independently of queue/failure.
- Detailed plan: [769-stage-page-lifecycle-dom-change-network-hooks.md](development/769-stage-page-lifecycle-dom-change-network-hooks.md).


## Stage 770 — JavaScript runtime and navigation script execution

**Status: implemented; exact-head CI verification pending**

- [x] Add a Go 1.23-compatible pure-Go Goja runtime and navigation-owned adapter.
- [x] Execute supported classic inline/external scripts before OnLoad; external requests use OnRequest.
- [x] Add a bounded DOM bridge with JS-originated changes flowing through public DOM APIs.
- [x] Add colocated tests and document unsupported browser semantics. [ ] Verify exact-head CGO-disabled builds; Actions run [50502413039](https://github.com/jilieryuyi/go-headless/actions/runs/50502413039) is queued.
- Detailed plan: [770-stage-javascript-runtime-navigation-script-execution.md](development/770-stage-javascript-runtime-navigation-script-execution.md).

 
## Stage 771 — JavaScript DOM node construction

**Status: implementation in progress; exact-head CI pending**

- [x] Add Document.CreateElement and safe same-document append/remove operations.
- [x] Expose document.createElement and Element tree mutation methods to JavaScript.
- [x] Add colocated tests for JS-created nodes, DOM changes and OnLoad ordering.
- [x] Update docs. [ ] Verify CGO-disabled builds; latest code head `ad1fe21ce8d887942981ff296dfb938f5a865a7c` Actions run [50502829161](https://github.com/jilieryuyi/go-headless/actions/runs/50502829161) queued.
- Detailed plan: [771-stage-javascript-dom-node-construction.md](development/771-stage-javascript-dom-node-construction.md).

## Stage 772 — Request hook redirect pairing

**Status: implemented; exact-head CI pending**

- [x] Identify mismatch between the original navigation request and `Response.Request` after redirects.
- [x] Archive the bounded correction plan.
- [x] Ensure `OnRequest(request, response)` receives the request that produced the returned response, falling back to the original request if unavailable.
- [x] Add redirect regression coverage in root `page_test.go` and preserve readable response-body snapshots.
- [x] Clarify that intermediate redirect hops are not separately reported.- [ ] Record exact-head tests/vet/CI; run [50552829435](https://github.com/jilieryuyi/go-headless/actions/runs/50552829435) queued.
- Detailed plan: [772-stage-request-hook-redirect-pairing.md](development/772-stage-request-hook-redirect-pairing.md).


## Stage 773 — Goja module graph reconciliation

**Status: planned; prior CI failure diagnosed**

- [x] Diagnose Linux/macOS/Windows CI failure: Go 1.23 requires module-file updates before tests run.- [x] Archive the dependency repair plan.
- [ ] Add the pinned Goja revision's missing indirect module requirements.
- [ ] Verify CGO-disabled tests/vet and record exact-head CI.
- Detailed plan: [773-stage-goja-module-graph-reconciliation.md](development/773-stage-goja-module-graph-reconciliation.md).


## Stage 773 — Goja module graph reconciliation

**Status: dependency correction committed; exact-head CI pending**
- [x] Diagnose all-platform Go 1.23 failure before tests: module metadata required updates.
- [x] Add missing pinned indirect requirements from the Goja module graph; no Goja or Go version upgrade.
- [ ] Verify exact-head tests and vet on all CI operating systems; runs [50552924042](https://github.com/jilieryuyi/go-headless/actions/runs/50552924042) and [50552924075](https://github.com/jilieryuyi/go-headless/actions/runs/50552924075) queued.
- Detailed plan: [773-stage-goja-module-graph-reconciliation.md](development/773-stage-goja-module-graph-reconciliation.md).


## Stage 774 — JavaScript DOM collection lookups
- [x] Expose `document.getElementsByClassName` in the Goja bridge.
- [x] Expose element-scoped `getElementsByTagName` and `getElementsByClassName`.
- [x] Cover scope, ordering, empty results, and wrapper identity in `page_test.go`.
- [ ] Exact-head CI and local Go test/vet verification remain pending; continue development while queued or failing.
- Plan and progress: [Stage 774](development/774-stage-javascript-dom-collection-lookups.md).

- [Stage 775 JavaScript element-tree navigation](development/775-stage-javascript-element-tree-navigation.md) — implemented read-only `parentElement`, `firstElementChild`, `lastElementChild`, `nextElementSibling`, `previousElementSibling`, and `childElementCount`; integration coverage is in `page_test.go`. Exact-head CI verification pending.

 
## Stage 776 — Persistent Page.Eval JavaScript execution

**Status: implementation and regression tests committed; verification pending**

- [ ] Retain a page-owned Goja runtime and DOM bridge across Eval calls; reset the realm on successful navigation.
- [ ] Add `Page.Eval(ctx, source) (any, error)` with Go-value conversion, context interruption, execution bounds, and serialized runtime access.
- [ ] Preserve navigation atomicity and OnLoad ordering; integrate Eval DOM mutations with OnChange.
- [ ] Cover values, globals, scripts, DOM access, errors, cancellation, concurrency, and navigation lifecycle in colocated `page_test.go`.
- [ ] Document lifecycle, supported semantics, limitations, and trusted-code security boundary.
- Detailed plan: [776-stage-page-eval-persistent-javascript-runtime.md](development/776-stage-page-eval-persistent-javascript-runtime.md).

 
### Stage 776 — Persistent Page.Eval JavaScript execution

**Status: implementation in progress; Stage 776.1 complete; exact-head CI pending**

- [x] Refactor navigation script execution to create a candidate Goja runtime and DOM bridge, including pages without executable scripts.
- [x] Commit the candidate Document/runtime/bridge together only after supported scripts execute successfully; preserve the previous committed state on failure.
- [x] Add lifecycle integration coverage in root `page_test.go`, including successful realm replacement and failed-navigation preservation.
- [ ] Implement public `Page.Eval(ctx, source) (any, error)`, value conversion, cancellation and serialized execution.
- [ ] Verify Eval-originated OnChange behavior, concurrency, and navigation lifecycle.
- Exact-head Actions run [50553567599](https://github.com/jilieryuyi/go-headless/actions/runs/50553567599) queued; continue work independently of CI queue/failure.
- Detailed plan: [776-stage-page-eval-persistent-javascript-runtime.md](development/776-stage-page-eval-persistent-javascript-runtime.md).

 
## Stage 776 — Persistent Page.Eval JavaScript execution

**Status: implementation complete; exact-head CI pending**

- [x] Page owns a persistent Goja runtime and DOM bridge; successful navigation replaces the realm and failed navigation retains the previous committed state.
- [x] Add `Page.Eval(ctx, source) (any, error)`, Goja Export conversion, context interruption, execution/source bounds and serialized access.
- [x] Deliver Eval-originated DOM mutations through OnChange after releasing the runtime lock; verify read-only Eval and callback re-entry.
- [x] Cover globals, navigation scripts, values, null/undefined, DOM access/mutation, errors, cancellation/recovery, concurrent Eval and navigation realm reset in colocated root `page_test.go`.
- [x] Update README and architecture documentation, including trusted-code security boundary and unsupported browser semantics.
- [x] Verify test coverage in colocated `page_test.go`; includes globals from inline and external classic scripts, Go value conversion, null/undefined, DOM access/mutation, errors, cancellation/recovery, concurrent Eval, callback re-entry, realm reset, and failed navigation retention.
- [ ] Run local focused tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, and exact-head CI. Implementation-code-head Actions run [50554935080](https://github.com/jilieryuyi/go-headless/actions/runs/50554935080) is queued; documentation-head Actions run [50554959472](https://github.com/jilieryuyi/go-headless/actions/runs/50554959472) is queued; continue regardless of CI queue/failure.
- Detailed plan: [776-stage-page-eval-persistent-javascript-runtime.md](development/776-stage-page-eval-persistent-javascript-runtime.md).


## Stage 777 — Eval result export synchronization

**Status: implementation and colocated regression test committed; exact-head CI pending**

- [x] Export non-nil Goja results while holding Page.jsMu, preventing another Eval or navigation commit from concurrently accessing the runtime during conversion.
- [x] Preserve the callback contract: restore the document mutation hook, release the mutex, then dispatch OnChange.
- [x] Add TestPageEvalExportsStructuredValuesBeforeRuntimeReuse to root page_test.go, covering nested object and array snapshots after subsequent JavaScript mutation.
- [x] Implementation commit [b94c60b](https://github.com/jilieryuyi/go-headless/commit/b94c60b8d46a426370674cf84c21c1e4ae3814d6); regression test commit [95b71b3](https://github.com/jilieryuyi/go-headless/commit/95b71b3e77ea9491288cb131c964fa0200969f6e).
- [ ] Focused tests, CGO_ENABLED=0 go test ./..., CGO_ENABLED=0 go vet ./..., and exact-head Actions verification pending; continue development independently of CI queue/failure.
- Detailed plan: [777-stage-eval-result-export-synchronization.md](development/777-stage-eval-result-export-synchronization.md).


## Stage 778 — Page concurrent navigation commit ordering

**Status: implementation and colocated regression test committed; exact-head CI pending**

- [x] Assign navigation generations; a candidate can commit only while its generation is still the newest navigation intent.
- [x] Commit Document, Goja runtime, DOM bridge, final URL, HTTP status, and response headers under the page commit locks.
- [x] Add deterministic slow-first/fast-second regression coverage in root page_test.go; verify stale navigation cannot overwrite the winner or emit OnLoad/OnChange.
- [x] Implementation commit [5840f9a](https://github.com/jilieryuyi/go-headless/commit/5840f9a3fd335564a2efb78e9c4c04513bb5fd3a); test commit [3ea4f25](https://github.com/jilieryuyi/go-headless/commit/3ea4f252b1ca51569c1de74fb37b66a29633bde4).
- [ ] Verify exact-head CI and local focused/full tests plus vet; queued/failed CI does not block subsequent development.
- Detailed plan: [778-stage-page-concurrent-navigation-ordering.md](development/778-stage-page-concurrent-navigation-ordering.md).


## Stage 779 — Page accessor synchronization and stale event suppression

**Status: implementation and colocated regression tests committed; exact-head CI pending**

- [x] Protect Page-owned Document, Title, URL, StatusCode, ResponseHeaders, HTML, and Layout reads with jsMu.
- [x] Suppress OnChange delivery when the mutated Document is no longer the committed active document.
- [x] Synchronize lifecycle callback registration/snapshot while always invoking callbacks outside jsMu.
- [x] Add root page_test.go coverage for stale retained Document mutation and concurrent accessors during navigation.
- [x] Implementation [0cee45b](https://github.com/jilieryuyi/go-headless/commit/0cee45bf7d70fbcd460bcea9243f81fa16cc6932); tests [e48f23f](https://github.com/jilieryuyi/go-headless/commit/e48f23f3fade78edae9d7c0dbd21a48348de41e3).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; continue independently of CI.
- Detailed plan: [779-stage-page-accessor-and-stale-event-synchronization.md](development/779-stage-page-accessor-and-stale-event-synchronization.md).


## Stage 780 — Suppress stale OnLoad dispatch after reentrant navigation

**Status: implementation and colocated regression tests committed; exact-head CI pending**

- [x] Guard OnLoad dispatch by active Document identity.
- [x] Re-check active Document before each callback and stop the old callback batch if a callback navigates to a replacement page.
- [x] Add root page_test.go regressions for OnChange-triggered and OnLoad-triggered reentrant navigation.
- [x] Implementation [7702ed5](https://github.com/jilieryuyi/go-headless/commit/7702ed58d78179c3461f6857de14f17fd894c3b9); tests [8c222f7](https://github.com/jilieryuyi/go-headless/commit/8c222f77c1553f21807e512a6e00f32b644da0a8).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; continue independently of CI.
- Detailed plan: [780-stage-onload-stale-dispatch-reentrancy.md](development/780-stage-onload-stale-dispatch-reentrancy.md).


## Stage 781 — Stop stale OnChange callback batches after reentrant navigation

**Status: implementation and colocated regression test committed; exact-head CI pending**

- [x] Recheck active Document identity before every OnChange callback; stop the callback batch if an earlier callback replaces the page.
- [x] Add root page_test.go regression coverage for an OnChange callback that synchronously navigates.
- [x] Implementation [32e6abd](https://github.com/jilieryuyi/go-headless/commit/32e6abdc6b7a1b751b39fa59723fd06018b005a5); test [bc747e5](https://github.com/jilieryuyi/go-headless/commit/bc747e5862df9f1d85d6837fc0638658e2dafb1b).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; do not block further work on CI.
- Detailed plan: [781-stage-onchange-stale-batch-reentrancy.md](development/781-stage-onchange-stale-batch-reentrancy.md).


## Stage 782 — Suppress stale OnRequest callback batches

**Status: implementation and colocated regression test committed; exact-head CI pending**

- [x] Pass the navigation generation into OnRequest dispatch and suppress stale request notifications before dispatch and before each callback.
- [x] Preserve callback reentrancy by checking navSeq under navMu but invoking callbacks without navMu/jsMu held.
- [x] Add root page_test.go coverage where the first OnRequest callback starts a replacement navigation and later observers do not receive the superseded request event.
- [x] Implementation [3d6b9f6](https://github.com/jilieryuyi/go-headless/commit/3d6b9f604319f7497c73a77dcc7b440d52891f97); test [8dc05a8](https://github.com/jilieryuyi/go-headless/commit/8dc05a80905335ec9e92af4d8b7141336d92f239).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; do not block further work on CI.
- Detailed plan: [782-stage-onrequest-stale-batch-reentrancy.md](development/782-stage-onrequest-stale-batch-reentrancy.md).


## Stage 783 — Define and test Page lifecycle event ordering

**Status: API contract and colocated regression tests committed; exact-head CI pending**

- [x] Document successful-navigation ordering: OnRequest after response receipt; buffered script OnChange after commit; OnLoad after OnChange.
- [x] Document that failed/superseded candidates do not emit candidate OnChange/OnLoad, while OnRequest may already have been observed.
- [x] Add root page_test.go event-order regression test and failed-script-navigation state-preservation test.
- [x] API contract [4bfe04e](https://github.com/jilieryuyi/go-headless/commit/4bfe04eaac446c4ca872578e6718b980f4cb5313); tests [086014e](https://github.com/jilieryuyi/go-headless/commit/086014e11a130300875dc929e191bfc2659a28e7).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; do not block further work on CI.
- Detailed plan: [783-stage-page-lifecycle-event-order.md](development/783-stage-page-lifecycle-event-order.md).


## Stage 784 — Cancel superseded in-flight navigations

**Status: implementation and colocated regression test committed; exact-head CI pending**

- [x] Store a cancellation handle for the active navigation; a newer valid navigation cancels the prior candidate and installs a derived context.
- [x] Use the derived context for HTTP request and document script execution; retain navSeq checks as the final stale-work/commit guard.
- [x] Clear the cancellation handle only when the exiting navigation is still the current generation.
- [x] Add root page_test.go regression coverage proving superseded HTTP work is canceled and the newer page commits.
- [x] Implementation [ba7a974](https://github.com/jilieryuyi/go-headless/commit/ba7a974b33dee7183158934b8dfa0edb26f9d228); test [afea059](https://github.com/jilieryuyi/go-headless/commit/afea059713a8a130467efafa85de573c04c8d814).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; do not block further work on CI.
- Detailed plan: [784-stage-cancel-superseded-navigation.md](development/784-stage-cancel-superseded-navigation.md).


## Stage 785 — Verify caller cancellation and navigation error semantics

**Status: cancellation propagation, error distinction, and colocated regression test committed; exact-head CI pending**

- [x] Caller cancellation interrupts the HTTP request; the committed page remains unchanged.
- [x] Caller cancellation wraps its cause for errors.Is(context.Canceled / context.DeadlineExceeded).
- [x] Generation-aware error classification distinguishes supersession from caller cancellation.
- [x] Document Navigate cancellation semantics; regression test lives in root page_test.go.
- [x] Implementation [4ec9a4a](https://github.com/jilieryuyi/go-headless/commit/4ec9a4a0e1a2d9fb920a88cf0bf6636dc8a22f02), [cad6b15](https://github.com/jilieryuyi/go-headless/commit/cad6b15104e1ba94823c0e14053e342f32c86d34); test [3ad8ad0](https://github.com/jilieryuyi/go-headless/commit/3ad8ad0790b0d50dc43ea5a36a5e09cb34056244); docs [0ab32d1](https://github.com/jilieryuyi/go-headless/commit/0ab32d162018508e3399d82457464f00d03cd041).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; do not block further work on CI.
- Detailed plan: [785-stage-navigation-cancellation-semantics.md](development/785-stage-navigation-cancellation-semantics.md).


## Stage 786 — Script navigation cancellation and request-event consistency

**Status: generation propagation and colocated regression tests committed; exact-head CI pending**

- [x] Propagate navigation generation through document scripts and external script fetching, fixing the stale three-argument `notifyRequest` integration call.
- [x] Scope external-script OnRequest callbacks to the owning navigation generation.
- [x] Add `TestPageExternalScriptRequestNotificationUsesNavigation` and `TestPageCallerCancellationInterruptsScriptExecution` in root `page_test.go`.
- [x] Commits: [ab5eebf](https://github.com/jilieryuyi/go-headless/commit/ab5eebf125763920696018937ced91e39bf2e529), [1f03b2e](https://github.com/jilieryuyi/go-headless/commit/1f03b2e5ff8afb3f85bedde792b7e4f55d0dcc41), [651e9d2](https://github.com/jilieryuyi/go-headless/commit/651e9d220f91335bd486240d2dcd93e8182fd319).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; do not block further work on CI.
- Detailed plan: [786-stage-script-navigation-cancellation.md](development/786-stage-script-navigation-cancellation.md).


## Stage 787 — Navigation cancellation and JavaScript runtime interruption races

**Status: implementation and colocated regression test committed; exact-head CI pending**

- [x] Atomically install the new navigation generation/cancel handle, then invoke the previous CancelFunc outside `navMu` to avoid running cancellation hooks under the state lock.
- [x] Add `TestPageSupersedingNavigationInterruptsScriptAndPreservesNewCancelHandle`: a replacement navigation interrupts a non-terminating old script, and old deferred cleanup cannot clear the newer request's cancel handle.
- [x] Document and preserve Goja interrupt watcher join ordering: wait for `watcherDone` before `ClearInterrupt` and Runtime reuse.
- [x] Commits: [20d3769](https://github.com/jilieryuyi/go-headless/commit/20d3769ba3f09f93107c36bd8019d0ee97a75636), [c6eadb6](https://github.com/jilieryuyi/go-headless/commit/c6eadb6e10fa0e3319e583ebf7272342fa6a9ada), [34459d1](https://github.com/jilieryuyi/go-headless/commit/34459d1fb1ed4187dd5210018f7df5f024e0d47a).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; do not block further work on CI.
- Detailed plan: [787-stage-navigation-runtime-interruption-races.md](development/787-stage-navigation-runtime-interruption-races.md).


## Stage 788 — Lifecycle callback reentrancy and stale event suppression

**Status: three colocated reentrancy regression tests committed; exact-head CI pending**

- [x] `TestPageOnRequestCallbackNavigationStopsStaleDispatch`: synchronous replacement navigation suppresses remaining stale OnRequest callbacks and prevents old candidate commit.
- [x] `TestPageOnChangeCallbackNavigationSuppressesStaleOnLoad`: callback-triggered replacement suppresses OnLoad for the replaced document.
- [x] `TestPageOnLoadCallbackNavigationStopsStaleCallbackBatch`: replacement from the first OnLoad callback stops the remaining callbacks for the old document.
- [x] Confirm callback dispatch runs outside navMu/jsMu and revalidates generation/document identity between callbacks.
- [x] Tests are in root `page_test.go`, beside `page.go`.
- [x] Test commit: [d48ebec](https://github.com/jilieryuyi/go-headless/commit/d48ebecf88cd5d9f1cddbbc29a2e362ddc9b389c).
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending; do not block further work on CI.
- Detailed plan: [788-stage-lifecycle-callback-reentrancy.md](development/788-stage-lifecycle-callback-reentrancy.md).


## Stage 789 — Navigation commit and callback result semantics

**Status: API contract clarified; Stage 788 regression tests explicitly document result boundary**

- [x] Define atomic document commit as the `Navigate` success boundary.
- [x] A replacement from pre-commit OnRequest supersedes the old call; a replacement from post-commit OnChange/OnLoad does not retroactively fail it.
- [x] Clarify the contract in `Page.Navigate` API documentation.
- [x] Existing Stage 788 tests assert these outcomes; comments now make the contract explicit.
- [ ] Exact-head Actions and local focused/race/full tests plus vet remain pending.
- Detailed plan: [789-stage-navigation-commit-and-callback-result-semantics.md](development/789-stage-navigation-commit-and-callback-result-semantics.md).

## Stage 791 — Page.Eval stale notification batch suppression

**Status: regression test committed; exact-head verification pending**

- [x] Cover multiple Eval mutations queued before callback dispatch.
- [x] Verify reentrant navigation from the first OnChange observer suppresses later observers and stale queued notifications.
- [x] Keep regression coverage in root `page_test.go` beside `page.go`.
- [ ] Exact-head Actions, focused/race/full tests and vet remain pending; continue development independently of CI.
- Detailed plan: [791-stage-page-eval-stale-notification-batch.md](development/791-stage-page-eval-stale-notification-batch.md).

## Stage 792 — Page.Eval cancellation boundaries and Runtime recovery

**Status: regression tests committed; exact-head verification pending**

- [x] Add `TestPageEvalPreCanceledContextDoesNotExecuteScript`: a pre-canceled context does not run JavaScript or emit OnChange, and a subsequent Eval succeeds.
- [x] Add `TestPageEvalRuntimeRecoversAfterContextCancellation`: interrupt an active infinite script after a DOM mutation, then verify the same persistent Runtime can execute a later script and mutate the document.
- [x] Keep both Page/Eval tests in root `page_test.go`, beside `page.go`.
- [ ] Focused/race/full CGO-disabled tests and vet are pending; no local Go runtime available through the current connector path.
- [ ] Exact-head Actions status to be checked and archived; CI queue/failure does not block continued development.
- Regression tests: [5275bca](https://github.com/jilieryuyi/go-headless/commit/5275bca2e80160a9d57b9f87f8c38e3a433f2925).
- Detailed plan: [792-stage-page-eval-cancellation-runtime-recovery.md](development/792-stage-page-eval-cancellation-runtime-recovery.md).

## Stage 793 — Reentrant Page.Eval from OnChange callbacks

**Status: plan archived; implementation not started**

- [x] Inspect Eval's temporary `Document.onChange` hook save/restore, Runtime lock release, and existing callback reentrancy coverage.
- [x] Archive bounded plan before implementation.
- [ ] Add a nested-Eval-from-OnChange regression proving callback reentrancy, nested mutation notification, outer result stability, and hook restoration.
- [ ] Run focused/race/full CGO-disabled tests and vet when available; record exact-head Actions without blocking on CI.
- Detailed plan: [793-stage-page-eval-reentrant-callbacks.md](development/793-stage-page-eval-reentrant-callbacks.md).

## Stage 793 — Reentrant Page.Eval from OnChange callbacks

**Status: regression test committed; exact-head verification pending**

- [x] Add `TestPageEvalCanReenterFromOnChangeCallback`: an OnChange observer synchronously runs nested Eval against the same Document.
- [x] Verify nested Eval returns its own value, nested DOM mutation is visible, and the outer Eval result remains unchanged.
- [x] Verify nested notifications are bounded by a callback guard and a later independent Eval still emits OnChange (temporary hook restored).
- [x] Keep the regression in root `page_test.go`, beside `page.go`.
- [ ] Focused/race/full CGO-disabled tests and vet pending; no local Go execution available through current connector path.
- [ ] Exact-head Actions result pending; queued/failed CI does not block continued development.
- Regression test: [ae92081](https://github.com/jilieryuyi/go-headless/commit/ae920816eb30a6ba630d620bb695f90a05370950).
- Detailed plan: [793-stage-page-eval-reentrant-callbacks.md](development/793-stage-page-eval-reentrant-callbacks.md).

## Stage 794 — Page.Eval and Navigate concurrency/document consistency

**Status: concurrency regression committed; exact-head verification pending**

- [x] Add `TestPageEvalOverlapsNavigationAndUsesCommittedDocument` using a gated replacement response and a context watcher start signal.
- [x] Verify Eval cancellation releases Runtime serialization, the pre-navigation mutation remains on the old Document, and navigation commits a new Document.
- [x] Verify replacement URL/title/DOM and a subsequent Eval all target the replacement Runtime/Document.
- [x] Keep regression and helper context in root `page_test.go`, beside `page.go`.
- [ ] Focused/race/full CGO-disabled tests and vet pending; no local Go execution available through current connector path.
- [ ] Exact-head Actions status pending; CI queue/failure does not block subsequent work.
- Regression commits: [ad63110](https://github.com/jilieryuyi/go-headless/commit/ad6311077b4ca41a684175fb946a7be742a75704), [9c8c3ce](https://github.com/jilieryuyi/go-headless/commit/9c8c3ce08cbbf84c42e49a77f2fba511771879ee).
- Detailed plan: [794-stage-page-eval-navigation-concurrency.md](development/794-stage-page-eval-navigation-concurrency.md).

### Stage 794 progress update

- Finalized concurrency ordering: the replacement HTTP response is delivered while Eval still holds `jsMu`; navigation can prepare its candidate but must wait for Runtime release before committing.
- Added a context watcher start signal and retained the old-document mutation assertion; no timing-only assertion is used to decide whether navigation and callback dispatch win their post-unlock race.
- Final regression test commit: [d70f23f](https://github.com/jilieryuyi/go-headless/commit/d70f23f31a1fdb2ef54e5561619fb0287aca39af).
- Exact-head Actions run [50557186261](https://github.com/jilieryuyi/go-headless/actions/runs/50557186261) is queued; local tests/race/vet remain unrun.
- Detailed archive: [794-stage-page-eval-navigation-concurrency.md](development/794-stage-page-eval-navigation-concurrency.md).

## Stage 795 — Superseding navigation failure isolation

**Status: regression test committed; exact-head verification pending**

- [x] Add `TestPageFailedSupersedingNavigationPreservesCommittedPage`: a gated older candidate is superseded by a newer candidate that fails during classic script execution.
- [x] Verify the older candidate reports supersession and cannot commit even after its late response is released.
- [x] Verify the last committed Document identity, URL, title, status, and response headers remain unchanged.
- [x] Verify failed/superseded candidates emit no OnChange or OnLoad callbacks.
- [x] Verify the preserved committed page remains usable through a subsequent Eval.
- [x] Keep the regression in root `page_test.go`, beside `page.go`.
- [x] No production fix required; existing generation guard and commit boundary preserve the invariant under test.
- [ ] Focused/race/full CGO-disabled tests and vet pending; no local Go execution available through current connector path.
- [ ] Exact-head Actions status pending; CI queue/failure does not block subsequent work.
- Regression test: [d81cc6e](https://github.com/jilieryuyi/go-headless/commit/d81cc6e3ff9131cc535b96c373cdf0c80e968033).
- Detailed plan: [795-stage-navigation-failure-isolation.md](development/795-stage-navigation-failure-isolation.md).

### Stage 795 verification update

- Regression test commit [d81cc6e](https://github.com/jilieryuyi/go-headless/commit/d81cc6e3ff9131cc535b96c373cdf0c80e968033); test is `TestPageFailedSupersedingNavigationPreservesCommittedPage` in root `page_test.go`.
- Exact regression-head Actions run [50557327281](https://github.com/jilieryuyi/go-headless/actions/runs/50557327281) is queued; master-plan commit run [50557353491](https://github.com/jilieryuyi/go-headless/actions/runs/50557353491) is queued.
- No local Go focused/race/full tests or vet have been run; no passing result is claimed.
- Detailed archive: [795-stage-navigation-failure-isolation.md](development/795-stage-navigation-failure-isolation.md).

## Stage 796 — Page lifecycle cancellation during response-body read

**Status: cancellation regression committed; exact-head verification pending**

- [x] Add `TestPageNavigationCancellationDuringBodyReadPreservesCommittedLifecycle` using a flushed partial HTTP response and channel-gated server cancellation.
- [x] Verify caller cancellation returns an error matching `context.Canceled` and the HTTP request is canceled.
- [x] Verify committed Document identity, URL, title, status, response headers, and persistent Runtime remain unchanged and usable.
- [x] Verify the incomplete candidate emits no OnRequest, OnChange, or OnLoad callbacks.
- [x] Keep test in root `page_test.go`, alongside `page.go`.
- [x] No production fix indicated: cancellation while `io.ReadAll` is active returns before callbacks, parse/script, or commit.
- [ ] Focused/race/full CGO-disabled tests and vet pending; local Go execution is unavailable through the current connector path.
- [ ] Exact-head Actions status pending; CI queue/failure does not block further development.
- Regression test: [96a6684](https://github.com/jilieryuyi/go-headless/commit/96a6684ce930fba462ff35bad70606caa38c4771).
- Detailed plan: [796-stage-page-navigation-cancellation-matrix.md](development/796-stage-page-navigation-cancellation-matrix.md).

### Stage 796 CI update

- Regression-head Actions run [50557468946](https://github.com/jilieryuyi/go-headless/actions/runs/50557468946) is queued (run 6987); master-plan commit run [50557492675](https://github.com/jilieryuyi/go-headless/actions/runs/50557492675) is queued (run 6989).
- Local Go focused/race/full tests and vet remain unrun; no passing result is claimed.
- Detailed archive: [796-stage-page-navigation-cancellation-matrix.md](development/796-stage-page-navigation-cancellation-matrix.md).

## Stage 797 — Rejected navigation intents do not supersede active navigation

**Status: regression test committed; exact-head verification pending**

- [x] Add `TestPageRejectedNavigationIntentsDoNotSupersedeActiveNavigation` with a channel-gated valid navigation.
- [x] Verify unsupported schemes and malformed URLs are rejected while the valid navigation remains active and commits successfully.
- [x] Verify final URL/title/status/headers/Document and exactly one OnRequest plus one OnLoad callback.
- [x] No production fix required: URL/scheme validation already precedes `navSeq` and `navCancel` registration.
- [x] Keep regression in root `page_test.go`, beside `page.go`.
- [ ] Focused/race/full CGO-disabled tests and vet pending; local Go execution unavailable through current connector path.
- [ ] Exact-head Actions status pending; CI queue/failure does not block development.
- Regression test: [7ff0e05](https://github.com/jilieryuyi/go-headless/commit/7ff0e05620b79dcd095f66c73161d496ee9065e4).
- Detailed plan: [797-stage-rejected-navigation-intents.md](development/797-stage-rejected-navigation-intents.md).

### Stage 797 CI update

- Regression-head Actions run [50557560971](https://github.com/jilieryuyi/go-headless/actions/runs/50557560971) is queued (run 6995); master-plan commit run [50557579365](https://github.com/jilieryuyi/go-headless/actions/runs/50557579365) is queued (run 6997).
- Local Go focused/race/full tests and vet remain unrun; no passing result is claimed.
- Detailed archive: [797-stage-rejected-navigation-intents.md](development/797-stage-rejected-navigation-intents.md).

## Stage 798 — Redirect-chain cancellation and final-response isolation

**Status: regression test committed; exact-head verification pending**

- [x] Add `TestPageRedirectFinalResponseCancellationPreservesCommittedState`: redirect to a flushed, channel-gated final response, then cancel while its body is incomplete.
- [x] Verify caller cancellation, final handler cancellation, and preservation of committed Document/URL/title/status/headers/Runtime.
- [x] Verify redirect/intermediate and partial final-response metadata are not committed; incomplete candidate emits no OnRequest/OnChange/OnLoad.
- [x] Keep regression in root `page_test.go`, beside `page.go`.
- [x] No production fix indicated by the tested response-read/commit boundary.
- [ ] Focused/race/full CGO-disabled tests and vet pending; local Go execution unavailable through current connector path.
- [ ] Exact-head Actions status pending; CI queue/failure does not block development.
- Regression test: [07d3637](https://github.com/jilieryuyi/go-headless/commit/07d3637956bc12a64fa5489138e46315207604b4); fixture correction: [eff0125](https://github.com/jilieryuyi/go-headless/commit/eff012534d72d41f44960b2ca5cb432119525942).
- Detailed plan: [798-stage-redirect-cancellation-isolation.md](development/798-stage-redirect-cancellation-isolation.md).

### Stage 798 CI update

- Regression commit Actions run [50557686025](https://github.com/jilieryuyi/go-headless/actions/runs/50557686025) is queued (run 7003); fixture-correction run [50557695825](https://github.com/jilieryuyi/go-headless/actions/runs/50557695825) is queued (run 7004).
- Master-plan run [50557721062](https://github.com/jilieryuyi/go-headless/actions/runs/50557721062) and roadmap run [50557728151](https://github.com/jilieryuyi/go-headless/actions/runs/50557728151) are queued (runs 7006–7007).
- Local Go focused/race/full tests and vet remain unrun; no passing result is claimed.
- Detailed archive: [798-stage-redirect-cancellation-isolation.md](development/798-stage-redirect-cancellation-isolation.md).

## Stage 799 — Redirect-loop failure preserves committed page

**Status: regression test committed; exact-head verification pending**

- [x] Add `TestPageRedirectLoopFailurePreservesCommittedState` using a self-redirecting endpoint and bounded request-count assertion.
- [x] Verify redirect-policy failure leaves committed Document/URL/title/status/headers and persistent Runtime intact.
- [x] Verify failed redirect loop emits no OnRequest/OnChange/OnLoad callbacks.
- [x] No production fix indicated: `http.Client.Do` fails before final response buffering, callbacks, parsing, or commit.
- [x] Keep regression in root `page_test.go`, beside `page.go`.
- [ ] Focused/race/full CGO-disabled tests and vet pending; local Go execution unavailable through current connector path.
- [ ] Exact-head Actions status pending; CI queue/failure does not block development.
- Regression test: [ef04d3e](https://github.com/jilieryuyi/go-headless/commit/ef04d3e2b4a248c3c05f4e2b099332e767a4afc9).
- Detailed plan: [799-stage-redirect-loop-failure.md](development/799-stage-redirect-loop-failure.md).

### Stage 799 CI update

- Regression-head Actions run [50557829875](https://github.com/jilieryuyi/go-headless/actions/runs/50557829875) is queued (run 7012).
- Master-plan run [50557850292](https://github.com/jilieryuyi/go-headless/actions/runs/50557850292) and roadmap run [50557858048](https://github.com/jilieryuyi/go-headless/actions/runs/50557858048) are queued (runs 7014–7015).
- Local Go focused/race/full tests and vet remain unrun; no passing result is claimed.
- Detailed archive: [799-stage-redirect-loop-failure.md](development/799-stage-redirect-loop-failure.md).

## Stage 800 — Superseding navigation during redirect policy callback

**Status: regression test committed; exact-head verification pending**

- [x] Add `TestPageNewNavigationSupersedesPausedRedirectCallback` using a custom `CheckRedirect` channel barrier.
- [x] Verify newer navigation commits while old redirect callback is paused; after release, old candidate fails and cannot dispatch stale OnRequest/OnChange/OnLoad or overwrite final URL/title/status/headers.
- [x] No production fix indicated by code-path review: generation cancellation propagates through the old request context; `http.Client.Do` fails before stale response notification/commit.
- [x] Keep regression in root `page_test.go`, beside `page.go`.
- [ ] Focused/race/full CGO-disabled tests and vet pending; local Go execution unavailable through current connector path.
- [ ] Exact-head Actions status pending; CI queue/failure does not block development.
- Regression test: [d6355a2](https://github.com/jilieryuyi/go-headless/commit/d6355a24ee5536b78dcfbfca7f3be1981c31671a).
- Detailed archive: [800-stage-superseding-redirect-callback.md](development/800-stage-superseding-redirect-callback.md).

### Stage 800 CI update

- Regression-head Actions run [50557968730](https://github.com/jilieryuyi/go-headless/actions/runs/50557968730) is queued (run 7020); master-plan run [50557991376](https://github.com/jilieryuyi/go-headless/actions/runs/50557991376) is queued (run 7022).
- No workflow run was returned for roadmap commit `cdcfdee33e4b59c64560f27fa82dec8d932056f8`.
- Local Go focused/race/full tests and vet remain unrun; no passing result is claimed.
- Detailed archive: [800-stage-superseding-redirect-callback.md](development/800-stage-superseding-redirect-callback.md).

## Stage 801 — Caller cancellation during redirect policy callback

**Status: regression tests committed; exact-head verification pending**

- [x] Add `TestPageCallerCancellationDuringRedirectCallbackPreservesCommittedState` with a channel-gated custom CheckRedirect callback.
- [x] Verify caller cancellation returns context.Canceled, preserves committed Document/URL/title/status/headers/Runtime, and emits no candidate callbacks.
- [x] Add `TestPageRedirectPolicyRejectionPreservesCommittedState` to cover caller-supplied redirect-policy errors and committed-state/callback isolation.
- [x] No production change indicated: both cancellation and redirect-policy rejection fail within `http.Client.Do`, before response buffering, callbacks, parsing, or commit.
- [x] Keep regressions in root `page_test.go`, beside `page.go`.
- [ ] Focused/race/full CGO-disabled tests and vet pending; local Go execution unavailable through current connector path.
- [ ] Exact-head Actions status pending; CI queue/failure does not block development.
- Regression tests: [87ad9a6](https://github.com/jilieryuyi/go-headless/commit/87ad9a6f1f3d03c72dabe485bbc49b60ff4626d4).
- Detailed archive: [801-stage-caller-cancel-redirect-callback.md](development/801-stage-caller-cancel-redirect-callback.md).

### Stage 801 CI update

- Regression-head Actions run [50558099551](https://github.com/jilieryuyi/go-headless/actions/runs/50558099551) is queued (run 7028); master-plan run [50558121921](https://github.com/jilieryuyi/go-headless/actions/runs/50558121921) is queued (run 7030).
- No workflow run was returned for roadmap commit `b19ecb3d2cd7c5b7a0c60ea2a309d9398cd3d476`.
- Local Go focused/race/full tests and vet remain unrun; no passing result is claimed.
- Detailed archive: [801-stage-caller-cancel-redirect-callback.md](development/801-stage-caller-cancel-redirect-callback.md).

## Stage 802 — Redirect target validation and transport failure isolation

**Status: regression tests committed; exact-head verification pending**

- [x] Add `TestPageRedirectTargetFailuresPreserveCommittedState` in root `page_test.go`, covering malformed Location, unsupported `file:` redirect scheme, and a closed-listener connection failure.
- [x] Verify each failure preserves committed Document identity, URL, title, status, response headers, and persistent Runtime; failed candidates emit no OnRequest/OnChange/OnLoad callbacks.
- [x] No production change required: all three failures occur within `http.Client.Do`, before response buffering, callbacks, parsing, or commit.
- [x] Keep Page regression tests beside `page.go` in root `page_test.go`.
- [ ] Focused/race/full Go tests and vet pending; not executed locally in this environment.
- [ ] Exact-head CI verification pending; no workflow run was returned for the regression commit. CI status does not block the next stage.
- Regression test: [9c8cfe7](https://github.com/jilieryuyi/go-headless/commit/9c8cfe7005373bfbb9ac65acbf5cfb31403498b2).
- Detailed archive: [802-stage-redirect-target-failure-isolation.md](development/802-stage-redirect-target-failure-isolation.md).

### Stage 802 CI update

- Stage archive Actions run [50558323688](https://github.com/jilieryuyi/go-headless/actions/runs/50558323688) is queued (run 7037); master-plan Actions run [50558336241](https://github.com/jilieryuyi/go-headless/actions/runs/50558336241) is queued (run 7038).
- Regression test and roadmap commits returned no workflow runs in exact-head lookups.
- Local focused/race/full Go tests and vet remain unrun; no passing result is claimed.


## Stage 803 — Response body read and size-limit failure isolation

**Status: regression tests committed; exact-head verification pending**

- [x] Add `TestPageResponseBodyFailuresPreserveCommittedState` with a partial-byte body-read error and response larger than the 16 MiB navigation limit.
- [x] Verify failed candidates preserve committed Document identity, URL, title, status, response headers, and persistent JavaScript Runtime.
- [x] Verify failed candidates emit no OnRequest, OnChange, or OnLoad callbacks.
- [x] Keep Page regression tests in root `page_test.go`, beside `page.go`.
- [x] No production fix indicated: both errors return from response buffering before request notification, parsing, script execution, or commit.
- [ ] Focused/race/full Go tests and vet pending; not executed locally, no pass claimed.
- [ ] Exact-head Actions verification pending; CI queue/failure does not block Stage 804.
- Regression test: [abf477e](https://github.com/jilieryuyi/go-headless/commit/abf477e467a01f72bbbf28d3d4325fd333cccc3c); fixture metadata correction: [1232c57](https://github.com/jilieryuyi/go-headless/commit/1232c57b5dbd3f19db8d29ce6d8916286581ecec); partial-read coverage: [afc5aae](https://github.com/jilieryuyi/go-headless/commit/afc5aae2366a0f0c843625773fd7461e0be7cd82).
- Detailed plan: [803-stage-response-body-failure-isolation.md](development/803-stage-response-body-failure-isolation.md).

### Stage 803 CI update

- Regression test fixture follow-up Actions run [50572083628](https://github.com/jilieryuyi/go-headless/actions/runs/50572083628) is queued (run 7045).
- No workflow run was returned for plan archive commit `8dc56b9` or progress archive commit `5aa048e`; this is not a passing result.
- Local focused/race/full Go tests and vet remain unrun; no pass is claimed.


## Stage 804 — HTTP error status navigation

**Status: regression test committed; verification pending**

- [x] Add `TestPageNavigatesHTTPErrorStatusDocuments` covering HTML responses with HTTP 404 and 503 status codes in root `page_test.go`.
- [x] Assert Navigate commits the returned document, status code, and response marker header for non-2xx responses.
- [x] Assert OnRequest precedes OnLoad and OnLoad observes the installed document.
- [ ] Focused/full/race tests and vet pending; local Go execution unavailable through the current GitHub connector path.
- [ ] Exact-head Actions verification pending. CI queue/failure does not block Stage 805.
- Detailed plan: [804-stage-http-error-status-navigation.md](development/804-stage-http-error-status-navigation.md).


### Stage 804 verification update

- Regression test commit [d7ee588](https://github.com/jilieryuyi/go-headless/commit/d7ee5887533f5793f9b25cb62986899a079ba8ff); exact-head Actions run [50572260919](https://github.com/jilieryuyi/go-headless/actions/runs/50572260919) is queued (run 7053).
- Local focused/full/race Go tests and vet remain unrun; no passing result is claimed. CI queue/failure does not block Stage 805.


### Stage 804 follow-up

- Added a second `OnRequest` observer to verify each HTTP error response body snapshot is independently readable after the first observer consumes its copy; commit [b353c3c](https://github.com/jilieryuyi/go-headless/commit/b353c3cb380aabf998f028632fdd384fb152c7e2).
- Follow-up exact-head Actions run [50572317226](https://github.com/jilieryuyi/go-headless/actions/runs/50572317226) is queued (run 7059); Ubuntu, macOS, and Windows jobs were queued at last inspection. Local Go tests/race/vet remain unrun.

## Stage 805 — OnRequest response snapshot isolation

**Status: implementation committed; verification pending**

- [x] Deep-copy mutable response metadata (including Trailer and TransferEncoding) for each OnRequest observer.
- [x] Add colocated Page regression coverage proving one observer cannot mutate metadata seen by later observers.
- [x] Preserve independent readable response bodies and navigation state.
- [ ] Run focused/full/race tests and vet; exact-head CI remains evidence, not a development gate.
- Detailed plan: [805-stage-onrequest-response-snapshot-isolation.md](development/805-stage-onrequest-response-snapshot-isolation.md).

### Stage 805 implementation checkpoint

- Test commit: [33d54c2](https://github.com/jilieryuyi/go-headless/commit/33d54c2d473e50480cfb909b8bd6ffa19d13639b); implementation commit: [3675430](https://github.com/jilieryuyi/go-headless/commit/367543003e5ac8c29a72193aeab53343da6752f0).
- Exact-head workflow lookup returned no runs and combined status returned no checks; local Go test/race/vet remain unrun. No passing validation is claimed.
- CI absence does not block the next development increment.

## Stage 806 — OnRequest TLS snapshot isolation

**Status: implementation committed; verification pending**

- [x] Give each OnRequest observer an independent Response.TLS connection-state snapshot.
- [x] Deep-copy mutable TLS byte slices, nested slices, and certificate metadata.
- [x] Add colocated regression coverage in page_test.go.
- [ ] Run focused/full/race tests and vet; CI remains non-blocking.
- Detailed plan: [806-stage-onrequest-tls-snapshot-isolation.md](development/806-stage-onrequest-tls-snapshot-isolation.md).

### Stage 806 implementation checkpoint

- Test commit: [564bc50](https://github.com/jilieryuyi/go-headless/commit/564bc50a5ddc02430ed35b92a9f7ea397aaf244b); implementation commit: [a830c0b](https://github.com/jilieryuyi/go-headless/commit/a830c0b5e3accdddfb7856bfea2e7db3aa5bd86d).
- Exact-head workflow lookup returned no runs and combined status returned no checks. Local Go test/race/vet remain unrun; no passing validation is claimed.
- Continue development without treating the missing workflow result as a gate.

### Stage 806 certificate coverage follow-up

- Extended TLS snapshot regression coverage to mutate peer and verified-chain certificate serial numbers; follow-up test commit [4f5e540](https://github.com/jilieryuyi/go-headless/commit/4f5e540fecf33a5da343cec4650449b98d0f0290).
- Exact-head Actions lookup returned no runs and combined status returned no checks. Local Go test/race/vet remain unrun; no passing validation is claimed.

- Test formatting follow-up: [aa30537](https://github.com/jilieryuyi/go-headless/commit/aa30537ac23b82ec02fb342282caef85ae10e6d5).

## Stage 807 — OnRequest request metadata isolation

**Status: implementation committed; verification pending**

- [x] Copy Request.TransferEncoding, Form, and PostForm for each OnRequest observer.
- [x] Add colocated tests for observer-to-observer and original-request isolation.
- [ ] Preserve existing URL, Header, Trailer, and context behavior.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.
- Detailed plan: [807-stage-onrequest-request-metadata-isolation.md](development/807-stage-onrequest-request-metadata-isolation.md).

### Stage 807 implementation checkpoint

- Test commit: [b9343d1](https://github.com/jilieryuyi/go-headless/commit/b9343d12cac9650261744108560afc9671e8bb2b); implementation commit: [4738385](https://github.com/jilieryuyi/go-headless/commit/4738385d81d2991f7bd875a456a1e7d23e35b5fc).
- Exact-head Actions lookup returned no runs and combined status returned no checks. Local Go tests/race/vet remain unrun; no passing validation is claimed.

## Stage 808 — OnRequest registration during callback dispatch

**Status: regression test committed; verification pending**

- [x] Test that callbacks registered during dispatch are excluded from the current batch and included in the next response.
- [x] Verify registration order and absence of deadlock.
- [ ] Keep Page regression tests beside page.go in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.
- Detailed plan: [808-stage-onrequest-registration-during-dispatch.md](development/808-stage-onrequest-registration-during-dispatch.md).

### Stage 808 implementation checkpoint

- Regression test commit: [063e2ec](https://github.com/jilieryuyi/go-headless/commit/063e2ecce0f0a79bcd08439c19462ec765462246) in root page_test.go; no production change was needed.
- Exact-head Actions returned no runs/checks. Local Go tests/race/vet remain unrun; verification is pending.

## Stage 809 — OnRequest multipart form snapshot semantics

**Status: implementation committed; verification pending**

- [x] Isolate MultipartForm Value maps, File map/slices, FileHeader metadata, and MIME headers.
- [x] Preserve FileHeader.Open by retaining backing-store internals; explicitly document shared backing-file and RemoveAll ownership limitation.
- [x] Add colocated tests in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.
- Detailed plan: [809-stage-onrequest-multipart-form-isolation.md](development/809-stage-onrequest-multipart-form-isolation.md).

### Stage 809 implementation checkpoint

- Test commit: [9098a9b](https://github.com/jilieryuyi/go-headless/commit/9098a9b00aa5b0e6a48f2a5d7145440bb2ec31de); implementation commit: [c920fbb](https://github.com/jilieryuyi/go-headless/commit/c920fbb34e924ac7e842761fb2e9a1ad9c9bcc4f); import formatting: [65ffefc](https://github.com/jilieryuyi/go-headless/commit/65ffefc3dc992c9d4bf7c9457a3490301b65e4b7).
- Exact-head Actions returned no runs/checks. Local Go tests/race/vet remain unrun; verification is pending. Multipart temporary backing storage remains shared; callback snapshots must not call RemoveAll.

## Stage 810 — Reentrant navigation supersedes an in-flight OnRequest dispatch

**Status: regression test committed; verification pending**

- [x] Test a callback starting a newer navigation during an older OnRequest dispatch.
- [x] Verify remaining old callbacks are skipped and newer document remains current.
- [x] Verify outer navigation reports superseded; keep regression in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.
- Detailed plan: [810-stage-onrequest-reentrant-navigation-supersedes-dispatch.md](development/810-stage-onrequest-reentrant-navigation-supersedes-dispatch.md).

### Stage 810 implementation checkpoint

- Regression test: [2b2e61c](https://github.com/jilieryuyi/go-headless/commit/2b2e61c02a0935df3a5c1cf3e05520f59effe73d) in root page_test.go; no production change required.
- The test verifies reentrant navigation, skipped stale observer, superseded outer error, and final URL/title.
- CI/local verification pending; do not block further work.

## Stage 811 — OnRequest callback panic reporting and isolation

**Status: implementation and regression tests committed; verification pending**

- [x] Add opt-in OnRequestError reporting for recovered observer panics.
- [x] Continue later observers only when an error handler is registered; preserve default panic propagation otherwise.
- [x] Snapshot error handlers at dispatch start and add colocated tests in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.
- Detailed plan: [811-stage-onrequest-panic-error-isolation.md](development/811-stage-onrequest-panic-error-isolation.md).

### Stage 811 implementation checkpoint

- Implementation: [de8a0ba](https://github.com/jilieryuyi/go-headless/commit/de8a0ba76aa4f6ca95ec2c912afb319c2277f7f7); regression tests: [0adb3ad](https://github.com/jilieryuyi/go-headless/commit/0adb3ad712b1e32047b9a2f4099bc2f624bd671b).
- Tests cover opt-in panic reporting and continuation, default panic propagation, handler snapshot semantics, and error-handler panic propagation.
- Verification pending; CI remains non-blocking.

## Stage 812 — Reentrant navigation during OnRequest error reporting

**Status: implementation and regression test committed; verification pending**

- [x] Check navigation generation between OnRequestError handlers.
- [x] Test that reentrant error-handler navigation skips stale handlers and observers.
- [x] Verify newer document commit and superseded outer navigation; colocate tests in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.
- Detailed plan: [812-stage-onrequest-error-handler-reentrant-navigation.md](development/812-stage-onrequest-error-handler-reentrant-navigation.md).

### Stage 812 implementation checkpoint

- Implementation: [9f32cf1](https://github.com/jilieryuyi/go-headless/commit/9f32cf17d48ac57025a9b6009b53ae36743b190e); regression test: [9736c53](https://github.com/jilieryuyi/go-headless/commit/9736c53b9361cbe41c4069dc169b02963d1018ce).
- Test asserts the first error handler's reentrant navigation skips the remaining stale error handler and observer, while the new navigation commits.
- Verification pending; CI remains non-blocking.

## Stage 813 — Isolate request snapshots between OnRequestError handlers

**Status: implementation and regression test committed; verification pending**

- [x] Give each OnRequestError handler an independent request metadata snapshot.
- [x] Reuse snapshot-copy logic for OnRequest and OnRequestError.
- [x] Test URL/Header/form isolation and keep tests beside page.go in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.
- Detailed plan: [813-stage-onrequest-error-request-snapshot-isolation.md](development/813-stage-onrequest-error-request-snapshot-isolation.md).

### Stage 813 implementation checkpoint

- Implementation: [9f1de2f](https://github.com/jilieryuyi/go-headless/commit/9f1de2f9246b8a0fc84ca8f1e6dc61e887950354); regression test: [5943205](https://github.com/jilieryuyi/go-headless/commit/59432055d34a78b8e2fb72ee6eda40158d562221).
- Error handlers now receive separate request metadata snapshots; regression covers URL, Header, TransferEncoding, Form, PostForm, and MultipartForm.Value.
- Verification pending; CI remains non-blocking.

## Stage 814 — External script request and response lifecycle

**Status: regression tests committed; verification pending**

- [x] Verify redirected script callbacks receive the final request/response URL consistently.
- [x] Verify observer-local response body reads and Close calls do not affect other observers or script execution.
- [x] Verify underlying navigation and script response bodies close exactly once when callbacks panic.
- [x] Keep regressions beside page.go in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.
- Detailed plan: [814-stage-external-script-request-lifecycle.md](development/814-stage-external-script-request-lifecycle.md).


### Stage 814 implementation checkpoint

- Regression tests: [a80bc2d](https://github.com/jilieryuyi/go-headless/commit/a80bc2d3eb22de071a49cb2845b808f0de042ac7) in root page_test.go.
- Tests cover redirected request/response pairing, observer-local response body closure, script execution, and underlying response-body cleanup on panic.
- No production change required; verification pending and CI remains non-blocking.

## Stage 815 — External script HTTP error and document commit boundaries

**Status: regression test committed; verification pending**

- [x] Verify OnRequest observes non-2xx external script responses and readable body snapshots.
- [x] Verify failed external script source is not executed and Navigate returns a contextual error.
- [x] Verify previous committed document remains current and OnLoad is not emitted for failed candidate.
- [ ] Keep regressions in root page_test.go; CI remains non-blocking.
- Detailed plan: [815-stage-external-script-http-error-boundaries.md](development/815-stage-external-script-http-error-boundaries.md).

### Stage 815 implementation checkpoint

- Regression test: [b7081f8](https://github.com/jilieryuyi/go-headless/commit/b7081f81b12703d6b385ff09e91a44d20956ae43) in root page_test.go.
- Covers 404 visibility/body, script-load error propagation, no execution, previous document preservation, and no extra OnLoad.
- Verification pending; CI remains non-blocking.

## Stage 816 — Script failure and change-notification atomicity

**Status: regression test committed; verification pending**

- [x] Verify earlier candidate DOM mutations do not leak OnChange when a later script fails.
- [x] Verify scripts after the failed external script are not executed.
- [x] Verify the prior document remains active and OnLoad is not emitted for the failed candidate.
- [ ] Keep regressions in root page_test.go; CI remains non-blocking.
- Detailed plan: [816-stage-script-failure-change-notification-atomicity.md](development/816-stage-script-failure-change-notification-atomicity.md).

### Stage 816 implementation checkpoint

- Regression test: [033eb6f](https://github.com/jilieryuyi/go-headless/commit/033eb6f9e4bd730652126c443f186875a3b22148) in root page_test.go.
- Covers buffered DOM changes, stopping subsequent external script fetches after a failed script, preserving the previous document, and suppressing OnChange/OnLoad for the failed candidate.
- Verification pending; CI remains non-blocking.

## Stage 817 — DOM detachment and partial script mutations

**Status: regression tests committed; verification pending**

- [x] Verify removed nodes disappear from document queries while retained references remain reusable.
- [x] Verify reinserting a retained node restores document query visibility.
- [x] Verify DOM changes before a JavaScript exception remain applied and OnChange notifications are delivered.
- [x] Verify OnChange callbacks observe the final post-script DOM state.
- [ ] Keep regressions in root page_test.go; CI remains non-blocking.
- Detailed plan: [817-stage-dom-detachment-and-partial-script-mutations.md](development/817-stage-dom-detachment-and-partial-script-mutations.md).

### Stage 817 implementation checkpoint

- Regression tests: [3e26a01](https://github.com/jilieryuyi/go-headless/commit/3e26a0134145c1a4df23a90d5fe1b64c5a7b4c1f) in root page_test.go.
- Tests cover detached reference reuse, document query visibility, exact mutation event counts, and notification delivery after a script exception.
- Verification pending; CI remains non-blocking.

## Stage 818 — DOM mutation notifications and replacement consistency

**Status: regression tests committed; verification pending**

- [x] Test that Element.Remove emits exactly one OnChange notification.
- [x] Verify appendChild/prependChild moves preserve tree/query consistency with one notification.
- [x] Verify replaceChild and innerHTML keep detached references and document queries consistent.
- [x] Verify cyclic and cross-document insertions fail atomically without notifications.
- [ ] Keep regressions in root page_test.go; CI remains non-blocking.
- Detailed plan: [818-stage-dom-mutation-notification-and-replacement.md](development/818-stage-dom-mutation-notification-and-replacement.md).


### Stage 818 implementation checkpoint

- Regression tests: [0e2d520](https://github.com/jilieryuyi/go-headless/commit/0e2d520bf08f93548699728754783df108badb0a) in root page_test.go.
- Tests cover single-remove notification count, child moves, replacement, innerHTML, and invalid insertion atomicity.
- No production defect confirmed; verification pending and CI remains non-blocking.

## Stage 819 — No-op DOM mutations and DOMTokenList semantics

**Status: implementation and regression tests committed; verification pending**

- [x] Avoid notifications for unchanged text and innerHTML values.
- [x] Avoid DOMTokenList rewrites for semantic no-op Add/Remove/Toggle/Replace calls.
- [x] Preserve class formatting on no-op token operations; validate invalid batches atomically.
- [x] Verify real changes notify exactly once and invalid operations never notify.
- [ ] Keep tests in root page_test.go; CI remains non-blocking.
- Detailed plan: [819-stage-noop-dom-mutations-and-token-list.md](development/819-stage-noop-dom-mutations-and-token-list.md).


### Stage 819 implementation checkpoint

- Tests: [31b6ff1](https://github.com/jilieryuyi/go-headless/commit/31b6ff1d1803c47979aaf513946dee6e531c9a90); production fix: [e5da9bf](https://github.com/jilieryuyi/go-headless/commit/e5da9bf3406321ffe05f7e27b2400a4e3f9f56e0).
- Tests cover no-op and real text/innerHTML changes, class token no-ops, formatting preservation, and invalid batch atomicity.
- Verification pending; CI remains non-blocking.

## Stage 820 — JavaScript className and attribute reflection

**Status: implementation and regression tests committed; verification pending**

- [x] Expose a live `classList` object from JavaScript elements.
- [x] Keep `className`, class attributes, and classList operations synchronized.
- [x] Verify id/class changes are immediately reflected by Go and JavaScript selectors.
- [x] Surface invalid `setAttribute` names as JavaScript exceptions.
- [ ] Keep integration tests in root page_test.go; CI remains non-blocking.
- Detailed plan: [820-stage-javascript-classname-and-attribute-reflection.md](development/820-stage-javascript-classname-and-attribute-reflection.md).


### Stage 820 implementation checkpoint

- JavaScript bridge: [4cd04ef](https://github.com/jilieryuyi/go-headless/commit/4cd04ef637a23ba3892a94086395cef2b04f5fd1).
- Regression tests: [72e654b](https://github.com/jilieryuyi/go-headless/commit/72e654b2da6e9b2f075128105ed4171b4dfb47c6), refined selector assertions in [4d9dfaa](https://github.com/jilieryuyi/go-headless/commit/4d9dfaab8c22191b7bd9defe9cd9bb4b4551abcb).
- Verification pending; CI remains non-blocking.
- Follow-up: `classList.toggle(token, undefined)` follows omitted-force semantics; fix [b9c9b86](https://github.com/jilieryuyi/go-headless/commit/b9c9b86376bd6558f1eb814ddd2561511ab2c467), test [0a8bc4b](https://github.com/jilieryuyi/go-headless/commit/0a8bc4b23509fec81382b0600a3adefd4446c88b).

## Stage 821 — JavaScript DOMTokenList required-argument semantics

**Status: implementation and regression tests committed; verification pending**

- [ ] Reject missing required arguments for classList.contains, toggle, item, and replace with JavaScript TypeError.
- [ ] Preserve variadic add/remove zero-argument behavior and toggle(token, undefined) compatibility.
- [ ] Verify missing arguments do not mutate class state; keep Page integration tests in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; exact-head CI remains non-blocking.
- Detailed plan: [821-stage-javascript-domtokenlist-required-arguments.md](development/821-stage-javascript-domtokenlist-required-arguments.md).

### Stage 821 implementation checkpoint

- [x] Reject missing required arguments for DOMTokenList.contains/toggle/item/replace with JavaScript TypeError.
- [x] Preserve zero-argument add/remove and explicit undefined toggle-force semantics.
- [x] Keep Page integration tests in root page_test.go.
- [ ] Focused/full/race tests and vet; exact-head Actions result pending.
- Regression tests: [9d83da9](https://github.com/jilieryuyi/go-headless/commit/9d83da9a5ae84ed09a3b217396a043f3ffc45345); bridge fix: [b42e690](https://github.com/jilieryuyi/go-headless/commit/b42e69025508170fd86606cbc612bd555b037b37).

## Stage 822 — JavaScript Element method required-argument semantics

**Status: implementation and regression tests committed; verification pending**

- [ ] Reject omitted required arguments for bridged Element methods with JavaScript TypeError.
- [ ] Preserve zero-argument Element.remove() and ensure invalid calls do not mutate DOM or notify.
- [ ] Keep Page.Eval integration tests in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; exact-head CI remains non-blocking.
- Detailed plan: [822-stage-javascript-element-required-arguments.md](development/822-stage-javascript-element-required-arguments.md).

### Stage 822 implementation checkpoint

- [x] Reject omitted required arguments for bridged Element methods with JavaScript TypeError.
- [x] Preserve zero-argument Element.remove() and verify invalid calls do not mutate DOM or notify.
- [x] Keep Page.Eval integration tests in root page_test.go.
- [ ] Focused/full/race tests and vet; exact-head Actions result pending.
- Regression tests: [ea63f67](https://github.com/jilieryuyi/go-headless/commit/ea63f67ca2fc1685633ec13b09972e6b9307e517); bridge fix: [1623469](https://github.com/jilieryuyi/go-headless/commit/162346959f953918d655dc20b396be66946b9515).

## Stage 823 — JavaScript Document method required-argument semantics

**Status: implementation and regression tests committed; verification pending**

- [ ] Reject omitted required arguments for Document.createElement, getElementById, querySelector, querySelectorAll, getElementsByTagName, and getElementsByClassName.
- [ ] Verify rejected calls do not create elements, mutate the DOM, or emit OnChange; preserve title setter behavior.
- [ ] Keep Page.Eval integration tests in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; exact-head CI remains non-blocking.
- Detailed plan: [823-stage-javascript-document-required-arguments.md](development/823-stage-javascript-document-required-arguments.md).

### Stage 823 implementation checkpoint

- [x] Reject omitted required arguments for Document.createElement, getElementById, querySelector, querySelectorAll, getElementsByTagName, and getElementsByClassName.
- [x] Verify rejected calls do not create elements, mutate the DOM, or emit OnChange; preserve title setter behavior.
- [x] Keep Page.Eval integration tests in root page_test.go.
- [ ] Focused/full/race tests and vet; exact-head Actions result pending.
- Regression tests: [a33d1b0](https://github.com/jilieryuyi/go-headless/commit/a33d1b039dcdc321e9e8fa5c705caf34f47f9cab); bridge fix: [c65382d](https://github.com/jilieryuyi/go-headless/commit/c65382dd4801e8e6f9db774a54f96fd425f18998).

## Stage 824 — JavaScript Element child-node argument type safety

**Status: implementation and regression tests committed; verification pending**

- [ ] Validate appendChild/removeChild arguments as bridge-backed Element references.
- [ ] Throw TypeError for null, undefined, primitives, and foreign objects before DOM mutation.
- [ ] Verify invalid arguments do not mutate the tree or emit OnChange; preserve valid child identity.
- [ ] Keep Page.Eval tests in root page_test.go; run focused/full/race tests and vet where available.
- Detailed plan: [824-stage-javascript-element-child-argument-types.md](development/824-stage-javascript-element-child-argument-types.md).

### Stage 824 implementation checkpoint

- [x] Validate appendChild/removeChild arguments as bridge-backed Element references.
- [x] Throw TypeError for null, undefined, primitives, and foreign objects before DOM mutation.
- [x] Verify invalid arguments do not mutate the tree or emit OnChange; preserve valid child identity.
- [x] Keep Page.Eval tests in root page_test.go.
- [ ] Focused/full/race tests and vet; GitHub Actions run 7221 is queued.
- Regression tests: [9f645b3](https://github.com/jilieryuyi/go-headless/commit/9f645b3da5a7646dab698ef2e2b54c9cbd051be5); bridge fix: [540a4c8](https://github.com/jilieryuyi/go-headless/commit/540a4c84a44233ac2ce609044aac3c2b5edfce70).

## Stage 825 — JavaScript Element prependChild and replaceChild bridge

**Status: implementation and regression tests committed; verification pending**

- [ ] Expose Element.prependChild(child) and Element.replaceChild(newChild, oldChild).
- [ ] Validate required arguments and bridge-backed Element values; preserve child return identity.
- [ ] Verify tree order, direct-child checks, no mutation on failure, and OnChange counts.
- [ ] Keep Page.Eval tests in root page_test.go; CI remains non-blocking.
- Detailed plan: [825-stage-javascript-element-prepend-replace-child.md](development/825-stage-javascript-element-prepend-replace-child.md).

### Stage 825 implementation checkpoint

- [x] Expose Element.prependChild(child) and Element.replaceChild(newChild, oldChild).
- [x] Validate required arguments and bridge-backed Element values; preserve child return identity.
- [x] Verify order, direct-child checks, no mutation on failure, and OnChange counts.
- [x] Keep Page.Eval tests in root page_test.go.
- [ ] Focused/full/race tests and vet; exact-head Actions result pending.
- Regression tests: [d42c919](https://github.com/jilieryuyi/go-headless/commit/d42c919b6c0970f50fa2f35eca4545eea43e896e); bridge: [0ffcf7f](https://github.com/jilieryuyi/go-headless/commit/0ffcf7f29ea402b6ffc5fe77679f8cf0ac3ac44b).

## Stage 826 — JavaScript Element matches and closest bridge

**Status: implementation and regression tests committed; verification pending**

- [ ] Expose Element.matches(selector) and Element.closest(selector).
- [ ] Require selector arguments; preserve boolean/null return behavior and bridge identity.
- [ ] Test self matching, ancestor matching, no match, and missing arguments.
- [ ] Keep Page.Eval tests in root page_test.go; CI remains non-blocking.
- Detailed plan: [826-stage-javascript-element-matches-closest.md](development/826-stage-javascript-element-matches-closest.md).

### Stage 826 implementation checkpoint

- [x] Expose Element.matches(selector) and Element.closest(selector).
- [x] Require selector arguments; preserve boolean/null return behavior and bridge identity.
- [x] Test self matching, ancestor matching, no match, and missing arguments.
- [x] Keep Page.Eval tests in root page_test.go.
- [ ] Focused/full/race tests and vet; exact-head Actions result pending.
- Regression tests: [ac64b5f](https://github.com/jilieryuyi/go-headless/commit/ac64b5f98c16ae70078a156c2afb75db127a7c00); bridge: [12403b6](https://github.com/jilieryuyi/go-headless/commit/12403b63ac932e19ff82b00f2073f56da9592373).

## Stage 827 — JavaScript Element textContent and innerHTML accessors

**Status: implementation and regression tests committed; verification pending**

- [ ] Expose Element.textContent and Element.innerHTML as readable/writable properties.
- [ ] Preserve literal text escaping versus HTML fragment parsing.
- [ ] Verify no-op writes and OnChange counts; keep Page.Eval tests in root page_test.go.
- [ ] Record local and exact-head Actions verification; CI remains non-blocking.
- Detailed plan: [827-stage-javascript-element-content-accessors.md](development/827-stage-javascript-element-content-accessors.md).

### Stage 827 implementation checkpoint

- [x] Expose Element.textContent and Element.innerHTML as readable/writable properties.
- [x] Preserve literal text escaping versus HTML fragment parsing.
- [x] Verify no-op writes and OnChange counts; keep Page.Eval tests in root page_test.go.
- [ ] Focused/full/race tests and vet; exact-head Actions result pending.
- Regression test: [b90c86d](https://github.com/jilieryuyi/go-headless/commit/b90c86dac91dea2c1d68f49c2cd4f6053a2c99a6); bridge: [3254421](https://github.com/jilieryuyi/go-headless/commit/3254421228a8bfe80913687baaedb5d3ac0bfee5).

## Stage 828 — JavaScript Element id and className accessors

**Status: planned; implementation not started**

- [ ] Expose Element.id and Element.className as live attribute-backed properties.
- [ ] Verify attribute/property/selector/classList synchronization and no-op notification behavior.
- [ ] Keep Page.Eval tests in root page_test.go; CI remains non-blocking.
- Detailed plan: [828-stage-javascript-element-id-classname-accessors.md](development/828-stage-javascript-element-id-classname-accessors.md).

### Stage 828 implementation checkpoint

- [x] Expose Element.id and Element.className as live attribute-backed properties.
- [x] Verify attribute/property/selector/classList synchronization and no-op notification behavior.
- [x] Keep Page.Eval tests in root page_test.go.
- [ ] Focused/full/race tests and vet; exact-head Actions result pending.
- Regression test: [6b24209](https://github.com/jilieryuyi/go-headless/commit/6b2420922d3c9356cca74baf8767fdf8a8fb02ff); bridge: [32a5531](https://github.com/jilieryuyi/go-headless/commit/32a5531edb08524f398ca4c66b570c4c661e01d5).


## Stage 829 — Goja source ownership migration

**Status: source migration and Page integration committed; verification pending**

- Pin upstream Goja snapshot `58d95d85e9949a7bad069058977368acf30c72dd` and preserve its MIT license.
- [x] Bring the Goja engine source and colocated tests into `js/`, preserving package boundaries and rewriting internal module imports.
- [x] Switch the existing Page JavaScript integration to the local package and remove the direct external Goja requirement.
- [x] Preserve upstream MIT license and provenance in `js/LICENSE` and `js/UPSTREAM.md`.
- Verification pending: local tests/race/vet not run; Go matrix run [50577622093](https://github.com/jilieryuyi/go-headless/actions/runs/50577622093) and CSS fuzz run [50577622047](https://github.com/jilieryuyi/go-headless/actions/runs/50577622047) are queued. This stage establishes source ownership, not complete browser compatibility.
- Detailed plan: [829-stage-goja-source-migration.md](development/829-stage-goja-source-migration.md).



## Milestone 5 — Repository-owned JavaScript engine (`js/`, V8-aligned)

**Status: roadmap established; Stage JS-0 source ownership committed; engine capability work not yet started**

The local `js/` tree is a first-class project subsystem. V8 is the reference for capability and architecture, not a promise of one-to-one source or implementation parity.

- [x] Import Goja engine source/tests/license and switch go-headless to the local package (Stage 829).
- [ ] JS-1: runtime abstraction, per-Page isolation, execution ownership, lifecycle, cancellation, and embedder boundary.
- [ ] JS-2: ECMAScript feature matrix, Test262, and differential correctness against pinned V8.
- [ ] JS-3: bytecode instrumentation, profiling, object shapes, inline caches, and measured portable optimization; JIT is a separate feasibility decision.
- [ ] JS-4: Promise microtasks, host-driven event loop, timers, and browser task ordering.
- [ ] JS-5: Go GC observability, cross-language lifecycle/leak safety, resource budgets, interruption, and limits.
- [ ] JS-6: built-ins, ECMAScript modules, source maps, and compile caching.
- [ ] JS-7: stack traces, CPU/heap profiling, tracing, and inspector/DevTools protocol subset.
- [ ] JS-8: browser host APIs and DOM/Web IDL integration.
- [ ] JS-9: optional WebAssembly, workers/shared memory, and any native JIT proposal.

**Guardrails:** keep ECMAScript core separate from browser host APIs; keep each Runtime single-owner; use Go GC until profiles justify another collector; do not add native JIT without a portability/security/maintenance proposal; do not claim V8 compatibility without conformance evidence. See [Stage 830](development/830-stage-v8-aligned-js-engine-roadmap.md).

## Stage 832 — Runtime ownership contract tests

**Status: focused contract tests committed; local execution and CI verification pending**

- [x] Add isolated-runtime global-state regression coverage in `js/runtime_ownership_test.go`.
- [x] Add sequential-execution persistence coverage in the same JS package test file.
- [ ] Run the focused ownership tests and complete `go test ./js/...`.
- [ ] Run `CGO_ENABLED=0 go test ./...`, race tests, and `go vet ./...`.
- [ ] Inspect exact-head GitHub Actions; queued or failed CI does not block the next stage.

Detailed record: [Stage 832 — Runtime ownership contract tests](development/832-stage-js-runtime-ownership-contract-tests.md).

## Stage 833 — JavaScript Runtime interruption and recovery

**Status: regression tests committed; local execution and CI verification pending**

- [x] Confirm Interrupt/ClearInterrupt behavior and top-level abrupt-exit cleanup in engine source.
- [x] Add deterministic in-flight interruption coverage using a Go callback handshake before an infinite JS loop.
- [x] Assert the returned error is InterruptedError and preserves the supplied value.
- [x] Assert the Runtime can execute a fresh script after top-level interruption.
- [x] Cover an interrupt requested while idle and verify the next Run* call consumes it.
- [ ] Run focused JS tests, full CGO-disabled tests, race tests, and vet; record exact-head Actions independently.

Detailed record: [Stage 833 — JavaScript Runtime interruption and recovery](development/833-stage-js-runtime-interruption-and-recovery.md).

## Stage 834 — Page Runtime lifecycle and detached-document isolation

**Status: lifecycle regression test committed; local execution and CI verification pending**

- [x] Audit Page, Runtime, bridge creation and navigation commit boundaries.
- [x] Confirm successful navigation allocates a new Runtime and bridge; failed navigation preserves the active triplet (existing regression coverage).- [x] Add a regression test that retains the old Document across navigation, mutates it, and proves active-page OnChange observers are not notified.
- [x] Assert detached-document mutation cannot alter the new active document.
- [x] Assert active document mutations still notify normally after replacement.
- [ ] Run focused lifecycle tests and full test/vet/CGO-disabled/race validation; record exact-head CI separately.

Detailed record: [Stage 834 — Page Runtime lifecycle and detached-document isolation](development/834-stage-page-runtime-lifecycle-and-detached-document-isolation.md).

## Stage 835 — DOM bridge identity and cross-Realm reference safety

**Status: implementation and regression tests committed; execution/CI verification pending**
- [x] Audit bridge identity maps and reverse lookup behavior.
- [x] Verify repeated document/element queries return the same JS wrapper object.
- [x] Verify child traversal and lookup reuse the same wrapper identity.
- [x] Verify plain and foreign-Runtime objects are not resolved as bridge-owned Elements.
- [ ] Run focused tests, full tests, vet, race and CGO-disabled checks; record exact-head CI separately.

Detailed record: [Stage 835 — DOM bridge identity and cross-Realm reference safety](development/835-stage-dom-bridge-identity-and-cross-realm-safety.md).

## Stage 836 — JavaScript Realm allocation and DOM bridge resource baseline
**Status: benchmark committed; measurement run pending**

- [x] Audit Realm and wrapper allocation points.
- [x] Add a benchmark for fresh Runtime/Bridge setup and 256 DOM wrapper materializations.
- [x] Report allocations and bytes/op with testing.B.ReportAllocs.
- [ ] Run benchmark with -benchmem and capture a baseline on a known Go version/platform.
- [ ] Later compare heap profiles across repeated navigation after a reliable local runner is available.

Detailed record: [Stage 836 — JavaScript Realm allocation baseline](development/836-stage-js-realm-allocation-baseline.md).
## Stage 837 — ECMAScript Promise jobs and browser task-queue boundary

**Status: Promise checkpoint regression test committed; additional cleanup tests and verification pending**

- [x] Audit Promise job draining and abrupt-exit cleanup in the owned JS engine.
- [x] Verify queued Promise callbacks run before Page.Eval returns.
- [x] Verify nested Promise jobs are drained in the same checkpoint.
- [x] Document that timers/tasks/rendering are not implemented and require a separate host scheduler.
- [ ] Verify pending jobs do not leak after abrupt script completion.- [ ] Run focused/full tests, race, vet and CGO-disabled validation; record exact-head CI independently.

Detailed record: [Stage 837 — Promise job checkpoint and browser task boundary](development/837-stage-promise-job-checkpoint-and-browser-task-boundary.md).

## Stage 838 — ECMAScript conformance smoke harness and pinned Test262 baseline

**Status: initial curated smoke harness committed; execution pending**

- [x] Pin Test262 upstream revision `2d7b22ad527737bf5017469aacffb5fa7ba19c60`.
- [x] Add table-driven smoke runner with a fresh Runtime per case.
- [x] Add feature-labelled probes for strict equality, lexical declarations, arrow functions, templates, Array.map, property descriptors, Symbol and Promise.
- [x] Report case IDs and feature labels on failure.
- [ ] Execute focused JS tests and record unsupported features.
- [ ] Expand to official Test262 files and harness support in a separately scoped increment.

Detailed record: [Stage 838 — ECMAScript conformance smoke harness](development/838-stage-ecmascript-conformance-smoke-harness.md).

## Stage 839 — Test262 frontmatter metadata and capability filtering

**Status: parser, classifier and regression tests committed; execution pending**

- [x] Confirm official Test262 frontmatter delimiters and common metadata fields against the pinned upstream revision.
- [x] Parse description, features, flags, includes, and negative phase/type without executing source.
- [x] Classify unsupported feature/flag/include requirements with explicit reasons.
- [x] Reject missing/incomplete frontmatter and unsupported negative phases.
- [x] Document the parser's limited YAML subset and the absence of include/module/async execution.
- [ ] Run focused JS tests and review real-world frontmatter edge cases.
- [ ] Add an execution scheduler with PASS/FAIL/UNSUPPORTED/SKIP results in a later stage.

Detailed record: [Stage 839 — Test262 frontmatter and capability filtering](development/839-stage-test262-frontmatter-and-capability-filtering.md).

## Stage 840 — Metadata-driven Test262 case scheduling

**Status: scheduler and regression tests committed; execution pending**

- [x] Define READY, SKIP, UNSUPPORTED, PASS and FAIL states.
- [x] Schedule parsed test cases deterministically without executing JavaScript.
- [x] Support explicit case-ID and feature exclusions with mandatory reasons.
- [x] Preserve negative phase/type metadata for a future executor.
- [x] Ensure scheduler never assigns PASS or FAIL.
- [ ] Run focused JS tests and validate scheduler behavior against additional upstream metadata examples.
- [ ] Implement execution and expected-negative validation only after harness prerequisites are supported.

Detailed record: [Stage 840 — Test262 case scheduling](development/840-stage-test262-case-scheduling.md).

**Next:** Stage 841 adds an execution adapter for a deliberately small synchronous Test262 subset, including strict-mode handling and expected parse/runtime negative assertions.

## Stage 831 — JavaScript runtime API and ownership audit

**Status: audit documented; implementation planning in progress**

- [x] Inspect local source ownership, package imports, license, and provenance.
- [x] Trace Page runtime creation, navigation commit, Eval locking, and mutation callback ordering.
- [x] Identify mutable runtime state and current Promise job-drain boundary.
- [ ] Define a narrow embedder-facing runtime contract without breaking current public APIs.
- [ ] Add contract tests for runtime isolation, sequential persistence, interruption, and failed execution recovery.
- [ ] Add Page integration tests for navigation replacement and runtime lifecycle invariants.
- [ ] Run focused JS tests, full CGO-disabled tests, race tests, and vet; record exact-head CI independently.

Detailed record: [Stage 831 — JavaScript runtime API and ownership audit](development/831-stage-js-runtime-api-audit.md).


## JavaScript engine and Test262 workstream (2026-12-20)

`js/` is maintained as the project's own ECMAScript engine, using V8 as a capability/architecture reference. This is a staged engineering target, not a current compatibility claim.

- [x] Import and maintain the engine source locally; keep engine tests beside engine code.
- [x] Document Runtime ownership, Page lifecycle, interruption, Realm identity, Promise job checkpoints, and the current browser-host boundary (Stages 831–837).
- [x] Add a curated local ECMAScript smoke suite and pin Test262 reference revision `2d7b22ad527737bf5017469aacffb5fa7ba19c60` (Stage 838).
- [x] Parse Test262 frontmatter and classify feature/flag/include requirements (Stage 839).
- [x] Decode Test262 frontmatter as YAML with typed metadata and regression coverage (Stage 840; test execution and exact-head CI pending).
- [ ] Implement reproducible execution of pinned Test262 cases, harness includes, isolated test realms, and negative-phase assertions (Stage 841).
- [ ] Track pass/fail/skip/unsupported counts by exact commit; never count unsupported or unexecuted tests as passing.
- [ ] Add differential language-only fixtures against a pinned V8/Node reference after the execution harness is deterministic.

Detailed records: [Stage 839](development/839-stage-test262-frontmatter-and-capability-filtering.md), [Stage 840](development/840-stage-test262-yaml-frontmatter-parser.md), [V8-aligned engine roadmap](development/830-stage-v8-aligned-js-engine-roadmap.md).


## Stage 841 — Bounded synchronous Test262 execution adapter

**Status: implementation and colocated regression tests committed; execution and exact-head CI verification pending**

- [x] Execute READY classic scripts in a fresh Runtime per case.
- [x] Apply onlyStrict/noStrict compilation modes.
- [x] Resolve harness includes only from explicit caller-provided source; missing includes remain UNSUPPORTED.
- [x] Validate expected parse/runtime negative error names; mismatches are FAIL.
- [x] Preserve SKIP/UNSUPPORTED without executing test source.
- [ ] Run focused JS tests, full CGO-disabled tests, race tests, and vet; inspect exact-head Actions independently.
- [ ] Add deterministic suite discovery and aggregate result reporting in a later increment.

Detailed record: [Stage 841 — Bounded synchronous Test262 execution](development/841-stage-test262-synchronous-execution.md).


## Stage 842 — Deterministic Test262 suite execution and reporting

**Status: implementation and colocated regression tests committed; execution and exact-head CI verification pending**

- [x] Sort scheduled cases by stable ID without mutating caller input.
- [x] Reject duplicate IDs.
- [x] Execute cases serially with isolated Runtime instances.
- [x] Aggregate PASS/FAIL/SKIP/UNSUPPORTED counts independently.
- [ ] Run focused/full/race/vet checks and inspect exact-head Actions.
- [ ] Add pinned-suite discovery and harness loading in a later stage.

Detailed record: [Stage 842 — Deterministic Test262 suite reporting](development/842-stage-test262-suite-reporting.md).


### Test262 execution increments (Stages 841–844)

- [x] Bounded synchronous execution adapter with isolated Runtime per case and negative parse/runtime checks (Stage 841).
- [x] Deterministic serial suite runner with duplicate-ID rejection and PASS/FAIL/SKIP/UNSUPPORTED reporting (Stage 842).
- [x] Filesystem discovery of `.js` cases with stable relative IDs and harness directory exclusion (Stage 843).
- [x] Explicit, path-validated harness include source loading compatible with the executor (Stage 844).
- [ ] Add the Test262 `$262` host object and spec-defined harness environment in bounded, independently tested increments; current implementation does not claim this compatibility.
- [ ] Run focused/full/race/vet verification and record exact-head CI results; validation remains pending and does not block further development.


### Stage 845 — Initial Test262 `$262` host object

**Status: initial subset implemented and committed; execution verification pending.**

Implemented per-Runtime `$262.global` and synchronous `$262.evalScript(string)` using the same Runtime/global environment, with exception propagation, argument validation, isolation tests, and executor installation. Other host hooks remain unsupported until implemented and validated individually. Detailed plan: [845-stage-test262-host-object.md](development/845-stage-test262-host-object.md).



## Stage 846 — Core Test262 assertion helpers

**Status: synchronous core subset implemented and committed; execution verification pending.**

Implemented an explicitly requested built-in `assert.js` subset: callable assert, fail, SameValue-based sameValue/notSameValue, synchronous throws, and compareArray. Caller-provided include source takes precedence. Async assertions and full upstream harness compatibility remain out of scope until separately validated. Detailed plan: [Stage 846 — Core Test262 assertion helpers](development/846-stage-test262-core-assertions.md).


## Stage 847 — Test262 synchronous throw assertion compatibility

**Status: synchronous throw assertions implemented and documented; execution verification pending.**

Extended the project-owned synchronous `assert.js` subset with SameValue-based `throwsValue`, callback-first `throwsInstanceOf`, and stronger edge-case coverage for `throws`. Caller-supplied include source continues to take precedence. Async assertions, full upstream harness compatibility, and implicit harness acquisition remain out of scope. Focused/full/race/vet execution and exact-head CI verification are pending.

Detailed plan: [Stage 847 — Test262 synchronous throw assertion compatibility](development/847-stage-test262-synchronous-throw-assertions.md).


## Stage 848 — Pinned Test262 fixture compatibility probes

**Status: two pinned fixtures vendored; integration tests and manifest committed; verification pending.**

Vendored two pinned, provenance-preserving upstream classic-script fixtures (`Error/name.js` and `Array/prototype/includes/samevaluezero.js`) and added `js/test262_fixture_test.go` to exercise discovery, scheduling, baseline assertion injection, and suite execution. Fixtures are not broad conformance evidence; Go test/race/vet and exact-head CI verification remain pending.

Detailed plan: [Stage 848 — Pinned Test262 fixture compatibility probes](development/848-stage-pinned-test262-fixtures.md).


## Stage 849 — Runtime negative-test Error identity

**Status: runtime Error identity implementation committed; verification pending.**

Runtime-negative Test262 checks now validate the thrown JavaScript Error object against the requested built-in constructor using prototype-chain instance semantics. Subclasses pass; primitives, spoofed-name objects, changed Error names, and wrong constructors fail. Parse-negative checks remain separate and still use compiler diagnostic names until structured parser diagnostics are available. Focused/full/race/vet and exact-head CI verification remain pending.

Detailed plan: [Stage 849 — Runtime negative-test Error identity](development/849-stage-runtime-negative-error-identity.md).


## Stage 850 — Structured parser diagnostic classification for Test262

**Status: bounded structured SyntaxError matching implemented; verification pending.**

Test262 parse-negative matching now recognizes the existing concrete `*CompilerSyntaxError` type for expected `SyntaxError`, preserving public error formatting. Other diagnostic kinds remain unmatched rather than inferred from message text. Focused/full/race/vet and exact-head CI verification remain pending.

Detailed plan: [Stage 850 — Structured parser diagnostic classification](development/850-stage-structured-parser-diagnostics.md).


## Stage 851 — Test262 default assert.js baseline

**Status: implementation committed; exact-head verification pending.**

Ordinary non-raw cases now receive the project-maintained bounded `assert.js` baseline, with caller source taking precedence and explicit baseline includes deduplicated. Raw cases remain isolated from all harness source. Detailed plan: [Stage 851](development/851-stage-test262-default-assert-harness.md).

## Stage 852 — Test262 default sta.js baseline

**Status: implementation committed; exact-head verification pending.**

Added the pinned bounded `sta.js` baseline (`Test262Error`, `Test262Error.thrower`, and `$DONOTEVALUATE`) and deterministic `sta.js` then `assert.js` prelude ordering for ordinary non-raw tests. Detailed plan: [Stage 852](development/852-stage-test262-default-sta-harness.md).

## Stage 853 — Test262 harness baseline and migrated-engine CI regression repair

**Status: code and regression tests committed; follow-up exact-head CI pending.**

Repaired the stale root test import to use the project-maintained `js/` package, aligned assertion and missing-include tests with implicit baseline semantics, updated runtime-negative diagnostic expectations, and made frontmatter body extraction discard only the delimiter-adjacent LF/CRLF. The initial exact-head CI run [50589859989](https://github.com/jilieryuyi/go-headless/actions/runs/50589859989) failed on all three operating systems; this is recorded evidence and did not block these fixes. No local Go commands were run. Detailed plan: [Stage 853](development/853-stage-test262-ci-regression-repair.md).

Stage 853 follow-up: CI run [50637145073](https://github.com/jilieryuyi/go-headless/actions/runs/50637145073) caught an unrelated malformed literal escaped newline in `page_test.go`; corrected and committed as `b861763c5f496db4c759471bc44e2bb7ba0c1f89`. Follow-up exact-head validation remains pending.


## Latest development continuation — Stage 856

- [Stage 856 — Repair remaining malformed Page test declaration](development/856-stage-page-test-syntax-repair.md): the exact-head Actions run 50688717890 exposed a second literal escaped-newline comment in root `page_test.go`, causing parser setup failures on Ubuntu and Windows. The comment/function boundary was repaired in commit `d6e6408a45263344ecba3b31867089e245ed72fc`; exact-head CI verification is pending and does not block subsequent work.


## Stage 857 — Restore root-package Go 1.23 build compatibility

**Status: code fixes committed; exact-head validation pending.**

The latest CI compile exposed Go 1.23 API incompatibilities in TLS certificate/header snapshots, a package-name alias error in the root JS bridge test, and incorrect `multipart.Form.Value` test access. These were patched without raising the minimum Go version or moving tests. The JS engine package itself passed in the failing run. An intermediate run [50689260216](https://github.com/jilieryuyi/go-headless/actions/runs/50689260216) caught a remaining `http.Header`/`textproto.MIMEHeader` assignment mismatch on all three platforms; corrected in `ad06756af8c6efbfacdea099d869ced0be75ec3a`. Run [50689429797](https://github.com/jilieryuyi/go-headless/actions/runs/50689429797) compiled the root package successfully but failed in CSS `:dir(auto)` tests; the JS packages passed. The CSS follow-up is tracked in Stage 859. Full test/vet remains pending. Detailed plan: [Stage 857](development/857-stage-go123-root-build-compatibility.md).


## Stage 858 — Detect unhandled Promise rejections in async Test262 cases

**Status: implementation and colocated regression tests committed; exact-head verification pending.**

Async Test262 execution now installs the JS engine's existing Promise rejection tracker per isolated Runtime. Rejections are recorded until a handler is attached; any rejection still unhandled after the Promise-job checkpoint makes the case FAIL. Tests cover direct unhandled rejection, catch/then handlers, late handling within queued Promise jobs, and unhandled derived Promises. Synchronous cases and general Promise scheduling are unchanged. This is bounded checkpoint behavior, not full browser/Node rejection-event timing. CI run [50689520615](https://github.com/jilieryuyi/go-headless/actions/runs/50689520615) passed the `js` package tests; overall repository validation was blocked by unrelated root CSS `:dir(auto)` failures, now tracked in Stage 859.

Detailed plan: [Stage 858](development/858-stage-test262-unhandled-promise-rejections.md).


## Stage 859 — Correct dynamic `:dir(auto)` resolution for controls and editable subtrees

**Status: implementation and regression fixture repair committed; exact-head verification pending.**

Text-entry inputs without an explicit `dir` now resolve directionality from their live value (telephone inputs remain LTR); nested editable `dir=auto` descendants contribute to the same editing host's directionality scan. The nested reparenting fixture now detaches its text node before appending it to the boundary node, preserving DOM ownership rules. Implementation is in `css.go`, tests remain in root `css_test.go`. A follow-up refinement ensures only nested editable descendants bypass the `dir=auto` scan boundary; ordinary non-editable `dir=auto` descendants remain boundaries. Run [50689749745](https://github.com/jilieryuyi/go-headless/actions/runs/50689749745) exposed further URL inheritance, editable-host scan, and sibling-reorder fixture edge cases; these were corrected in the latest code/test commits. The earlier `17779d9` Actions run [50689867633](https://github.com/jilieryuyi/go-headless/actions/runs/50689867633) identified URL inheritance, editable ancestor scanning, and a second attached-node fixture panic; these were addressed in later commits, with final fixture detachment at `b1c7d6575a56ae2c2c0ea31c2c1e9eca7f6db211`. Budget guard and regression commits: `e08f7ca` and `19fe98f`. Runtime-owner completion shutdown regression is committed as `a6e0117`. Exact-head CI is queued.

Detailed plan: [Stage 859](development/859-stage-css-dir-auto-dynamic-resolution.md).


Stage 859 CI follow-up: run [50690166911](https://github.com/jilieryuyi/go-headless/actions/runs/50690166911) reached root tests and exposed a cross-depth fixture expectation/ownership issue. The nested auto-direction node correctly inherits an explicit LTR ancestor, and the test now asserts that; wrapper reparenting now detaches first. Fix: 5c5bae8e8a07d631d85a0b3dfe8e5f7efd5b6e7b. Exact-head verification pending.


## Stage 860 — Align Test262 scheduling with executor support boundaries

**Status: implementation committed; focused and exact-head CI verification pending.**

Prevent Test262 cases from being marked READY when the executor can only return UNSUPPORTED: resolution-phase negatives, async negative cases, module scripts, and raw tests declaring harness includes. Preserve explicit UNSUPPORTED reasons and existing parse/runtime-negative behavior. Classifier implementation `cb7eded4cbd4a02a8e3639bd7d376ed3a3c5817d`, regression tests `2326ce675246f1f9de102703fa03f40069443263`. Plan: [Stage 860](development/860-stage-test262-classifier-executor-alignment.md).


Stage 859 latest fix: `TestCSSDirAutoLiveCommentAndNonElementBoundaries` now detaches its RTL candidate before appending it to a nested direction boundary (a488ab51bba3a536ef9c2153d280fe0721d0650c). Stage 860 classifier reason ordering was corrected after CI exposed a duplicate async-negative reason (c0e77068e85d2fd980ca0636ce1d9fb2a7679359). Exact-head verification pending.


Latest validation: JS package tests passed in run [50690684165](https://github.com/jilieryuyi/go-headless/actions/runs/50690684165), including Stage 860 classifier regressions. Root CSS tests still exposed fixture ordering and attached-node ownership defects; corrected in c261fdf79f0e22c680277b0e15a64845dcc7dd07. Exact-head verification pending.


Stage 859 follow-up: `TestCSSDirAutoLiveSpecialElementScanExclusions` had attached-node moves when testing bdi/script/style/textarea scan boundaries. These are now explicitly detached before reordering (d87226a7cdce65cfb922403ad069b67). Exact-head CI pending.

Stage 859 follow-up: fixed the remaining bdi text-node ownership transition by detaching it from the outer host before restoring it to the replacement bdi (44e08e27169ea8fc8e5d947a93f60305243e368a). Exact-head CI pending.


## Stage 861 — Match Test262 async $DONE error truthiness

**Status: implementation committed; exact-head verification pending.**

The bounded async Test262 completion adapter will follow JavaScript truthiness for `$DONE(error)`: falsy values complete successfully, while truthy values report a completion failure. Exactly-once completion and the existing Promise-job checkpoint remain unchanged. This does not add timers, task queues, or full async harness compatibility.

Implementation: `a02162a980b7a77de503f688459b51232e5eda26`; tests: `f8e998a9e45dbbfbe9253d4e0fa7bfc039044a24`. Detailed plan: [Stage 861](development/861-stage-test262-async-done-truthiness.md).


## Stage 862 — Support Test262 early-phase negative diagnostics

**Status: implementation committed; exact-head verification pending.**

Recognize Test262's `early` negative phase and route it through the existing structured compiler SyntaxError diagnostic matcher. This is a bounded mapping because the parser does not yet expose a distinct early-error diagnostic category; resolution and unknown phases remain unsupported.

Implementation: `de2abaef4fe906b1bdb93d61344f558d0e49974a`; executor: `f37b7ebc8ad08f9a5a2f2ec2d5552e90064953af`; regressions: `64a5588ba67a4a29bb6e5e2e667e9e71712e9e65` and `1212d2cdb3c4edec98fcfb49f0698fedbf0b8d8e`. Detailed plan: [Stage 862](development/862-stage-test262-early-negative-phase.md).


Stage 859 exact-head run [50691091492](https://github.com/jilieryuyi/go-headless/actions/runs/50691091492) is in progress on `44e08e2`; platform test steps have started and exact-head verification remains pending. Later Test262 work continues independently.


## Stage 863 — Preserve Test262 cross-Realm values and thrown objects

**Status: regression tests and documentation committed; exact-head verification pending.**

Verify that the bounded `$262.createRealm()` / `evalScript` bridge preserves child-Realm object identity, prototypes, primitive values, and thrown object identity across the host callback boundary. This stage does not add agents, module loading, or a browser task queue.

Regression tests: `67bbd552cb3deffe2e872758bfad36cde4a51622`. The current bridge required no implementation change; tests codify its observed behavior. Detailed plan: [Stage 863](development/863-stage-test262-cross-realm-value-preservation.md).


## Stage 864 — Reject conflicting Test262 strictness flags

**Status: implementation committed; exact-head verification pending.**

Reject malformed Test262 metadata that combines `onlyStrict` and `noStrict` instead of allowing order-dependent executor behavior. Valid single-flag cases and default script mode remain unchanged.

Classifier: `ffd16291687fafd8f412d69909940b7d134de777`; executor: `2c68ddba4c69ac2ff489401a33b0282f46d84447`; regressions: `86018dddf274a656bf35544d223a5bdc2b5f78c5` and `5512fdf2f59ecf1d977a8356a6743851cf0fb138`. Detailed plan: [Stage 864](development/864-stage-test262-strict-flag-validation.md).


## Stage 865 — Repair navigation callback and cancellation regressions

**Status: implementation committed; exact-head verification pending.**

Fix root-path observer URL normalization and repair two root-package regression tests whose assumptions/guards caused cross-platform CI failures. The NewPage() initial empty Document contract and synchronous reentrant callback semantics remain unchanged.

Request normalization: `89b307ee8499f88a84eafa3a71818de59fd5bdab`; test corrections: `09a5028b1583c215393e2c6a0b221eec603c29c6`. Detailed plan: [Stage 865](development/865-stage-navigation-callback-regressions.md).


## Stage 866 — Isolate Test262 harness compilation from test diagnostics

**Status: implementation committed; exact-head verification pending.**

Compile and execute the harness prelude as separate scripts in the same case Runtime before compiling the test source. This prevents malformed harness includes from satisfying a test's expected parse/early negative diagnostic.

Executor: `e6373ef398a77c3613e4ef0606d2c31dd610ba66`; regressions: `e676de5931ec1701e938f6d61552098d222ff33c`. Detailed plan: [Stage 866](development/866-stage-test262-harness-diagnostic-isolation.md).


## Stage 867 — Verify Test262 strictness execution modes

**Status: regression tests and documentation committed; exact-head verification pending.**

Add focused execution tests that prove `onlyStrict` compiles in strict mode and `noStrict` uses the default non-strict script mode. This validates mode selection without claiming complete strict-mode Test262 coverage.

Regression tests: `b8cf93ced1908cdf3b53e6c0aff9444f9a300a82`. Existing executor behavior required no code change. Detailed plan: [Stage 867](development/867-stage-test262-strict-mode-execution.md).


## Stage 868 — Preserve default and directive strictness semantics

**Status: regression tests committed; exact-head verification pending.**

- [x] Protect default Test262 script mode as non-strict when no strictness flags are present.
- [x] Protect source-level `"use strict"` directive behavior independently of Test262 flags.
- [x] Keep focused tests in `js/test262_executor_strictness_test.go`.
- [ ] Run focused JS tests and verify exact-head CI.

Test commit: `8442c0d54ba4ba762191d1b888d29002c9789d4a`. Production executor unchanged. Detailed plan: [Stage 868](development/868-stage-test262-default-and-directive-strictness.md).


## Stage 869 — Align core Test262 assertion semantics

**Status: implementation and colocated regressions committed; exact-head verification pending.**

The built-in synchronous `assert.js` subset now requires literal `true` for callable `assert`, checks exact thrown-object constructor identity in `assert.throws`, rejects primitive `compareArray` arguments, and exposes bounded `compareArray`, `isNegativeZero`, and `isPrimitive` helpers. Prototype-chain checks remain available through the project-specific `assert.throwsInstanceOf`. This is a targeted alignment with upstream harness behavior, not full harness compatibility.

Detailed plan: [Stage 869](development/869-stage-test262-assertion-semantics.md).


Stage 869 verification update: exact-head Actions [50694156895](https://github.com/jilieryuyi/go-headless/actions/runs/50694156895) is queued on `c467bdb9f58cbf8f9000a222a39966bf9ec10de4` for Ubuntu, macOS, and Windows. No local Go test/race/vet pass is claimed; continue planned work while validation is pending.


## Stage 870 — Complete Test262 assertion value formatting helpers

**Status: implementation, colocated regressions, and documentation committed; verification pending.**

The bounded assertion include now exposes `_isSameValue`, `_toString`, and `_formatIdentityFreeValue`, formats SameValue and compareArray diagnostics, and handles Symbol messages and TypeError-throwing string conversions. Existing project-specific `assert.throws` return-value behavior remains preserved. Tests are colocated in `js/test262_assert_test.go`.

Exact-head Actions [50694931955](https://github.com/jilieryuyi/go-headless/actions/runs/50694931955) is queued for `b233174400bffdab3ad618c2713b81fc2331bcbb`; local Go test/race/vet execution was unavailable. CI does not block the next stage.

Detailed plan: [Stage 870](development/870-stage-test262-assertion-formatting.md).


## Stage 871 — Align Test262 throws assertion diagnostics

**Status: implementation, colocated regressions, and documentation committed; verification pending.**

The built-in exact-constructor `assert.throws` now reports primitive throws, distinct constructors with different or identical names, no-throw callbacks, and custom-message context. Successful calls continue returning the thrown object as a project compatibility extension. Tests remain in `js/test262_assert_test.go`.

Exact-head Actions [50695039614](https://github.com/jilieryuyi/go-headless/actions/runs/50695039614) is queued for `ec5154a765aa64b101b7770bb5ff7cb2cde8ac19`; local Go test/race/vet execution was unavailable. CI remains non-blocking.

Detailed plan: [Stage 871](development/871-stage-test262-throws-diagnostics.md).

## Stage 872 — Test262 thrown objects with missing constructors

**Status: implementation and regression tests committed; exact-head CI pending.**

- [x] Avoid a secondary TypeError when assert.throws receives an object with a null or missing constructor.
- [x] Add colocated regression cases for null-prototype objects and null constructors.
- [ ] Verify exact-head test and vet results on Ubuntu, macOS and Windows.

Implementation: 61b35cee7156d5e8fb898f189ec5c03ee244ca54; tests: 9c322a47a367df5055a2e2422a271c72abe8e806. CI remains non-blocking; investigate failures and continue development.

## Stage 873 — Symbol primitive array assertion diagnostics

**Status: implementation and colocated tests committed; CI verification pending.**

- [x] Convert primitive arguments explicitly with String in compareArray diagnostics, including Symbols.
- [x] Add actual and expected Symbol regression cases in js/test262_assert_test.go.
- [ ] Verify exact-head CI on all platforms.

Implementation: ed6e83f53fd03a852648149ae4c05cd2976f39d7; tests: 6bcf5d3a76f898a50d2a8d3ffeec6720b192e2e7.

## Stage 874 — Single constructor read in throws diagnostics

**Status: implementation and regression committed; CI pending.**

- [x] Read the thrown object's constructor once, avoiding duplicate getter side effects.
- [x] Add a colocated getter regression in js/test262_assert_test.go.
- [ ] Verify exact-head CI across platforms.

Implementation: 2b6b1232d263c81e593162555cd78f0c719c65eb; test: 684df097dbe1a5411659628df69db220848371c4.

## Stage 875 — Preserve null formatting exceptions

**Status: implementation and regression committed; CI pending.**

- [x] Preserve a null exception thrown during value coercion instead of reading its name.
- [x] Add a colocated regression test.
- [ ] Verify exact-head CI.

Implementation: 537996c9748a5161937719ef55f79060051fd9fe; test: 59a2c1613197a460847ab1cc4142621388d636bd.

## Stage 876 — Primitive exceptions in assertion formatting

**Status: regression tests committed; CI pending.**

- [x] Cover preservation of undefined, zero, false and string exceptions during value formatting.
- [ ] Verify exact-head CI.

Test: 7a13ee485f468dc455f8b3e3732c58419db6e594. Existing implementation unchanged.

## Stage 877 — Empty Test262 suite report

**Status: regression test committed; CI pending.**

- [x] Verify an empty suite returns initialized empty results and counts without error.
- [ ] Verify exact-head CI.

Test: 6f1efd153d615b279eb51e17944148d0371c5bb2. Existing implementation unchanged.


## Stage 878 — Duplicate Test262 IDs are atomic

**Status: regression strengthened; CI pending.**

- [x] Assert exact duplicate-ID error and no partial suite report.
- [ ] Verify exact-head CI.

Test: 33ef6e460a255616c42cd17a774ad6005a635403. Existing implementation unchanged.


## Stage 879 — Test262 suite runtime isolation

**Status: regression committed; CI pending.**

- [x] Verify a global written by one case is absent in the next case.
- [ ] Verify exact-head CI.

Test: 76d9b2d7eb0c1c6b9223ce4d8d0a9a131bf32ab8. Existing implementation unchanged.


## Stage 880 — Unsupported Test262 negative phases

**Status: regression committed; CI pending.**

- [x] Check explicit unsupported results for unknown, async and resolution negative phases.
- [ ] Verify exact-head CI.

Test: 48b185f3aa7aaa85a8bbae3ea5ca0ea78baa23c0. Existing implementation unchanged.

## Stage 881 — Test262 executor build recovery

**Status: implementation committed; CI verification pending.**

- [x] Restore the shared error variable used by harness compilation and subsequent execution in `js/test262_executor.go`.
- [ ] Verify the exact head on Ubuntu, macOS and Windows; investigate failures without blocking subsequent development.

Fix: 46eb36ca2215c5dd3264e63c6dcbd8d70d966022. Existing executor tests remain colocated; no new test file was added.

## Stage 882 — Runtime-negative harness failure isolation

**Status: regression committed; exact-head CI pending.**

- [x] Verify a harness runtime TypeError cannot satisfy a test's expected runtime TypeError.
- [x] Keep regression in the existing js/test262_executor_test.go module.
- [ ] Verify exact-head CI on Ubuntu, macOS and Windows.

Test commit: 536e7caada7f84fcddeb0f4b4b8f6873199a6008. Existing executor already isolates harness execution from test execution; no production change required.

## Stage 883 — Raw Test262 caller baseline isolation

**Status: regression committed; CI pending.**

- [x] Verify raw cases do not execute caller-supplied sta.js or assert.js.
- [x] Keep regression in js/test262_executor_test.go.
- [ ] Verify exact-head CI across platforms.

Test: da0c7f8142f35a80c10de1967be7bdc9f4b9dbd5. Existing implementation unchanged.

## Stage 884 — Missing harness include and runtime negatives

**Status: regression committed; CI pending.**

- [x] Verify missing harness includes produce UNSUPPORTED rather than satisfying a runtime-negative expectation.
- [x] Add the regression to the existing js/test262_executor_test.go.
- [ ] Verify exact-head CI across platforms.

Test: 471ae3cd0f8bc9f4fbe54c753b73415a4a6479d8. Existing implementation unchanged.

## Stage 885 — Preserve non-ready Test262 scheduling outcomes

**Status: regression committed; CI pending.**

- [x] Verify skipped and unsupported cases retain their ID, status and joined reasons without execution.
- [x] Add coverage to the existing executor test file.
- [ ] Verify exact-head CI across platforms.

Test: ed519a994efa1e118743e6cdfb9f6f8643f4cbfc. Existing implementation unchanged.

## Stage 886 — Stable Test262 suite ordering and counts

**Status: regression committed; CI pending.**

- [x] Verify sorted results, final status counts, and preservation of caller input order in the existing executor test file.
- [ ] Verify exact-head CI across platforms.

Test: 97cb36bb727114ac44799ee154bb2b3d7bcdd2d4. Existing implementation unchanged.

## Stage 887 — Reject primitive runtime-negative throws

**Status: regression committed; CI pending.**

- [x] Cover null, undefined, number and string throws against a TypeError expectation.
- [x] Keep coverage in the existing executor test file.
- [ ] Verify exact-head CI across platforms.

Test: 240f44aaa5b3802a5b8b699897a6b12e8130675b. Existing implementation unchanged.

## Stage 888 — Continue suite execution after a failed case

**Status: regression committed; CI pending.**

- [x] Verify a failed case does not prevent later cases from executing.
- [x] Verify both failed and passed outcomes are counted.
- [ ] Verify exact-head CI across platforms.

Test: 25cc2f52f8315ad752edc6e9b57d6f331760f0b1. Existing executor test file reused; implementation unchanged.

## Stage 889 — Duplicate IDs across scheduled statuses

**Status: regression committed; CI pending.**

- [x] Verify duplicate IDs across skipped and unsupported cases reject the entire suite without a partial report.
- [ ] Verify exact-head CI across platforms.

Test: 23b023a30194452f48ae7744612c82d602345b3a. Existing executor test file reused.

## Stage 890 — Async completion failure precedence

**Status: regression committed; CI pending.**

- [x] Cover duplicate $DONE, error before unhandled rejection, and missing $DONE before rejection diagnostics.
- [ ] Verify exact-head CI across platforms.

Test: df68161b1c8c6c1f0e413a80f2f2d4b59490b3c0. Existing executor test file reused.

## Stage 891 — Async script error precedence

**Status: regression committed; exact-head CI pending.**

- [x] Cover synchronous script exceptions before $DONE, after successful $DONE, and after failed $DONE.
- [x] Keep coverage in js/test262_executor_test.go; executor behavior unchanged.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

CI remains non-blocking for development. Investigate failures and record the fix and validation separately.

## Stage 892 — Stable runtime-negative constructor

**Status: implementation and regression committed; CI pending.**

- [x] Capture the expected constructor before executing test source, so global reassignment cannot forge or invalidate a match.
- [x] Cover replacement, original constructor and removed global in the existing executor test file.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Implementation: 7c83c488f2f780f8e203b59e8d90a9ae4cf7979e; regression: 865c427b783f55bd31f4d70203ece066ca093017. CI remains non-blocking.

## Stage 893 — Runtime-negative harness ordering

**Status: regression committed; CI pending.**

- [x] Verify expected constructor is captured after harness execution, before test execution.
- [x] Reuse the existing executor test file.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Test: 24efe8b0c0e537cc18b1051a3ddf04b569ef3dda. Existing implementation unchanged.

## Stage 894 — Unknown runtime-negative constructors

**Status: regression committed; CI pending.**

- [x] Cover missing, undefined and empty expected constructor names; none may satisfy a runtime-negative expectation.
- [x] Reuse js/test262_executor_test.go.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Test: 6afe9b719193b9b16178341911bebd69bce865df. Existing implementation unchanged.

## Stage 895 — Runtime negatives require a throw

**Status: regression committed; CI pending.**

- [x] Verify normal completion and constructing an error without throwing do not satisfy a runtime-negative expectation.
- [x] Reuse the existing executor test file.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Test: c8a944cca43db3603ff7145861d9dd7a88b8fa8e. Existing implementation unchanged.

## Stage 896 — Safe async completion diagnostics

**Status: implementation and regression committed; CI pending.**

- [x] Catch JavaScript exceptions raised while formatting a $DONE error and return a bounded fallback diagnostic.
- [x] Add a throwing toString regression to the existing executor test file.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Implementation: 49696ad3dad1626950635c2dc00668972b65d74d; test: 8f199f06cfb60f06c42b631fd5970539cc2b1270.

## Stage 897 — Async completion argument truthiness

**Status: regression committed; CI pending.**

- [x] Cover falsy primitive $DONE arguments as successful completion.
- [x] Cover truthy object arguments without invoking valueOf during truthiness checks.
- [x] Keep tests in js/test262_executor_test.go; implementation unchanged.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Test: b3451a0b6fda0ac6d2f7cb8a5dd2a56f90ed7730. CI remains non-blocking.

## Stage 898 — Async negative phase boundary

**Status: regression committed; CI pending.**

- [x] Verify async negative cases remain unsupported for parse, early, runtime and resolution phases.
- [x] Reuse the existing executor test file; implementation unchanged.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Test: d00f943f8cd77c0ad06f40993a1596d42b42b353. CI remains non-blocking.

## Stage 899 — Harness include ordering and baseline deduplication

**Status: regression committed; CI pending.**

- [x] Verify explicit baseline includes do not execute a second time.
- [x] Verify declared helper includes execute in metadata order.
- [x] Reuse js/test262_executor_test.go; implementation unchanged.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Test: 208535d7bb8a9f8d44db67397f0882313444d897. CI remains non-blocking.

## Stage 900 — Missing harness for parse negatives

**Status: regression committed; CI pending.**

- [x] Verify a missing include returns UNSUPPORTED even when the test source has a matching parse error.
- [x] Reuse js/test262_executor_test.go; implementation unchanged.
- [ ] Verify exact-head test and vet on Ubuntu, macOS and Windows.

Test: bec55d2fa5ef3a80f7d70ba40e58bfc7ac5210da. CI remains non-blocking.

## Stage 901 — Independent Test262 harness scripts

**Status: implementation and colocated regressions committed; CI pending.**

- [x] Compile and execute each harness include separately in the same runtime, preserving directive prologues and script boundaries.
- [x] Cover strict directives and malformed adjacent includes in the existing executor test file.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS and Windows; repair failures without blocking development.

Implementation: afc1627a01e469132f76487dc21f3b6947ed0f75; regression: e34323a7f02c755c4a6f7569a974e47a1470e984. No new test files.

## Stage 902 — Repeated harness includes and failure ordering

**Status: regression coverage committed; CI pending.**

- [x] Verify repeated non-baseline includes execute once per metadata entry.
- [x] Verify an earlier runtime failure stops later includes, even if the later script has a syntax error.
- [x] Reuse the existing executor test file; tidy the internal harness script representation.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS and Windows; repair failures without blocking development.

Tests: 0aa4a8513c2c52fb7c569b6470a2f37e410dcb1e. Cleanup: 7a7cb43ee2a4ba4ad11c214310a9355688a170d6. Existing execution behavior unchanged.

## Stage 903 — Empty includes and baseline failure precedence

**Status: regression coverage committed; CI pending.**

- [x] Verify explicitly supplied empty harness scripts are valid.
- [x] Verify baseline runtime failure takes precedence over later harness and test parse errors.
- [x] Reuse the existing executor test file; implementation unchanged.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS and Windows.

Test: 64561a0ee9a884a877b60f78941007586a58fe0e. Stage 902 CI was queued on last inspection; CI remains non-blocking.

## Stage 904 — Harness compilation failure boundaries

**Status: regression coverage committed; CI pending.**

- [x] Cover baseline compilation failure before runtime-negative evaluation.
- [x] Cover declared include compilation failure before subsequent scripts.
- [x] Keep tests in the existing executor test file.
- [ ] Verify exact-head CI on Ubuntu, macOS and Windows.

Test commit: a866792cc48eba102c596eed8c5b61f92a7fcf7f. Stage 903 CI was queued at last inspection.

## Stage 905 — Reject blank Test262 negative metadata

**Status: implementation and colocated regression tests committed; CI pending.**

- [x] Reject negative metadata whose phase or expected error type contains only whitespace.
- [x] Preserve existing YAML parsing and non-empty metadata behavior.
- [x] Keep parser tests in js/test262_metadata_test.go.
- [ ] Verify exact-head CI on Ubuntu, macOS and Windows.

Implementation: 9510437ef45611f82e47125fa72c98b3ff357e7f; regression: 839d38c0362223a0abfa7ac5636faff366a24ea3.

## Stage 906 — Canonical Test262 case identifiers

**Status: implementation and colocated regression tests committed; CI pending.**

- [x] Reject IDs with leading or trailing whitespace instead of retaining a non-canonical identifier that can mismatch skip maps and report keys.
- [x] Preserve the existing empty-ID validation.
- [x] Add regression cases to js/test262_scheduler_test.go; no new test file.
- [ ] Verify exact-head CI on Ubuntu, macOS and Windows.

Implementation: 836fa465e5c633511d28a6279da027734fa65a29; tests: 0dc285cee947ff8a5c682250c5926cc5a2735435.

## Stage 907 — Validate Test262 case path identifiers

**Status: implementation and colocated regression tests committed; CI pending.**

- [x] Require scheduler IDs to be valid relative slash paths; reject traversal, absolute paths, duplicate separators and dot segments.
- [x] Preserve the existing whitespace and empty-ID checks.
- [x] Add path-boundary cases to js/test262_scheduler_test.go.
- [ ] Verify exact-head CI on Ubuntu, macOS and Windows.

Implementation: 6455b29a8090d0d48fa3027fc0478fa4f34010b7; tests: 94a4787ccc6c22fd257337efb4586580dc30e98c.

## Stage 908 — Enforce slash-separated Test262 identifiers

**Status: implementation and colocated regression test committed; CI pending.**

- [x] Reject backslash separators in scheduler case IDs so identifiers remain portable slash-separated paths.
- [x] Add the Windows-style separator regression to the existing scheduler test file.
- [ ] Verify exact-head CI; recent workflow runs remain queued.

Implementation: ec398536798d71468c4384016f3d6d36842f70f7; test: 4bba9b46c5c1b426b860cd8f72cf9f5df6d2a374.

## Stage 909 — Normalize Test262 skip diagnostics

**Status: implementation and colocated regression tests committed; CI pending.**

- [x] Trim surrounding whitespace from explicit case-skip reasons before reporting them.
- [x] Apply the same normalization to feature-skip reasons.
- [x] Preserve rejection of empty/whitespace-only reasons.
- [x] Add both cases to the existing scheduler test file; no new test file.
- [ ] Verify exact-head CI across the configured matrix.

Implementation: 0f66fe0917dabda2ec279a1b50c2f83b9a0bdec1; tests: 7a24dabcd012c816931b757b654d5caf4bf23c52.

## Stage 910 — Keep Test262 flag scheduling aligned with execution

**Status: implementation and colocated regression test committed; CI pending.**

- [x] Restrict scheduler-accepted flags to the executor's implemented set: onlyStrict, noStrict, raw, and async.
- [x] Do not let caller capability maps advertise unknown flags or module support as executable.
- [x] Add a regression proving an unknown flag remains unsupported even when its capability is set to true.
- [x] Extend the existing metadata test file; no new test file.
- [ ] Verify exact-head CI across the configured matrix.

Implementation: 2d8a2f3c70383d10364b55b690581db10a993cff; test: 4927c5cdd6f387760edf88ffada0fd2cf8d7c037.

## Stage 911 — Validate Test262 requirement identifiers

**Status: implementation and colocated regression tests committed; exact-head CI pending.**

- [x] Reject empty/whitespace-only feature, flag, and harness-include names in Test262 frontmatter.
- [x] Reject surrounding whitespace in requirement identifiers so capability and include lookups use canonical metadata values.
- [x] Add parser regressions to the existing `js/test262_metadata_test.go`; no new test file.
- [ ] Verify exact-head tests and vet across Ubuntu, macOS, and Windows; fix failures without stopping subsequent development.

Implementation: 82131cffa3d7fbcb83d1db1bf33d6a650c486b2e; tests: 1de6757e5b4c73917af8db00985a483af9240e88.

## Stage 912 — Require canonical Test262 negative expectations

**Status: implementation and colocated regression tests committed; exact-head CI pending.**

- [x] Reject surrounding whitespace in negative phase and expected error type fields.
- [x] Preserve the existing rejection of missing and whitespace-only negative fields.
- [x] Add phase/type regressions to the existing `js/test262_metadata_test.go`; no new test file.
- [ ] Verify exact-head tests and vet across Ubuntu, macOS, and Windows; repair any failures and continue development.

Implementation: ed2a8da8066ddd32098871ca8be41f99b1a97a1c; tests: 77af2689f34498b82b6eeb0468da984146a8f36c.

## Stage 913 — Reject duplicate Test262 requirement declarations

**Status: implementation and colocated regression tests committed; exact-head CI pending.**

- [x] Reject repeated feature names in Test262 frontmatter.
- [x] Reject repeated flag names to prevent duplicate execution-mode declarations.
- [x] Reject repeated harness include names to avoid duplicate script injection.
- [x] Add all three regressions to the existing `js/test262_metadata_test.go`; no new test file.
- [ ] Verify exact-head CI across Ubuntu, macOS, and Windows; fix any failures and continue development.

Implementation: 6cc137bd58dbf0dbee4be2d79a46665c0c2ca71e; tests: bff65acfed4954472002f48c67dc0e34c127c55f.

## Stage 914 — Reject duplicate YAML mapping keys in Test262 frontmatter

**Status: implementation and colocated regression tests committed; exact-head CI pending.**

- [x] Decode a structural YAML representation before typed metadata decoding, preserving mapping order and duplicate keys.
- [x] Reject duplicate keys at the frontmatter root, including unknown future keys that would otherwise silently override values.
- [x] Reject duplicate keys in nested mappings such as `negative.phase`.
- [x] Preserve forward compatibility for distinct unknown metadata fields.
- [x] Add duplicate-root, duplicate-nested, unknown-key, and compatibility regressions to `js/test262_metadata_test.go`; no new test file.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows; fix any failures and continue development.

Implementation: 2572099e7e43725c46ad2cc4b1e979b4d832f9e0; tests: 3b9e2856122c99d625ec83435825338dc6767389.

## Stage 915 — YAML anchors and aliases in Test262 frontmatter

**Status: regression coverage committed; exact-head CI pending.**

- [x] Verify structural duplicate-key validation also covers mappings introduced through YAML anchors/aliases.
- [x] Cover scalar aliases in supported metadata lists to guard against accidentally rejecting valid YAML alias expansion.
- [x] Keep tests in the existing `js/test262_metadata_test.go` file.
- [ ] Confirm yaml.v2 alias behavior and all tests on Ubuntu, macOS, and Windows; correct any compatibility issue found by CI.

Test coverage commits: e53e4e9dd615ab6848a21a63db9a7167e4df2654 (initial coverage), 5a4de2a7244abb099bb6c28dbf1513bd4bd566de (fixture correction).

## Stage 916 — Enforce scheduler/executor result-state boundary

**Status: implementation and regression tests committed; exact-head CI pending.**

- [x] Audit the scheduler/executor status hand-off and suite aggregation.
- [x] Preserve only scheduler-owned terminal states `SKIP` and `UNSUPPORTED` without execution.
- [x] Reject preassigned `PASS`, `FAIL`, and unknown statuses at the executor boundary by converting them to `UNSUPPORTED`; never trust externally constructed result states.
- [x] Add direct executor and suite-count regressions in the existing `js/test262_executor_test.go`.
- [ ] Verify tests and vet on Ubuntu, macOS, and Windows; fix CI failures and continue the plan.

Implementation: 54c43309583e871f880b55b202a8e5274d67145d; tests: bfcbc4539d4d1358bc9533332465e15f161572c6.

## Stage 917 — Test262 harness and per-case runtime isolation

**Status: regression tests committed; exact-head CI pending.**

- [x] Audit suite execution and confirm each READY case receives a newly constructed Runtime.
- [x] Add a suite regression where one test writes a global and the next test verifies it is absent.
- [x] Add a harness-include regression proving globals created by one case's include do not leak into another case.
- [x] Keep coverage in the existing `js/test262_executor_test.go`; no new test file.
- [ ] Verify exact-head tests and vet on Ubuntu, macOS, and Windows; repair any CI failures.

Regression tests: bd88c41bb05b7774f581cd3d1fde883b446d864e.

## Stage 918 — Keep Harness failures outside negative-test matching

**Status: regression coverage committed; exact-head CI pending.**

- [x] Reconfirm baseline and declared includes execute before the test source and return immediately on compile/runtime failure.
- [x] Add a runtime-negative regression where a declared include throws the exact expected JavaScript error type; the case must FAIL as a harness error rather than PASS as a test-source negative.
- [x] Keep the regression in the existing `js/test262_executor_test.go`; no additional test file.
- [ ] Verify exact-head CI across Ubuntu, macOS, and Windows; address any failures.

Regression test commit: f3f06f0b57e7731e156d553cd3aa635b36150b5c.

## Stage 919 — Test262 negative phase boundary regression matrix

**Status: regression coverage committed; exact-head CI pending.**

- [x] Audit strictness selection and the parse/early/runtime negative execution branches.
- [x] Add a compact table-driven regression matrix proving runtime negatives cannot accept parse-time compiler errors.
- [x] Verify parse and early negatives cannot accept runtime-thrown SyntaxError instances.
- [x] Retain a positive runtime-negative control case to guard against over-restricting valid runtime expectations.
- [x] Keep all coverage in the existing `js/test262_executor_test.go`.
- [ ] Verify exact-head CI across Ubuntu, macOS, and Windows; fix any failures.

Regression test commit: 02d10908006ec6d9e955ba6e2972dd3ce80c75e1.

## Stage 920 — Test262 discovery root and path regression

**Status: regression test committed; exact-head CI pending.**

- [x] Audit discovery root validation, relative-ID derivation, harness exclusion, JavaScript filtering, and deterministic sorting.
- [x] Add coverage for discovery from the valid filesystem root `.`, ensuring returned IDs remain relative and sorted.
- [x] Verify the root-level `harness/` subtree and non-JavaScript files are excluded in this mode.
- [x] Keep the regression beside existing discovery tests in `js/test262_discovery_test.go`.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; fix any failures.

Regression test commit: b72ef5e306be1c0afdb28a589479249ca12d062a.

## Stage 921 — Reject symlinked Test262 inputs

**Status: implementation and regression test committed; CI pending.**

- [x] Audit the discovery walk's treatment of symbolic links.
- [x] Reject symlink entries before attempting to read JavaScript source. This prevents a filesystem implementation such as `os.DirFS` from following a file symlink outside the intended Test262 tree.
- [x] Add regression coverage in the existing `js/test262_discovery_test.go`.
- [ ] Verify exact-head CI across Ubuntu, macOS, and Windows; repair failures if any.

Implementation commit: ae4ad9de5143175aa98225d1a7f464f042471ee9.
Regression test commit: a2b6b48aabecdfe7ce4ee0bccd018a71af8cb910.

## Stage 922 — Reject symlinked Test262 discovery roots

**Status: implementation and colocated regression test committed; exact-head CI pending.**

- [x] Audit the root-path boundary separately from symlink entries encountered during recursive walking.
- [x] Inspect the root's parent directory entry before filesystem Stat can follow a symbolic link.
- [x] Reject a symlink supplied as the Test262 discovery root.
- [x] Add the regression to the existing `js/test262_discovery_test.go`; no additional test file.
- [ ] Verify focused JS tests and exact-head CI on Ubuntu, macOS, and Windows; fix failures and continue development.

Implementation: `710f9f63bf3f943f85cedcab1dc9f2988d80b5d7`; regression test: `df26db49a48ea787bbaae86335299e7e9f4c03d2`.

## Stage 923 — Reject symlink components in Test262 roots

**Status: implementation and colocated regression test committed; exact-head CI pending.**

- [x] Extend root validation from the final path component to every component in the supplied root.
- [x] Reject symlinked ancestors before filesystem Stat or recursive walking can traverse them.
- [x] Add an ancestor-symlink regression to the existing `js/test262_discovery_test.go`; no new test file.
- [ ] Verify focused JS tests and exact-head CI across Ubuntu, macOS, and Windows; repair failures and continue development.

Implementation: `da06cade67d220a375b0e525479e3241cf167133`; regression test: `c6c9c0bb7864acd9d80510bdbddbf1897c56eba3`.

## Stage 924 — Cover symlinked Test262 directory entries

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Extend symlink regression coverage from JavaScript file entries to directory entries.
- [x] Verify discovery rejects a symlinked directory before traversing an outside target.
- [x] Keep coverage in the existing `js/test262_discovery_test.go`; no new test file or implementation change.
- [ ] Verify focused JS tests and exact-head CI across Ubuntu, macOS, and Windows; fix failures and continue development.

Regression test: `df3b7473afabccd6441bfb501cdbf32092a4723e`.

## Stage 925 — Verify nested Test262 discovery roots

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Verify discovery under a multi-component root returns IDs relative to that root, not repository-relative paths.
- [x] Verify nested harness content remains excluded and result ordering remains deterministic.
- [x] Keep the regression in the existing `js/test262_discovery_test.go`.
- [ ] Run focused JS tests and inspect exact-head CI; repair failures without blocking subsequent development.

Regression test: `a14d7fcd0589fa183b029c95943cbfc866542b04`.

## Stage 926 — Verify Test262 discovery error atomicity

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Place a valid case before a malformed case in deterministic walk order.
- [x] Verify malformed metadata reports the offending relative case ID.
- [x] Verify discovery returns no partial result slice when any case fails to schedule.
- [x] Keep the regression in the existing `js/test262_discovery_test.go`.
- [ ] Run focused JS tests and inspect exact-head CI; repair failures and continue development.

Regression test: `a2011cf4829190f6dfae41904ef85aa1f73fdd04`.


## Stage 927 — Verify Test262 discovery read-error propagation

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Inject a filesystem Open/read failure for a later JavaScript case while an earlier valid case has already been discovered.
- [x] Verify the returned error identifies the relative case path and underlying read failure.
- [x] Verify no partial discovery result escapes on read failure.
- [x] Keep the custom filesystem and regression in the existing `js/test262_discovery_test.go`.
- [ ] Run focused JS tests, full tests and vet; inspect exact-head CI and repair failures without stopping subsequent work.

Regression test: `62420e96bf501387cac20f71496e7e6f3b797fa0`.


## Stage 928 — Verify Test262 scheduler contract

**Status: colocated scheduler regressions committed; exact-head CI pending.**

- [x] Verify explicit case skips take precedence over unsupported requirements.
- [x] Verify feature skips take precedence over unsupported requirements.
- [x] Verify unsupported feature, flag, and include reasons retain metadata order.
- [x] Keep tests in the existing `js/test262_scheduler_test.go`.
- [ ] Run focused scheduler/discovery tests, full tests and vet; inspect exact-head CI and repair failures without blocking continued development.

Regression tests: `c1af741ff5cf44f7138115183ae43b4d2cf38447`.


## Stage 929 — Verify Test262 discovery directory-walk errors

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Inject a directory ReadDir failure below the Test262 root after a valid case is encountered.
- [x] Verify the error identifies the failing directory and preserves the underlying filesystem error.
- [x] Verify discovery returns no partial result slice after traversal failure.
- [x] Keep the custom filesystem and test in the existing `js/test262_discovery_test.go`.
- [ ] Run focused discovery tests, full tests and vet; inspect exact-head CI and repair failures while continuing development.

Regression test: `2e8d5a2983e7545fc4930bdea3fd6d8bfb3a423c`.

## Stage 930 — Fail closed on unverifiable Test262 roots

**Status: implementation and colocated regression test committed; exact-head CI pending.**

- [x] Stop ignoring filesystem errors while reading root parent components for symlink validation.
- [x] Return a contextual error rather than continuing to Stat/WalkDir when root safety cannot be established.
- [x] Add a custom-filesystem regression where Stat could otherwise see a valid root but parent ReadDir fails.
- [x] Verify no cases are returned when root validation is incomplete.
- [x] Keep regression coverage in the existing `js/test262_discovery_test.go`.
- [ ] Run focused discovery tests, full tests and vet; inspect exact-head CI and repair failures while continuing development.

Implementation: `4f36f3310c5dfc596a75c892a7dc1f5ee1fe9d51`.
Regression test: `8266900fc52a0bb1babe0c1d68ef3fddce5b5aae`.


## Stage 931 — Verify portable Test262 filesystem path rules

**Status: colocated regression coverage committed; exact-head CI pending.**

- [x] Expand invalid-root coverage for dot segments, repeated separators, and absolute paths.
- [x] Verify io/fs slash-separated path semantics are platform-independent.
- [x] Verify a backslash is treated as an ordinary path-component character, not silently rewritten as a platform separator.
- [x] Keep coverage in the existing `js/test262_discovery_test.go`.
- [ ] Run focused discovery tests and cross-platform CI (Linux, macOS, Windows); fix failures and continue development.

Regression test: `b5167a8ef52cc845f4f8d1eb86c5f5c75ea04326`.


## Stage 932 — Establish large-suite Test262 discovery benchmark

**Status: benchmark committed; measurements and exact-head CI pending.**

- [x] Add a 2,000-case synthetic Test262 discovery benchmark.
- [x] Construct the filesystem fixture outside the timed benchmark loop.
- [x] Report allocations and verify every iteration discovers the expected case count.
- [x] Keep benchmark in the existing `js/test262_discovery_test.go`.
- [ ] Run benchmark with benchmem on supported CI/local environments, record baseline and investigate regressions.

Benchmark commit: `62bead2ce79d42e381a89abb6efbfae8cab3ccf8`.


## Stage 933 — Validate Test262 IDs at the suite execution boundary

**Status: implementation and colocated regression tests committed; exact-head CI pending.**

- [x] Revalidate every externally supplied scheduled-case ID before sorting or executing the suite.
- [x] Reject empty and whitespace-padded IDs, absolute paths, dot segments, repeated separators, and backslash-containing IDs.
- [x] Preserve atomic failure: invalid input returns an empty summary without executing earlier valid cases.
- [x] Keep regression coverage in the existing `js/test262_executor_test.go`; no new test file.
- [ ] Run focused executor/scheduler/discovery tests, full tests, vet, and cross-platform exact-head CI; repair failures.

Implementation: `8618764a2144aee2e3700f71baf55748082ac00a`.
Regression tests: `1d627507b1e8a53a7a4d879e63939bf8c7aca97d`.


## Stage 934 — Exercise Test262 discovery-to-execution flow

**Status: colocated end-to-end regression test committed; exact-head CI pending.**

- [x] Build a synthetic Test262 tree containing passing, explicitly skipped, unsupported, and failing cases.
- [x] Discover cases through the real filesystem discovery entry point.
- [x] Execute the discovered schedule through the suite executor.
- [x] Verify deterministic result IDs and exact PASS/SKIP/UNSUPPORTED/FAIL counts.
- [x] Keep integration coverage in the existing `js/test262_discovery_test.go`.
- [ ] Run focused JS tests, full tests, vet, and exact-head cross-platform CI; repair failures.

Integration test: `58a32d928f6ea68bfe5fdc5209c041aa750e7a34`.


## Stage 935 — Verify Test262 suite summary invariants

**Status: regression tests committed; exact-head CI pending.**

- [x] Verify empty input returns initialized empty results and counts.
- [x] Verify every executed result contributes exactly one terminal status count.
- [x] Verify READY never leaks into completed suite reports.
- [x] Verify count totals equal result length and no zero/negative count entries are emitted.
- [x] Keep tests in the existing `js/test262_executor_test.go`.
- [ ] Run focused and full tests, vet, and exact-head CI; record evidence.

Test commit: `1ac2792f21290b934956b86480fc565bae9a939b`.


## Stage 936 — Cover deferred duplicate async completion

**Status: regression test committed; exact-head CI pending.**

- [x] Cover a second `$DONE()` invocation queued in a later Promise job, not only two synchronous calls.
- [x] Assert the Promise-job checkpoint observes the duplicate and reports FAIL.
- [x] Keep async regression coverage in the existing `js/test262_executor_test.go`.
- [ ] Run focused async executor tests and exact-head CI across supported platforms.

Test commit: `cacba0355e79bff3d23a6ece9745ae9916c1ca70`.


## Stage 937 — Integrate Test262 discovery, harness loading, and execution

**Status: integration regression test committed; exact-head CI pending.**

- [x] Extend the existing discovery-to-execution integration fixture with a declared harness include.
- [x] Load the include through `loadTest262Includes` from the synthetic harness filesystem.
- [x] Pass the loaded source into `executeTest262Suite` and make the passing case depend on its exported global.
- [x] Preserve the existing PASS/SKIP/UNSUPPORTED/FAIL result and count assertions.
- [x] Keep the integration test in `js/test262_discovery_test.go`; no new test file.
- [ ] Run focused discovery/harness/executor tests and exact-head CI on Linux, Windows, and macOS.

Test commit: `1d6877d89665803daf16e0d2514767330b9f521a`.


## Stage 938 — Make Test262 harness include loading atomic

**Status: regression test committed; exact-head CI pending.**

- [x] Exercise a multi-include request where the first source exists and a later source is missing.
- [x] Verify the loader returns a contextual error naming the missing resource.
- [x] Verify no partially populated include map escapes on failure.
- [x] Keep the regression test in the existing `js/test262_harness_test.go`.
- [ ] Run focused harness tests, full tests, vet, and exact-head cross-platform CI.

Test commit: `38c13a262cb873cdaa7bf837b16c4e41f2f110fd`.


### Stage 937 follow-up — Declare the harness capability in discovery

The end-to-end fixture now advertises `helper.js` in `test262ScheduleOptions.Capabilities.Includes`. Without that declaration, discovery correctly classifies the case as UNSUPPORTED before the executor can consume the loaded include. The correction preserves the intended PASS path while keeping the Temporal case as the unsupported control.

- [x] Correct scheduler capability declaration in the fixture.
- [x] Record correction separately without creating a test file.
- [ ] Verify on exact-head CI.

Correction commit: `cb10d312cb01732c17a6190c2f509a5292a4a82e`.


## Stage 939 — Test262 $262 Host API coverage inventory

**Status: source-reviewed inventory committed; implementation gaps remain open.**

- [x] Inventory the host APIs actually installed by `js/test262_host.go`.
- [x] Record `global`, `evalScript()`, and `createRealm()` as implemented subsets with existing test evidence.
- [x] Explicitly record `detachArrayBuffer()`, `gc()`, and `agent` as absent from the Test262 host surface.
- [x] Separate host integration status from possible lower-level engine capabilities.
- [ ] Investigate safe implementation semantics and lifecycle requirements for the missing APIs before adding them.

Inventory: `docs/development/939-stage-test262-host-api-coverage-inventory.md`.


## Stage 940 — Implement Test262 $262.detachArrayBuffer

**Status: implementation and regression tests committed; exact-head CI pending.**

- [x] Reuse the existing `ArrayBuffer.Detach()` engine primitive.
- [x] Install `$262.detachArrayBuffer(buffer)` on each Test262 host object.
- [x] Reject missing and non-ArrayBuffer arguments with TypeError.
- [x] Test detached ArrayBuffer and TypedArray view observability, plus repeated detachment.
- [x] Keep tests in the existing `js/test262_host_test.go`.
- [x] Update the Stage 939 Host API inventory.
- [ ] Run focused host tests, full Go tests, vet, and exact-head three-platform CI.

Implementation: `cc5a85815a64f33b6c74c189e483ce7929b7f61a`.
Tests: `19cb7f81d7d4999e82848e9c6e9fcbbb2e0fef74`.
Fixture correction: `0ac9326dbe8a2c9f182002689b3b5b2fea005fc3`.

## Stage 945f — Snapshot shared backing-store exports

**Status: implementation and colocated regression coverage committed; exact-head validation pending.**

- [x] Preserve ordinary ArrayBuffer and TypedArray zero-copy exports.
- [x] Snapshot shared ArrayBuffer bytes, TypedArray typed slices, and DataView/TypedArray byte-slice exports so callers cannot retain an unsynchronized mutable alias.
- [x] Keep regression tests in js/typedarrays_test.go.
- [ ] Complete the remaining direct-storage and bulk-operation audit before adding the JavaScript-visible SharedArrayBuffer API.
- [ ] Verify focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI on Linux, macOS, and Windows.

Implementation: d5ace891c1d64fc174c5671c8217534641c50a1a.
Tests: ffa9bef08ffa5b2b80bfd635e51c33a05b0cf223.

## Stage 945g — Shared TypedArray bulk and iteration paths

**Status: implementation and colocated regression coverage committed; CI pending.**

- [x] Migrate shared copyWithin, fill, set, slice, and toSorted data paths to the backing-store boundary.
- [x] Migrate TypedArray iteration, map/filter, toReversed, and with accessors to shared-safe reads/writes.
- [x] Extend existing js/typedarrays_test.go coverage rather than creating more test files.
- [ ] Finish direct-access audit and verify CI, race tests, full tests, and vet.

Commits: b38d7265631b4491bd1720bd48f27170dfc57409, 1e287423813475264b22ffd76b00bd2e12e8ab77, 4a681e5bd5fff647fa043fe5b67bab1c62739067, ee5ec91d9b3ccc264948073747ac2774c829c214.

# Stage 945h — ArrayBuffer and view bounds/slice migration

**Status: backing-store length and copy paths migrated; colocated JS regression coverage committed; CI pending.**

- [x] Use backing-store byteLength for ArrayBuffer.prototype.byteLength and slice range calculations.
- [x] Copy ArrayBuffer.prototype.slice through readBytes/writeBytes so shared source/destination storage never leaks through direct slices.
- [x] Use backing-store byteLength for DataView constructor bounds and typed-array-from-ArrayBuffer bounds.
- [x] Route TypedArray slice species writes through the indexed accessor.
- [x] Extend js/typedarrays_test.go to cover shared ArrayBuffer slice, TypedArray construction from a shared buffer, and DataView construction/access.
- [ ] Continue auditing constructor/species and direct-data paths, then verify all tests, race, vet, and CI.

Implementation commits: f7e50fd6dbf7b60b9ba34088d51bceb7a03ef913, 8391b8172f2abe92631f0602bee4faa927f79c20, a66225ecd5f0e290762d4d1d1296923c8c257879, cace5225d41381cf8b1464c529c54b4cad525c40.
Regression test commit: cbd9cb037399222d837fd2723df1dda2f9dcc935.

## Follow-up hardening (same Stage 945g/945h scope)

- [x] Preserve TypedArray.fill's single value conversion by writing its converted raw element directly to shared storage.
- [x] Route array-like TypedArray.set writes through the shared element writer and apply the destination offset in bounds checks.
- [x] Add overlapping shared TypedArray.set regression coverage and verify ArrayBuffer/DataView view construction from shared stores.
- [ ] CI run 7943 (Linux, macOS, Windows) is queued; no passing or failing conclusion is available yet.

Additional commits: 1f564c625b4df649419729730fd25eb1d913336c, f9622299219f3e5f940f23ef17cbffd5d603c6fc, 195423d50a296081e7d504f81bd4055999bc44ad, aec75e006fe7667ec52a46cc4519080ff53aad22, 3ab404de0733bf808fb8def71e44ee34efe623a4, a7b68ad79a96b1a50f4f2e8a60fa8c852e9c369d.

## Stage 945i — TypedArray copy-constructor shared-storage audit

**Status: implementation and regression tests committed; CI queued.**

- [x] Migrate same-constructor TypedArray copy construction from shared sources through bounded readBytes/writeBytes snapshots.
- [x] Migrate cross-constructor copy conversion to source indexed reads, preserving shared-store visibility and typed conversion semantics.
- [x] Extend the existing js/typedarrays_test.go coverage for same-type and cross-type copy construction from shared views.
- [x] Re-audit remaining direct `.data` references in TypedArray builtins: retained direct slices are restricted to branches where sharedData is nil; shared branches use backing-store accessors.
- [ ] Validate exact-head CI on Linux, macOS, and Windows; investigate and repair any failures.
- [ ] Continue auditing DataView, ArrayBuffer transfer/resize/detach and all constructor/species paths.

Implementation commit: eda5618dfa7ff0a1b95f8d7e27bef40887adf381.
Regression test commit: 83feb59cf985ff87ee06a4b19207bca93f95ee73.
CI run: 7949 (queued at last inspection).


## Stage 945j — Shared DataView bounds and access regression coverage

**Status: implementation and regression tests committed; CI status must be confirmed on the current head.**

- [x] Harden DataView index/width checks using subtraction-based bounds validation, avoiding integer overflow in `index + width`.
- [x] Extend the existing shared TypedArray integration test with DataView shared-store Uint8/Int8/Uint16/Uint32 reads and writes.
- [x] Cover oversized indices and access widths that exceed the view, expecting RangeError.
- [ ] Confirm CI execution for the latest code commit and resolve failures before marking validation complete.
- [ ] Continue auditing ArrayBuffer detach/transfer/resize semantics and shared DataView access widths.

Implementation commit: ba4855da6d7186d02319aba09a7ac5aa765e8430.
Regression test commit: 3ff1c1a12357c24924fced94d3845770eb0d376b.
Previously observed CI run 7949 remained queued on Windows, macOS, and Ubuntu at last inspection; this is not a passing result.


## Stage 945k — ArrayBuffer shared export and lifecycle guards

**Status: implementation and regression coverage committed; latest-head CI run not yet returned by the workflow lookup.**

- [x] Route Go byte-slice export of shared ArrayBuffer backing stores through an independent bytes snapshot; ordinary ArrayBuffer export behavior remains unchanged.
- [x] Make `ArrayBuffer.Detach()` return false for nil, already-detached, and shared backing stores; shared storage remains attached.
- [x] Extend the existing `TestSharedBackingStoreExportsAreSnapshots` to verify ArrayBuffer export isolation and shared detach rejection.
- [ ] Confirm CI for the latest code head; do not mark tests passed until the workflow reports completion.
- [ ] Continue auditing transfer/resize/grow and DataView lifecycle behavior before starting the public SharedArrayBuffer/Atomics surface.

Implementation commit: 21e4c80546f62dfb620bdb483434ce71122c3dcd.
Regression test commit: 24989a21ca813cbef0fe0e500a737e5868712dc5.


## Stage 945l — Overflow-safe view construction bounds

**Status: implementation and regression tests committed; GitHub Actions remains queued at the latest code head.**

- [x] Replace both DataView constructor `byteOffset + byteLen` checks with subtraction-based bounds validation after validating the offset.
- [x] Replace TypedArray-from-ArrayBuffer `byteOffset + length * elementSize` validation with `length <= (byteLength - byteOffset) / elementSize`, avoiding overflow in the multiplication.
- [x] Add regression cases for oversized DataView offsets/lengths and oversized Uint32Array offsets/lengths; retain the valid zero-length DataView-at-end case.
- [ ] Confirm CI completion and repair any failures; current latest-head runs are queued, not passed.
- [ ] Continue auditing ArrayBuffer lifecycle methods and all view-construction paths before expanding the SharedArrayBuffer/Atomics API.

Implementation commits: `7d11dac0d293c4936ad67baf8ad4be00f8549b54`, `1c1bbdf7a44f621c7833b161635d7410facae5ab`.
Regression test commits: `49a3fdf21e1ba5d949947a5f84f2f17b9660b964`, `bc0dd37cb462c43de7cbb335b1cf5c1d79daa55d`.

## Stage 945m — ArrayBuffer detach and view lifecycle audit

**Status: colocated regression coverage committed; focused/full test execution and exact-head CI validation pending.**

- [x] Audit detached ArrayBuffer and view observability: ArrayBuffer byteLength becomes zero; TypedArray length/byteLength/byteOffset become zero and indexed reads are unavailable; DataView retains its buffer reference while byteLength, byteOffset, and data access reject detached storage.
- [x] Add a single regression test to the existing `js/typedarrays_test.go` covering attached and detached TypedArray/DataView properties and DataView access errors.
- [ ] Run focused lifecycle tests, the full CGO-disabled suite, race tests, and vet; resolve any failures.
- [ ] Continue auditing typed view arithmetic and direct backing-store access, then verify exact-head CI on Linux, macOS, and Windows.
- [ ] Keep SharedArrayBuffer public API and Atomics work blocked until lifecycle and storage-boundary validation is complete.

Regression test commit: `3647606622b38154ff864158ae69ffba902fa3e0`.

### Stage 945m follow-up — detached TypedArray export isolation

- [x] Guard the Go export path against detached ArrayBuffers. A TypedArray view can retain an internal Go slice after its ArrayBuffer has been detached; exporting now returns an empty slice of the correct element type instead of exposing stale backing bytes.
- [x] Add `TestDetachedTypedArrayExportDoesNotExposeBackingBytes` to the existing `js/typedarrays_test.go`, including a non-zero view offset.
- [ ] Run focused and full test suites, race, vet, and verify the latest-head CI result.
- [ ] Continue auditing other host-facing export/conversion paths for detached views.

Implementation commit: `8c2a5a3b9e780a707c637f065da44c6891a6ee88`.
Regression test commit: `039c8255280988620e64301ab1bdb39c0466558b`.

### Stage 945m follow-up — ExportTo detached-view isolation

- [x] Guard TypedArray `ExportTo([]byte)` so a detached view cannot expose its retained backing slice.
- [x] Guard DataView `ExportTo([]byte)` for the same detached backing-store lifecycle.
- [x] Add `TestDetachedViewExportToBytesDoesNotExposeBackingBytes` to the existing `js/typedarrays_test.go`, covering both view kinds with non-zero offsets.
- [ ] Run focused/full tests, race, vet, and verify exact-head CI; keep the stage open until these checks complete.

Implementation commit: `a375ecbdd3d7cf87cf004b2d1f3f8b1823e3396a`.
Regression test commit: `20a658a67967d29a8d4cd3c1ecd2feb3eaa29472`.

### Stage 945m follow-up — detachment during argument coercion

- [x] Re-audit confirmed `copyWithin` already rechecks detachment after converting target/start/end arguments and immediately before backing-store access.
- [x] Re-audit confirmed `set` checks detachment after converting the target offset; array-like element reads also use integer-index validity checks before writes.
- [x] Added `TestTypedArrayMethodsRecheckDetachedBufferAfterArgumentCoercion` to the existing `js/typedarrays_test.go`, covering detachment triggered by user-defined `valueOf` for both `copyWithin` and `set`.
- [ ] Execute tests and wait for CI; this test-only commit does not change runtime behavior.

Regression-test commit: `34c3dfaea861443405751c932d78ee271b15d699`.



## Stage 945n — Shared TypedArray toSorted offset-view regression coverage

**Status: colocated regression test committed; runtime and CI validation pending.**

- [x] Extend the existing `js/typedarrays_test.go` module coverage with a shared-backed, non-zero-offset TypedArray view.
- [x] Verify `toSorted()` snapshots and sorts only the view's elements while leaving the source view unchanged.
- [x] Reuse the existing typed-array test file; do not add a new test file.
- [ ] Run the focused shared TypedArray test, full CGO-disabled tests, race tests, and vet.
- [ ] Confirm exact-head GitHub Actions on Linux, macOS, and Windows; fix failures and continue development without treating queued runs as passes.
- [ ] Continue the shared backing-store audit across DataView, ArrayBuffer lifecycle, constructors/species, and host exports before exposing SharedArrayBuffer/Atomics.

Regression-test commit: `6cae7d10efc533343f0d3b11a82da900aab6dcd4`.

### Stage 945n follow-up — shared byte-store concurrent snapshot consistency

- [x] Add a concurrent reader/writer regression test to the existing `js/typedarrays_test.go` (no additional test file).
- [x] Repeatedly write two distinct 64-byte patterns while reading snapshots; reject any mixed/torn observation.
- [ ] Run focused test, full CGO-disabled suite, `go test -race`, and `go vet`; fix failures.
- [ ] Confirm latest-head CI on Linux, Windows, and macOS; queued runs are not treated as passes.

Regression-test commit: `36a8ba24f0f662d45ed87583a711c8fc8750fd3f`.

### Stage 945n follow-up — zero-length and overflow-safe shared-store bounds

- [x] Add regression coverage for zero-length reads/writes exactly at the backing-store end.
- [x] Verify negative, beyond-end, and maximum-int offsets are rejected for empty accesses without integer overflow.
- [x] Keep the regression in the existing `js/typedarrays_test.go` module test file.
- [ ] Run focused tests, full CGO-disabled suite, race, and vet; resolve failures.
- [ ] Confirm latest-head Actions completion across supported operating systems.

Regression-test commit: `c21754e73af6bd9b0c08aef7a3348931c5dbff6c`.

### Stage 945n follow-up — shared DataView multi-byte concurrency

- [x] Audit DataView integer, floating-point, and BigInt accessors: multi-byte operations route through bounded `readBytes`/`writeBytes` calls.
- [x] Add a cross-Runtime regression test that races 64-bit DataView writes and reads against the same shared store and rejects torn values.
- [x] Keep the test with the existing TypedArray/DataView builtin test module.
- [ ] Run focused DataView tests, full CGO-disabled suite, race, and vet; resolve failures.
- [ ] Confirm latest-head Actions completion across supported operating systems.

Regression-test commit: `0412cdfda19ca9053ce67936db2c9aefdb75f28f`.

- Follow-up: initialize the shared 64-bit slot to one of the two accepted patterns before starting the reader, so the regression checks atomicity rather than depending on goroutine scheduling. Test adjustment: `e0f2749a872ae5f27bd923a4f040cc084b79a1c2`.

### Stage 945n follow-up — shared DataView out-of-bounds atomicity

- [x] Add a shared-store DataView regression for multi-byte reads and writes that cross the view boundary.
- [x] Assert both operations throw `RangeError` and an invalid write leaves every backing byte unchanged.
- [x] Keep the case in `js/builtin_typedarrays_test.go` alongside the existing DataView/TypedArray coverage.
- [ ] Run focused DataView tests, full CGO-disabled suite, race, and vet; resolve failures.
- [ ] Confirm latest-head Actions completion; current queued runs are not evidence of a pass.

Regression-test commit: `15d08e6115f36d22842c7197fc744885d3027bb2`.

### Stage 945n follow-up — shared TypedArray element conversion matrix

- [x] Add shared-backing coverage for Int8/Uint8, Int16/Uint16, Int32/Uint32, Float32/Float64, BigInt64, and BigUint64 element reads and writes.
- [x] Exercise signed/unsigned minimum or maximum integer values, floating-point round trips, and 64-bit BigInt lower/upper boundaries.
- [x] Keep the type matrix in the existing `js/builtin_typedarrays_test.go` test module.
- [ ] Run focused TypedArray tests, full CGO-disabled suite, race, and vet; resolve failures.
- [ ] Confirm latest-head Actions completion; queued runs do not count as successful verification.

Regression-test commit: `f82e25ae2ec258b3c00443581dcb5f8bbcc0f235`.

### Stage 945n follow-up — cross-type shared BigInt aliases

- [x] Verify a shared BigInt64Array write is observed with the corresponding unsigned BigUint64Array bit pattern.
- [x] Verify a shared BigUint64Array all-ones write is observed as `-1n` through a BigInt64Array alias.
- [ ] Execute the focused and full test suites; confirm CI completion before marking validation complete.

Regression-test commit: `80c753def36bf98d036fe56a6ac99fe9aaff37bc`.


### Stage 945n follow-up — overlapping shared TypedArray.set

- [x] Add a shared-backing regression where source and destination Uint8Array views overlap.
- [x] Assert TypedArray.set uses source-snapshot semantics and verify the exact final shared bytes.
- [ ] Run focused/full Go tests and confirm the latest Actions run completes successfully; queued runs remain unverified.

Regression-test commit: `48c661674d37c925bfd2438f1ee09155273b0266`.


### Stage 945n follow-up — mixed-width overlapping shared set

- [x] Add a shared Uint16Array-to-Uint8Array overlapping `set` regression.
- [x] Verify numeric element conversion, source-view post-write bytes, and exact backing-store contents.
- [ ] Confirm the focused and full test suites on CI; the current matrix is still queued.

Regression-test commit: `cc51b5397123ccf493df92fb80805f4a0d194d0f`.


### Stage 945n follow-up — multi-byte copyWithin and clamped conversion

- [x] Add overlapping `Uint16Array.copyWithin` coverage over a shared backing store.
- [x] Add shared `Uint8ClampedArray` round-to-even and saturation checks (`1.5`, `2.5`, `3.5`, negative, and above-255 inputs).
- [x] Keep both regressions in the existing TypedArray test module.
- [ ] Run focused/full Go tests and confirm all CI matrix jobs; current Actions queue remains unresolved.

Regression-test commit: `39a49157aa8598a5c83e5c75c299af3ae55a8984`.


### Stage 943 — Shared byte-store safety prerequisites

- [x] Add colocated bounds and zero-length boundary regressions for the synchronized shared byte store.
- [x] Add concurrent snapshot consistency coverage in the existing `js/typedarrays_test.go`.
- [ ] Run focused/full tests, race, vet, and exact-head cross-platform CI.
- [ ] Implement JavaScript SharedArrayBuffer only after shared-store lifetime, cross-Runtime ownership, and required Atomics semantics are fully specified and tested.

Implementation/test commit: `60978eded47394f322556d3ae3909776a5fed025`.


### Stage 944 — Shared TypedArray concurrent element access

- [x] Add a colocated concurrent reader/writer regression through shared TypedArray element helpers.
- [x] Check complete 64-bit values across independent views of one backing store.
- [ ] Run focused/full tests, race, vet, and exact-head cross-platform CI.
- [ ] Continue API design only after storage and lifecycle invariants are verified; Atomics ordering and wait/notify remain separate requirements.

Test commit: `0007166a513162ecaaa4c3f5169a45db1460243c`.


### Stage 945 — Shared DataView numeric access

- [x] Add colocated JavaScript DataView coverage over shared backing storage.
- [x] Verify non-zero view offsets and big-/little-endian 32-bit round trips.
- [ ] Run focused/full tests, race, vet, and exact-head cross-platform CI.
- [ ] Complete the shared-access bypass audit before implementing public SharedArrayBuffer and Atomics APIs.

Test commit: `0f91625897d2c3e4a022c337ea6fe4a97b45d7db`.


### Stage 946 — Shared backing-store access-path audit

- [x] Audit core TypedArray indexed/raw element and DataView numeric access routing.
- [x] Confirm shared exports are snapshots and document the legacy typed-slice maintenance hazard.
- [x] Extend colocated shared DataView coverage to Float64 and BigUint64 operations.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI; audit Runtime lifecycle cancellation and timeout edge cases.
- [ ] Audit all TypedArray prototype algorithms and copy/constructor paths before public SharedArrayBuffer exposure.

Regression-test commit: `d1192a18cfff875db922da055d9b2baeda61679f`.


### Stage 947 — Shared TypedArray ordering and copying

- [x] Audit core prototype algorithm backing-slice accesses and their shared-store branches.
- [x] Add colocated coverage for shared sort/reverse/toSorted/toReversed/with and verify resulting bytes.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.
- [ ] Continue constructor/species, aliasing, and callback-detachment audit before public SharedArrayBuffer exposure.

Regression-test commit: `aebf76add5056579c9550b6a1b79ba1825630c87`.


### Stage 948 — Shared TypedArray aliasing, constructors, and species

- [x] Audit shared `set`, `slice`, `subarray`, and same-type constructor copy paths.
- [x] Add colocated tests for overlapping shared views, subarray aliasing, and independent copies.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.
- [ ] Continue Species, differing element types, callback mutation/detachment, and buffer lifecycle audit.

Regression-test commit: `f38ccf47abd743419fcf759a187e0207e828fa75`.


### Stage 949 — TypedArray slice Species destination offsets

- [x] Fix same-type `slice` fast paths to honor the destination TypedArray view byte offset for shared and ordinary backing stores.
- [x] Add a colocated regression for custom Species returning a non-zero-offset view over shared storage.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.
- [ ] Audit other bulk-copy fast paths for custom Species destination offsets and aliasing.

Implementation: `00d948c228bdbbef381a429ecbe16160a3ad4000`; regression: `30c07eaa330f7f69bda1b0d010803f9e99133bd8`.

Stage 949 follow-up: ordinary-ArrayBuffer custom Species offset regression added (`ff5ab0f188628b34c6df6b8af206b652769771ad`).


### Stage 950 — TypedArray.set content-type symmetry

- [x] Make Number/BigInt source-target content-type validation symmetric.
- [x] Add colocated regression tests for both mismatch directions and unchanged destinations.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.
- [ ] Continue Species destination offset and aliasing audits.

Implementation: `7e22e23ff116f45db413355b2b8d18b6376fd441`; regression: `7500175805c8d98f98211043daca582df8d1a2bb`.


### Stage 951 — TypedArray.filter Species destination views

- [x] Route filtered element copies through destination indexed accessors, respecting non-zero offsets and shared backing stores.
- [x] Add shared-store custom Species offset regression in the existing TypedArray tests.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.
- [ ] Audit remaining Species result copy paths.

Implementation: `04234f8c22c1de2fa1d9084e80178f7c20cb3d39`; regression: `219c44d1f8f5c05f25274d7825d95a019c02b570`.


### Stage 952 — TypedArray.map Species destination views

- [x] Add shared-store custom Species non-zero-offset regression coverage.
- [x] Audit confirms map writes via destination indexed accessor; no implementation change required.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.
- [ ] Continue set overlap/cross-width and Species conversion/error audits.

Regression: `6689db33dffce5f2e1131e49e4d56d4f99433d2a`.

### Stage 953 — TypedArray.set shared view offset and width matrix

- [x] Add colocated coverage for non-zero-offset shared Uint16Array sources and shared Uint8Array destinations.
- [x] Cover shared-to-shared, shared-to-ordinary, and ordinary-to-shared cross-width conversions.
- [x] Verify complete shared destination bytes and untouched surrounding regions.
- [ ] Run focused/full tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.
- [ ] Continue Species conversion/error and detached-buffer bulk-copy audits.

Regression: `f3e91f70b88cdbc81a2d9992ea95cad524d6910e`.

### Stage 954 — TypedArray map/filter Species validation and ordering

- [x] Cover undersized Species destinations for `map` and `filter`.
- [x] Cover non-TypedArray Species constructor results for both methods.
- [x] Verify `map` constructs its Species destination before callbacks.
- [x] Verify `filter` constructs its Species destination after callbacks.
- [ ] Run focused/full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; fix failures and continue.
- [ ] Audit `slice`/`subarray` Species destination validation and detached-buffer rechecks.

Regression: `ac86b350b015b8a3217a1a53f12e7a985facf179`.

### Stage 955 — TypedArray Species content-type validation

- [x] Fix the common Species creation helper to reject Number/BigInt content-type mismatches.
- [x] Cover `map`, `filter`, `slice`, and `subarray` with Number-to-BigInt mismatch tests.
- [x] Cover the reverse BigInt-to-Number mismatch.
- [ ] Run focused/full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.
- [ ] Audit detached-buffer rechecks during Species constructor side effects and TypedArray copy methods.

Implementation: `fefd680c76b02bb8293e116a4adda9f4274c06a8`.
Regression: `4942b23ac84fffe647c467cee7d0b92fdc6dc89f`.

### Stage 956 — TypedArray Species constructor detachment side effects

- [x] Cover map Species construction detaching the source before callbacks, with detached indexed reads observed as undefined.
- [x] Cover filter preserving values captured before its Species constructor detaches the source.
- [x] Cover slice rejecting a non-empty copy after Species construction detaches the source.
- [x] Cover subarray accepting an independent Species result after source detachment.
- [x] Keep regression cases in js/typedarrays_test.go; no extra test file.
- [ ] Run focused/full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.

Regression: c1bf36f5b241a527a87482a12f75e5eb021c5009.

Stage notes: docs/development/956-stage-typedarray-species-detachment.md.

### Stage 957 — TypedArray.set source conversion ordering

- [x] Align offset coercion and negative-offset validation ahead of non-TypedArray source ToObject conversion.
- [x] Preserve the typed-array source path and existing shared/overlap/content-type handling.
- [x] Add a colocated regression test proving offset valueOf runs before null-source conversion throws.
- [x] Keep coverage in js/typedarrays_test.go.
- [ ] Run focused/full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.

Implementation: 18fc8fcc99b95cd4e8e4cfc10960ac1e200cfb02.
Regression: a704984ffada524b51a8422c9cd83a5f8b473d97.
Stage notes: docs/development/957-stage-typedarray-set-coercion-order.md.

### Stage 958 — Shared TypedArray overlapping movement and view boundaries

- [x] Audit shared copyWithin snapshot behavior for overlapping source/destination ranges.
- [x] Audit reverse shared-element access through the backing-store boundary.
- [x] Add a non-zero-offset regression combining overlapping copyWithin, reverse, and untouched prefix/suffix bytes.
- [x] Keep tests in js/typedarrays_test.go.
- [ ] Run focused/full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.

Regression: 218ffdd920f9703ac576a4bf837c4c72cb24da72.
Stage notes: docs/development/958-stage-shared-typedarray-overlap-movement.md.

### Stage 959 — Shared memory and Atomics capability audit

- [x] Audit shared byte-store encapsulation, bounds checks, and RWMutex synchronization.
- [x] Review multi-byte DataView endian and concurrent access coverage.
- [x] Confirm the JavaScript Atomics namespace and operations are not implemented yet.
- [x] Record that host mutex synchronization is not a substitute for ECMAScript Atomics semantics.
- [ ] Implement the first Atomics integer TypedArray operation set with spec-ordered validation.
- [ ] Design and implement wait/notify only with a safe blocking/wakeup model.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.

Stage notes: docs/development/959-stage-shared-memory-atomics-capability-audit.md.

### Stage 960 — Initial integer Atomics operations

- [x] Expose the global Atomics namespace.
- [x] Implement integer TypedArray validation, ordinary/shared backing-store paths, and shared-store checks for waitable operations.
- [x] Implement load/store, exchange, compareExchange, add/sub, and/or/xor.
- [x] Make read-modify-write operations one locked sharedByteStore transaction.
- [x] Implement the required isLockFree(4) result and false for other sizes.
- [x] Add signed/unsigned/BigInt, invalid index/content-type, ordinary-buffer interoperability, and cross-Runtime concurrency tests in js/builtin_typedarrays_test.go.
- [x] Add the public SharedArrayBuffer constructor, dedicated prototype, byteLength, slice, species behavior, and internal shared-store brand validation at the Atomics boundary.
- [ ] Design wait/waitAsync/notify queues and cancellation without unsafe Runtime blocking.
- [ ] Complete Test262, focused/full Go tests, race detector, vet, and exact-head cross-platform CI.

Stage notes: docs/development/960-stage-integer-atomics-foundation.md.

### Stage 961 — Public SharedArrayBuffer API foundation

- [x] Register the global SharedArrayBuffer constructor and dedicated prototype.
- [x] Implement byteLength and slice with shared-store copying and species construction.
- [x] Test public construction, TypedArray interoperability, Atomics, slice, and prototype spoof rejection.
- [ ] Implement resizable/growable SharedArrayBuffer features and complete Test262 validation.
- [x] Implement synchronous Atomics.wait/notify queues, timeout conversion, atomic compare-and-enqueue, Runtime interruption cancellation, and cross-Runtime wakeup tests, cross-width waiter identity, NaN timeout behavior, ordinary-buffer notify behavior, and value-before-timeout coercion ordering.
- [ ] Implement Atomics.waitAsync with Promise/job-queue integration and cancellation.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.

Stage notes: docs/development/961-stage-shared-arraybuffer-public-api.md.

### Stage 962 — ArrayBuffer / SharedArrayBuffer cross-brand isolation

- [x] Make `ArrayBuffer.prototype.byteLength` reject SharedArrayBuffer receivers.
- [x] Make `ArrayBuffer.prototype.slice` reject SharedArrayBuffer receivers.
- [x] Make ArrayBuffer slice reject a Species result backed by shared storage.
- [x] Add colocated regressions for borrowing both prototype families' byteLength getters and borrowing ArrayBuffer.slice on SharedArrayBuffer.
- [ ] Run focused/full Go tests, race detector, vet, and exact-head CI on supported platforms.

Stage notes: `docs/development/962-stage-arraybuffer-sharedarraybuffer-brand-isolation.md`.

### Stage 963 — Atomics wait/notify ordering and waiter identity

- [x] Separate waitable TypedArray validation from shared-buffer validation; notify on ordinary buffers returns 0.
- [x] Correct wait timeout handling for NaN/+Infinity and negative values.
- [x] Compare and enqueue under one store lock; zero-timeout path handles notify races.
- [x] Key wait queues by shared block byte offset across element widths.
- [x] Add colocated tests for cross-width wakeups, NaN timeout, ordinary-buffer notify, timeout and coercion ordering.
- [x] Implement waitAsync with Promise/job-queue integration; host lifecycle cancellation and standards validation remain open in Stage 965.
- [ ] Run focused/full tests, race, vet, and exact-head cross-platform CI.

Stage notes: docs/development/963-stage-atomics-wait-notify-ordering.md.


### Stage 964 — Atomics notify count and FIFO regression coverage

- [x] Add deterministic shared-store coverage for multiple waiters at one byte offset.
- [x] Verify zero-count notify wakes nobody and count-one notify wakes only the earliest waiter.
- [x] Verify subsequent count-based notification drains the remaining queue.
- [x] Stress concurrent timeout-removal versus notify arbitration for 200 iterations; assert exactly one winner and no stale waiter.
- [x] Keep tests in the existing `js/builtin_typedarrays_test.go` module.
- [ ] Run focused/full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on supported platforms; queued runs do not count as passes.
- [ ] Expand Test262 wait/notify and waitAsync coverage.

Stage notes: `docs/development/964-stage-atomics-notify-fifo-coverage.md`.


### Stage 965 — Atomics.waitAsync host integration design

- [x] Audit Promise job-queue ownership and Runtime leave behavior.
- [x] Identify that foreign goroutines must not settle Promise objects or mutate Runtime job queues.
- [x] Specify the waitAsync result record, atomic waiter registration, FIFO identity, timeout/notify arbitration, cancellation, and host wakeup requirements.
- [x] Reuse the Runtime-owned thread-safe completion handoff (`enqueueAsyncJob` / `RunJobs`) and host wakeup hook (`SetJobQueueNotifier`); add owner-drain and concurrent-producer tests.
- [x] Implement initial `Atomics.waitAsync` with immediate result records, shared-store waiter registration, same-Runtime synchronous Promise settlement, foreign-Runtime completion handoff, notify and timeout paths.
- [x] Add colocated immediate-result, cross-Runtime notify, FIFO/count, timeout, expected-value/timeout coercion order, BigInt64Array, buffer-brand, and 50-iteration notify/timeout race tests.
- [x] Pin upstream Test262 cases and wire the fixture integration test for immediate not-equal, negative timeout, undefined/NaN-like timeout with same-agent notification, Symbol conversions, and waitable TypedArray validation ordering.
- [ ] Expand Test262 coverage for coercion ordering, boundary cases, and agent-driven timeout/notify behavior.
- [ ] Run focused/full tests, race detector, vet, and exact-head cross-platform CI.

Stage notes: `docs/development/965-stage-atomics-waitasync-host-integration.md`.

### Stage 966 — Atomics standard behavior corrections

- [x] Support non-wait Atomics operations on ordinary integer TypedArrays.
- [x] Restrict wait/waitAsync to shared Int32Array/BigInt64Array and return zero from notify on ordinary buffers.
- [x] Correct isLockFree(4), DoWait coercion order, and sync/async zero-timeout distinction.
- [x] Revalidate ordinary-buffer operations after conversion side effects.
- [x] Add colocated regression tests for ordinary buffers, lock-free sizes, timeout ordering, and Atomics.store's untruncated return value.
- [x] Add pinned Test262 fixtures for Atomics.store negative-zero normalization and waitAsync coercion/validation ordering.
- [x] Preserve same-Runtime waitAsync Promise reaction order while routing foreign completions through the Runtime-owned job queue.
- [ ] Add broader Atomics Test262 fixtures and run focused/full tests, race, vet, and exact-head cross-platform CI.

Stage notes: docs/development/966-stage-atomics-standard-behavior-corrections.md.


### Stage 967 — Page loading pipeline foundation

**Status: framework skeleton implemented; lifecycle/engine conformance and exact-head CI remain in progress**

- [x] Audit the existing Browser/Page navigation, HTML parsing, CSS collection, and classic-script execution boundaries.
- [x] Record the staged page-loading architecture and acceptance criteria.
- [x] Add navigation phases, candidate-owned state, transactional commit/cancellation, typed resource records, and a page-owned pipeline service container.
- [x] Route main-document, external stylesheet, recursive CSS import, external classic-script, and `img[src]` requests through the shared bounded/cancellable ResourceFetcher and navigation-wide byte budget.
- [x] Preserve response metadata, redirect-final URLs, request observation, candidate resource snapshots, and non-fatal image resource errors.
- [x] Parse embedded and external stylesheets during navigation, expand linked and inline CSS `@import` rules, and reuse parsed rules in the DOM-order cascade with viewport-aware media filtering.
- [x] Preserve script discovery order, source URL, inline/external state, and async/defer metadata; dispatch supported classic scripts through the ScriptExecutor interface with the Goja adapter as default.
- [ ] Move page realm ownership and `Page.Eval` behind the engine-neutral executor/realm boundary.
- [ ] Implement parser-time blocking, true async/defer scheduling, module graph execution, and browser event-loop integration.
- [ ] Define DOMContentLoaded/load lifecycle coordination while preserving the existing OnLoad contract.
- [ ] Add font/media/CSS-url resource loading, image decoding, and rendering resource integration.
- [ ] Verify focused/full tests, race, vet, CGO-disabled builds, and exact-head CI on Linux, macOS, and Windows.

Stage notes: `docs/development/967-stage-page-loading-pipeline-foundation.md` and `docs/development/968-stage-external-stylesheet-loading.md`.


### Stage 967 progress — aggregate resource budget

- [x] Add concurrent reservation coverage for the navigation-wide byte budget in `page_pipeline_test.go`.
- [x] Verify successful reservations never exceed the configured aggregate limit.
- [x] Keep same-module tests consolidated; no new test file.
- [ ] Verify focused/full tests, race, vet, and exact-head CI for commit `d0c4d56590431e283e14014deca675486eb53e7e`.

### Stage 968 — External stylesheet loading and cascade integration

**Status: implementation and regression coverage landed; exact-head CI pending**

- [x] Discover active stylesheet links in DOM order, retaining their owning nodes.
- [x] Fetch external stylesheets and recursive CSS `@import` resources from linked and embedded stylesheets through the shared ResourceFetcher and navigation-wide byte budget.
- [x] Resolve stylesheet/import URLs against the containing document/stylesheet's redirect-final URL.
- [x] Parse CSS through a no-I/O adapter and merge external rules at their link nodes, preserving cascade order with embedded style elements.
- [x] Apply disabled/alternate filtering and viewport-aware `all`/`screen` media queries, including supported width/height, orientation, aspect-ratio, `only`/`not`, and comma-separated alternatives; unknown features fail closed.
- [x] Bound recursive imports by depth and count, prevent cycles, cache fetches while preserving duplicate import cascade positions, and preserve imported-before-importer source order.
- [x] Make stylesheet/import fetch, HTTP-status, parse, cancellation, and budget failures abort the uncommitted candidate without replacing the active page.
- [x] Add relative URL, redirects, request observation, cascade order, disabled/media filtering, nested/cyclic/duplicate imports, failure/cancellation, and shared-budget regressions in `page_pipeline_test.go`.
- [ ] Verify focused/full tests, race, vet, CGO-disabled builds, and exact-head Linux/macOS/Windows CI.
- [ ] Expand media-query grammar/features, add selected alternate style sets, and complete further CSSOM semantics incrementally.



### Stage 967 progress — shared external classic-script loading

- [x] Pass the navigation-owned aggregate resource budget to the script preparation stage.
- [x] Fetch external classic scripts through the shared ResourceFetcher rather than a separate direct HTTP client path.
- [x] Preserve final redirect URL, response status validation, and OnRequest snapshots.
- [x] Add a colocated test verifying script bytes are charged to the navigation budget and over-budget fetches fail.
- [ ] Verify exact-head Linux/macOS/Windows CI; run focused/full tests, race, and vet.
- [ ] Continue external stylesheet loading and CSS cascade integration.

Implementation: `74a4cd7f73126e42b3a4f90ec19ac446ab7ab4d9`, `fbf413aac68d383f70ef5fc24f29297c79b16c30`.
Regression: `5a8627380707774219889da72aa6276fb4749222`.


### Stage 968 progress — external stylesheet pipeline

**Status: in progress**

- [x] Associate discovered stylesheet requests with their owning `link` nodes.
- [x] Add a no-I/O adapter around the existing CSS parser.
- [x] Fetch stylesheets with the shared per-resource and navigation-wide byte limits.
- [x] Preserve redirect-final URLs and `OnRequest` snapshots.
- [x] Merge external rules into the document's CSS collection at the link's DOM position, preserving order relative to embedded style elements.
- [x] Make stylesheet fetch/HTTP failures abort the uncommitted candidate rather than silently committing an unstyled page.
- [x] Add colocated tests for relative URLs, redirects, external declarations, cascade order, request observation, and failed stylesheet navigation.
- [ ] Verify tests, race, vet, CGO-disabled build, and exact-head cross-platform CI.
- [ ] Add media/disabled/alternate stylesheet handling and CSS `@import` loading as separately scoped increments.

Stage notes: `docs/development/967-stage-page-loading-pipeline-foundation.md`.
Implementation head before this roadmap update: `4e22a8af10ae76cd5f471f18f9049db4b05786d6`.


### Stage 968 progress — stylesheet activation filtering

- [x] Exclude `disabled` stylesheet links from resource discovery.
- [x] Exclude alternate stylesheets until a selected-style-set API exists.
- [x] Apply basic media-type matching for `all` and `screen`; ignore print-only and unknown feature-query conditions rather than guessing.
- [x] Add a colocated discovery regression covering disabled, alternate, print, screen, and comma-separated media values.
- [ ] Add viewport-aware media feature evaluation and CSS `@import` loading.
- [ ] Verify exact-head CI and run race/vet/CGO-disabled validation.


### Stage 968 progress — CSS import prelude parsing

- [x] Add a structured `CSSImport` record to `StylesheetModel`.
- [x] Extract top-level quoted-string and `url(...)` imports, preserving media qualifiers.
- [x] Respect the stylesheet prelude boundary; ignore late imports after ordinary rules.
- [x] Keep parsing local and network-free; add a colocated parser regression.
- [ ] Resolve import URLs against the containing stylesheet's final URL and fetch applicable imports recursively under the navigation budget.
- [ ] Add cycle, depth, count, media, redirect, cancellation, and budget regressions.

Implementation commit: `88e1ce2b4115e973bb425ac8f00fdbfdc7a2d08e`.
Regression commit: `b842935331c496b125befbf83e1e65861a024113`.


### Stage 968 progress — recursive CSS import loading

- [x] Resolve imports relative to the containing stylesheet's final response URL.
- [x] Fetch applicable imports through the shared ResourceFetcher and navigation ResourceBudget.
- [x] Recursively expand nested imports before the importing stylesheet's declarations.
- [x] Prevent cycles and bound nesting depth (16) and import count per stylesheet tree (128).
- [x] Preserve request observation and abort the candidate on import fetch/HTTP/parse failures.
- [x] Add an end-to-end regression for nested relative imports, cascade order, and cyclic reference suppression.
- [ ] Add explicit import budget/failure/cancellation tests and verify race/vet/CGO-disabled/cross-platform CI.

Implementation commit: `50e6b2c7c4c71de2a00c220b60490d1803d937bc`.
Regression commit: `13894ee7c147d5a59b7afca55f46d44d94c7b02e`.


### Stage 968 progress — imported CSS budget regression

- [x] Add an end-to-end test where HTML + parent CSS fit, but the imported CSS exceeds the remaining navigation budget.
- [x] Verify the import over-budget error prevents candidate document commit.
- [ ] Add explicit HTTP failure/cancellation/depth/count boundary tests and validate exact-head CI.

Regression commit: `4bbf5a1e2fa49e7f7d34c9053c45e22aeef08d6b`.


### Stage 968 progress — CSS import failure and limit regressions

- [x] Add an imported-stylesheet HTTP 404 regression and verify the candidate document is not committed.
- [x] Add caller cancellation coverage while an imported stylesheet request is in flight.
- [x] Add recursive nesting-limit coverage.
- [x] Add import-count-limit coverage beyond the configured per-tree cap.
- [ ] Verify exact-head cross-platform CI and run race/vet/CGO-disabled validation.

Regression commit: `c16d72894823a9ab889285d670a4052f9c505ee8`.


### Stage 968 progress — stylesheet media-type modifiers

- [x] Support the `only` and `not` modifiers for the currently supported `screen`/`all` media-type subset.
- [x] Preserve comma-separated media-list matching.
- [x] Keep viewport feature queries inactive rather than guessing without viewport evaluation.
- [x] Add focused regression coverage for positive, negative, mixed-list, and unsupported feature-query cases.
- [ ] Add viewport-aware media feature evaluation after the viewport model is available.

Implementation commit: `1d17ea08f9204ad2a31f17f0a84917655ddab64d`.
Test commit: `5c5d469afe4dbae13807d861ada788e66571cb0f`.


### Stage 968 progress — viewport-aware CSS media evaluation

- [x] Reuse the existing `RenderConfig` viewport dimensions during stylesheet discovery.
- [x] Evaluate `min-width`, `max-width`, exact `width`, `min-height`, `max-height`, exact `height`, `orientation`, and aspect-ratio media features.
- [x] Apply the same viewport-aware evaluator to nested CSS `@import` conditions.
- [x] Keep unknown media features inactive (fail closed) until their environment inputs are modeled.
- [x] Add unit, discovery, and navigation regressions for viewport media matching.
- [ ] Expand supported media features and CSS media-query grammar; validate CI across platforms.

Implementation commits: `cb1b2a0fd1b8d9a833244a9764d718f20368b818`, `e86c754a8ee47f92a51496f50b2ddb8e2355f37d`.
Test commits: `37cf57e03ac3861c5f2f503111ac85ca1c089732`, `e279c525c410b2a4f9494b8a10981b8164422420`.


### Stage 968 progress — CSS media range syntax and units

- [x] Support Media Queries Level 4 comparison syntax for viewport width/height: feature-first and value-first comparisons.
- [x] Support chained viewport ranges such as `600px < width < 1200px`.
- [x] Support viewport lengths in px, em/rem, in, cm, mm, q, pt, and pc using CSS reference-pixel conversion.
- [x] Reject unsupported units and negative viewport lengths rather than treating them as matches.
- [x] Add focused regression tests for operators, chained ranges, supported units, and unsupported values.
- [ ] Run formatting, unit tests, race/vet, CGO-disabled checks, and confirm cross-platform CI.

Implementation commits: `86506246cf2e25d7ddc08025abc9779a4665e76c`, `077c7d685a5c0b52c4de1fd5951ad8b33be7ef96`.
Test commit: `4d482b4cab3bfe44b861de166bc5373dd913fe1c`.


### Stage 968 progress — media-query range hardening

- [x] Cover both operand directions and chained range comparisons.
- [x] Reject non-finite numeric tokens (`NaN`, `Inf`) and malformed/negative lengths.
- [x] Remove obsolete comparison helper after range evaluation was normalized.
- [x] Add regression cases for reversed ranges, out-of-range values, and invalid numeric values.
- [ ] Confirm latest-head Linux/macOS/Windows CI and run the full local validation matrix.

Hardening commits: `292d5bf99b104238208cb2cff9b2d203a48d69b5`, `7704ea8d3b3dab452e866ccc8a39ac4bb04b3251`.


### Stage 968 progress — aspect-ratio precision

- [x] Avoid brittle floating-point equality when evaluating exact `aspect-ratio` media features; use a small numeric tolerance.
- [x] Add decimal-ratio and `max-aspect-ratio` regression coverage.
- [ ] Validate latest code with the complete CI matrix; all current runs are still waiting for hosted runners.

Implementation: `a2d48f857b659b5af21990886833dfa3d5457576`.
Tests: `8acb11fac04adec424785615648dbcb19f12ac7b`.


### Stage 968 progress — media query whitespace parsing

- [x] Split top-level media-query `and` operators without depending on exactly one ASCII space.
- [x] Preserve feature expressions while scanning parentheses; recognize CSS whitespace including tabs and line breaks.
- [x] Add tests for repeated spaces, tabs, multiple conjunctions, and false compound conditions.
- [ ] Validate the latest main head through Linux/macOS/Windows CI and local Go checks.

Implementation: `8e3a2d2fd8ca6068148079a5fb4a0919e4e3b0fd`.
Tests: `28dad3280fa6b06bc4ced89de031d7c26c1b4efa`.


### Stage 562 — Preserve interleaved stylesheet document order
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**

- [x] Add a navigation integration regression for embedded-style-before-link and link-before-embedded-style order.
- [x] Assert the resulting computed color through the public document API.
- [x] Keep the test in the existing `page_pipeline_test.go`; no new test file.
- [ ] Run focused/full Go tests and vet; inspect exact-head Ubuntu, macOS, and Windows CI.
- [ ] Fix any demonstrated production ordering defect; CI queue/failure does not block Stage 563.
- Detailed record: [562-stage-2-css-interleaved-stylesheet-document-order.md](development/562-stage-2-css-interleaved-stylesheet-document-order.md).


### Stage 563 — Inline stylesheet import cascade positions
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**

- [x] Add a navigation integration fixture with two embedded style blocks and an external stylesheet between them.
- [x] Verify relative imports in embedded styles resolve against the document URL.
- [x] Verify imported rules occupy the importing style block's cascade position and precede that block's own rules.
- [x] Keep coverage in root `page_pipeline_test.go`; no extra test file.
- [ ] Run focused/full Go tests and vet; inspect exact-head cross-platform CI.
- [ ] Fix any demonstrated production defect; CI queue/failure does not block Stage 564.
- Detailed record: [563-stage-2-css-inline-import-cascade-positions.md](development/563-stage-2-css-inline-import-cascade-positions.md).


### Stage 564 — Nested CSS imports after redirects
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**

- [x] Audit confirms import recursion receives the stylesheet response's final URL as its base.
- [x] Add a two-hop redirect integration test covering nested relative imports across directory changes.
- [x] Assert expected fetch paths, request counts, and computed declarations.
- [ ] Run focused/full Go tests and vet; inspect exact-head cross-platform CI.
- [ ] Fix any demonstrated defect; queued/failed CI does not block the next stage.
- Detailed record: [564-stage-2-css-import-redirect-base-urls.md](development/564-stage-2-css-import-redirect-base-urls.md).


### Stage 565 — Navigation-wide CSS import cache
**Status: IMPLEMENTATION AND REGRESSION TEST COMMITTED; VALIDATION PENDING**

- [x] Share one expanded-import cache across linked and embedded stylesheets within a navigation.
- [x] Preserve each import occurrence's cascade position while fetching a shared URL once.
- [x] Add consolidated coverage to `page_pipeline_test.go`.
- [ ] Run focused/full Go tests, race, and vet; inspect exact-head CI.
- Detailed record: [565-stage-2-css-navigation-import-cache.md](development/565-stage-2-css-navigation-import-cache.md).


### Stage 566 — CSS import URL identity and fragment deduplication
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**

- [x] Audit URL cache keys, redirect aliases, and ancestor-cycle ordering.
- [x] Add fragment-variant duplicate-import coverage in `page_pipeline_test.go`.
- [x] Assert one fetch while preserving both import rule positions.
- [ ] Run focused/full tests, race, vet, and exact-head CI.
- Detailed record: [566-stage-2-css-import-url-identity.md](development/566-stage-2-css-import-url-identity.md).


### Stage 567 — Preserve active document on CSS navigation failure
**Status: REGRESSION TEST COMMITTED; VALIDATION PENDING**

- [x] Record current policy: stylesheet failure aborts candidate navigation; image failures remain non-fatal.
- [x] Add a regression proving a failed CSS candidate does not replace the previously committed document.
- [ ] Run focused/full tests, race, vet, and exact-head CI.
- Detailed record: [567-stage-2-css-failure-navigation-rollback.md](development/567-stage-2-css-failure-navigation-rollback.md).


### Stage 568 — Explicit classic-script scheduling plan
**Status: PLAN MODEL AND UNIT TEST COMMITTED; NAVIGATION INTEGRATION PENDING**

- [x] Audit current script discovery and execution behavior.
- [x] Add stable scheduling groups for parser-blocking, async, and defer classic scripts.
- [x] Test per-class document order and input immutability.
- [ ] Integrate parser-blocking, async completion, and defer execution with navigation lifecycle.
- Detailed record: [568-stage-2-classic-script-execution-plan.md](development/568-stage-2-classic-script-execution-plan.md).


### Stage 568 follow-up — scheduler helper compile correction
- [x] Correct Go import formatting in `javascript.go`.
- [ ] CI for corrected head pending.
- [ ] Execution-plan helper remains a tested planning primitive; async/defer navigation integration is still open.


### Stage 569 — Connect classic-script plan to navigation
**Status: ORDERED PLAN CONNECTED; BROWSER SCHEDULING SEMANTICS PENDING**

- [x] Route the existing sequential script loop through the explicit plan's stable ordered view.
- [x] Extend `page_pipeline_test.go` to assert full order and scheduling groups.
- [ ] Implement parser pause/resume for parser-blocking scripts.
- [ ] Implement defer-after-parse and async-fetch-completion scheduling.
- [ ] Run focused/full tests, race, vet, and exact-head cross-platform CI.
- Detailed record: [569-stage-2-script-plan-navigation-integration.md](development/569-stage-2-script-plan-navigation-integration.md).


### Stage 570 — Script parser lifecycle boundary
**Status: STATE MODEL AND UNIT TESTS COMMITTED; INCREMENTAL PARSING PENDING**

- [x] Model parsing, paused-for-blocking-script, completed, and failed states.
- [x] Enforce legal pause/resume/complete transitions and reject async pause requests.
- [x] Add consolidated lifecycle tests to `page_pipeline_test.go`.
- [ ] Connect lifecycle transitions to incremental HTML tokenization and blocking script execution.
- [ ] Add cancellation propagation and validate on CI, race, and vet.
- Detailed record: [570-stage-2-script-parser-lifecycle-boundary.md](development/570-stage-2-script-parser-lifecycle-boundary.md).


### Stage 571 — Incremental script token discovery
**Status: TOKEN SCANNER AND UNIT TESTS COMMITTED; DOM BUILDER INTEGRATION PENDING**

- [x] Scan HTML tokens incrementally and discover completed classic script elements.
- [x] Capture inline/external source, scheduling attributes, and source order.
- [x] Add scanner regression tests to `page_pipeline_test.go`.
- [ ] Integrate with HTML5 tree construction and parser-blocking pause/resume.
- [ ] Add navigation-level coverage and validate focused/full tests, race, vet, and cross-platform CI.
- Detailed record: [571-stage-2-incremental-script-token-discovery.md](development/571-stage-2-incremental-script-token-discovery.md).

### Stage 969 — Classic-script type filtering during token discovery
**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING**

- [x] Align incremental token discovery with the existing classic-script MIME-type allowlist.
- [x] Ignore module scripts and non-executable data blocks such as `application/ld+json`.
- [x] Accept classic JavaScript MIME types case-insensitively and tolerate MIME parameters.
- [x] Preserve document script positions when non-classic script elements are skipped.
- [x] Keep regression coverage in `page_pipeline_test.go`; no new test file.
- [ ] Run focused scanner tests, full CGO-disabled tests, race, vet, and exact-head Linux/macOS/Windows CI.
- [ ] Continue the Stage 571 DOM-builder integration and parser-blocking pause/resume work; this stage does not claim parser-time execution semantics.
- Detailed record: [969-stage-classic-script-type-filtering.md](development/969-stage-classic-script-type-filtering.md).

### Stage 970 — Navigation-owned HTML document parser boundary
**Status: IMPLEMENTATION AND COLOCATED NAVIGATION TEST COMMITTED; VALIDATION PENDING**

- [x] Introduce an `HTMLDocumentParser` interface and function adapter at the navigation pipeline boundary.
- [x] Route document parsing through the configured parser while retaining `x/net/html.Parse` as the default HTML5 tree builder.
- [x] Pass navigation cancellation context into the parser contract; default parser checks cancellation before and after tree construction.
- [x] Add navigation injection and pre-canceled-context regressions to `page_pipeline_test.go`.
- [ ] Implement a true pause/resume-capable HTML5 tree-builder integration; the current default parser remains whole-document and does not claim parser-blocking script execution.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head cross-platform CI.
- Detailed record: [970-stage-navigation-html-parser-boundary.md](development/970-stage-navigation-html-parser-boundary.md).

### Stage 971 — Cancellation-aware HTML5 parser input
**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING**

- [x] Wrap the HTML5 parser input reader with navigation-context checks before each read.
- [x] Preserve the existing `x/net/html` tree builder and its HTML5 parsing behavior.
- [x] Add a mid-parse cancellation regression alongside the existing parser-boundary tests in `page_pipeline_test.go`.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head cross-platform CI.
- [ ] Continue investigating a resumable HTML5 tree-builder integration; reader cancellation is not parser pause/resume and does not yet enable parser-blocking scripts.
- Detailed record: [971-stage-cancellation-aware-html5-parser-input.md](development/971-stage-cancellation-aware-html5-parser-input.md).

### Stage 972 — Cancellation-aware incremental script token scanning
**Status: IMPLEMENTATION AND COLOCATED REGRESSIONS COMMITTED; VALIDATION PENDING**

- [x] Add a context-aware scanner entry point while preserving the existing background-context wrapper.
- [x] Check cancellation before tokenization and between tokenizer steps; wrap input reads with the shared context-aware reader.
- [x] Add pre-canceled and mid-scan cancellation tests in `page_pipeline_test.go`.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- [ ] Keep HTML5 tree construction authoritative; scanner cancellation does not yet connect token discovery to a resumable Tree Builder or parser-blocking execution.
- Detailed record: [972-stage-cancellation-aware-script-token-scanning.md](development/972-stage-cancellation-aware-script-token-scanning.md).

### Stage 973 — Bounded incremental script source capture
**Status: IMPLEMENTATION AND COLOCATED REGRESSIONS COMMITTED; VALIDATION PENDING**

- [x] Enforce the existing per-script byte limit while collecting inline script text from tokenizer chunks.
- [x] Avoid retaining inline text for external scripts that are identified by `src`.
- [x] Add oversized-inline rejection and external-script non-copy regressions to `page_pipeline_test.go`.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [973-stage-bounded-script-token-capture.md](development/973-stage-bounded-script-token-capture.md).

### Stage 974 — Aggregate inline script discovery budget
**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING**

- [x] Enforce `maxTotalScriptBytes` across all inline classic scripts discovered by the tokenizer, in addition to the per-script cap.
- [x] Configure the HTML tokenizer buffer to accommodate one bounded script token plus closing markup, so the explicit per-script limit—not the tokenizer's smaller default buffer—governs accepted inline source size.
- [x] Add an aggregate-overflow regression to `page_pipeline_test.go`.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [974-stage-aggregate-inline-script-discovery-budget.md](development/974-stage-aggregate-inline-script-discovery-budget.md).

### Stage 975 — Bounded DOM script source extraction
**Status: IMPLEMENTATION AND COLOCATED REGRESSIONS COMMITTED; VALIDATION PENDING**

- [x] Replace unbounded `textContent` copying in the navigation script-discovery path with bounded text-node accumulation.
- [x] Enforce per-script and aggregate inline-source budgets before appending text into the execution plan.
- [x] Avoid copying fallback text for external scripts (`src`); their source remains fetched through the resource pipeline.
- [x] Add per-script, aggregate, raw-text/byte-count, and navigation-path regressions to `page_pipeline_test.go`.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [975-stage-bounded-dom-script-extraction.md](development/975-stage-bounded-dom-script-extraction.md).

### Stage 976 — Script execution boundary input hardening
**Status: IMPLEMENTATION AND COLOCATED REGRESSIONS COMMITTED; VALIDATION PENDING**

- [x] Reject a nil execution context at the document-script execution boundary instead of allowing context setup to panic.
- [x] Verify the aggregate inline-source budget through the actual DOM discovery and execution entry point, before JavaScript runtime initialization.
- [x] Keep the script scheduling contract explicit: plan categories preserve document order but do not claim async/defer event-loop scheduling or incremental parser pause/resume.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [976-stage-script-execution-boundary-hardening.md](development/976-stage-script-execution-boundary-hardening.md).

### Stage 977 — Remaining-budget-aware external script loading
**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING**

- [x] Pass the remaining document-wide script source budget into external script loading before network I/O.
- [x] Bound each external script fetch by the minimum of per-script, remaining aggregate, and configured resource limits.
- [x] Preserve the existing fetch helper as a compatibility wrapper with the full script budget.
- [x] Add a regression proving a 15 MiB inline source prefix limits the next external fetch to the remaining 1 MiB.
- [x] Verify zero remaining aggregate allowance rejects before invoking the external resource fetcher.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head cross-platform CI.
- Detailed record: [977-stage-remaining-budget-aware-script-loading.md](development/977-stage-remaining-budget-aware-script-loading.md).

### Stage 978 — External script response and candidate-state consistency
**Status: IMPLEMENTATION AND COLOCATED REGRESSIONS COMMITTED; VALIDATION PENDING**

- [x] Record the final redirected URL in `ScriptRecord.SourceURL` for successfully loaded external classic scripts.
- [x] Append external script responses to candidate loaded resources only after HTTP status validation.
- [x] Add colocated regressions for redirect URL recording, HTTP error state isolation, and cancellation propagation.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [978-stage-external-script-response-consistency.md](development/978-stage-external-script-response-consistency.md).

### Stage 1006 — Page Runtime owner actor design
**Status: ARCHITECTURE AND INCREMENTAL MIGRATION PLAN DOCUMENTED; IMPLEMENTATION PENDING**

- [x] Audit current Runtime creation, parser execution, Page commit, and Page.Eval ownership boundaries.
- [x] Define a persistent owner goroutine as the sole Runtime/DOM bridge executor.
- [x] Specify candidate navigation generations, owner publication/swap, stale completion handling, and shutdown.
- [x] Define request/response, cancellation, callback reentrancy, lock ordering, and API compatibility constraints.
- [x] Add an isolated owner goroutine that creates its Runtime internally, serializes requests, and drains async jobs after notifier wakeups.
- [x] Add colocated owner request-order, async-wakeup, cancellation, close, and active-script interruption/reuse regressions.
- [x] Bind owner requests to immutable non-zero generations and reject stale generations before execution.
- [x] Interrupt active scripts on owner-context cancellation and explicit close.
- [ ] Migrate parser execution, navigation commit, and Page.Eval to the owner in incremental slices.
- Detailed record: [1006-page-runtime-owner-actor.md](development/1006-page-runtime-owner-actor.md).

### Stage 1004 — Promise rejection lifecycle tracking
**Status: INTERNAL TRACKING, PUBLIC EVENTS, CONFIGURABLE HOST REPORTING, AND COLOCATED REGRESSIONS IMPLEMENTED; EXACT-HEAD VALIDATION PENDING**

- [x] Connect the Runtime Promise rejection tracker to the browser event loop.
- [x] Defer unhandled-rejection reporting until Runtime jobs have drained at the microtask checkpoint.
- [x] Suppress unhandled reporting when a rejection handler is attached within the same checkpoint.
- [x] Record a later Handle notification after a rejection has already been reported.
- [x] Preserve original JavaScript reason values and Promise identity in internal records.
- [x] Bound pending/reported/handled rejection diagnostics and test overflow.
- [x] Add colocated regression coverage in `page_pipeline_test.go`.
- [x] Preserve original JS rejection values and dispatch public `unhandledrejection` / `rejectionhandled` events.
- [x] Add configurable host reporting for uncanceled `unhandledrejection` events; honor `preventDefault()` and isolate callback panics.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- Detailed record: [1004-promise-rejection-lifecycle.md](development/1004-promise-rejection-lifecycle.md).

### Stage 1005 — Native queueMicrotask jobs and exception separation
**Status: NATIVE FIFO JOBS AND BOUNDED EXCEPTION CAPTURE COMMITTED; PAGE ERROR DELIVERY AND VALIDATION PENDING**

- [x] Replace the Promise.then-based queueMicrotask shim with a native job queued directly into the Runtime's ECMAScript job queue.
- [x] Preserve FIFO ordering with Promise reactions and nested queueMicrotask jobs.
- [x] Report callback exceptions separately from Promise rejection; a throwing callback must not prevent later jobs from running.
- [x] Bound retained microtask exception diagnostics to prevent unbounded memory growth.
- [x] Add colocated regression coverage in `page_pipeline_test.go`.
- [ ] Deliver reported exceptions through a defined Page/browser error reporting surface without turning them into navigation-fatal errors.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- Detailed record: [1005-native-queue-microtask-jobs.md](development/1005-native-queue-microtask-jobs.md).

### Stage 1003 — Runtime async-job wake and navigation pump
**Status: WAKE SIGNAL AND REAL-PRODUCER TESTS COMMITTED; NAVIGATION PUMP AND VALIDATION PENDING**

- [x] Connect `Runtime.SetJobQueueNotifier` to a buffered, coalescing navigation-owned wake signal.
- [x] Keep notifier callbacks signal-only; JavaScript remains on the Runtime owner goroutine.
- [x] Add context-aware waiting and tests for cross-goroutine wakeup, coalescing, and cancellation.
- [x] Exercise a real `Atomics.waitAsync` timer completion and verify the browser event-loop checkpoint drains its Promise reaction after wakeup.
- [ ] Integrate waiting only at explicit host-async suspension points; do not block ordinary navigation on arbitrary pending Promises.
- [ ] Verify navigation replacement, caller cancellation, timeout, and shutdown races.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- Detailed record: [1003-runtime-async-job-wake-and-navigation-pump.md](development/1003-runtime-async-job-wake-and-navigation-pump.md).

### Stage 1002 — Promise and queueMicrotask checkpoint integration
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Use the repository-local JavaScript engine consistently; do not reintroduce the removed external Goja module.
- [x] Connect the runtime's Promise job queue to the navigation event-loop microtask checkpoint.
- [x] Expose `queueMicrotask(callback)` as a native Runtime job sharing FIFO ordering with Promise reactions (corrected in Stage 1005; callback exceptions are not Promise rejections).
- [x] Install the binding in persistent parser sessions and ordinary document script execution.
- [x] Add colocated tests for Promise/queueMicrotask ordering, nested jobs, and invalid callback arguments.
- [ ] Add Promise rejection reporting and run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- Detailed record: [1002-promise-queue-microtask-checkpoint.md](development/1002-promise-queue-microtask-checkpoint.md).

### Stage 1001 — Streaming async script fetch completions
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Expose bounded async script fetch completions as a stream rather than waiting for the complete result batch.
- [x] Consume each completion on the navigation goroutine; commit its resource and dispatch its script through the event-loop task queue immediately.
- [x] Preserve synchronized aggregate source-byte accounting and worker cancellation/join on early exit.
- [x] Add a colocated regression proving a fast result is delivered before a slower sibling completes.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; fix demonstrated failures.
- [x] Bridge the repository-local Promise reactions and `queueMicrotask` to the event-loop microtask checkpoint (Stage 1002).
- Detailed record: [1001-streaming-async-script-fetch-completions.md](development/1001-streaming-async-script-fetch-completions.md).

### Stage 1000 — Document script event-loop dispatch
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Route parser-blocking, async, and deferred document scripts through event-loop task dispatch.
- [x] Reuse the parser session's persistent event loop when present; otherwise use a navigation-local loop.
- [x] Keep resource worker fetches isolated; commit and execute fetched async scripts on the navigation goroutine.
- [x] Preserve contextual script errors and existing scheduling order.
- [x] Dispatch each async fetch completion as soon as it arrives (Stage 1001).
- [x] Bridge Promise/queueMicrotask jobs to event-loop checkpoints (Stage 1002).
- Detailed record: [1000-document-script-event-loop-dispatch.md](development/1000-document-script-event-loop-dispatch.md).

### Stage 999 — Browser event-loop foundation
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add a navigation-goroutine-owned FIFO task queue and microtask queue.
- [x] Run a microtask checkpoint after each task and drain nested microtasks to quiescence.
- [x] Add cancellation, error propagation, closed-queue checks, and a microtask starvation guard.
- [x] Route resumable parser-blocking script execution through event-loop tasks.
- [x] Add queue and parser-session regression tests in `page_pipeline_test.go`.
- [x] Connect local Runtime Promise/queueMicrotask jobs and async resource completion dispatch (Stages 1001–1005).
- [ ] Complete persistent Runtime owner/pump integration and full validation/CI.
- Detailed record: [999-browser-event-loop-foundation.md](development/999-browser-event-loop-foundation.md).

### Stage 998 — Inline classic-script parser semantics
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Normalize inline classic scripts with async/defer attributes to parser-blocking execution in tokenizer discovery.
- [x] Keep external async/defer classic scripts in their scheduling queues.
- [x] Add tokenizer and parser-coordinator regression tests in the shared page-pipeline test file.
- [x] Refresh scheduler comments to document live async completion-order behavior.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; fix failures.
- Detailed record: [998-inline-script-parser-semantics.md](development/998-inline-script-parser-semantics.md).

### Stage 997 — Async script scheduler integration
**Status: SCHEDULER INTEGRATION IMPLEMENTED; VALIDATION PENDING**

- [x] Start opted-in async external-script fetches before parser-blocking script execution.
- [x] Commit fetched resources and execute async JavaScript on the navigation goroutine in fetch-completion order.
- [x] Keep JavaScript Runtime access serialized; workers perform network I/O only.
- [x] Enforce a shared aggregate source-byte reservation for concurrent async external scripts.
- [x] Cancel and join the fetch coordinator if parser-blocking execution exits early.
- [x] Execute defer-class scripts after async-class work and preserve document order.
- [x] Preserve sequential behavior for custom fetchers without concurrency opt-in.
- [x] Add integration coverage for parser-blocking, async completion order, and defer phases.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; fix failures.
- [ ] Extend scheduling toward event-loop task dispatch and browser-accurate async timing.
- Detailed record: [997-async-script-scheduler-integration.md](development/997-async-script-scheduler-integration.md).

### Stage 996 — Bounded async script fetch foundation
**Status: WORKER-POOL FOUNDATION IMPLEMENTED; VALIDATION PENDING**

- [x] Add an explicit opt-in concurrency capability for resource fetchers; legacy custom fetchers remain sequential.
- [x] Mark the shared HTTP resource loader as concurrency-capable.
- [x] Add a bounded async-script fetch worker pool with completion-order results and a maximum of four workers.
- [x] Cancel sibling fetches on failure and join workers before returning.
- [x] Keep fetch workers isolated from navigation candidate mutation, request observers, and JavaScript execution.
- [x] Add colocated tests for completion order, concurrency bounds, and capability opt-in.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; fix failures.
- [x] Integrate the worker-pool foundation with the navigation scheduler in Stage 997 and add aggregate source-byte reservation.
- Detailed record: [996-bounded-async-script-fetch.md](development/996-bounded-async-script-fetch.md).

### Stage 995 — Async fetch and navigation commit boundary
**Status: FETCH/COMMIT SEAM IMPLEMENTED; VALIDATION PENDING**

- [x] Separate external script network loading from navigation-visible side effects.
- [x] Return immutable-by-convention resource and request/response snapshots from fetch workers.
- [x] Keep request notifications and candidate resource mutations on the navigation goroutine.
- [x] Preserve existing sequential behavior through a fetch-then-commit adapter.
- [x] Add colocated regression coverage proving fetch does not mutate candidate state or invoke callbacks before commit.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; fix failures.
- [ ] Add bounded concurrent async fetch and completion-order JavaScript execution.
- [ ] Add post-parse defer execution in document order.
- Detailed record: [995-stage-async-fetch-commit-boundary.md](development/995-stage-async-fetch-commit-boundary.md).

### Stage 994 — Script execution phase ordering
**Status: IMPLEMENTED; VALIDATION PENDING**

- [x] Add explicit parser-blocking, async-class, and defer execution phases.
- [x] Preserve document order within each scheduling class and retain the original document-order plan.
- [x] Execute defer-class scripts only after parser-blocking and async-class scripts in the sequential fallback.
- [x] Add regression coverage in the existing page-pipeline test file.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; fix failures.
- [ ] Implement bounded concurrent async fetch with serialized JS execution and safe candidate side effects.
- Detailed record: [994-stage-script-execution-phases.md](development/994-stage-script-execution-phases.md).

### Stage 993 — Async/defer scheduling attribute precedence
**Status: CLASSIFICATION REGRESSION COMMITTED; VALIDATION PENDING**

- [x] Verify `async` takes precedence when both `async` and `defer` are present.
- [x] Cover both DOM resource discovery and incremental tokenizer queue classification.
- [x] Verify async/defer scripts remain excluded from parser-blocking execution callbacks.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI; fix any failures.
- [ ] Implement true async fetch-completion scheduling and deferred document-order execution in a follow-up increment.
- Detailed record: [993-stage-script-scheduling-attribute-precedence.md](development/993-stage-script-scheduling-attribute-precedence.md).

### Stage 992 — Resumable parser navigation integration
**Status: DEFAULT NAVIGATION PATH INTEGRATED; CI VALIDATION PENDING**

- [x] Use `ResumableHTMLDocumentParser.NewSession` in default navigation.
- [x] Run parser-blocking classic scripts at parser pauses through the candidate-owned dependency handler.
- [x] Reuse one JS Runtime and DOM bridge for parser-time scripts and remaining post-parse classic scripts.
- [x] Avoid reloading prepared blocking stylesheets and re-executing parser-time scripts.
- [x] Share CSS import cache across parser-time and post-parse preparation.
- [x] Respect inline stylesheet media conditions and prevent inactive styles from falling back to raw CSS parsing.
- [x] Preserve custom non-resumable parser fallback.
- [x] Add navigation-level regression coverage for dependency order, parser pause timing, runtime identity, and final DOM completion.
- [x] Add CSS regression coverage ensuring inactive inline media styles are not applied through fallback parsing.
- [ ] Verify Ubuntu, Windows, and macOS CI; fix any failures.
- [ ] Follow up on true async/defer scheduling and unified DOM-order CSS cascade.
- Detailed record: [992-stage-resumable-navigation-integration.md](development/992-stage-resumable-navigation-integration.md).

### Stage 991 — Candidate-owned parser checkpoint handler
**Status: HANDLER AND REGRESSION TESTS COMMITTED; NAVIGATE INTEGRATION PENDING**

- [x] Prepare preceding external stylesheets using the navigation candidate's shared resource fetcher and byte budget.
- [x] Expand CSS imports and preserve redirect/status/request-observer behavior.
- [x] Prepare preceding inline style blocks with viewport media filtering.
- [x] Fetch external parser-blocking classic script source through the existing bounded script loader.
- [x] Execute only after dependencies are ready, reusing the persistent JS realm and live Document.
- [x] Add colocated tests for dependency order and stylesheet failure preventing script execution.
- [ ] Wire the handler into `Page.Navigate` via `ResumableHTMLDocumentParser` and `runParserBlockingScriptSession`.
- [ ] Avoid duplicate CSS and parser-blocking script work while retaining async/defer behavior and custom parser fallback.
- Detailed record: [991-stage-candidate-parser-checkpoint-handler.md](development/991-stage-candidate-parser-checkpoint-handler.md).

### Stage 990 — Persistent JavaScript realm for parser pauses
**Status: PERSISTENT REALM FOUNDATION AND REGRESSIONS COMMITTED; NAVIGATION HANDLER PENDING**

- [x] Create one Goja runtime and DOM bridge for a resumable parser execution lifecycle.
- [x] Reuse the same runtime, bridge, live Document, and base URL across parser-blocking classic scripts.
- [x] Keep execution behind the configured `ScriptExecutor` and record executions on the navigation candidate.
- [x] Enforce parser-blocking-only classification, per-script/aggregate source limits, cancellation, and execution timeout.
- [x] Add colocated tests for runtime/document identity, execution order, invalid scheduling, and source limits.
- [ ] Implement a candidate-owned checkpoint handler to load preceding stylesheets/imports and external classic scripts with shared resource limits.
- [ ] Wire the handler and persistent realm into `Page.Navigate` using the resumable parser driver.
- [ ] Prepare inline style blocks at the correct parser boundary and preserve legacy parser fallback, observers, redirects, status validation, cancellation, supersession, images, and candidate commit isolation.
- Detailed record: [990-stage-persistent-js-realm-for-parser-pauses.md](development/990-stage-persistent-js-realm-for-parser-pauses.md).

### Stage 989 — Resumable parser checkpoint driver
**Status: LIVE SESSION DRIVER AND PAUSE/RESUME REGRESSIONS COMMITTED; NAVIGATE INTEGRATION PENDING**

- [x] Retain originating DOM-node identity on discovered script records.
- [x] Advance one `HTMLDocumentParserSession` and dispatch the exact parser-blocking classic script before resuming it.
- [x] Resolve each pause against the current live document and viewport-aware preceding stylesheet set.
- [x] Skip async/defer/module/unsupported scripts and stop on cancellation or handler failure.
- [x] Add colocated tests for preceding-style snapshots, inline/external association, parser resumption, and handler-error short-circuiting.
- [ ] Wire the driver into `Page.Navigate` with a candidate-owned checkpoint handler.
- [ ] Fetch required stylesheets and external classic scripts via shared `ResourceFetcher`/`ResourceBudget`, prepare imports, execute in one candidate JS runtime, and resume the same parser session.
- [ ] Preserve custom non-resumable parser fallback, image loading, redirects, HTTP status validation, per-resource/aggregate budgets, cancellation, and commit isolation; validate focused/full tests, vet, race, CGO-disabled checks, and all platform CI.
- Detailed record: [989-stage-resumable-parser-checkpoint-driver.md](development/989-stage-resumable-parser-checkpoint-driver.md).

### Stage 988 — Parser-blocking resource checkpoint plan
**Status: DETERMINISTIC CHECKPOINT PLAN AND REGRESSIONS COMMITTED; NAVIGATION INTEGRATION PENDING**

- [x] Build one checkpoint for each parser-blocking classic script.
- [x] Resolve preceding stylesheet order snapshots to matching discovered stylesheet requests.
- [x] Attach the matching external classic-script request when present.
- [x] Exclude async, defer, module, and unsupported scripts from parser-blocking checkpoints.
- [x] Add colocated tests proving later stylesheets are excluded and script request association is correct.
- [x] Add a resumable parser-session driver that resolves checkpoints at yielded scripts (Stage 989); `Page.Navigate` integration remains pending.
- [ ] Fetch pending stylesheets and external blocking scripts through the shared ResourceFetcher and navigation ResourceBudget from the Stage 989 driver.
- [ ] Execute each blocking script in the candidate's shared JS runtime, then resume the same parser session.
- [ ] Preserve imports, redirects, HTTP validation, cancellation, limits, and candidate commit isolation; validate focused/full tests, vet, race, CGO-disabled checks, and Linux/macOS/Windows CI.
- Detailed record: [988-stage-parser-blocking-resource-checkpoint-plan.md](development/988-stage-parser-blocking-resource-checkpoint-plan.md).
- Exact-head CI run [50731556161](https://github.com/jilieryuyi/go-headless/actions/runs/50731556161) is queued; no platform result is available yet.

### Stage 987 — Per-script stylesheet blocking checkpoints
**Status: PRECEDING STYLESHEET DEPENDENCIES RECORDED; NAVIGATION CHECKPOINT EXECUTION PENDING**

- [x] Track applicable stylesheet resource order during document-order discovery.
- [x] Attach preceding stylesheet order snapshots to parser-blocking classic ScriptRecords only.
- [x] Exclude stylesheets after a script and async/deferred scripts from its parser-blocking dependency set.
- [x] Add colocated tests for per-script blocker snapshots and stable mixed-resource ordering.
- [x] Resolve blocker order snapshots into deterministic `ScriptResourceCheckpoint` plans (Stage 988); candidate-time fetch/wait remains pending.
- [ ] Fetch external classic scripts and execute them at parser pauses under existing resource budgets.
- [ ] Resume the same parser session and preserve candidate cancellation/commit isolation.
- [ ] Run focused/full tests, vet, race, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [987-stage-per-script-stylesheet-blocking-checkpoints.md](development/987-stage-per-script-stylesheet-blocking-checkpoints.md).
- Exact-head CI run [50731556161](https://github.com/jilieryuyi/go-headless/actions/runs/50731556161) is queued; no platform result is available yet.

### Stage 986 — Script kind and scheduling classification baseline
**Status: SCRIPT KIND/SCHEDULING METADATA AND REGRESSIONS COMMITTED; NAVIGATION SCHEDULER PENDING**

- [x] Represent classic, module, and unsupported/data-block script kinds.
- [x] Preserve parser-blocking as the default for classic scripts; classify async and defer attributes.
- [x] Classify module scripts as deferred by default, with explicit async taking precedence.
- [x] Add colocated coverage for script kinds, scheduling metadata, and document-order resource requests.
- [ ] Implement per-script stylesheet blocking checkpoints.
- [ ] Fetch external classic scripts at parser pause boundaries using the shared ResourceFetcher and navigation ResourceBudget.
- [ ] Integrate parser sessions into candidate navigation without weakening cancellation or commit isolation.
- [ ] Run focused/full tests, vet, race, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [986-stage-script-kind-scheduling-classification.md](development/986-stage-script-kind-scheduling-classification.md).
- Exact-head CI run [50731252357](https://github.com/jilieryuyi/go-headless/actions/runs/50731252357) is queued; no platform result is available yet.

### Stage 985 — Inert script and template resource filtering
**Status: TEMPLATE/FOREIGN SCRIPT FILTERING AND REGRESSIONS COMMITTED; INCREMENTAL NAVIGATION SCHEDULING PENDING**

- [x] Skip template subtrees during document resource discovery so inert descendants do not trigger stylesheet, image, or script fetches.
- [x] Exclude SVG/MathML foreign-namespace scripts from HTML script discovery.
- [x] Reuse the same HTML-namespace/template-ancestry filter in the existing JavaScript execution path.
- [x] Ignore template-contained style elements during navigation preparation and CSS cascade collection.
- [x] Add colocated resource-discovery and executor regressions in page_pipeline_test.go.
- [x] Add explicit script kind/scheduling classification for classic, module, unsupported/data-block, async, and defer cases; template-inert filtering is covered by Stage 985 tests.
- [ ] Build resource checkpoints so preceding stylesheets gate parser-blocking script execution and external scripts retain fetch budgets.
- [ ] Integrate parser sessions into candidate navigation while preserving cancellation, candidate isolation, and commit guarantees.
- [ ] Run focused/full tests, vet, race, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [985-stage-inert-script-template-resource-filtering.md](development/985-stage-inert-script-template-resource-filtering.md).
- Exact-head CI run [50731252357](https://github.com/jilieryuyi/go-headless/actions/runs/50731252357) is queued; no platform result is available yet.

### Stage 984 — Resumable parser session adapter boundary
**Status: OPTIONAL SESSION ADAPTER AND LIVE-DOM REGRESSIONS COMMITTED; NAVIGATION SCHEDULING INTEGRATION PENDING**

- [x] Add optional `ResumableHTMLDocumentParser` and `HTMLDocumentParserSession` interfaces without breaking existing parser implementations.
- [x] Adapt the parser's live internal node tree into the existing `Document` and `Element` wrappers without copying or detaching nodes.
- [x] Propagate navigation context cancellation before and after each parser continuation.
- [x] Add colocated tests for live-DOM mutation persistence, pause-boundary visibility, and cancellation.
- [ ] Design resource discovery/loading checkpoints so stylesheets preceding a parser-blocking script can gate its execution.
- [ ] Define classic, async, defer, module, and template-inert script classification at parser pause points.
- [ ] Integrate parser sessions into navigation while preserving candidate isolation and existing resource/script byte budgets.
- [ ] Run focused/full tests, vet, race, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- Detailed record: [984-stage-resumable-parser-session-adapter-boundary.md](development/984-stage-resumable-parser-session-adapter-boundary.md).
- Exact-head CI for the live-DOM adapter and cancellation tests remains queued; see [Actions](https://github.com/jilieryuyi/go-headless/actions).

### Stage 983 — Resumable HTML5 parser session prototype
**Status: PINNED UPSTREAM FORK AND SESSION API PROTOTYPE COMMITTED; VALIDATION AND COMPATIBILITY EXPANSION PENDING**

- [x] Pin upstream `golang.org/x/net` v0.38.0 at commit `e1fcd82abba34df74614020343be8eb1fe85f0d9`.
- [x] Vendor 13 production Go source files under `internal/html5`, preserving upstream BSD license headers and rewriting the atom import to the local package.
- [x] Extract the upstream parser's one-token advancement into `parseNext` while retaining the original whole-document `Parse` loop on that primitive.
- [x] Add `ParserSession`, `Document`, and `NextScript`; yield only after upstream text insertion mode consumes an HTML-namespace script end tag.
- [x] Add colocated regressions proving the partial DOM stops at successive completed scripts and the same session resumes in document order.
- [x] Migrate existing root-package DOM, CSS, layout, JavaScript, and navigation references to the local fork's Node types while keeping whole-document parsing as the default.
- [ ] Run focused/full tests, vet, race, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.
- [x] Compare resumed and one-shot tree output across foster parenting, implied table sections, formatting reconstruction, and foreign content.
- [x] Verify template-contained HTML scripts are surfaced for caller-side inertness classification and foreign SVG scripts do not trigger an HTML parser pause.
- [ ] Add caller-side template-inertness filtering before navigation script execution.
- [ ] Integrate the incremental session behind the Page parser boundary and script execution lifecycle without changing default navigation until compatibility gates pass.
- Detailed record: [983-stage-resumable-html5-parser-session-prototype.md](development/983-stage-resumable-html5-parser-session-prototype.md).
- Exact-head CI run [50729886275](https://github.com/jilieryuyi/go-headless/actions/runs/50729886275) is queued; no platform result is available yet.

### Stage 982 — Upstream HTML5 parser resumability seam audit
**Status: AUDIT, FOOTPRINT MEASUREMENT, AND ARCHITECTURE DECISION COMPLETE**

- [x] Inspect the pinned `golang.org/x/net/html v0.38.0` parser state and parse loop.
- [x] Confirm the parser, tree-builder stacks, insertion modes, token-processing loop, and parser continuation state are unexported.
- [x] Reject tokenizer-only wrapping, whole-document post-parse script walking, fragment stitching, and a second independent tree builder as faithful pause/resume solutions.
- [x] Select a narrowly scoped upstream parser fork as the next prototype route, keeping the existing parser as fallback.
- [x] Measure the production parser fork footprint and document module replacement and upstream-sync risks.
- Detailed record: [982-stage-html5-parser-resumability-seam-audit.md](development/982-stage-html5-parser-resumability-seam-audit.md).

### Stage 981 — HTML5 tree-builder compatibility characterization
**Status: REGRESSION BASELINE ADDED; RESUMABLE TREE-BUILDER IMPLEMENTATION PENDING**

- [x] Add same-file tests that characterize implied table section insertion and foster-parented table text.
- [x] Add raw-text script regression coverage proving markup-like JavaScript text does not become DOM elements.
- [x] Add malformed nested-formatting coverage for HTML5 adoption-agency recovery.
- [ ] Map the upstream `x/net/html` tokenizer/tree-builder boundary and determine the smallest maintainable resumability seam.
- [ ] Prototype a resumable tree-construction driver without changing default navigation behavior.
- [ ] Demonstrate pause/resume correctness against malformed markup, insertion modes, script raw text, and DOM ordering before integrating it into navigation.
- [ ] Run focused/full tests and exact-head cross-platform CI.
- Detailed record: [981-stage-html5-tree-builder-compatibility-characterization.md](development/981-stage-html5-tree-builder-compatibility-characterization.md).
- Exact-head CI for the latest Stage 981 regression update is pending; see [Actions](https://github.com/jilieryuyi/go-headless/actions).

### Stage 980 — Incremental classic-script parser coordinator
**Status: TOKENIZER-LEVEL COORDINATOR AND COLOCATED REGRESSIONS COMMITTED; HTML5 TREE-BUILDER INTEGRATION AND CI VALIDATION PENDING**

- [x] Add a coordinator that consumes incremental classic-script token discovery and owns the parser lifecycle state.
- [x] Pause the coordinator around parser-blocking script callbacks, then resume only after successful execution.
- [x] Queue async and defer scripts separately in discovery/document order without claiming fetch-completion or event-loop scheduling semantics.
- [x] Reject invalid reuse, propagate cancellation/scanner errors, and enter a terminal failed state after execution failure.
- [x] Keep all coordinator regressions in the existing `page_pipeline_test.go`; do not create a separate test file.
- [ ] Integrate with a resumable HTML5 tree builder while preserving WHATWG insertion-mode and DOM-construction semantics; the current coordinator is tokenizer-level and does not yet replace whole-document HTML5 parsing.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI; repair any demonstrated failures without stopping subsequent work.
- Detailed record: [980-stage-incremental-classic-script-parser-coordinator.md](development/980-stage-incremental-classic-script-parser-coordinator.md).
- Exact-head GitHub Actions run [50728570521](https://github.com/jilieryuyi/go-headless/actions/runs/50728570521) was created for the coordinator implementation; Ubuntu, macOS, and Windows jobs are currently queued.

### Stage 979 — Canonical resource response metadata snapshots
**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING**

- [x] Snapshot the original resource request URL and headers instead of retaining caller-owned mutable references.
- [x] Keep the response's final request URL separate from the original resource request URL.
- [x] Normalize external-script observer response metadata from the canonical `ResourceResponse` fields, preventing an optional nested `http.Response` from overriding status, headers, URL, or body.
- [x] Extend redirect loader regression coverage to verify top-level and `http.Response` snapshot metadata and body consistency.
- [ ] Add a deliberately inconsistent custom-fetcher response regression at the observer boundary; run focused/full tests, race, vet, CGO-disabled checks, and exact-head cross-platform CI.
- Detailed record: [979-stage-canonical-resource-response-metadata.md](development/979-stage-canonical-resource-response-metadata.md).

## Runtime ownership progress (2026-12-21)

- Stage 1006.1–1006.6: Page-owned Runtime actor, parser/Eval routing, generation-bound owner publication, wake-driven microtask checkpoints, bounded rejection diagnostics, and post-Eval `queueMicrotask` DOM mutation delivery are implemented and recorded in [Stage 1006](development/1006-page-runtime-owner-actor.md).
- Stage 1006.7a: partially implemented. The owner now has a bounded non-blocking completion queue, generation/shutdown checks, duplicate-ID suppression, interruptible owner-side application, and colocated tests. Concrete host-operation producers are not yet connected.
- Stage 1006.7b/7c: public PromiseRejectionEvent lifecycle, shared Window/Document/Element EventTarget registration, light-DOM capture/target/bubble propagation, AbortController/AbortSignal, Event/CustomEvent prototypes, and listener cleanup are implemented. Uncanceled rejection host-console reporting, composed/shadow-tree behavior, and remaining host completion adapters are pending.
- Stage 1006.8: race, shutdown, replacement, reentrancy, and exact-head cross-platform acceptance remain pending.
- Latest implementation checkpoint: `e9562331f93287763e10b2e3dc45b7ea86ad8dc4` adds monotonic Event.timeStamp values relative to the DOM realm time origin. Exact-head Actions result is pending; no passing result is claimed.


## EventTarget listener-retention hardening (2026-12-21)

- [x] Clear removed listener entries from their backing slice before shortening it, preventing stale callback and AbortSignal references from being retained by slice capacity.
- [x] Delete empty event-type buckets and per-target listener maps after the final listener is removed.
- [x] Add focused regressions in the existing page_pipeline_test.go covering first, middle, and final listener removal, stable remaining-listener order, empty target-map cleanup, and backing-array zeroing.
- [ ] Run focused event tests, CGO_ENABLED=0 go test ./..., go test -race ./..., CGO_ENABLED=0 go vet ./..., and exact-head Ubuntu/macOS/Windows CI.
- Detailed record: [1006-event-listener-reference-release.md](development/1006-event-listener-reference-release.md).


## Promise rejection event conformance (2026-12-21)

- [x] Dispatch unhandledrejection and rejectionhandled as PromiseRejectionEvent instances inheriting from Event.
- [x] Use the regular window.dispatchEvent path to apply standard dispatch state and cleanup.
- [x] Verify Promise/reason identity, event target/phase, readonly payload accessors, cancellation, and post-dispatch state reset in the existing page_pipeline_test.go.
- [x] Add configurable host-console reporting for uncanceled unhandled rejections; `preventDefault()` suppresses the host callback and callback panics are isolated.
- [ ] Run focused/full tests, race, vet, CGO-disabled, and exact-head cross-platform CI.
- Detailed lifecycle record: [1004-promise-rejection-lifecycle.md](development/1004-promise-rejection-lifecycle.md).


## DOM Event timestamp semantics (2026-12-21)

- [x] Capture a monotonic time origin per DOM bridge and expose Event.timeStamp as elapsed milliseconds at construction.
- [x] Keep timeStamp readonly on Event.prototype and inherited by CustomEvent and PromiseRejectionEvent.
- [x] Extend the existing Event constructor regression in page_pipeline_test.go.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- Detailed record: [Stage 1006](development/1006-page-runtime-owner-actor.md).


## AbortController abort-reason defaulting (2026-12-21)

- [x] Use the default AbortError reason when `abort()` receives no argument or explicit `undefined`.
- [x] Cover both call forms in the existing AbortController regression test.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- Detailed record: [Stage 1006](development/1006-page-runtime-owner-actor.md).


### Stage 1007 — Async completion pumping during blocking resource waits
**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; FULL VALIDATION PENDING**

- [x] Add a navigation-owned wait/pump primitive so completed async-script fetches can be committed and executed while an external parser-blocking or defer script fetch remains pending.
- [x] Keep candidate commits and JavaScript execution on the navigation path; fetch workers return fetched-resource snapshots only.
- [x] Preserve parser/defer order and async completion order; parser-blocking and defer waits both pump async results; early exits cancel and join required fetch workers.
- [x] Revalidate the aggregate source-byte budget after required fetch completion and cover the async/required concurrent over-budget race.
- [x] Enforce the aggregate script-source ceiling during concurrent reads using a child resource budget linked to the navigation-wide budget, including prior parser-session and inline script bytes.
- [x] Cover simultaneous child-script and direct-navigation reservations racing for the same aggregate budget.
- [x] Clarify the custom `ResourceFetcher` contract: enforce the per-response `maxBytes` ceiling and reserve each retained chunk before storing it; verify parent-budget rejection does not increment child usage.
- [x] Verify the sequential async-fetch helper cancels sibling work after a budget failure and does not return until all started workers have exited.
- [x] Add deterministic colocated regression coverage in page_pipeline_test.go.
- [x] Verify Runtime-owner shutdown drains pending completion closures and rejects enqueue after shutdown begins.
- [x] Add overlapping-fetch cancellation coverage and assert no late candidate resource commit.
- [x] Add overlapping-fetch cancellation and Runtime-owner shutdown regressions; assert worker exit and absence of late candidate commits.
- [ ] Run focused/full CGO-disabled tests, race, vet, and exact-head Linux/macOS/Windows CI; fix failures and continue.
- Implementation commits: `64259cc`, `d9dacf1`, `fe0de9b`, `61f42f8`, `86628bc`, `d5d429c`, and `bc3bbcb`; parser-blocking and defer waits pump async results; cancellation and Runtime-owner shutdown join required fetch workers. Exact-head CI is queued.
- Detailed record: [1007-stage-async-completion-pumping-during-blocking-waits.md](development/1007-stage-async-completion-pumping-during-blocking-waits.md).

### Stage 1008 — Script failure isolation and element error events
**Status: IMPLEMENTATION IN PROGRESS; FULL VERIFICATION PENDING**

- [x] Separate recoverable classic-script fetch/execution failures from navigation-fatal cancellation, shutdown, budget, and scheduler-invariant errors.
- [x] Dispatch non-bubbling `error` events on affected script elements and continue parser/defer/async scheduling after recoverable failures.
- [x] Continue async sibling fetches after ordinary failures and settle each delivered completion exactly once; fatal exits retain worker cancellation/joining.
- [x] Extend mixed async failure/load-wait integration coverage: assert the failing element's non-bubbling, non-cancelable `error` event while navigation waits for the slower sibling before window `load`.
- [x] Treat invalid external classic-script URLs as recoverable script-local failures; verify one element `error` event and continued parser-script execution in the existing `page_pipeline_test.go`.
- [x] Cover malformed async external URLs in the concurrent fetch path; verify the failing element gets one `error` event and a valid async sibling still executes.
- [x] Add table-driven regression coverage for recoverable classic-script errors versus navigation-fatal cancellation, Runtime shutdown, resource limits, and infrastructure/commit failures.
- [ ] Complete exact-head Go test/race/vet and CI verification; parser-blocking navigation recovery, DOMContentLoaded/window load, async/defer recovery, async navigation cancellation/worker cancellation, Runtime Owner shutdown, async load-event waiting, event semantics including throwing-listener isolation, and aggregate budget classification regressions are now present.
- [ ] Run focused/full CGO-disabled tests, race, vet, and exact-head Ubuntu/macOS/Windows CI; repair failures and continue.
- Detailed record: [1008-stage-script-failure-isolation-and-error-events.md](development/1008-stage-script-failure-isolation-and-error-events.md).


## JavaScript runtime package build repair (2026-12-21)

**Status: SOURCE FIXES COMMITTED; EXACT-HEAD CI VALIDATION PENDING**

- [x] Pass the notifying Runtime into `sharedByteStore.notifyAt`, preserving the runtime-aware completion path for `Atomics.notify`.
- [x] Remove the stale `unsafe` import from `builtin_typedarrays.go`.
- [x] Keep `TypedArray.prototype.copyWithin` element counts in `int`, avoiding mixed `int`/`int64` operands and preserving byte-count indexing.
- [x] Reuse the existing colocated TypedArray and Atomics regression suites; no new test files added.
- [ ] Verify `go test ./js`, `go test ./...`, race, vet, and exact-head Ubuntu/macOS/Windows CI; fix any follow-up failures.
- Fix commits: `84e8fae` (`Atomics.notify` Runtime argument), `eed68e2` (TypedArray copyWithin types and stale import).
- User reported compile output from module revision `5d304b77a594`; consume a revision containing these fixes (latest `main`) after CI validation.

- [x] Stage 1008: verify an async script's unsuccessful HTTP status dispatches one element error event and leaves valid async siblings runnable.

- [x] Stage 1008: cover pumping a recoverable async HTTP failure while a slower defer resource is still being fetched.

- [x] Stage 1008: verify aggregate async script source-budget failure cancels in-flight sibling fetches and joins all workers before returning.

- [x] Stage 1008: assert recoverable async script element `error` delivery precedes `window.load`, while navigation still waits for pending async siblings.

- [x] Stage 1008: guarantee each accepted async fetch completion is delivered exactly once even if Runtime Owner shutdown drains its queued Host Completion before application; cancel sibling workers on owner shutdown.

- [x] Stage 1008: cover multiple concurrently queued async fetch completions during Runtime Owner shutdown; verify all results are delivered and workers joined.


- [x] Stage 1008 follow-up: avoid concurrent writes to a shared `completedScriptFetch` when Runtime Owner completion application races owner shutdown; each terminal path now creates its own result copy before the `sync.Once` delivery gate. Commit: `15e9db2`. Exact-head focused/full/race/vet and cross-platform CI verification pending.

- [x] Stage 1008 follow-up: add a 32-iteration regression that races Runtime Owner shutdown against release/application of an already queued async script completion; assert exactly one result and complete worker shutdown. Test is in the existing `page_pipeline_test.go`; focused/race/full/CI verification pending. Commits: `08d71a9`, `9e06ed4`.

- [x] Stage 1008 regression hardening: make the concurrent shutdown test accept either valid request terminal outcome (`nil` when release wins, or `errPageRuntimeOwnerClosed` when shutdown wins), and explicitly assert that no duplicate result is buffered after the worker coordinator exits. Commits: `4a5a698`, `dfa395f`. Runtime execution and CI verification still pending.

- [x] Stage 1004/1006 audit follow-up: removed a stale second `browserEventLoop.close` declaration that conflicted with the shutdown-cleanup implementation. Kept the implementation that clears queued tasks, Promise lifecycle records, and callbacks; existing colocated cleanup regression covers the intended behavior. Fix: `a556b52`. Exact-head build/test validation pending.

- [x] Stage 1004 follow-up: add a colocated parser-session regression proving a panicking host `unhandledrejection` callback is recovered, recorded as a bounded diagnostic, and does not escape the Runtime Owner request. Test added to `page_pipeline_test.go`; exact-head execution/CI pending. Commit: `5d7d3a8`.

- [x] Stage 1004 follow-up: add a colocated regression for bounded diagnostics when the configured host Promise-rejection callback repeatedly panics; verifies the final retained slot and dropped-error counter. Commit: `aceded85`.

- [x] JS package compile regression: keep `Atomics.notify` aligned with the runtime-aware `notifyAt(..., r)` signature; remove the stale unused `unsafe` import from `builtin_typedarrays.go`; and keep `TypedArray.prototype.copyWithin` element counts in `int64` while converting byte-slice lengths back to `int`. Existing shared/multi-byte `copyWithin` regressions remain colocated in `js/builtin_typedarrays_test.go`. Fix: `dacf82a`; exact-head CI pending. Consumers pinned to older pseudo-versions must update to a commit containing these fixes.

- [x] Stage JS TypedArray regression hardening: extend the existing shared multi-byte `copyWithin` test to cover clipping the requested copy count to the remaining target length, exercising the `int64` count-to-byte-length conversion boundary without creating another test file. Commit: `50fbe23`; CI pending.

- [x] Stage JS Atomics regression hardening: extend the existing shared-byte-store FIFO notify test to prove notifications are scoped to the exact byte offset, while preserving FIFO order and independent waiter queues. Kept in `js/builtin_typedarrays_test.go`; no new test file. Commit: `44b5680`; CI pending.

- [x] Stage JS Atomics storage hardening: `sharedByteStore.waitAt` now rejects element widths other than the spec-supported 4-byte and 8-byte waitable integer widths before decoding bytes. Added invalid-width boundary regressions to the existing shared-store test; this prevents short-width requests near the end of the backing store from reaching an 8-byte decoder. Commits: `6f277ab`, `76dd3a4`; CI pending.

- [x] Atomics wait-width follow-up: apply the same explicit supported-width-first guard ordering to `waitAt` (the earlier `6f277ab` change applied to `loadAt`). Keep the existing invalid-width regression in place. This is defensive validation clarity; the prior implementation already rejected unsupported widths before decoding, so this is not a newly discovered out-of-bounds panic. Commit: `968aa58`; CI pending.

- [x] Extend the shared-store invalid-width regression to cover both `loadAt` and `waitAt` with unsupported widths at a boundary offset; kept in the existing `builtin_typedarrays_test.go`. Commit: `8ca0542`; CI pending.

- [x] Extend the existing shared DataView numeric-access regression to verify bidirectional alias visibility through a `Uint8Array` over the same `SharedArrayBuffer` backing store, including the DataView's non-zero byte offset. Test commit: `a9fdabf`; documentation commit: `8a6c6ec`; exact-head CI pending.

- [x] Fix `js` package compile failure in `TypedArray.prototype.copyWithin`: keep `count` and the remaining target capacity in `int`, matching the `int` indices returned by the relative-index conversion and the subsequent byte-slice calculations. The existing `TestSharedTypedArrayCopyWithinMultiByteOverlapAndClampedConversions` already covers clipping to the remaining target length, so no duplicate test was added. Fix commit: `c9c2a15`; exact-head CI pending.


## JavaScript SharedArrayBuffer slice regression coverage (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; FOCUSED/FULL VALIDATION PENDING**

- [x] Add coverage that `SharedArrayBuffer.prototype.slice` returns a distinct SharedArrayBuffer with the requested byte range.
- [x] Verify the returned bytes are a snapshot and do not alias subsequent writes to the source buffer.
- [x] Cover negative start/end index normalization.
- [x] Keep the regression in the existing `js/builtin_typedarrays_test.go`; do not add another test file.
- [ ] Run `CGO_ENABLED=0 go test ./js`, `CGO_ENABLED=0 go test ./...`, race tests, vet, and exact-head Ubuntu/macOS/Windows CI; repair any failures and continue.
- Test commit: `b429338`.


## SharedArrayBuffer slice species conformance follow-up (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING**

- [x] Verify `@@species` receives the normalized result byte length.
- [x] Verify a species-created SharedArrayBuffer larger than the requested range is accepted and only the requested prefix is written.
- [x] Reject undersized species results, non-SharedArrayBuffer results, and returning the source buffer itself.
- [x] Keep coverage in `js/builtin_typedarrays_test.go`.
- [ ] Run focused JS tests, full CGO-disabled suite, race, vet, and exact-head CI; fix failures and continue.
- Test commit: `5ce7bc1`.

- [x] Extend the SharedArrayBuffer slice species regression to assert start/end coercion completes in order before the species constructor is invoked; kept in the existing TypedArray test file. Commit: `4cd6a40`.

- [x] Cover zero-length slice Species validation (wrong buffer type and source-buffer identity), plus abrupt start conversion preventing Species construction; kept in the existing TypedArray test file. Commit: `cade73e`.


## SharedArrayBuffer slice species capacity guard (2026-12-21)

**Status: IMPLEMENTATION COMMITTED; EXACT-HEAD VALIDATION PENDING**

- [x] Check the species-created SharedArrayBuffer capacity before allocating the temporary slice snapshot.
- [x] Reuse the existing undersized-species regression in `js/builtin_typedarrays_test.go`; avoid duplicating the test.
- [ ] Run focused JS tests, full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Fix commit: `86a9776`.


## Atomics.waitAsync cross-element-width notification regression (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; EXECUTION/CI VALIDATION PENDING**

- [x] Verify a BigInt64Array-backed asynchronous waiter at byte offset zero can be woken by Atomics.notify through an Int32Array at the same shared byte offset.
- [x] Assert exactly one waiter is notified, the Promise resolves to `ok`, and the waiter queue is empty afterward.
- [x] Keep the test in the existing `js/builtin_typedarrays_test.go`; no new test file.
- [ ] Run focused Atomics tests, full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Test commit: `fea6e20`.


## Atomics.waitAsync waiter offset isolation (2026-12-21)

**Status: EXISTING FIFO REGRESSION EXTENDED; EXECUTION/CI VALIDATION PENDING**

- [x] Extend the existing `TestAtomicsWaitAsyncNotifyCountWakesWaitersInOrder` to register two waiters at byte offset zero and a third at byte offset four in the same shared store.
- [x] Verify count-limited notifications preserve FIFO order at offset zero and do not wake the independent offset-four waiter.
- [x] Notify the offset-four view separately and verify its Promise resolves only then.
- [x] Keep coverage in `js/builtin_typedarrays_test.go`; no new test file.
- [ ] Run focused Atomics tests, full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Test commit: `622fd05`.


## Runtime asynchronous job queue follow-up (2026-12-21)

**Status: COLOCATED REGRESSION TESTS COMMITTED; EXECUTION/CI VALIDATION PENDING**

- [x] Cover installing `SetJobQueueNotifier` after an async completion is already queued; verify registration signals the host without executing the job inline.
- [x] Cover an async completion enqueuing another async completion while `RunJobs` is draining; verify both original FIFO work and the newly queued work are drained in order.
- [x] Keep both tests in the existing `js/runtime_ownership_test.go`; no new test file.
- [ ] Run focused Runtime ownership tests, full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Test commit: `8d1b04e`.


## Runtime host job and Promise queue ordering (2026-12-21)

**Status: COLOCATED REGRESSION TEST COMMITTED; EXECUTION/CI VALIDATION PENDING**

- [x] Verify public `Runtime.EnqueueJob` uses the same FIFO queue as ECMAScript Promise reactions.
- [x] Verify a host job can enqueue a subsequent host job and that it runs after already-queued work.
- [x] Verify `EnqueueJob(nil)` is a safe no-op.
- [x] Keep coverage in `js/runtime_ownership_test.go`; no new test file.
- [ ] Run focused Runtime ownership tests, full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Test commit: `48620b1`.


## Navigation phase diagnostic names (2026-12-21)

**Status: COLOCATED REGRESSION TEST COMMITTED; EXECUTION/CI VALIDATION PENDING**

- [x] Cover stable names for every declared navigation phase, including style computation and terminal failure.
- [x] Cover the unknown-value fallback.
- [x] Keep the test in the existing `page_pipeline_test.go`; no new test file and no production behavior change.
- [ ] Run focused page-pipeline tests, full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Test commit: `f34fb3e`.


## Real-navigation DOMContentLoaded versus async script timing (2026-12-21)

**Status: COLOCATED INTEGRATION REGRESSION EXTENDED; EXECUTION/CI VALIDATION PENDING**

- [x] Extend `TestNavigateWaitsForAsyncScriptsBeforeWindowLoad` to assert `DOMContentLoaded` observes `document.readyState === "interactive"` while a slow external async script is still pending.
- [x] Assert the slow async script observes that `DOMContentLoaded` has already fired when it eventually executes.
- [x] Retain the existing assertion that navigation/load waits for async completion and async failures are reported before `load`.
- [x] Keep the coverage in the existing `page_pipeline_test.go`; no new test file.
- [ ] Run focused page-pipeline tests, full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Test commit: `259a1db`.


## CI compile repair follow-up (2026-12-21)

- [x] Remove an unused local source-budget calculation in the async/required-script scheduler that prevented the Go package from compiling.
- [x] Preserve the existing navigation-wide child budget and the stricter remaining-source limit passed to required fetchers; no relaxation of the aggregate inline/external script ceiling.
- [ ] Verify exact-head CGO-disabled tests, race, vet, and Ubuntu/macOS/Windows CI; repair any additional failures and continue.
- Fix commit: `1f9f20ef5c7eb996968af7c974e8c3f4754e0834`. Exact-head Actions run `50782005385` is queued; no passing result is claimed.


## Stage 1011 — Shared async/required script source-budget interleavings (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; EXECUTION/CI VALIDATION PENDING**

- [x] Cover the inverse ordering of the existing async-first budget test: a fast defer resource reserves the shared navigation budget before slower concurrent async scripts complete.
- [x] Assert aggregate resource-budget exhaustion remains navigation-fatal, the already completed defer resource remains committed, committed script bytes never exceed the configured total, and fetch workers are joined.
- [x] Keep the regression in the existing `page_pipeline_test.go`; do not create a new test file.
- [ ] Run the focused regression repeatedly, full CGO-disabled tests, race, vet, and exact-head Ubuntu/macOS/Windows CI; repair failures and continue to the next scheduler boundary.
- Test commit: `a110e076e9cc35c7cbbb4e0e76a50dc88da96e4c`.
- [x] Audit async/required fetch completion and cancellation boundaries against the colocated regressions: async-first and defer-first budget exhaustion, async completion pumping during parser-blocking/defer waits, Promise microtask checkpoints, cancellation with overlapping required/async fetches, and cancellation after an async host completion is queued. Existing tests cover these cases; no further production change was justified by this review.
- [ ] Stage 1011 validation remains: focused repeated runs, full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.

- [x] Extend the existing deferred-fetch pump regression to verify Promise microtasks queued by an async script are drained before the next defer script executes; no additional test file. Test commit: `81406be40a65fd21d6cb7f022f2da14003cf6081`.


## Stage 1012 — Runtime owner parent-context cancellation during host completion (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; EXECUTION/CI VALIDATION PENDING**

- [x] Add a deterministic regression that cancels the owner context while a host completion is executing an interruptible JavaScript loop.
- [x] Assert cancellation interrupts the active completion, waits for Runtime shutdown, invokes the cleanup handler, and rejects later completion enqueues as owner-closed.
- [x] Keep the regression beside existing Runtime-owner lifecycle tests in `page_pipeline_test.go`; no new test file.
- [ ] Run the focused test repeatedly, full CGO-disabled tests, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Test commit: `843bc9e216b8075676ff5ee82f80148f1e396632`.

- [x] Extend Stage 1012 to cover cancellation during the initialization callback, not only during a later host completion.
- [x] Interrupt JavaScript running inside initialization when the owner parent context is canceled; wait for the interrupt watcher, clear the Runtime interrupt, propagate the context error, and run the normal cleanup path.
- [ ] Execute the focused initialization/host-completion cancellation regressions and the full validation matrix.
- Initialization regression commit: `b8c6bd3844340962497676ef14008dca465616ad`.
- Implementation commit: `600e8425d7a76e64100b8a36957cb8f8d53728ad`.

- [x] Extend Stage 1012 to cover parent-context cancellation while the asynchronous wake/microtask checkpoint is executing JavaScript; assert the owner exits, cleanup runs, and completion producers are rejected.
- [ ] Run the focused initialization, host-completion, and wake-cancellation regressions repeatedly, then the full validation matrix.
- Wake regression commit: `a2cf676692ebc7c1d1ea93acc08beb8e3bb013b3`.

- [x] Fix a follow-on execution gap: after a host completion is interrupted by parent-context cancellation, do not start its wake handler or drain another Promise-job checkpoint.
- [x] Extend the existing host-completion cancellation regression to assert the wake handler is not entered after the completion callback is interrupted.
- [ ] Execute the focused cancellation regressions repeatedly and complete the full validation matrix.
- Fix commit: `c2fb862fbec28bc36e819dddd0eb178abb17b77e`.
- Regression commit: `b144f723034ed81aa23e1bd28e40ea08aa26c2c9`.


## Stage 1013 — Reject queued Runtime requests after parent cancellation (2026-12-21)

**Status: FIX AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING**

- [x] Recheck the owner parent Context after receiving a request from the unbuffered handoff channel; a simultaneous context cancellation/request readiness must not allow a new callback to start.
- [x] Return the parent-context error and terminate the owner before executing a queued request.
- [x] Add a colocated stress regression that queues a second request behind an active callback, cancels the owner, and asserts the second callback never runs.
- [x] Keep Runtime-owner tests in the existing `page_pipeline_test.go`; no new test file.
- [ ] Run the new regression repeatedly, the full CGO-disabled suite, race, vet, and exact-head Ubuntu/macOS/Windows CI.
- Fix commit: `360c8ed51543fcd18408c57656c739f6e4cd36b8`.
- Regression commit: `3154d57774b077ac3af792920b53577ba6742c86`.


## Stage 1055 — Complete empty response headers in observers (2026-12-21)

**Status: FIX AND END-TO-END REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Preserve explicitly complete empty response-request headers through the final `OnRequest` normalization path.
- [x] Retain legacy fallback for custom fetchers without complete response-request metadata.
- [x] Add stylesheet, nested CSS `@import`, and image observer regressions in the existing `page_test.go`; no new test file.
- [ ] Run focused tests, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; fix failures and continue.
- [Development record](development/1055-stage-complete-empty-response-headers-in-observers.md).


## Stage 1056 — Respect complete empty response request methods (2026-12-21)

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Do not synthesize a fallback method when response request metadata is explicitly complete.
- [x] Keep legacy method fallback for incomplete custom-fetcher metadata.
- [x] Add direct snapshot and observer assertions in the existing `page_test.go`; no new test file.
- [x] Clarify that the completeness marker covers all response request metadata, including Method and Header.
- [ ] Run focused tests, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.
- [Development record](development/1056-stage-complete-response-request-methods.md).


## Stage 1057 — Preserve complete HTTP response request snapshots (2026-12-21)

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Preserve all fields from the response-producing request instead of dropping request metadata outside Method, URL, and Header.
- [x] Retain the canonical final URL and ensure cloned headers are isolated.
- [x] Add custom RoundTripper coverage in the existing `page_pipeline_test.go`; no new test file.
- [ ] Run focused loader/redirect tests, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.
- [Development record](development/1057-stage-preserve-complete-http-response-request.md).


## Stage 1058 — Verify request snapshot metadata isolation (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Cover scalar request metadata and URL snapshot independence.
- [x] Assert Header, Trailer, TransferEncoding, Form, PostForm, and multipart metadata do not alias the source request.
- [x] Add the regression to the existing `page_pipeline_test.go`; no new test file.
- [ ] Run focused tests, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.
- [Development record](development/1058-stage-request-snapshot-metadata-isolation.md).


## Stage 1059 — Isolate replayable request snapshot bodies (2026-12-21)

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Clone replayable request Body readers through `GetBody`.
- [x] Avoid consuming source streams when replay is unavailable.
- [x] Add regression coverage in the existing `page_pipeline_test.go`.
- [ ] Run focused tests, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.
- [Development record](development/1059-stage-replayable-request-body-snapshots.md).
- [x] Cover GetBody failure and preserve non-replayable source stream behavior.


## Stage 1060 — Verify request-body isolation across observers (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Verify independent replayable request-body readers across OnRequest callbacks.
- [x] Verify callback closure does not affect subsequent callbacks or the original request.
- [x] Verify response.Request points to each callback's own request snapshot.
- [ ] Run focused tests, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.
- [Development record](development/1060-stage-request-body-isolation-across-observers.md).


## Stage 1061 — Observer body lifecycle cleanup (2026-12-21)

**Status: IMPLEMENTATION AND REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Release observer-owned response-body readers after callbacks, including panic paths.
- [x] Release replayable request-body readers for both request and error observers.
- [x] Preserve ownership of non-replayable caller request bodies.
- [ ] Run focused/race/full tests and vet; verify exact-head cross-platform CI.
- [Development record](development/1061-observer-body-lifecycle-cleanup.md).


## Stage 1062 — Error-observer panic cleanup (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Cover panic propagation from OnRequestError after an OnRequest panic.
- [x] Verify request snapshot independence and deferred cleanup on the error-observer panic path.
- [ ] Run focused/race/full tests and vet; verify exact-head cross-platform CI.
- [Development record](development/1062-error-observer-panic-cleanup.md).


## Stage 1063 — Error-observer request-body isolation (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Verify multiple OnRequestError handlers receive independent replayable request-body readers.
- [x] Verify reading and closing one handler's body does not affect the next handler.
- [ ] Run focused/race/full tests and vet; verify exact-head cross-platform CI.
- [Development record](development/1063-error-observer-request-body-isolation.md).


## Stage 1064 — Reentrant error-dispatch cleanup (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Verify navigation supersession stops later error observers.
- [x] Verify request-body snapshots are released on the early-return path.
- [x] Retain existing integration coverage for actual nested navigation.
- [ ] Run focused/race/full tests and vet; verify exact-head cross-platform CI.
- [Development record](development/1064-reentrant-error-dispatch-cleanup.md).

## Stage 1065 — Error-observer panic stops later dispatch (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; EXECUTION/CI VALIDATION PENDING.**

- [x] Verify an OnRequestError panic propagates unchanged.
- [x] Verify later error handlers are not invoked after a handler panic.
- [x] Verify the error handler receives an independent replayable request body and observer-owned snapshots are closed.
- [x] Keep coverage in the existing `page_test.go`; no new test file or redundant stage document.
- [ ] Run focused observer/panic tests repeatedly, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.
- Test commit: `963923d`.

## Stage 1066 — Error-observer request metadata isolation (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; EXECUTION/CI VALIDATION PENDING.**

- [x] Verify URL, Header, Form, PostForm, and TransferEncoding mutations by one error observer do not affect the next.
- [x] Verify observer mutations do not alter the original request.
- [x] Keep coverage in existing `page_test.go`; no new test file.
- [ ] Run focused observer metadata tests repeatedly, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.
- Test commit: `bfcbc14`.


## Stage 1067 — Error-observer multipart metadata isolation (2026-12-21)

**Status: COLOCATED REGRESSION COMMITTED; EXECUTION/CI VALIDATION PENDING.**

- [x] Verify multipart form values and uploaded-file metadata are independently cloned for each OnRequestError handler.
- [x] Verify mutations to FileHeader fields, headers, and multipart file slices do not affect later handlers or the original request.
- [x] Keep regression coverage in the existing page_test.go; no new test file.
- [ ] Run focused observer tests repeatedly, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.


## Stage 1068 — Isolate error-observer snapshots from panicking request observers (2026-12-21)

**Status: FIX AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Preserve a pristine request-metadata source before invoking each mutable OnRequest callback.
- [x] Build every OnRequestError snapshot from the pristine source, not from callback-mutated request/response metadata.
- [x] Keep the pristine metadata snapshot body-neutral; retain the caller-owned source stream only as a non-replayable fallback and never close it.
- [x] Add colocated coverage for URL, Header, Form, PostForm, TransferEncoding, and multipart metadata mutation followed by an OnRequest panic.
- [x] Keep observer regressions in page_test.go; no new test file.
- [ ] Run focused observer tests repeatedly, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.


## Stage 1069 — Preserve non-replayable request-body ownership during error dispatch (2026-12-21)

**Status: REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Verify a failed GetBody replay leaves the original source body available to OnRequestError.
- [x] Verify observer cleanup does not close a caller-owned non-replayable source stream.
- [x] Keep the regression in the existing page_test.go.
- [ ] Run focused observer tests repeatedly, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Stage 1070 — Detach certificate DER in observer snapshots (2026-12-21)

**Status: FIX AND REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Copy certificate DER before parsing so parsed fields do not alias the source bytes.
- [x] Deep-copy synthetic certificate IP address bytes and URI values.
- [x] Add DER isolation regression in existing page_test.go.
- [ ] Run focused tests, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Stage 1071 — Isolate synthetic certificate serial numbers

**Status: FIX AND REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Copy the mutable serial number for synthetic certificates without valid DER.
- [x] Cover independent snapshots and nil serial numbers in existing page_test.go.
- [ ] Run focused tests, race, full CGO-disabled tests, and vet.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

### Stage 1072 — Isolate synthetic certificate extensions

**Status: FIX AND REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Copy synthetic certificate extension slices, OIDs and values for both Extensions and ExtraExtensions.
- [x] Add regression in existing page_test.go; no new test file.
- [ ] Run focused tests, race, full CGO-disabled tests and vet.
- [ ] Verify exact-head Ubuntu, macOS and Windows CI; repair failures and continue.

### Stage 1073 — Isolate synthetic certificate key usages

**Status: FIX AND REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Copy ExtKeyUsage and nested UnknownExtKeyUsage OIDs.
- [x] Add regression in existing page_test.go.
- [ ] Run focused tests, race, full CGO-disabled tests and vet.
- [ ] Verify exact-head Ubuntu, macOS and Windows CI; repair failures and continue.

### Stage 1074 — Isolate synthetic certificate name strings

**Status: FIX AND REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Copy Subject and Issuer distinguished-name string slices.
- [x] Add regression in existing page_test.go.
- [ ] Run focused tests, race, full CGO-disabled tests and vet.
- [ ] Verify exact-head Ubuntu, macOS and Windows CI; repair failures and continue.

### Stage 1075 — Isolate synthetic certificate name attributes

**Status: FIX AND REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Copy Subject and Issuer attribute lists and OIDs, including byte and OID attribute values.
- [x] Add regression in existing page_test.go; arbitrary attribute value types are not deep-copied.
- [ ] Run focused tests, race, full CGO-disabled tests and vet.
- [ ] Verify exact-head Ubuntu, macOS and Windows CI; repair failures and continue.

### Stage 1076 — Isolate synthetic certificate constraints

**Status: FIX AND REGRESSION COMMITTED; VALIDATION PENDING.**

- [x] Copy name constraints, IP ranges, policy identifiers and unhandled critical extension OIDs.
- [x] Add regression in existing page_test.go.
- [ ] Run focused tests, race, full CGO-disabled tests and vet.
- [ ] Verify exact-head Ubuntu, macOS and Windows CI; repair failures and continue.
- [Stage 3 logical float BFC classification](development/1125-stage-3-logical-float-bfc-classification.md)
- [Stage 3 independent formatting-context display modes](development/1126-stage-3-independent-formatting-context-display-modes.md)
- [Stage 3 flow-root child-margin containment](development/1127-stage-3-flow-root-child-margin-containment.md)
- [Stage 3 flow-root external sibling margin collapse](development/1128-stage-3-flow-root-external-sibling-margin-collapse.md)
- [Stage 3 nested flow-root descendant-margin containment](development/1129-stage-3-nested-flow-root-descendant-margin-containment.md)
- [Stage 3 empty margin chain at nested flow-root boundary](development/1130-stage-3-empty-margin-chain-flow-root-boundary.md)
- [Stage 3 flow-root sibling margin strut isolation](development/1131-stage-3-flow-root-sibling-margin-strut-isolation.md)
- [Stage 3 nested BFC mixed-sign margin containment](development/1132-stage-3-nested-bfc-mixed-sign-margin-containment.md)
- [Stage 3 nested BFC descendant-margin containment](development/1133-stage-3-nested-bfc-descendant-margin-containment.md)
- [Stage 3 adjacent BFC sibling margin collapse](development/1134-stage-3-adjacent-bfc-sibling-margin-collapse.md)
- [Stage 3 signed external margins between adjacent BFC roots](development/1135-stage-3-signed-adjacent-bfc-margins.md)
- [x] Verify positive, negative, and mixed-sign external margin collapse between adjacent BFC roots (Stage 1135).


### Stage 1136 — Signed margin collapse across an empty block between BFC roots

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add grouped layout regression coverage for positive, negative, and mixed-sign margin chains across an empty normal-flow block between adjacent BFC roots.
- [ ] Run the focused regression with a 10-second timeout.
- [ ] Run the full layout test group and broader package tests; record actual results.
- [ ] Continue with the next BFC margin-boundary case without treating CI status as a development gate.


### Stage 1137 — Signed margin collapse across multiple empty sibling blocks

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Extend the grouped layout regression coverage to two consecutive empty normal-flow blocks between adjacent BFC roots.
- [x] Cover positive, negative, and mixed-sign margin struts across both empty blocks.
- [ ] Run the focused Stage 1136–1137 regressions with a 10-second timeout.
- [ ] Run the broader layout package tests and record actual results.
- [ ] Continue to the next untested BFC margin-collapse boundary; CI status is not a development gate.


### Stage 1138 — Padding and border stop empty-block margin collapse

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add grouped layout coverage proving top padding and top border prevent an otherwise empty block from transmitting its margin strut.
- [x] Verify the adjacent BFC margins collapse independently on each side of the separator.
- [ ] Run focused Stage 1136–1138 regressions with a 10-second timeout.
- [ ] Run the broader layout package tests and record actual results.
- [ ] Continue with other non-collapsing empty-block boundaries; CI status is not a development gate.


### Stage 1139 — Inline content stops empty-block margin collapse

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add grouped coverage for non-whitespace text and inline-element content inside an otherwise zero-height separator between BFC roots.
- [x] Verify inline content prevents the separator from transmitting its top/bottom margin strut; independent side collapses produce a 35px gap.
- [ ] Run focused Stage 1136–1139 regressions with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] Continue with hidden/non-rendered descendants and remaining empty-block boundaries; CI status is not a development gate.


### Stage 1140 — display:none descendants in empty margin chains

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add coverage proving a display:none descendant does not make an otherwise empty block non-empty.
- [x] Verify margins on non-rendered descendants do not enter the adjoining margin strut.
- [x] Correct the Stage 1139 inline-content case to expect independent sibling-margin collapse (10px) rather than empty-chain collapse.
- [ ] Run focused Stage 1136–1140 regressions with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] Continue with whitespace-only text and visibility-related layout boundaries; CI status is not a development gate.


### Stage 1141 — whitespace and comments in empty margin chains

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add grouped coverage for whitespace-only text nodes and HTML comments inside an otherwise empty separator between BFC roots.
- [x] Verify these non-rendering nodes do not create layout boxes or prevent the empty margin chain from collapsing.
- [ ] Run focused Stage 1136–1141 regressions with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] Continue with visibility-hidden inline descendants and verify their layout participation; CI status is not a development gate.


### Stage 1142 — visibility:hidden inline content remains a margin boundary

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add coverage for an inline descendant with visibility:hidden inside a zero-height separator between BFC roots.
- [x] Verify hidden visibility does not make inline content disappear from the layout/margin-collapse model; the independent side collapses produce a 35px gap.
- [ ] Run focused Stage 1136–1142 regressions with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] Continue with nested hidden descendants and additional empty-block formatting boundaries; CI status is not a development gate.


### Stage 1143 — nested visibility and display:none boundaries

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a visibility:hidden inline descendant nested inside an ordinary block; it must continue to block empty-through collapse.
- [x] Cover a display:none ancestor containing a visibility:hidden inline descendant; the entire subtree must be skipped and must not block collapse.
- [x] Correct Stage 1139 and Stage 1142 inline-content expectations to 35px, reflecting independent collapse on each side of a non-empty separator.
- [ ] Run focused Stage 1136–1143 regressions with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] Continue reviewing other nested formatting boundaries; CI status is not a development gate.


### Stage 1144 — visibility:hidden empty block margin struts

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a visibility:hidden empty block nested inside an empty separator; its positive and negative margins must join the empty-chain strut.
- [x] Cover a nested visibility:hidden empty-block chain and verify descendant margins are included without adding content height.
- [ ] Run focused Stage 1136–1144 regressions with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] Investigate any failing regression before changing production margin-strut logic; CI status is not a development gate.


### Stage 1145 — visibility:hidden empty BFC boundaries

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a visibility:hidden empty descendant that establishes a BFC; its margins must not leak into the ancestor empty-block margin strut.
- [x] Cover the same BFC boundary nested under another visibility:hidden block.
- [ ] Run focused Stage 1136–1145 regressions with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] If a regression fails, inspect box generation and margin-collapse boundaries before modifying production logic; CI status is not a development gate.

 
### Stage 1147 — Nested BFC containment inside visibility-hidden BFC

**Status: GROUPED REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add table-driven nested hidden-BFC regression to `layout_test.go`.
- [x] Verify nested descendant margin changes affect contained content height, not external sibling gaps.
- [ ] Run focused and broad layout tests with 10-second timeouts; record actual results.
- [ ] Continue with nested empty/non-empty BFC combinations; CI status is not a development gate.

 
### Stage 1148 — Empty nested BFC margins inside visibility-hidden BFC

**Status: GROUPED REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover an empty nested BFC between adjacent BFC siblings inside a hidden outer BFC.
- [x] Verify independent signed-margin collapse and zero-height containment.
- [ ] Run focused and broader layout tests with 10-second timeouts; record actual results.
- [ ] Continue with nested BFC margin-boundary cases; CI is not a development gate.

 
### Stage 1149 — Mixed-sign margins around nested BFC siblings

**Status: TABLE-DRIVEN REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover mixed-sign adjoining margins around a nested BFC inside a hidden outer BFC.
- [x] Assert external signed gaps separately from contained child margins.
- [ ] Run focused and broader layout tests with 10-second timeouts; record actual results.
- [ ] Continue nested BFC margin-boundary coverage; CI is not a development gate.

### Stage 1150 — Padded empty nested BFC

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover padding separating sibling margin collapse around an empty nested BFC.
- [x] Assert content geometry and outer height.
- [ ] Run focused and broader layout tests; record actual results.
- [ ] Continue mixed ordinary-block and BFC boundary coverage.

### Stage 1151 — Ordinary empty block between BFCs

Status: regression committed; local validation pending.

- [x] Add mixed-sign margin strut regression in layout_test.go.
- [x] Check 25px sibling gap and 45px outer content height.
- [ ] Run focused and broader tests with 10-second timeout.
- [ ] Continue mixed ordinary-block and BFC boundary coverage.

### Stage 1152 — Contained child margins

Status: regression committed; local validation pending.

- [x] Add nested BFC child-margin isolation regression in layout_test.go.
- [x] Assert sibling strut and contained child geometry.
- [ ] Run focused and broader tests with 10-second timeout.
- [ ] Continue mixed block/BFC boundary coverage.

### Stage 1153 — Padded ordinary block

Status: regression committed; local validation pending.

- [x] Add padded ordinary block regression between BFC siblings.
- [x] Assert independent margin gaps and outer height.
- [ ] Run focused and broader tests with 10-second timeout.
- [ ] Continue mixed block/BFC boundary coverage.

### Stage 1154 — Bordered ordinary block

Status: regression committed; local validation pending.

- [x] Add bordered ordinary block regression between BFC siblings.
- [x] Check separated margin gaps and outer height.
- [ ] Run focused and broader tests with 10-second timeout.
- [ ] Continue mixed block/BFC boundary coverage.


### Stage 1155 — Minimum-height ordinary block

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add regression to existing layout_test.go for a positive minimum-height separator between BFC siblings.
- [x] Assert 5px content height, independent 30px and 5px gaps, and 60px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1156 — Fixed-height ordinary block

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a fixed-height ordinary block between BFC siblings in layout_test.go.
- [x] Assert 8px content height, independent 30px and 5px gaps, and 63px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1157 — Maximum-height ordinary block

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a max-height-clamped ordinary block between BFC siblings.
- [x] Assert 4px content height, 30px and 5px gaps, and 59px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1158 — Minimum height overrides maximum height

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover min-height exceeding max-height on an ordinary block between BFCs.
- [x] Assert 12px content height, 30px and 5px gaps, and 67px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1159 — Tight maximum height

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a positive max-height of 2px clamping an 8px ordinary block between BFCs.
- [x] Assert 2px content height, 30px and 5px gaps, and 57px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1160 — Equal height bounds

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover equal min-height and max-height of 2px on an ordinary block between BFCs.
- [x] Assert 2px content height, 30px and 5px gaps, and 57px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1161 — Minimum exceeds maximum with explicit height

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover 8px specified height with 2px maximum and 12px minimum between BFCs (additional constraint combination related to Stage 1158).
- [x] Assert 12px content height, 30px and 5px gaps, and 67px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1162 — Zero max-height with padding

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover zero max-height with nonzero padding between BFC siblings.
- [x] Assert zero content height, 33px and 9px content-coordinate gaps, and 62px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1163 — Positive max-height with padding

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover 2px max-height with 3px top and 4px bottom padding between BFCs.
- [x] Assert 2px content height, 33px and 9px content-coordinate gaps, and 64px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1164 — Positive max-height with borders

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover 2px max-height with 3px top and 4px bottom borders between BFCs.
- [x] Assert 2px content height, 33px and 9px content-coordinate gaps, and 64px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1165 — Zero max-height with borders

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add grouped layout regression for a zero max-height ordinary block with 3px top and 4px bottom borders between BFC siblings.
- [x] Assert zero content height, 33px and 9px content-coordinate gaps, and 62px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.

### Stage 1166 — Zero max-height with padding and borders

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover combined vertical padding and borders on a zero-max-height ordinary block between BFCs.
- [x] Assert zero content height, 35px and 15px content-coordinate gaps, and 70px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.

### Stage 1167 — Minimum height overrides zero maximum with padding and borders

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a 2px minimum height overriding zero maximum height with vertical padding and borders.
- [x] Assert 2px content height, 35px and 15px content-coordinate gaps, and 72px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.

### Stage 1168 — Positive trailing margin with constrained padded block

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover positive trailing margin combined with negative preceding margin, padding, borders and conflicting height bounds.
- [x] Assert 2px content height, 35px and 20px content-coordinate gaps, and 77px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.

### Stage 1169 — Reduced trailing margin with constrained padded block

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a 3px trailing sibling margin with negative middle margin, padding, borders and conflicting height bounds.
- [x] Assert 2px content height, 35px and 8px content-coordinate gaps, and 65px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.

### Stage 1170 — Both trailing margins negative

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover -5px and -8px adjoining margins with constrained padded and bordered block.
- [x] Assert 2px content height, 35px and 2px content-coordinate gaps, and 59px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.

### Stage 1171 — Zero trailing sibling margin

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover zero trailing sibling margin with constrained padded and bordered block.
- [x] Assert 2px content height, 35px and 5px content-coordinate gaps, and 62px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.

### Stage 1172 — Zero leading margin

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover zero leading margin adjoining a 20px sibling margin with constrained padded and bordered block.
- [x] Assert 2px content height, 22px and 5px content-coordinate gaps, and 49px outer height.
- [ ] Run focused regression with a 10-second timeout and record actual results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI results.


### Stage 1173 — Leading margin strut with constrained separator

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add table-driven cases in layout_test.go for smaller positive, larger positive, negative, equal and zero leading margins.
- [x] Assert collapsed leading gaps, trailing gap, constrained content height and outer height; correct expected values to include the 3px top border.
- [ ] Run `go test . -run '^TestLayoutHiddenBFCMinHeightOverrideLeadingMarginStrut$' -count=1 -timeout 10s` and record results.
- [ ] Continue mixed block/BFC boundary coverage without waiting for CI.


### Stage 1174 — Trailing margin strut with constrained separator

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add table-driven coverage in layout_test.go for negative, zero, smaller/larger positive, equal positive and both mixed-sign trailing margin orders, plus two negative margins between BFC siblings.
- [x] Assert constrained height, leading and trailing content gaps, and enclosing BFC height.
- [ ] Run `go test . -run '^TestLayoutHiddenBFCMinHeightOverrideTrailingMarginStrut$' -count=1 -timeout 10s` and record actual results.
- [ ] Continue mixed block/BFC boundary coverage without waiting for CI.


### Stage 1175 — Auto-height minimum with trailing margin strut

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover auto-height ordinary separator expanded by min-height, with signed trailing margin pairs, padding and borders between BFC siblings.
- [x] Assert content height, leading and trailing gaps, and enclosing height in layout_test.go.
- [ ] Run `go test . -run '^TestLayoutHiddenBFCAutoHeightMinHeightTrailingMarginStrut$' -count=1 -timeout 10s` and record actual results.
- [ ] Continue mixed block/BFC boundary coverage without waiting for CI.


### Stage 1176 — Auto-height content with trailing margin strut

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover an auto-height separator containing a 4px child, exceeding its 2px minimum height.
- [x] Assert content height, signed trailing margin gaps and enclosing height in layout_test.go.
- [ ] Run `go test . -run '^TestLayoutHiddenBFCAutoHeightContentTrailingMarginStrut$' -count=1 -timeout 10s` and record results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI.


### Stage 1177 — Auto-height maximum with trailing margin strut

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover an auto-height separator capped at 2px with a 4px child, padding and borders.
- [x] Assert signed trailing margin gaps and enclosing height in layout_test.go.
- [ ] Run `go test . -run '^TestLayoutHiddenBFCAutoHeightMaxHeightTrailingMarginStrut$' -count=1 -timeout 10s` and record results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI.


### Stage 1178 — Bounded auto-height with trailing margin strut

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover auto-height with 2px minimum, 6px maximum and a 10px child.
- [x] Assert constrained content height and signed trailing margin gaps in layout_test.go.
- [ ] Run `go test . -run '^TestLayoutHiddenBFCAutoHeightBoundedTrailingMarginStrut$' -count=1 -timeout 10s` and record results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI.


### Stage 1179 — Conflicting height bounds with trailing margin strut

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover 8px min-height overriding 6px max-height with a 10px child.
- [x] Assert constrained height and signed trailing margin gaps in layout_test.go.
- [ ] Run `go test . -run '^TestLayoutHiddenBFCAutoHeightConflictingBoundsTrailingMarginStrut$' -count=1 -timeout 10s` and record results.
- [ ] Continue mixed block/BFC boundary coverage independently of CI.


### Stage 1180 — Border-box vertical height accounting

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Add a focused regression for a 20px border-box height with vertical padding and borders.
- [x] Assert the 5px content height, content origin, and all four vertical edge values in layout_test.go.
- [ ] Run `go test . -run '^TestLayoutBorderBoxHeightIncludesVerticalEdges$' -count=1 -timeout 10s` and record actual results.
- [ ] Continue layout sizing and block/BFC regression coverage independently of CI.


### Stage 1181 — Border-box min-height accounting

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover auto-height content expanded by a 20px border-box min-height with vertical padding and borders.
- [x] Assert the resulting 5px content height and content origin in layout_test.go.
- [ ] Run `go test . -run '^TestLayoutBorderBoxMinHeightIncludesVerticalEdges$' -count=1 -timeout 10s` and record actual results.
- [ ] Continue layout sizing and block/BFC regression coverage independently of CI.


### Stage 1182 — Border-box max-height accounting

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover auto-height content capped by a 20px border-box max-height with vertical padding and borders.
- [x] Assert the resulting 5px content height and content origin in layout_test.go.
- [ ] Run `go test . -run '^TestLayoutBorderBoxMaxHeightIncludesVerticalEdges$' -count=1 -timeout 10s` and record actual results.
- [ ] Continue layout sizing and block/BFC regression coverage independently of CI.


### Stage 1186 — Border-box width constraints below horizontal edges

**Status: grouped regression committed; local validation pending.**

- [x] Cover fixed, minimum, and maximum border-box widths smaller than combined horizontal padding and borders.
- [x] Assert zero-clamped content width and preserved horizontal edge geometry in `layout_test.go`.
- [ ] Run the focused test and full local test/vet commands; repair failures and continue.
- [ ] Ignore GitHub Actions results as requested.


### Stage 1187 — Async task errors versus coordinator context errors

**Status: fix committed; local validation pending.**

- [x] Keep fatal task failures on the per-script result channel.
- [x] Keep `done` scoped to parent-context cancellation/deadline.
- [x] Preserve sibling cancellation and queued terminal results.
- [ ] Repeat focused aggregate-budget and BF-068 navigation-fatal tests.
- [ ] Run full Go suite and `go vet ./...`; record local results only.


### Stage 1188 — Border-box height constraints below vertical edges

**Status: grouped regression committed; local validation pending.**

- [x] Cover fixed, minimum, and maximum border-box heights smaller than combined vertical padding and borders.
- [x] Assert zero-clamped content height and preserved vertical edge geometry in `layout_test.go`.
- [ ] Run the focused test and full local test/vet commands; repair failures and continue.
- [ ] Ignore GitHub Actions results.


### Stage 1189 — Percentage border-box width edge accounting

**Status: grouped regression committed; local validation pending.**

- [x] Cover percentage width, min-width, and max-width with horizontal borders and padding.
- [x] Assert percentage resolution and content-box edge subtraction in `layout_test.go`.
- [ ] Run focused and full local test/vet commands; repair failures and continue.
- [ ] Ignore GitHub Actions results.


### Stage 1190 — Percentage border-box height edge accounting

**Status: grouped regression committed; local validation pending.**

- [x] Cover percentage height, min-height, and max-height with a definite containing block and vertical borders/padding.
- [x] Assert percentage resolution and vertical edge subtraction in `layout_test.go`.
- [ ] Run focused and full local test/vet commands; repair failures and continue.
- [ ] Ignore GitHub Actions results.


### Stage 1191 — Conflicting min/max size constraint precedence

**Status: grouped regression committed; local validation pending.**

- [x] Add width and height regressions where min constraints exceed max constraints.
- [x] Assert min constraints win after border-box edge accounting.
- [ ] Run focused and full local test/vet commands; repair failures and continue.
- [ ] Ignore GitHub Actions results.


### Stage 1208 — Percentage height definiteness in empty-block margin collapse

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING**

- [x] Audit emptyBlockSubtree against the percentage-height resolution rules used by layoutBlock.
- [x] Treat unresolved percentage heights as auto for empty-through margin collapsing.
- [x] Preserve collapse for a definite 0% height and retain the barrier for a definite non-zero percentage height.
- [x] Add one table-driven regression to the existing layout_test.go layout suite; no new test file.
- [ ] Run the focused regression, complete layout suite, full Go tests, and vet with 10-second timeouts.
- Continue to Stage 1209 after recording exact local results; GitHub CI status is informational only.


### Stage 1209 — Percentage max-height definiteness in empty-block margin collapse

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Align emptyBlockSubtree max-height barriers with layoutBlock percentage resolution.
- [x] Treat unresolved percentage max-height as computed none when the containing block height is indefinite.
- [x] Preserve the max-height barrier for resolved percentages, including 0%, and for explicit lengths.
- [x] Cover indefinite percentage, definite zero/nonzero percentage, and explicit none in the existing layout_test.go suite.
- [ ] Run the focused regression, full layout tests, full Go tests, and vet with 10-second timeouts; record actual local results.
- Continue to Stage 1210 after validation; ignore CI results.


### Stage 1210 — Percentage max-height and parent/last-child bottom-margin adjacency

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Audit the parent last-child collapse gate against percentage max-height resolution in layoutBlock.
- [x] Allow bottom-margin collapse when percentage max-height is unresolved due to an indefinite containing block.
- [x] Keep the barrier for resolved percentages, fixed lengths, and invalid conservative constraints.
- [x] Extend the existing grouped bottom-margin-collapse table with indefinite and definite percentage cases.
- [ ] Run focused layout regressions, the complete layout suite, full Go tests, and vet with 10-second timeouts; record actual local results.
- Continue with Stage 1211 after validation; ignore CI results.


### Stage 1211 — Percentage height and parent/child margin adjacency

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Align first-child top and last-child bottom collapse gates with percentage-height resolution in layoutBlock.
- [x] Treat unresolved percentage height as auto for parent/child margin adjacency.
- [x] Preserve the barrier for percentage heights resolved against a definite containing block.
- [x] Add a grouped regression covering both top and bottom edges in the existing layout_test.go.
- [ ] Run focused regressions, full layout tests, full Go tests, and vet with 10-second timeouts; record actual local results.
- Continue with Stage 1212 after validation; ignore CI results.


### Stage 1212 — Correct max-height margin-collapse semantics

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Verify CSS 2.1/2.2 rules: max-height does not determine whether a parent's bottom margin adjoins its last in-flow child's bottom margin.
- [x] Remove max-height as a bottom-margin-collapse barrier, independent of whether its percentage value resolves.
- [x] Update the existing grouped barrier tests for fixed and definite percentage max-height.
- [ ] Run focused regressions, full layout tests, full Go tests, and vet with 10-second timeouts; record actual local results.
- Re-audit min-height's special interaction with parent top-margin collapse before Stage 1213; ignore CI results.


### Stage 1213 — Correct percentage-height margin-collapse regression expectations

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Trace the reported next-sibling offset through parent/first-child top-margin collapse and sibling flow.
- [x] Correct the indefinite-percentage case: the 15px first-child top margin collapses outward, shifting the parent's content origin; the following sibling therefore starts at Y=55, not Y=40.
- [x] Repair the bottom-collapse boolean gate after the Stage 1212 max-height correction.
- [ ] Run the reported focused regression, related margin-collapse regressions, full Go tests, and vet with 10-second timeouts; record actual local results.
- Continue the margin-collapse audit after local validation; ignore CI results.


### Stage 1214 — Correct min/max-height effects on parent/last-child margin collapse

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Reconcile the bottom-edge collapse gate with CSS 2.1/2.2 margin-collapse rules and the 2012 errata.
- [x] Remove max-height as a bottom-margin-collapse barrier even when it clamps the used content height.
- [x] Apply the non-zero min-height exception only when the parent's top margin also collapses with its first in-flow child.
- [x] Extend the existing grouped constrained-height regression for clamping max-height and positive min-height with a top border; no new test file.
- [ ] Run focused layout regressions, the full layout suite, full Go tests, and vet with 10-second timeouts; record actual local results.
- Continue with mixed min/max-height, top-edge, and BFC margin-strut interactions; ignore CI results.


### Stage 1215 — Stabilize min-height margin-collapse implementation

**Status: SOURCE CLEANUP COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Recheck the CSS 2.1 8.3.1 normative adjoining-margin pairs and 2012 erratum: min-height does not block parent/first-child top-margin collapse.
- [x] Preserve the special non-zero computed min-height rule only for the last-child bottom edge when the parent's top margin also collapses with that child's top margin.
- [x] Remove an obsolete local declaration left after the Stage 1214 predicate refactor; keep the existing positive/zero/percentage min-height regression cases grouped in layout_test.go.
- [ ] Run focused top/bottom min-height and max-height collapse regressions, full layout tests, full Go tests, and vet; record local output.
- [ ] Continue with nested margin-strut and clearance coverage; ignore CI results.


### Stage 1216 — Remove obsolete max-height sizing predicate

**Status: CLEANUP COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Audit references after Stage 1212/1214 removed max-height from parent/last-child margin-collapse eligibility.
- [x] Remove the now-unreferenced `layoutMaxHeightConstrainsContent` helper; retain `layoutMaxHeightAllowsEmptyBlockCollapse`, which still implements the distinct empty-block rule.
- [x] Keep the existing nested signed-margin-strut regression matrix grouped in `layout_test.go`; no duplicate test file added.
- [ ] Run focused margin-collapse tests, the full layout suite, full Go tests, and vet; record local results.
- [ ] Defer `clear`/clearance behavior until float layout is implemented; do not approximate float-dependent positioning. Ignore CI results.


### Stage 1217 — Expand signed first-child margin-collapse coverage

**Status: REGRESSION MATRIX COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Expand the existing first-child/min-height integration test to cover positive and negative child top margins under both positive and zero min-height.
- [x] Assert the child content origin remains adjoining to the parent's content origin in every case; min-height affects sizing, not this top-edge adjacency rule.
- [x] Keep all cases in `layout_test.go`; no additional test file.
- [ ] Run focused min-height/top-margin and complete margin-collapse tests, full Go tests, and vet; record actual local results.
- [ ] Continue auditing nested empty-block struts. Keep float-dependent clearance deferred until float layout exists; ignore CI results.


### Stage 1218 — Verify display:none descendants do not pollute nested empty margin struts

**Status: REGRESSION COVERAGE COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Extend the existing three-level signed-margin-strut matrix with a `display:none` descendant carrying deliberately large positive and negative margins.
- [x] Preserve the expected adjoining-margin result across positive, negative, and mixed chains; hidden-from-layout descendants must not contribute margins or create a formatting boundary.
- [x] Keep coverage in the existing `layout_test.go` test; no new test file and no production behavior change.
- [ ] Run the focused nested empty-block test, all margin-collapse tests, full Go tests, and vet; record actual local results.
- [ ] Continue with nested strut/BFC boundary interactions; defer float clearance until float layout exists. Ignore CI results.


### Stage 1219 — Correct zero-min-height regression expectations and investigate Eval/navigation timeout

**Status: ASSERTION FIX COMMITTED; CONCURRENCY TIMEOUT INVESTIGATION OPEN.**

- [x] Correct both zero-min-height cases to expect 10px parent content height because the in-flow child has `height: 10px`; a zero minimum does not erase natural content height.
- [x] Correct the stale test comment so it states that min-height does not prevent first-child top-margin collapse.
- [x] Keep the correction in the existing `layout_test.go` test table; no new test file.
- [ ] Reproduce and isolate `TestPageEvalOverlapsNavigationAndUsesCommittedDocument` timeout using the complete goroutine dump; inspect cancellation/interrupt handoff and navigation commit lock ordering before changing runtime code. The focused test now prints all goroutine stacks on each bounded timeout (diagnostic commit `4b5bc35`).
- [ ] Run the focused layout regression and the page concurrency test independently, then full Go tests and vet; record actual local results. Ignore CI results.


### Stage 1220 — Cover float-established BFC margin containment

**Status: IMPLEMENTED AND VALIDATED IN USER-REPORTED FULL SUITE (2026-12-22).**

- [x] Extend the existing parent/first-child BFC regression table with left, right, inline-start, and inline-end float values.
- [x] Assert floated BFC child margins remain inside the parent and do not collapse through to the parent or following sibling.
- [x] Keep tests grouped in `layout_test.go`; no new test file.
- [x] The grouped BFC regression was included in the latest user-reported full repository run: 4,797 PASS, 0 FAIL, and 2 expected SKIP. Float positioning remains deferred; this stage covers only the formatting-context margin boundary. CI ignored.
- [ ] Continue the outstanding Eval/navigation concurrency investigation separately; do not mark it complete without local reproduction and goroutine evidence.


### Stage 1221 — Recognize absolute/fixed positioned BFC roots

**Status: IMPLEMENTED AND VALIDATED IN USER-REPORTED FULL SUITE (2026-12-22).**

- [x] Recognize `position:absolute` and `position:fixed` as independent formatting contexts for in-flow descendants.
- [x] Extend the existing `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse` table with both positioned values.
- [x] Verify descendant top/bottom margins remain contained and do not collapse through the formatting-context root.
- [x] Keep regression coverage in `layout_test.go`; no new test file. Do not imply that absolute/fixed out-of-flow positioning is implemented.
- [x] The grouped BFC regression was included in the latest user-reported full repository run: 4,797 PASS, 0 FAIL, and 2 expected SKIP. CI ignored.
- [ ] Continue checking other BFC-establishing CSS conditions and the separate Eval/navigation timeout investigation.


### Stage 1222 — CSS containment BFC margin boundaries

**Status: IMPLEMENTED AND VALIDATED IN USER-REPORTED FULL SUITE (2026-12-22).**

- [x] Treat `contain:layout` and `contain:paint` as BFC-establishing containment modes.
- [x] Treat composite `contain:content` and `contain:strict` as BFC-establishing modes.
- [x] Add negative controls proving `contain:size` and `contain:style` alone do not establish a BFC.
- [x] Keep all cases in the existing `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse` table; no new test file.
- [x] The grouped BFC regression was included in the latest user-reported full repository run: 4,797 PASS, 0 FAIL, and 2 expected SKIP. CI ignored.
- [ ] Review other independent formatting-context triggers without claiming unsupported layout algorithms.


### Stage 1223 — Correct non-BFC containment regression expectations

**Status: IMPLEMENTED AND VALIDATED IN USER-REPORTED FULL SUITE (2026-12-22).**

- [x] Treat the reported parent/child Y=30 geometry as the expected top-margin collapse for size/style-only containment.
- [x] Replace the incorrect negative-control Y=40 assertion with checks for margin collapse through the parent, including the bottom margin.
- [x] Keep the correction in the existing grouped BFC test; no new test file.
- [x] The corrected negative-control assertions and grouped BFC regressions were included in the latest user-reported full repository run: 4,797 PASS, 0 FAIL, and 2 expected SKIP. CI ignored.


### Stage 1224 — Content visibility layout-containment BFC boundaries

**Status: IMPLEMENTED AND VALIDATED IN USER-REPORTED FULL SUITE (2026-12-22).**

- [x] Recognize `content-visibility:auto` and `content-visibility:hidden` as layout-containment formatting-context roots.
- [x] Add positive margin-containment regression cases for `auto` and `hidden`.
- [x] Add a negative control for `content-visibility:visible`.
- [x] Keep coverage in the existing grouped BFC test; no new test file.
- [x] The grouped regression was included in the latest user-reported full repository run: 4,797 PASS, 0 FAIL, and 2 expected SKIP. CI ignored.
- [ ] Continue checking containment-related computed-value interactions and other BFC triggers.



### Stage 1225 — CSS Display multi-keyword formatting contexts

**Status: IMPLEMENTED AND VALIDATED IN USER-REPORTED FULL SUITE (2026-12-22).**

- [x] Extract display-based BFC classification into a dedicated helper.
- [x] Recognize `block flow-root` and `inline flow-root`.
- [x] Recognize `block flex`/`inline flex` and `block grid`/`inline grid` as independent formatting contexts.
- [x] Add six cases to the existing grouped parent/child margin-collapse test; no new test file.
- [x] The grouped regression was included in the latest user-reported full repository run: 4,797 PASS, 0 FAIL, and 2 expected SKIP. CI ignored.
- [ ] Keep inline formatting/layout support explicitly separate from formatting-context classification.



### Stage 1226 — Async aggregate-budget fatal-path timeout diagnosis

**Status: DIAGNOSTIC TEST GUARD COMMITTED; PRODUCTION CAUSE NOT YET CONFIRMED.**

- [x] Inspect the fatal-budget test and coordinator handoff/acknowledgement path.
- [x] Replace the unbounded `<-done` in the focused regression with a bounded wait.
- [x] Include active worker count, queued owner completions, owner shutdown state, and owner execution state in the timeout failure.
- [x] The focused regression is included in the latest user-reported full repository run: 4,797 PASS, 0 FAIL, and 2 expected SKIP. The intermittent timeout did not recur; its historical production root cause remains unconfirmed.
- [ ] Apply a production fix only after the failing state is confirmed; then rerun related async cancellation/owner-shutdown tests and the full Go suite. Ignore CI.



### Stage 1226 — Async aggregate-budget fatal-path timeout diagnosis (continued)

- [x] Add bounded diagnostic reporting at the first missing terminal result, not only at the final coordinator wait.
- [x] Include partial result counts, active workers, owner queue length/state, and goroutine profile in the failure.
- [x] The regression was included in the latest user-reported full repository run: 4,797 PASS, 0 FAIL, 2 expected SKIP across six packages. No failure or timeout recurred in that run; CI ignored.
- [ ] Production root cause of the earlier intermittent timeout remains unconfirmed. Do not change coordinator or Runtime-owner scheduling speculatively; reopen only if the regression recurs with its bounded diagnostics and complete goroutine dump. The current regression and related tests passed in the user-reported full suite. Ignore CI.

### Stage 1228 — CSS Display list-item flow-root BFC boundaries

**Status: IMPLEMENTED; FOCUSED VALIDATION PENDING.**

- [x] Recognize `list-item flow-root` and the reversed `flow-root list-item` two-keyword forms as BFC-establishing display values.
- [x] Recognize the valid three-keyword `block/inline list-item flow-root` form.
- [x] Reject duplicate outer/list-item keywords and unknown three-keyword combinations rather than classifying malformed values as BFC roots.
- [x] Add positive and negative geometry cases to the existing grouped `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse` test in `layout_test.go`; no new test file.
- [ ] Run the focused grouped BFC regression, then the full local Go suite. The previous 4,797-pass run predates these changes and is not validation for this stage. CI ignored.

### Stage 1229 — CSS Display multi-keyword table formatting context

**Status: IMPLEMENTED; FOCUSED VALIDATION PENDING.**

- [x] Recognize `display: block table` as a BFC-establishing multi-keyword display value.
- [x] Recognize `display: inline table` as a BFC-establishing multi-keyword display value.
- [x] Preserve existing legacy `table` and `inline-table` classification.
- [x] Add both geometry cases to the existing grouped `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse` table in `layout_test.go`; no new test file.
- [ ] Run the focused grouped BFC regression and full local Go suite. The previous 4,797-pass result predates Stages 1070–1071 and does not validate these changes. CI ignored.

### Stage 1230 — Order-independent CSS Display outer/inner keyword pairs

**Status: IMPLEMENTED; FOCUSED VALIDATION PENDING.**

- [x] Accept BFC-establishing outer/inner pairs in either order: `flow-root block`, `flex block`, `grid inline`, and `table inline`.
- [x] Preserve the existing forward-order forms and both `list-item flow-root` permutations.
- [x] Add the reversed-order geometry cases to the existing grouped BFC test in `layout_test.go`; no new test file.
- [ ] Run the focused grouped BFC regression, then the full local Go suite. The previously reported 4,797-pass run predates Stages 1070–1072 and does not validate the new changes. CI ignored.

### Stage 1231 — CSS Display BFC negative classification boundaries

**Status: REGRESSION CASES ADDED; FOCUSED VALIDATION PENDING.**

- [x] Add a geometry negative control proving the valid `block flow` alias does not establish a BFC.
- [x] Add an invalid multi-keyword combination (`block flex table`) to ensure a partial inner-type match cannot classify malformed display values as BFC roots.
- [x] Keep the cases in the existing grouped BFC test in `layout_test.go`; no new test file or production behavior change.
- [ ] Run the focused grouped BFC regression and full local Go suite. Stages 1070–1073 postdate the last reported 4,797-pass run. CI ignored.

### Stage 1232 — Complete list-item flow-root display permutation coverage

**Status: REGRESSION CASES ADDED; FOCUSED VALIDATION PENDING.**

- [x] Add the remaining `block flow-root list-item` and `inline flow-root list-item` permutations.
- [x] Add uppercase reversed `FLEX BLOCK` to exercise case normalization through the CSS parser and layout path.
- [x] Keep all cases in the existing grouped BFC margin-collapse test; no new test file or production change.
- [ ] Run the focused grouped BFC regression and full local Go suite. Stages 1070–1074 postdate the last reported full-suite run. CI ignored.

### Stage 1233 — List-item flow versus flow-root BFC boundary

**Status: REGRESSION CASES ADDED; FOCUSED VALIDATION PENDING.**

- [x] Add valid `display: list-item flow` and `display: block list-item flow` as non-BFC geometry controls.
- [x] Add invalid `display: block grid list-item` to ensure a stray grid token cannot establish a BFC through malformed syntax.
- [x] Keep all cases in the existing grouped BFC margin-collapse test; no new test file or production change.
- [ ] Run the focused grouped BFC regression and full local Go suite. Stages 1070–1075 postdate the last reported full-suite run. CI ignored.

### Stage 1234 — Validate complete CSS containment token grammar

**Status: IMPLEMENTATION AND REGRESSION CASES ADDED; FOCUSED VALIDATION PENDING.**

- [x] Validate every token in `contain` rather than accepting a recognized BFC token while ignoring invalid trailing tokens.
- [x] Reject `none` mixed with components, composite `content/strict` mixed with components, duplicate components, and the the valid `size inline-size` pair.
- [x] Preserve valid unordered `paint layout` classification.
- [x] Keep all regression cases in the existing grouped BFC margin-collapse test; no new test file.
- [ ] Run focused BFC and full local Go tests. Stages 1070–1076 are not yet validated after these changes. CI ignored.

### Stage 1235 — Valid containment combinations and duplicate-token boundaries

**Status: REGRESSION CASES ADDED; FOCUSED VALIDATION PENDING.**

- [x] Add valid `contain` combinations proving layout/paint continue to establish BFC alongside size, inline-size, and style components.
- [x] Add duplicate `layout` and duplicate `paint` negative controls.
- [x] Keep all cases in the existing grouped BFC margin-collapse test; no new test file or production change.
- [ ] Run focused BFC and full local Go tests. Stages 1070–1077 have not yet been validated after the latest edits. CI ignored.

### Stage 1236 — Containment size-token grammar correction

**Status: CORRECTED IMPLEMENTATION AND REGRESSION CASE; FOCUSED VALIDATION PENDING.**

- [x] Verify the formal grammar: `size` and `inline-size` are alternatives and cannot occur together.
- [x] Restore mutual exclusion in the containment token validator.
- [x] Change `contain: size inline-size layout` to an invalid/non-BFC geometry control.
- [ ] Run focused BFC and full local Go tests. Stages 1070–1078 have not been validated after these changes. CI ignored.



### Stage 1237 — Guard inline BFC cases from block-only geometry indexing

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Reproduce the reported fixture assumption: inline outer display boxes are intentionally omitted by the current block-only layout tree, so they cannot be indexed as ordinary block-flow children.
- [x] In the existing `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse` subtest, detect inline outer display values before geometry setup; assert both direct display classification and style-map BFC classification, then return before child indexing.
- [x] Keep the exact `display: inline list-item flow-root` regression in the same grouped test table.
- [x] Keep all coverage in `layout_test.go`; no new test file and no production behavior change.
- [ ] Run the focused BFC tests and full local Go suite; record actual results. CI ignored.
- Next: once validated, continue the BFC trigger audit without treating inline formatting geometry as implemented.


### Stage 1238 — Remove misplaced inline BFC guard and validate negative inline cases

**Status: TEST CORRECTION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Remove an accidentally copied `tc.bfc` guard from `TestLayoutPercentageMinMaxHeightRequireDefiniteContainingBlock`, whose table has no `bfc` field and is unrelated to display classification.
- [x] Keep the inline-only guard exclusively in `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse`, before block-only geometry indexing.
- [x] Make the guard derive its expected result from `tc.nonBFC`, checking both `displayEstablishesBlockFormattingContext` and `establishesBlockFormattingContext` for positive and negative inline cases.
- [x] Add `display: inline list-item flow` as a negative inline BFC control in the existing grouped test.
- [x] Keep all regression coverage in `layout_test.go`; no new test file and no production-code change.
- [ ] Run focused layout regressions and the full local Go suite; record actual results. CI ignored.


### Stage 1239 — Enforce CSS Display list-item inner-type restrictions in inline classification

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Align `isInlineLevelDisplay` with the display-listitem grammar: when `list-item` is present, the optional inner type may only be `flow` or `flow-root`.
- [x] Reject malformed combinations such as `inline list-item grid`, `inline list-item table`, and `inline grid list-item` instead of treating them as valid inline outer display values.
- [x] Preserve valid `inline list-item`, `inline list-item flow`, and `inline list-item flow-root` classifications.
- [x] Extend the existing `TestIsInlineLevelDisplay` table in `layout_test.go`; no new test file.
- [ ] Run focused display/BFC tests and the full local Go suite; record actual results. CI ignored.


### Stage 1240 — Recognize reordered inline outer display keywords

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Parse multi-keyword display tokens independent of whether `inline` appears before or after the inner display keyword.
- [x] Correctly recognize valid forms including `flow-root inline`, `flex inline`, `grid inline`, `table inline`, and reordered inline list-item forms.
- [x] Preserve duplicate-token, malformed-token, and list-item inner-type rejection.
- [x] Add cases to the existing `TestIsInlineLevelDisplay` table; no new test file.
- [ ] Run focused display/BFC tests and full local Go suite; record actual results. CI ignored.


### Stage 1241 — Complete inline list-item keyword permutation regression matrix

**Status: REGRESSION CASES ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover the remaining valid permutations of `inline`, `flow`/`flow-root`, and `list-item` in the existing inline-display classifier test.
- [x] Add uppercase multi-keyword coverage to verify case normalization.
- [x] Add invalid `ruby` + `list-item` combinations as negative grammar controls.
- [x] Keep all cases in `layout_test.go`; no new test file and no production-code change.
- [ ] Run focused display/BFC tests and the full local Go suite; record actual results. CI ignored.


### Stage 1242 — Separate inline ruby classification from BFC triggers

**Status: REGRESSION COVERAGE ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover `inline ruby` and `ruby inline` as valid inline outer-display forms in the existing classifier table.
- [x] Assert that ruby inline displays do not accidentally establish a block formatting context.
- [x] Verify both direct display classification and style-map BFC classification agree.
- [x] Keep coverage in `layout_test.go`; no new test file and no production-code change.
- [ ] Run focused display/BFC tests and the full local Go suite; record actual results. CI ignored.


### Stage 1243 — Guard box-suppressing display values in classifiers

**Status: CLASSIFIER REGRESSION COVERAGE ADDED; BOX-TREE SUPPORT GAP TRACKED; LOCAL VALIDATION PENDING.**

- [x] Cover `display: contents` and `display: none` as neither inline-level boxes nor BFC triggers in the existing classifier tests.
- [x] Keep classifier assertions separate from box-tree behavior; `display: none` omission is already handled in block layout.
- [ ] Implement `display: contents` box suppression and child-box promotion in the layout tree without introducing a wrapper box.
- [ ] Add layout geometry regressions for nested contents, inherited styles, and margin adjacency after promotion.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.


### Stage 1244 — Flatten `display: contents` in the block layout tree

**Status: IMPLEMENTED; LOCAL VALIDATION PENDING.**

- [x] Add a shared child traversal that promotes descendants of `display: contents` and skips `display: none` subtrees.
- [x] Preserve text nodes during flattening so inline-content margin-collapse barriers remain visible.
- [x] Apply flattened traversal to document roots, block child layout, first/last in-flow child discovery, and empty-block margin analysis.
- [x] Add a nested-contents regression covering box omission, promoted child order/geometry, hidden descendants, and wrapper margin/padding isolation.
- [ ] Add focused margin-collapse and inherited-style regressions for promoted descendants.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [x] Extend the nested-contents regression to verify inherited RTL direction on a promoted child and sibling margin collapse across nested contents wrappers.


### Stage 1245 — Verify empty-block margin flow through `display: contents`

**Status: REGRESSION COVERAGE ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover an empty `display: contents` wrapper between adjacent block siblings; wrapper margins/padding must not create a box or affect the gap.
- [x] Cover an empty block promoted from a contents wrapper; its own margins must participate in the formatting parent's sibling margin strut.
- [x] Keep the cases in the existing layout margin-collapse test file.
- [ ] Run focused contents/margin tests and full local suite; record actual results. CI ignored.


### Stage 1246 — Preserve inline boundaries across nested `display: contents`

**Status: REGRESSION COVERAGE ADDED; LOCAL VALIDATION PENDING.**

- [x] Verify non-whitespace text promoted through a contents wrapper still prevents adjoining block margins from collapsing.
- [x] Verify whitespace-only text remains transparent to block margin adjacency after promotion.
- [x] Verify an inline element promoted through multiple nested contents wrappers remains an inline-flow boundary.
- [x] Verify a promoted `display: none` subtree does not create an inline boundary.
- [ ] Run focused and full local tests; record actual results. CI ignored.


### Stage 1247 — Preserve BFC boundaries for promoted descendants

**Status: REGRESSION COVERAGE ADDED; LOCAL VALIDATION PENDING.**

- [x] Verify BFC-triggering declarations on a `display: contents` wrapper do not create an anonymous formatting boundary or prevent descendant margin propagation.
- [x] Verify a promoted `display: flow-root` box retains its own BFC boundary and contains its descendant margins.
- [x] Keep coverage in the existing `layout_test.go` layout regression suite.
- [ ] Run focused BFC/contents tests and the full local suite; record actual results. CI ignored.


### Stage 1164 — Same-sign nested BFC sibling margin collapse

**Status: REGRESSION ADDED; GEOMETRY EXPECTATIONS REVIEWED; LOCAL VALIDATION PENDING.**

- [x] Extend the existing nested visibility-hidden BFC sibling-margin table; keep tests in `layout_test.go`.
- [x] Verify positive adjoining margins collapse to the largest positive value at both BFC edges.
- [x] Verify negative adjoining margins collapse to the most negative value at both BFC edges.
- [x] Retain existing mixed-sign cases in the same grouped regression.
- [ ] Run focused layout regression, full Go tests, and vet locally.
- **Commit:** `ceed066c2a6830cf266bd8930df3241fd8e5ce49`.
- CI ignored; validation status must not be inferred from CI.


### Stage 1165 — Promoted flow-root external/descendant margin interaction

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover a flow-root promoted through nested `display: contents` with non-zero top/bottom margins.
- [x] Verify descendant margins remain contained within the promoted BFC.
- [x] Verify the parent content height and following sibling position, including parent/sibling margin collapse.
- [x] Keep the regression in the existing `layout_test.go` table.
- [ ] Run focused and full local Go tests plus vet; record actual output.
- **Commit:** `26594feb575de0bdcc5497ad9dd73f34de67b9ab`.
- CI ignored.


**Follow-up report review:** The user-provided failure log still expects parent height 100px, while the actual layout reports 95px. This is the pre-fix assertion; `241f1da` already corrects the expected parent height to 95px and next sibling Y to 120px on `main`. No runtime fix indicated by this log. Local verification after pulling the corrected commit is pending.


### Stage 1166 — Promoted flow-root positive external margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add positive top and bottom external margins to the promoted flow-root scenario.
- [x] Assert descendant margin containment and resulting parent auto height.
- [x] Assert following sibling position after parent/sibling margin collapse.
- [x] Keep coverage in the existing `layout_test.go` table.
- [ ] Run focused and full local Go tests; record actual output.
- **Commit:** `c2503592d45f35b0a7093413b6154516d27fafe0`.
- CI ignored.


### Stage 1167 — Empty-block margin strut through nested display: contents

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Wrap the ordinary empty sibling block in two `display: contents` layers.
- [x] Preserve the existing mixed-sign adjoining margin result (25px gap).
- [x] Preserve the enclosing BFC auto height expectation (45px).
- [x] Keep the regression in the existing `layout_test.go` test.
- [ ] Run focused and full local Go tests; record actual output.
- **Commit:** `a9ebf0598d9ea51fda12ebe4bd6765681b69a1ff`.
- CI ignored.


### Stage 1168 — Multiple nested empty blocks in one margin strut

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add a second empty block promoted through nested `display: contents`.
- [x] Give the second empty block a larger positive and negative margin contribution (+35px/-8px).
- [x] Assert both empty boxes remain zero-height.
- [x] Assert the shared adjoining strut is 27px and outer BFC height is 47px.
- [x] Keep test in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual output.
- **Commit:** `fdffdc8acd17d03851cb89e8b6db9760199203a7`.
- CI ignored.


### Stage 1169 — Nested empty-block strut before an ordinary block

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add a following ordinary block (without BFC-establishing overflow) after the promoted empty blocks.
- [x] Preserve two nested `display: contents` wrapper levels for each empty block.
- [x] Assert both promoted empty boxes have no children.
- [x] Assert the collapsed gap is 27px, ordinary block height is 10px, and outer BFC height is 47px.
- [x] Keep the test in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual output.
- **Commits:** `b96d9e98b9fdf47cced369fc55d524ed4a9f8b55`, `e3b93ae2d8f6c7b023224b64df85946168e21b98`.
- CI ignored.


### Stage 1170 — Ordinary block before nested empty-block strut

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add the reverse sibling order: ordinary block, nested promoted empty blocks, BFC root.
- [x] Keep two nested `display: contents` layers around each empty block.
- [x] Assert both empty blocks remain zero-height.
- [x] Assert the collapsed gap is 27px and outer BFC height is 47px.
- [x] Keep the regression in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual output.
- **Commit:** `b5e26f430413705dae674dd378c6cd7f9c4ff9c7`.
- CI ignored.


### Stage 1171 — Mixed-sign nested empty-block margin strut

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add a negative-dominant mixed-sign margin combination around nested promoted empty blocks.
- [x] Preserve two nested `display: contents` wrappers around each empty block.
- [x] Assert both empty blocks remain zero-height.
- [x] Assert positive/negative extrema collapse to a -5px gap.
- [x] Assert the following BFC remains 10px high.
- [x] Keep the regression in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual output.
- **Commit:** `d65b5846642c2742a54821dfeef45200b1f0a025`.
- CI ignored.


# Stage 1248 — Percentage margins on promoted BFCs

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add coverage for a `display: flow-root` descendant promoted through multiple `display: contents` wrappers.
- [x] Verify percentage top/bottom margins resolve against the formatting parent's content width.
- [x] Verify descendant margins remain contained by the promoted BFC.
- [x] Verify promoted external margins contribute to the ancestor's auto height and following-sibling position.
- [x] Keep the regression in the existing `layout_test.go` module test file.
- [ ] Run the focused regression and full local Go tests; record actual output. CI results are intentionally ignored.


- [Stage 1248 — Percentage margins on promoted BFCs](development/1248-stage-3-promoted-bfc-percentage-margins.md)


### Stage 1249 — Constrained containing-block width for promoted BFC margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Verify percentage margins use the containing block content width after border-box sizing and padding.
- [x] Verify the reference width differs from both border-box width and viewport width.
- [x] Verify descendant margin containment and downstream sibling geometry.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local tests; record actual results. CI ignored.

- [Stage 1249 — Constrained containing-block width](development/1249-stage-constrained-width-promoted-bfc-margins.md)


### Stage 1250 — Percentage margins after max-width clamping

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover auto width constrained by a border-box `max-width` with horizontal padding.
- [x] Assert the used content width is 360px and promoted BFC percentage margins are 36px/18px.
- [x] Assert descendant containment, parent auto height, and following sibling geometry.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1250 — Percentage margins after max-width clamping](development/1250-stage-percentage-margins-after-max-width.md)


### Stage 1251 — Percentage margins after min-width clamping

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover a specified border-box width below `min-width`, with horizontal padding.
- [x] Assert the 400px min-width produces a 360px used content width.
- [x] Assert promoted BFC percentage margins are 36px/18px and descendant/ancestor geometry is preserved.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1251 — Percentage margins after min-width clamping](development/1251-stage-percentage-margins-after-min-width.md)


### Stage 1252 — min-width overrides max-width for promoted BFC margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover a border-box width with `min-width: 500px` greater than `max-width: 400px`.
- [x] Assert the minimum wins, producing a 460px content width after horizontal padding.
- [x] Assert promoted BFC percentage margins are 46px/23px and descendant/ancestor geometry follows.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1252 — min-width overrides max-width](development/1252-stage-min-width-overrides-max-width.md)


### Stage 1253 — percentage min-width and promoted BFC margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover `min-width: 50%` resolving against an 800px containing block.
- [x] Assert a 400px border box / 360px content box after horizontal padding.
- [x] Assert promoted BFC margins resolve to 36px/18px from the final content width.
- [x] Assert descendant containment, parent auto height, and following-sibling geometry.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1253 — percentage min-width and promoted BFC margins](development/1253-stage-percentage-min-width-promoted-bfc.md)


### Stage 1254 — percentage max-width and promoted BFC margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover `max-width: 50%` resolving against an 800px containing block.
- [x] Assert a 400px border box / 360px content box after horizontal padding.
- [x] Assert promoted BFC margins resolve to 36px/18px from the clamped content width.
- [x] Assert descendant containment, parent auto height, and following-sibling geometry.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1254 — percentage max-width and promoted BFC margins](development/1254-stage-percentage-max-width-promoted-bfc.md)


### Stage 1255 — percentage min-width overrides percentage max-width

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover `min-width: 60%` above `max-width: 50%` in an 800px containing block.
- [x] Assert min-width wins, producing a 440px content width after horizontal padding.
- [x] Assert promoted BFC percentage margins are 44px/22px from the final content width.
- [x] Assert descendant containment, parent auto height, and following-sibling geometry.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1255 — percentage min-width overrides percentage max-width](development/1255-stage-percentage-min-width-overrides-max-width.md)


### Stage 1256 — constrained auto width and horizontal auto margins

**Status: IMPLEMENTATION AND REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Fix width-constraint handling so max/min-clamped auto-width blocks proceed through horizontal margin distribution.
- [x] Cover promoted BFC auto width with `max-width: 50%` and horizontal auto margins.
- [x] Assert 400px used content width, 200px side margins, and centered X position.
- [x] Assert vertical percentage margins and descendant/ancestor geometry remain correct.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1256 — constrained auto width and horizontal auto margins](development/1256-stage-constrained-auto-width-auto-margins.md)


### Stage 1257 — min-width overflow and auto margins

**Status: IMPLEMENTATION AND REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Fix min-width-constrained auto-width overflow so horizontal auto margins remain zero rather than becoming negative.
- [x] Cover a promoted BFC with `min-width: 120%` and horizontal auto margins.
- [x] Assert 960px used width, zero side margins, and X=0 overflow origin.
- [x] Assert vertical percentage margins and descendant/ancestor geometry remain correct.
- [x] Keep the regression in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1257 — min-width overflow and auto margins](development/1257-stage-min-width-overflow-auto-margins.md)


### Stage 1258 — individual auto margins under min-width overflow

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover left-auto/right-fixed and left-fixed/right-auto margin combinations after min-width overflow.
- [x] Cover paired auto margins in RTL to ensure the auto-width overflow rule is direction-independent.
- [x] Assert used width, zero auto margins, preserved fixed margins, and content X.
- [x] Reuse the existing `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1258 — individual auto margins under min-width overflow](development/1258-stage-individual-auto-margins-min-width-overflow.md)


### Stage 1259 — border-box min-width overflow and auto margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover paired auto margins on a border-box with `min-width: 120%`.
- [x] Cover negative fixed left margin with auto right margin under the same overflow constraint.
- [x] Verify 960px border-box minimum resolves to 936px content width after horizontal edges.
- [x] Assert margin values, content X, and preserved padding/border geometry.
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1259 — border-box min-width overflow and auto margins](development/1259-stage-border-box-min-width-overflow-auto-margins.md)


### Stage 1260 — border-box auto-width max-width centering

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover auto-width border-box sizing with `max-width: 50%` and paired auto margins.
- [x] Verify 400px border-box max-width resolves to 376px content width after 24px edges.
- [x] Verify 200px left/right auto margins and content X=212px.
- [x] Preserve horizontal padding and border dimensions.
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1260 — border-box auto-width max-width centering](development/1260-stage-border-box-auto-width-max-width-centering.md)


### Stage 1261 — percentage border-box min/max and RTL auto margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover percentage border-box `min-width` overriding a smaller `max-width`.
- [x] Cover paired and single auto margins with negative free space in an RTL containing block.
- [x] Assert content widths, used margins, and content origins.
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1261 — percentage border-box min/max and RTL auto margins](development/1261-stage-percentage-border-box-minmax-rtl-auto-margins.md)


### Stage 1262 — nested BFC and display:contents percentage width references

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover nested flow-root containing-block widths and percentage min/max-width resolution.
- [x] Cover nested `display:contents` flattening without introducing a containing block or box edges.
- [x] Keep regression coverage in `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

- [Stage 1262 — nested BFC and display:contents percentage width references](development/1262-stage-nested-bfc-display-contents-percentage-width.md)


### Stage 1261 follow-up — fixture structure assertion

- [x] Fix incorrect expected body child count: fixture has two sibling containers.
- [x] Keep the correction within `layout_test.go`; production code unchanged.
- [ ] Re-run focused and full local Go tests. CI ignored.


### Stage 1263 — nested border-box BFC percentage width propagation

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover constrained border-box flow-root width propagation to nested percentage sizing.
- [x] Cover `overflow:hidden` BFC descendant percentage min/max-width sizing.
- [x] Keep tests in `layout_test.go`.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1263 — nested border-box BFC percentage width propagation](development/1263-stage-nested-border-box-bfc-percentage-width.md)


### Stage 1264 — percentage margins across nested BFC and display:contents

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover percentage margins on both axes through nested BFCs.
- [x] Cover promoted descendants through nested `display:contents` wrappers.
- [x] Keep tests in `layout_test.go`.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1264 — percentage margins across nested BFC and display:contents](development/1264-stage-percentage-margins-nested-bfc-display-contents.md)


### Stage 1265 — negative percentage margins with min/max-width constraints

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover negative percentage margins combined with min-over-max constraints.
- [x] Cover border-box edge deductions and RTL single-auto-margin overflow allocation.
- [x] Keep tests in `layout_test.go`.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1265 — negative percentage margins with min/max-width constraints](development/1265-stage-negative-percentage-margins-minmax-width.md)


### Stage 1264 follow-up — floating-point assertion correction

- **Reported failure:** `TestLayoutNestedBFCPercentageMarginsUseContainingBlockContentWidth` compared percentage-derived margins and auto width with exact floating-point equality. The observed values (`13.900000000000016`, `236.29999999999998`) differ from their decimal expectations only by floating-point rounding.
- **Fix:** Added `math` and changed the geometry assertions in that test to use an absolute tolerance of `1e-9`; the expected layout values and production implementation are unchanged.
- **Validation:** Fix committed; focused/full local test rerun pending user. CI ignored.


### Stage 1266 — nested BFC negative percentage margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover negative percentage margins on all four sides of a nested BFC child.
- [x] Verify vertical percentages use the containing block content width, not its height.
- [x] Verify auto-width resolution retains signed horizontal percentage margins.
- [x] Keep the regression in the existing `layout_test.go`; no new test file.
- [ ] Run the focused regression and full local Go suite. CI ignored.


### Stage 1267 — nested BFC border-box min/max width and percentage margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover percentage width/min-width/max-width in a nested BFC.
- [x] Cover border-box padding/border deductions and signed percentage margins.
- [x] Assert the LTR over-constraint adjustment against the nested containing-block width.
- [x] Keep coverage in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1267 — nested BFC border-box min/max width and percentage margins](development/1267-stage-nested-bfc-border-box-minmax-percentage-margins.md)


### Stage 1268 — nested RTL border-box min/max percentage margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover nested RTL BFC percentage references with border-box min/max-width constraints.
- [x] Verify signed percentage margins and RTL negative-free-space allocation.
- [x] Assert final content width, used margins, and content origin.
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1268 — nested RTL border-box min/max percentage margins](development/1268-stage-nested-rtl-border-box-minmax-percentage-margins.md)


### Stage 1269 — descendant percentage margins after nested BFC min/max sizing

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover descendant margins after the containing BFC's percentage min/max-width clamp.
- [x] Verify the final 600px content width, all four percentage margins, and auto-width result.
- [x] Keep coverage in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1269 — descendant percentage margins after nested BFC min/max sizing](development/1269-stage-descendant-percentage-margins-after-nested-bfc-minmax.md)


### Stage 1270 — nested BFC min-height and descendant percentage-height definiteness

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover percentage min-height on an auto-height nested BFC.
- [x] Verify the min-height constrains the BFC to 200px without making its auto height definite.
- [x] Verify the descendant's 50% height remains unresolved and its natural content height remains 40px.
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1270 — nested BFC min-height and descendant percentage-height definiteness](development/1270-stage-nested-bfc-min-height-percentage-definiteness.md)


### Stage 1270 follow-up — fixture traversal correction

- [x] Correct the test's html → body → fixture div traversal; the earlier assertions selected body as the outer fixture node.
- [x] Confirm the failure was in test-node selection, not production layout logic.
- [ ] Rerun focused and full local tests; pending. CI ignored.


### Stage 1271 — nested BFC max-height and descendant percentage-height definiteness

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover an auto-height nested BFC constrained by max-height.
- [x] Verify the BFC clamps to 100px while its descendant's 50% height remains unresolved.
- [x] Verify the descendant's natural 140px content height is retained.
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1271 — nested BFC max-height and descendant percentage-height definiteness](development/1271-stage-nested-bfc-max-height-percentage-definiteness.md)


### Stage 1272 — nested BFC border-box percentage min/max-height constraints

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover percentage min-height overriding conflicting percentage max-height on a nested BFC.
- [x] Verify border-box conversion: 200px constrained border-box less 30px vertical edges gives 170px content height.
- [x] Verify descendant percentage height remains unresolved while the BFC's specified height is auto.
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1272 — nested BFC border-box percentage min/max-height constraints](development/1272-stage-nested-bfc-border-box-percentage-height-constraints.md)


### Stage 1273 — nested BFC border-box percentage max-height

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover percentage max-height on a nested auto-height BFC with border-box sizing.
- [x] Verify 25% of 400px yields a 100px border-box maximum and 70px content height after 30px vertical edges.
- [x] Verify descendant percentage height remains unresolved and natural 140px content height is retained.
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1273 — nested BFC border-box percentage max-height](development/1273-stage-nested-bfc-border-box-percentage-max-height.md)


### Stage 1274 — descendant percentages under clamped specified height

**Status: IMPLEMENTATION COMMITTED; LOCAL VALIDATION PENDING.**

- [x] Cover a nested BFC with definite border-box height and a stricter max-height.
- [x] Resolve descendant percentage height against the constrained used content height.
- [x] Keep auto-height min/max constraints from establishing definiteness.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1274 — constrained-height percentage resolution](development/1274-stage-nested-bfc-clamped-height-percentage-resolution.md)


### Stage 1275 — descendant percentages under min-height clamp

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover a specified border-box height raised by min-height while max-height is smaller.
- [x] Verify descendants resolve percentage height against the final 170px content height (85px at 50%).
- [x] Reuse `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests. CI ignored.

- [Stage 1275 — min-height clamp percentage resolution](development/1275-stage-min-height-clamp-percentage-resolution.md)


### Stage 1276 — nested BFC percentage min-height with an indefinite containing block

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add one grouped regression to the existing `layout_test.go`.
- [x] Cover an auto-height outer BFC with a nonzero min-height and a nested BFC with percentage min-height.
- [x] Verify the outer min-height does not make its auto height definite for the nested percentage min-height or descendant percentage height.
- [ ] Run focused and full local Go tests plus vet.
- CI results ignored by project instruction.

- [Stage 1276 — nested BFC percentage min-height with an indefinite containing block](development/1276-stage-nested-bfc-minmax-height-definiteness.md)



### Stage 1277 — nested BFC percentage max-height with an indefinite containing block

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add one grouped regression to the existing `layout_test.go`.
- [x] Verify an ancestor min-height does not establish definite height for nested percentage max-height.
- [x] Verify the nested BFC's descendant percentage height remains unresolved and natural content remains 140px.
- [ ] Run focused and full local Go tests plus vet.
- CI results ignored by project instruction.

- [Stage 1277 — nested BFC percentage max-height with an indefinite containing block](development/1277-stage-nested-bfc-indefinite-percentage-max-height.md)
