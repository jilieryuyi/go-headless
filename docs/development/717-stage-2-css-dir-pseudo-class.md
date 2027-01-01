# Stage 717 — CSS :dir() pseudo-class

**Status: COMPLETE — Go Test/Vet and CSS fuzz passed after Stage 718 follow-up**

## Context

The selector matcher supports :lang() and several structural/relational pseudo-classes, but the pseudo-class dispatcher has no :dir() branch. CSS Selectors Level 4 defines :dir(ltr) and :dir(rtl) based on the element's resolved directionality. Implement a focused, interoperable subset using inherited HTML dir attributes and first-strong resolution for dir=auto.

## Scope and acceptance criteria

- [ ] Parse and match only valid :dir(ltr) and :dir(rtl) arguments (ASCII case-insensitive); reject empty/unknown/malformed arguments.
- [ ] Resolve nearest explicit dir=ltr/rtl declaration and inherit through descendants; default to ltr when no directionality override exists.
- [ ] Resolve dir=auto from the first strong Unicode bidi character in descendant text; skip non-strong characters.
- [ ] Treat HTML dir attribute names ASCII case-insensitively and foreign-content names case-sensitively.
- [ ] Exercise :dir() through :is(), :not(), :has(), and nth-child(... of ...); verify specificity, serialization, and cascade.
- [ ] Keep all CSS tests in root css_test.go; modify css.go only for this feature.
- [ ] Track exact-head Go Test/Vet and bounded CSS fuzz independently; CI failures do not block development.

## Implementation plan

1. Audit pseudo-class dispatch, HTML directionality inheritance, and available Unicode bidi utilities.
2. Add parser/matcher tests for valid and invalid :dir() arguments and inherited explicit direction values.
3. Implement first-strong scanning for dir=auto using the existing x/text dependency where possible.
4. Add foreign-content namespace, functional/relational/structural composition, specificity, serialization, and cascade tests.
5. Update the master plan, roadmap, and this stage record with exact commits and validation outcomes.

## Progress

- [x] Confirmed :dir() has no matcher branch in the current pseudo-class dispatcher.
- [x] Confirmed `golang.org/x/text` is already a direct dependency.
- [x] Archived Stage 717 plan before implementation.
- [x] Implemented `:dir(ltr|rtl)` matching, argument normalization, and directionality resolution in `css.go` (commits `5616b326ce66c3cc62ac2bc2cd5e8a84c35b13e8`, `c88281fd17a21afaa9cee355eba378ad83a929d2`, `5d81b2379c51cf587b0ec150bade14e588eeee5c`, and `0cf5b3b4f335aeec831606cff20e6c493ea0d252`).
- [x] Added `TestCSSDirPseudoClassResolvesInheritedAndAutoDirection` to root `css_test.go` (commits `1e77d16f85d784669972a2aa212a290902f55bb5`, `18e1b5cb17ce7e5d946667e24a677aa14a6b97c9`, and `6be555291a6c6e9db48b81d9a62389e7c82081b5`).
- [x] Added coverage for explicit inheritance, first-strong dir=auto, HTML/foreign attribute-name casing, functional/relational/filtered structural composition, invalid arguments, specificity, serialization, and cascade.
- [x] Go Test/Vet run `50487687983` passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz run `50487688012` passed all five bounded fuzz steps.


## CI and follow-up

- [x] Diagnosed Go run [50487553346](https://github.com/jilieryuyi/go-headless/actions/runs/50487553346): the test treated `:dir(rtl)` as if it matched only paragraph siblings, while the later SVG sibling also inherited RTL direction.
- [x] Corrected the filtered structural-selector fixtures to use `p:dir(rtl)` (commit `6be555291a6c6e9db48b81d9a62389e7c82081b5`); this was a test expectation correction, not a production matcher defect.
- [x] Follow-up validation passed: Go Test/Vet run `50487687983` and CSS fuzz run `50487688012` both succeeded after Stage 718 implementation and Stage 717 selector-fixture correction.
