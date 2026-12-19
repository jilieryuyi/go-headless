# Stage 730 — CSS :dir(auto) supplementary-plane bidi directionality

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

## Context

The first-strong resolver iterates Go runes and consults Unicode bidi classes. Existing fixtures primarily use Hebrew and Arabic characters in the Basic Multilingual Plane. This stage adds explicit coverage for supplementary-plane strong characters and combining marks so UTF-8 decoding and bidi classification remain correct beyond BMP text.

## Scope and acceptance criteria

- [x] Verify a supplementary-plane RTL strong character (Adlam U+1E900) determines RTL before later LTR text.
- [x] Verify a supplementary-plane LTR strong character (Deseret U+10400) determines LTR before later RTL text.
- [x] Verify a combining mark (U+0301, NSM) does not count as a strong character and scanning continues to the next strong character.
- [ ] Keep regressions in root `css_test.go`; production changes only if tests reproduce a defect.
- [ ] Verify exact-head Go Test/Vet on Ubuntu, macOS, Windows and bounded CSS fuzz independently.

## Implementation plan

1. Add isolated `dir=auto` fixtures using numeric character references for supplementary-plane and combining characters.
2. Assert direct `:dir(rtl)` / `:dir(ltr)` matches and first-strong ordering.
3. Make the smallest correction to UTF-8/bidi classification only if a regression is reproduced.
4. Keep tests colocated in root `css_test.go`.
5. Update master plan, roadmap, and this stage record with commits and CI outcomes.

## Progress

- [x] Audited Unicode bidi classes for Adlam, Deseret, and combining acute accent.
- [x] Archived Stage 730 plan before implementation.
- [x] Add colocated supplementary-plane regression cases in root `css_test.go` (commits `a80c10b8c37de9ca0eebe1f45a9627a66389e23c`, `578a7d6c30ec7ffb02f9469f2c25295a651b6f9d`).
- [x] Exact-head Go Test/Vet [50490745434](https://github.com/jilieryuyi/go-headless/actions/runs/50490745434) passed on Ubuntu, macOS, and Windows.
- [ ] CSS fuzz [50490745459](https://github.com/jilieryuyi/go-headless/actions/runs/50490745459) remains in progress.

CI failures or delays do not block unrelated development increments.


## Validation checkpoint
- [ ] Exact-head Go Test/Vet [50490745434](https://github.com/jilieryuyi/go-headless/actions/runs/50490745434) is queued.
- [ ] CSS fuzz [50490745459](https://github.com/jilieryuyi/go-headless/actions/runs/50490745459) is running.


## Validation checkpoint
- [x] Go Test/Vet [50490745434](https://github.com/jilieryuyi/go-headless/actions/runs/50490745434) passed on all three platforms.
- [ ] CSS fuzz [50490745459](https://github.com/jilieryuyi/go-headless/actions/runs/50490745459) remains in progress.
