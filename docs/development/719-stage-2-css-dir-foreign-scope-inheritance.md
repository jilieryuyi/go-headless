# Stage 719 — CSS :dir() foreign-content scopes and bdi inheritance

**Status: TESTS ADDED — Go test/vet passed on all platforms; CSS fuzz pending**

## Context

Stage 718 implemented nested directionality-scope boundaries and automatic directionality for `bdi`. This increment verifies those rules across HTML/foreign-content namespace boundaries and confirms that descendants inherit the resolved direction of an automatic `bdi` ancestor.

## Scope and acceptance criteria

- [x] Verify a valid foreign-content `dir` attribute excludes its text from an HTML ancestor's `dir=auto` scan.
- [x] Verify a differently cased foreign-content `Dir` attribute is not treated as the directionality attribute.
- [x] Verify descendants inherit the resolved automatic direction of a `bdi` ancestor.
- [x] Keep all regression cases in root `css_test.go`; no production code change unless a failure reproduces.
- [x] Run exact-head CGO-disabled Go test/vet on Ubuntu, macOS, and Windows (run [50487831731](https://github.com/jilieryuyi/go-headless/actions/runs/50487831731)).
- [x] Run bounded CSS relative-selector Fuzz independently (run [50487831739](https://github.com/jilieryuyi/go-headless/actions/runs/50487831739), all five steps passed).

## Progress

- [x] Added foreign-content namespace/case fixtures and a `bdi` descendant inheritance case to `TestCSSDirPseudoClassResolvesInheritedAndAutoDirection`.
- [x] Test commit: `a683e8970ae0ab518b14d1b285ed782f3fe8771f`.
- [x] Go Test/Vet passed on Ubuntu, macOS, and Windows in run [50487831731](https://github.com/jilieryuyi/go-headless/actions/runs/50487831731).
- [x] CSS fuzz run [50487831739](https://github.com/jilieryuyi/go-headless/actions/runs/50487831739) passed all five bounded steps.


## Standards correction recorded in Stage 722

The original foreign-content directionality assumptions in this stage were superseded after auditing the current WHATWG HTML Living Standard. The HTML `dir` attribute is defined only for HTML-namespace elements. Literal `dir` or `Dir` attributes on SVG/MathML/other foreign elements do not set directionality and do not form `dir=auto` scan boundaries; their text remains eligible for an ancestor HTML auto-directionality scan.

Corrected production behavior and tests:
- [Stage 722 plan and implementation](722-stage-2-css-dir-foreign-namespace-inheritance.md)
- Production: `2edf97d380e701d76a8c0eb706afd3e2ac10dd78`
- Tests: `2019956085364dfb84b954757b2091ca5ae1abcd`
