---
name: gzs-idiomatic-pattern-apply
description: Use after one concrete design-pattern candidate and a target idiom in the project's language have been selected and the user has authorized the refactor.
compatibility: Requires inspectable source and a runnable project-approved behavioral verification seam.
metadata:
  govzero-version: "0.3.0"
  govzero-portability: "portable"
  govzero-origin: "gz-skills"
---

# GovZero Idiomatic Pattern Application

Refactor one pattern imported from another language's idioms into the selected
idiomatic form. Preserve observable behavior and relevant boundaries. The active
project implementation workflow owns scope, ordering, gates, and evidence.

## Discovery and fallback

Identify the project's language. Load its `references/<language>.md` when
available. Only the [Python reference](references/python.md) ships today.
Go guidance arrives with `references/go.md`. Until then, use the shared workflow
and evidence from the Go project and its supported language documentation.
Do not apply the Python reference to Go code.

Prefer the active workflow's checks. Otherwise use the repository's documented
commands and neighboring test style. Inspect source and tests directly to
understand the candidate. If you cannot verify the selected idiom against the
supported runtime or run a behavior check, report the gap before rewriting.

## Apply one candidate

1. Confirm the authorized candidate, selected idiom, supported runtime, affected
   callers, and public or plugin contracts. Return the candidate for review if
   the proposed form would erase a useful domain concept or architectural port.
2. Establish a focused behavior test or executable characterization that covers
   the candidate's purpose and meaningful edge cases. Record a passing baseline
   against the original. If it exposes a defect, follow the project's correction
   route. Keep the behavior assertions for the refactor.
3. Capture relevant baseline evidence, such as public API behavior, dependency
   direction, complexity, or class/module size. Use configured project probes
   where they apply and treat measurements as evidence about the change.
4. Change the smallest coherent slice. Rerun the same behavior witness and check
   affected callers and neighboring tests. If the selected idiom proves
   unsuitable, explain the alternative within the authorized scope or stop for
   review before changing the design.
5. Rerun relevant measurements and the project's required verification unless
   the active workflow owns the final gate. Investigate meaningful regressions
   and correct or revert a behavioral or boundary regression before completion.

Report the selected candidate and target, original and final shape, unchanged
behavior witness with before and after commands and results, relevant boundary
or metric changes, final gate outcome, and any limits. Use the project's
reporting mechanism when it requires one.
