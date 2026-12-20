# Stage 819 — No-op DOM mutations and DOMTokenList semantics

**Status: planned**

## Scope

- Ensure setting an attribute to its existing value and removing a missing attribute do not notify.
- Define and test same-value SetTextContent and SetInnerHTML behavior.
- Ensure DOMTokenList Add(existing), Remove(missing), Toggle(token, force=current), and Replace(missing, new) do not rewrite class text or notify.
- Ensure invalid token batches are atomic and do not mutate class values or notify.
- Preserve original class attribute formatting when a token operation makes no semantic change.
- Keep tests in root page_test.go.

## Acceptance criteria

- [ ] No-op mutations do not emit OnChange or rewrite the DOM.
- [ ] Real mutations emit exactly one OnChange.
- [ ] Invalid token operations are atomic.
- [ ] Focused/full/race tests and vet run where available; CI remains non-blocking.

## Progress log

- 2026-12-20: source audit found SetTextContent and SetInnerHTML always notify, even when resulting content is unchanged. DOMTokenList Add/Remove also serialize the full token list even when no token changes, potentially normalizing whitespace and causing an unintended attribute mutation.
