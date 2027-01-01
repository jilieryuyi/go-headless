# Stage 374 — CSS namespace-qualified type selectors

## Goal

Audit and implement CSS namespace-qualified type selectors in the selector engine, including default, explicit-prefix, wildcard, and no-namespace forms. Keep namespace URI resolution explicit and avoid confusing CSS namespace prefixes with literal element names.

## Planned changes

- Audit selector tokenization, compound selector parsing, stylesheet at-rule handling, and DOM namespace values.
- Define the supported namespace declaration/resolution model before implementation; do not hardcode arbitrary user prefixes to namespace URIs.
- Implement and test supported forms: `prefix|type`, `*|type`, `|type`, and `prefix|*` as appropriate to the engine's stylesheet context.
- Preserve ordinary unqualified type-selector behavior and universal selector semantics.
- Add colocated direct-DOM and stylesheet regressions in `css_test.go`.
- Run exact-head Go CI and CSS fuzzing; queued or failing CI does not block Stage 375.

## Progress

- [x] Audit current matcher: `matchesCSSCompound` treats the entire pre-pseudo/type prefix as a local name and does not resolve CSS namespace prefixes.
- [x] Audit stylesheet at-rule handling: no `@namespace` processing is currently present in `css.go`.
- [x] Design stylesheet-scoped namespace declaration storage and rule-local snapshots (design commit `1935ad9`).
- [x] Add stylesheet-order `@namespace` parsing for prefixed/default declarations and quoted / `url(...)` URI forms; snapshot bindings per parsed rule (`cbbb3b5`, scanner correction `e754e82`).
- [x] Add colocated parser regressions for prefix/default mappings and stylesheet-scope isolation (`222b7e6`, invalid-prefix case refinement `5688b5c`).
- [ ] Implement namespace-qualified type and universal selectors (next substage; namespace bindings are now available on each `cssRule`).
- [ ] Add colocated selector and namespace declaration regressions.
- [ ] Verify exact-head Ubuntu, Windows, and macOS CI plus CSS fuzz workflow; CI does not block Stage 375.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

IMPLEMENTED; stylesheet-scoped namespace declarations and namespace-qualified selector matching are committed. Exact-head cross-platform CI and CSS fuzz validation are in progress.


## Design decisions (Stage 374 audit)

The current selector engine stores each compound as a normalized string in `cssSelector.parts`. Matching is performed by `cssSelector.matches` and `matchesCSSCompound`; selector lists inside functional pseudo-classes are parsed again from their argument text. Stylesheet parsing currently discards every at-rule in `parseCSS`, and `collectCSSRules` parses each `style` element independently.

To avoid an unsafe partial implementation, namespace resolution will be attached to each parsed stylesheet rule rather than stored in package-global state:

- Parse `@namespace` declarations in stylesheet order, accepting the optional prefix and quoted / `url(...)` URI forms.
- Store an immutable prefix-to-URI mapping on each `cssRule` (or an equivalent parsed-selector context), so separate `style` elements cannot leak prefixes into one another.
- Represent a type selector's namespace constraint separately from its local-name text. The matcher must distinguish an omitted namespace constraint (default namespace rules apply), an explicit empty namespace (`|type`), wildcard namespace (`*|type`), and a resolved prefix.
- Thread the same namespace context into selector lists nested in `:is()`, `:where()`, and `:not()`; otherwise qualified selectors would behave differently inside functional pseudo-classes.
- Keep the public/direct selector helper's unqualified behavior stable. Invalid or unresolved prefixes must make the affected selector branch invalid rather than silently matching by local name.

Implementation order is parser representation, stylesheet-scoped namespace declarations, matcher integration, then colocated regressions. This avoids hardcoding prefixes or changing ordinary unqualified selectors accidentally.


## Substage 374A — stylesheet namespace declaration parsing

- `cssRule` now carries a rule-local prefix-to-URI snapshot and optional default namespace URI.
- `parseCSS` consumes `@namespace` statements in source order, so later declarations affect later rules without mutating earlier rules.
- Supported declaration URI forms in this substage: quoted strings and `url(...)`; selector prefixes are validated before being stored.
- Colocated tests cover prefixed declarations, default declarations, URL forms, invalid prefixes, and rule snapshot isolation.
- First exact-head Go CI on `5688b5c` exposed a fixture issue: the parser-only test used qualified selectors before selector matching existed (Ubuntu run `50332036518`, Ubuntu and Windows failed at that test; macOS was queued). The fixture now uses unqualified type selectors so this substage tests declaration parsing only (`78b8c45`). The corrected parser-only run `50332236266` passed on Ubuntu; Windows and macOS were still pending at the time. The subsequent selector-matching run exposed an attribute-pipe tokenization regression, corrected in `59569d3`.


## Substage 374B — namespace-qualified selector matching

- Added namespace constraints to normalized type-selector compounds: `prefix|type`, `*|type`, `|type`, and `prefix|*`.
- Applied each rule's namespace snapshot during selector matching; unqualified type and universal selectors honor a declared default namespace, while absent default namespaces preserve the existing any-namespace behavior.
- Propagated stylesheet namespace context into nested `:not()`, `:is()`, `:where()`, and relative selectors used by `:has()`.
- Added colocated matching regressions for SVG / MathML / HTML namespaces, wildcard and empty namespace forms, default namespace behavior, and nested `:is()` / `:not()` (`203ec62`).
- Implementation commits: `5193220` (selector context), `406fb19` (qualified type matching), `fce671f` (functional pseudo propagation), `15c7209` (escaped prefixes), `40d58e6` (empty namespace URI).
- Exact-head Go CI run `50332662700` exposed a regression: the initial namespace-prefix detector also treated the `[attr|=value]` operator and escaped pipes as namespace separators. The detector is now restricted to the leading type-selector segment (`59569d3`). Corrected exact-head Go run `50332867030`: Ubuntu and Windows passed `go test ./...` and `go vet ./...`; macOS remains queued. CSS fuzz run `50332867179` completed successfully. macOS remains queued; Ubuntu and Windows passed. CI remains non-blocking for subsequent work.


## Follow-up — namespaced universal specificity

- Corrected type specificity so `prefix|*` and `*|*` contribute zero type specificity, while namespace-qualified type names still contribute one (`11c9f63`).
- Added colocated specificity regressions for qualified type and universal forms (`eee42e2`).
- Exact-head validation is included in Go run `50334161437` and CSS fuzz run `50334161575`.
