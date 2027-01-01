# Stage 228 — CSS :read-only / :read-write pseudo-classes

## Goal

Add static HTML matching for read-only and user-editable text controls.

## Plan and progress

- [x] Audit pseudo-class normalization and form-control state matching.
- [x] Add colocated css_test.go coverage for editable, readonly, disabled, and inherently non-editable controls.
- [x] Implement :read-write for text-like input types and textarea when not readonly or disabled.
- [x] Implement complementary :read-only matching for all other elements/control states in the supported static model.
- [x] Add composition regressions with :required, :disabled, and :not().
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- Editable input types: text (including omitted type), search, url, tel, email, and password.
- Textarea is editable unless readonly or disabled directly/by an ancestor disabled fieldset.
- Checkbox, number, button, and other controls are treated as read-only in this static matcher.
- Contenteditable editing hosts and runtime editing state are not modeled.
- All CSS tests remain in root css_test.go.

## Verification

- Implementation, tests, and CI: pending; CI delays/failures do not block independent work.

## Implementation and CI update

- Implementation commit: [`d55844fe71902bfdd38641e54aa4b003d09d0734`](https://github.com/jilieryuyi/go-headless/commit/d55844fe71902bfdd38641e54aa4b003d09d0734).
- Regression tests: [`52f003c579640cd912f320fd678fd06ffb57b10d`](https://github.com/jilieryuyi/go-headless/commit/52f003c579640cd912f320fd678fd06ffb57b10d).
- Roadmap update: `da7385322e3a7df02fc3bf4c953b34922a531135`; master-plan update: `55d6dafe5b85d543b7941a7fc57866826adf0519`.
- Go workflow [run `50287772450`](https://github.com/jilieryuyi/go-headless/actions/runs/50287772450) was queued when checked; CSS fuzz [run `50287772502`](https://github.com/jilieryuyi/go-headless/actions/runs/50287772502) was in progress.
- Exact test-head Go workflow [run `50287781836`](https://github.com/jilieryuyi/go-headless/actions/runs/50287781836) was queued; fuzz [run `50287781892`](https://github.com/jilieryuyi/go-headless/actions/runs/50287781892) was in progress.
- Latest documentation-head Go workflow [run `50287803327`](https://github.com/jilieryuyi/go-headless/actions/runs/50287803327) was queued.
- No local test execution is claimed. Queued/in-progress CI is not counted as passing; Stage 228 remains validation-pending.

## Superseded applicability note

Stage 271 corrects the earlier bounded statement that number inputs are read-only: the HTML `readonly` attribute applies to number inputs, so an enabled number input without `readonly` matches `:read-write`. The narrower placeholder-supported type set remains unchanged.
