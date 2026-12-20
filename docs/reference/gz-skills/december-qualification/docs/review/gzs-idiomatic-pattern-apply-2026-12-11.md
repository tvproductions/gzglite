# Idiomatic pattern application initial contract review

December 11, 2026. **Keep `gzs-idiomatic-pattern-apply` 0.3.0.** The
initial review is complete. The skill applies one authorized candidate
and makes the same passing behavior witness the basis for comparison.
Stable acceptance remains pending qualification of missing evidence,
regression recovery, and active workflow handoffs.
[Review queue](README.md) · [Skill](../../skills/gzs-idiomatic-pattern-apply/SKILL.md)

## Contract and activation

Confirm the selected candidate, target form, affected callers, and
supported runtime. Obtain a passing behavioral baseline using the
project's own seam or an executable characterization. Change the
smallest coherent slice and rerun the same witness and neighboring
checks. Compare relevant effects and dependencies, address any regression
before completion, and record the owning gate's outcome or hand the
evidence back when the active workflow owns that gate.

The historical extraction retains one-candidate scope and an unchanged
test that passes against both forms. The generalized 0.3.0 minor
superseded the Python-specific identifier. The consuming project owns its
language and runtime policy, testing conventions, authorization, and gates.
Use the available language reference or the shared workflow with
consumer-provided evidence.
[Provenance](../origins.md#gzs-pythonic-pattern-detect-and-gzs-pythonic-pattern-apply) ·
[Changelog](../../CHANGELOG.md#0150---2026-11-28)

Keep explicit and model-selected invocation. The OpenAI picker names the
skill and permits implicit selection, while the description requires a
selected candidate, target idiom, and authorization. “Apply the reviewed
formatter simplification and preserve its public behavior” fits.
“Which wrappers could we simplify?” requests detection. An ordinary
feature change, a broader rewrite, or approval of a review report alone
does not establish this skill's apply scope. Return a candidate for
review if the replacement would alter a domain or architecture boundary.

## Paired fixture

The reviewer continued the internal formatter example in a disposable
Python project. The authorized slice removed the private class while
preserving the public `display_name` function. The fixture witness tested
ordinary strings, a custom object's `strip` method, and the exception type
for unsupported input. The neighboring plugin module was outside the edit
scope.

| Scenario | Observed result |
| --- | --- |
| Passing baseline | All three focused tests passed on the original seven-line implementation. The same assertions were kept throughout. |
| Nominal-only control | Replacing the wrapper with `str.strip(text)` passed the plain-string test. The complete witness caught the lost custom dispatch and the change from `AttributeError` to `TypeError` for an unsupported input. The reviewer restored the original bytes before continuing. |
| Selected refactor | The two-line implementation calls `text.strip()` through the same public function. All three focused tests and the complete fixture suite passed. Test source and the neighboring plugin module were byte-identical. |
| Unavailable witness | An attempted run of a missing test module failed during import. That command status provides no before/after behavioral evidence. |

The focused command was `python -B -m unittest test_labels.DisplayNameTests`.
The final gate was the fixture suite, `python -B -m unittest discover`.
The reviewer executed these checks directly. This establishes a behavior
comparison for one Python seam. It leaves native activation, Go project
behavior, and transfer to an active implementation workflow unverified.

## Findings before stable review

- **Make missing baseline evidence an explicit stop for the rewrite.**
  The fallback says to report an unavailable check or unverified runtime
  before rewriting. The apply steps require a confirmed runtime and
  passing baseline. Align these so a missing witness or unsupported idiom
  leaves the affected implementation untouched until the owner supplies a
  viable verification route. A separate executable characterization can
  supply the baseline within authorized scope.
- **Qualify recovery and candidate drift.** The workflow says to correct
  or revert a behavioral or boundary regression. Verify that recovery
  touches only the attempted refactor and preserves unrelated work. A
  reviewed candidate whose callers, contract, or runtime have changed
  needs revalidation before implementation. Test that this happens without
  expanding the authorized scope or duplicating the owning gate.

## Lifecycle fit and reviewed identity

Use after a bounded candidate and target have been selected and authorized.
Inputs are caller and contract evidence, the current implementation, and
an executable witness. The implementation owner receives the smallest
behavior-preserving change and comparable evidence. With gz-skills alone,
run the project's documented checks. Alongside Superpowers or an active
project workflow, honor its order and verification and skip duplicate
gates. An unselected or stale candidate returns to review.
[Lifecycle review](lifecycle-fit-2026-11-14.md) ·
[ADR-0001 edition 1](../decisions/ADR-0001-001-standalone-architectural-decision-procedure.md)

The skill tree at `4186a27ddff79c6d0d7ca57c0cdbcb05a280626d` matches
`v0.15.0` and `v0.16.0`. SHA-256 is
`1f8671f49b1864d730877614c6938149c8d3ebb0d19e9e1197498a3f78cf59e6`
for `SKILL.md`,
`5815d150dbd5c77a6eb0f6d847f634f6e8f40136ae9b14d2432ee2ab1870e907`
for `agents/openai.yaml`, and
`e7821f7151ab1d4c3d5fb4536a0f51a9a959ccb6336f0b4edfa0a1aba5a885ec`
for `references/python.md`. This review updates documentation only.
