# Stage 234 — CSS :default submit-button boundaries

## Goal

Improve the static :default pseudo-class approximation around submit button types and nested form subtrees.

## Plan and progress

- [x] Audit submit-capable button type handling.
- [x] Treat missing, empty, and invalid button type values as the submit state; preserve explicit button/reset exclusions.
- [x] Stop an ancestor form's default-button traversal at nested form elements.
- [x] Add css_test.go coverage for nested forms, invalid/empty button types, explicit button/reset types, and input image submit controls.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- The matcher uses nearest ancestor form ownership and static DOM traversal.
- Explicit form= ownership and complete HTML form-owner algorithms remain out of scope.
- Nested form behavior is tested against the repository's parsed DOM representation; malformed markup recovery may differ from browser HTML parsing.
- All CSS tests remain in root css_test.go.

## Commits

- Implementation: cd632c3dcc31187b9b6365f4e90f6e5dac96e933
- Tests: ce0b2a4a2bb95a126d5fee4ddc2d471f05876c05

## Verification

- CI status: pending initial lookup.
- No local test execution is claimed.

## CI status update

- Implementation commit: Go/Fuzz workflow states queried in GitHub Actions for `cd632c3dcc31187b9b6365f4e90f6e5dac96e933`.
- Test commit: Go/Fuzz workflow states queried in GitHub Actions for `ce0b2a4a2bb95a126d5fee4ddc2d471f05876c05`.
- Verification remains pending until the relevant jobs complete.
- No local test execution is claimed.
