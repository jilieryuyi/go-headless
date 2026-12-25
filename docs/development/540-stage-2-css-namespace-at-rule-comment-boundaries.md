# Stage 540 — Comment boundaries in CSS @namespace prelude declarations

## Goal
Verify comments in @namespace at-rule preludes preserve at-keyword, namespace-prefix, URL-function, and quoted-URI token boundaries.

## Scope
- Cover comments between namespace prefixes and quoted URI or url() values.
- Verify comment-like text inside quoted namespace URIs remains literal.
- Verify comments do not synthesize required separation between the @namespace at-keyword and its prefix.
- Exercise namespace binding application through subsequent qualified attribute selectors.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected parseCSS prelude handling, stripCSSComments, and existing @namespace URI/prefix token tests.
- [x] Added cases for comments between the namespace prefix and quoted URI or `url()` function.
- [x] Verified comment-like bytes inside quoted namespace URIs remain literal.
- [x] Verified comments do not synthesize required whitespace between the `@namespace` keyword and its prefix or between prefix and quoted URI.
- [x] Preserved the actual whitespace boundary before `url()` where the prefix and function name would otherwise merge into one identifier.
- [x] Corrected the initial invalid expectation: the quoted URI requires actual whitespace after the prefix; a comment alone does not supply it.
- [x] Exact-head Go run [4647](https://github.com/jilieryuyi/go-headless/actions/runs/50445148893) failed only on that initial test expectation on Ubuntu; Windows failed on the same assertion, and macOS remained queued.
- [x] Corrected test commit `f941364` adds actual whitespace after the namespace prefix and a negative case proving comments do not synthesize it.
- [x] Exact-head Go run [4662](https://github.com/jilieryuyi/go-headless/actions/runs/50445492187) was queued/running at last check (Ubuntu/macOS queued; Windows running).
- [x] Exact-head CSS Fuzz run [775](https://github.com/jilieryuyi/go-headless/actions/runs/50445492213) was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block Stage 541.

## Status
IMPLEMENTED; VALIDATION PENDING.


## Standards correction
The namespace grammar is `@namespace <namespace-prefix>? [ <string> | <url> ] ;`; whitespace tokens may appear between tokens but are not required between an identifier prefix and a quoted string token. The regression now expects the quoted URI to remain a distinct token immediately after the prefix.
