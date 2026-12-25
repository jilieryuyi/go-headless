# Stage 508 investigation — malformed custom-property component values (reverted)

## Initial hypothesis

An unclosed var() in a custom-property declaration might be retained until computed-value time so a use-site fallback could recover.

## Experiment

- Temporarily allowed custom-property values with unclosed simple blocks through structural declaration validation.
- The exact-head Go run [50439040202](https://github.com/jilieryuyi/go-headless/actions/runs/50439040202) showed that this changed the dependent custom-property result from inherited parent value teal to fallback lime.
- The follow-up test update and CI run confirmed that the parser's malformed-declaration recovery intentionally discards the unclosed child declaration; the parent custom property is inherited by the child.

## Decision

REVERTED. Restore strict balanced-component validation for unclosed blocks. Keep the corrected regression expectation (teal) in root css_test.go. The experiment is archived here so the rationale remains traceable; it is not an active implementation stage.
