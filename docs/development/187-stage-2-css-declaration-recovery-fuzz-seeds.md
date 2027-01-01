# Stage 187 — CSS declaration recovery fuzz seeds

## Goal

Make the bounded declaration-scanner fuzz workflow exercise the Stage 186 malformed-component recovery boundaries from its deterministic seed corpus.

## Plan and progress

- [x] Add unclosed-parenthesis and unclosed-bracket recovery seeds.
- [x] Add crossed-delimiter recovery seed.
- [x] Add an unclosed outer function containing a curly simple block, ensuring recovery waits until the curly block closes.
- [x] Add a balanced-curly negative-control seed to protect valid semicolons inside component values.
- [ ] Verify the exact-head Go test/vet matrix and bounded CSS fuzz workflow.
- [ ] Record failures without blocking subsequent planned increments.

## Implementation

- Extended `FuzzCSSDeclarationScannerDeterminism` in root `css_test.go`.
- Reused the existing bounded declaration-scanner fuzz job; no duplicate workflow or separate test file was added.

## Verification

Pending exact-head GitHub Actions results.
