# Stage 1 DOM selector fuzz safety

## Scope

Add a Go fuzz target for the supported selector subset and malformed or unsupported selector strings. The goal is to catch panics and unstable behavior when selector parsing receives arbitrary input.

## Coverage

- Seeds include tag, ID, class, attribute, and same-element compound selectors.
- Seeds include empty, truncated, malformed, and unsupported combinator/list forms.
- The target asserts that repeated queries over the same document return consistent match counts.
- Fuzz target is colocated in `document_test.go` with the DOM selector implementation.

## Verification

Go's ordinary test run executes the fuzz seed corpus. Extended mutation fuzzing can be run with:

```sh
go test -run=^$ -fuzz=FuzzSelectorPredicateNoPanic -fuzztime=30s
```

The preceding compound-selector GitHub Actions run has not completed yet; this commit also requires fresh CI verification.
