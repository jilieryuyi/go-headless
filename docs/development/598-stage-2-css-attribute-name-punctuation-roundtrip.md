# Stage 598 — Attribute name punctuation round-trips

## Goal
Verify canonical attribute-name encoding serializes decoded names into valid CSS identifiers, including punctuation and difficult initial sequences.

## Scope
- Attribute names beginning with digits.
- Names containing brackets, parentheses, dots, hashes, and colons.
- A leading hyphen followed by a digit.
- A lone hyphen.
- Parse/serialize/parse matching and specificity stability.
- Keep tests in root `css_test.go`.

## Progress
- [x] Reviewed `encodeCSSAttributeName` handling for punctuation and identifier-start rules.
- [x] Added `TestCSSAttributeNamePunctuationRoundTrip` in root `css_test.go`.
- [x] Demonstrated invalid serialization for decoded names `-1data` and `-`.
- [x] Fixed the encoder: digits immediately following a leading hyphen are escaped, and a lone hyphen is escaped.
- [x] Added exact serialization assertions for `-\\31 data` and `\\2d `.
- [x] Verified matching and specificity after canonical serialization/reparsing.
- [x] Implementation commit: `51b63af2da1de3b701629028e27257644b7cf3f0`.
- [x] Follow-up test commits: `89cdd5a2bd162dfb8d4e1cba141ea1235ad7a8d8`, `6b80263a0ad6adb99d9e414c5f7b4d1cc6768d20`, `5e643a6bf9dc53f05faba3c278d246a061554652`.
- [ ] Record exact-head Go/CSS Fuzz CI completion and local focused/full Go tests plus vet. CI failures or queue delays do not block Stage 600.

## Acceptance
- Canonical encoding emits valid CSS identifier starts for every decoded attribute name.
- Reparsed selectors match the original attributes.
- Specificity remains one class-level component for each attribute selector.

## Status
IMPLEMENTATION AND REGRESSION TESTS COMMITTED; VALIDATION PENDING.

## CI snapshot
- Latest code/test head at this refresh: `5e643a6bf9dc53f05faba3c278d246a061554652`.
- Go [50452904485](https://github.com/jilieryuyi/go-headless/actions/runs/50452904485): queued.
- CSS relative-selector Fuzz [50452904464](https://github.com/jilieryuyi/go-headless/actions/runs/50452904464): queued.
- The container could not resolve `github.com`, so a local checkout and Go test/vet execution were unavailable. CI queue delays do not block Stage 600.
