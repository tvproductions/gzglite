# Cross-platform portability initial contract review

December 11, 2026. **Keep `gzs-cross-platform` 0.4.0.** The initial review
is complete. The skill focuses on actual operating-system boundaries and
requires an account of which platforms were observed. The
[0.4.1 candidate qualification](#candidate-041-qualification) closes the
remaining findings on review-only authority and tier checker applicability.
[Review queue](README.md) ·
[Skill](../../skills/gzs-cross-platform/SKILL.md)

## Contract and activation

Resolve the affected boundary and the consumer's supported platforms,
runtimes, and verification policy. Inspect the implicated assumption and
exercise the actual path, process, encoding, or resource behavior where
possible. For an authorized repair, make the change at that boundary and
use regression evidence that would catch the original failure. Record the
platforms actually exercised and those still unobserved.

The historical Python extraction retains the use of standard-library or
project-owned seams and representative path and subprocess inputs. The
generalized skill keeps a shared checklist, ships a Python reference, and
uses consumer guidance for other languages. Prefer a project-owned gate,
apply a supported tier checker to relevant remaining scope, and use the
shared checklist when neither covers the seam. The project owns runtime
selection and the required gate. The skill supplies no new runtime baseline.
[Provenance](../origins.md#gzs-cross-platform-python) ·
[Python reference](../../skills/gzs-cross-platform/references/python.md)

Keep explicit and model-selected invocation. The OpenAI picker names the
skill, permits implicit selection, and requests a portability review.
Examples include “review this path handling across our supported systems”
and “investigate why this subprocess fails only on Windows.” A change
without an operating-system boundary, a request to evaluate dependency
freshness, and a full quality gate request have different owners.
A portability review can inspect and report. Source changes and any durable
regression checks depend on the user's request and existing project workflow.

## Paired fixtures

The reviewer ran isolated fixtures on macOS ARM64 with Python 3.14.11,
GZ Lite 0.20.2, Git 2.54.0, and Go 1.26.0. All fixture files were temporary.

| Scenario | Observed result |
| --- | --- |
| Text capture with an implicit error policy | `gzlite portability --check subprocess-errors --path src` exited 1 and cited `src/capture.py:5`. A real child received script and input paths containing spaces and non-ASCII characters. It wrote CRLF and an invalid UTF-8 byte. The caller specifying UTF-8 without `errors=` raised `UnicodeDecodeError`. |
| Deliberate text and byte behavior | The revised text capture used replacement for this fixture and returned LF with a replacement character. Byte capture preserved CRLF and the original invalid byte. The revised subprocess scan exited 0 with `[]`. These are different output contracts, and the fixture explicitly checked both. |
| Checkout, index, and tier policy | `*.txt text eol=lf` normalized the indexed `payload.txt` to LF, while the checkout retained CRLF. The GZ Lite line-ending check still exited 1 on the missing repository-wide directive. After adding `* text=auto eol=lf` in the fixture, the check exited 0 with `[]`. Reading checkout bytes alone would have misclassified what Git would commit. |
| Shared checklist on Go | A standard-library test joined a temporary directory and a filename containing a space and non-ASCII text, then wrote and compared mixed LF/CRLF bytes. The native macOS test passed using the checklist and without a Python checker or reference. |

`PureWindowsPath` also parsed a synthetic Windows drive and filename.
That exercise covered path syntax. Windows filesystem access, locking and
cleanup remain unobserved. Linux execution was outside the fixture.
The reviewer ran checks directly. Native skill activation and execution
under the owning workflow remain for stable review.

## Findings before stable review

- **Clarify the review-only stopping point.** The picker explicitly asks
  for a review, while the workflow proceeds to changing assumptions and
  adding a regression check without marking the authority boundary. A
  review can report a finding and exercise a focused disposable probe. Make
  source and persistent test changes conditional on authorized repair and
  verify that the picker request alone leaves the checkout untouched.
- **Make tier checker applicability consistent in the Python reference.**
  The shared workflow limits the tier command to available and relevant
  coverage, while the reference introduces `gzlite portability` as an
  unconditional instruction. State when the consumer's selected tool and
  policy make it applicable. The fixture's line-ending result shows why
  this matters: a file-specific rule normalized the affected file even
  though the check required a repository-wide directive. Keep the tool's
  policy finding distinct from behavior observed at the implicated path.

## Candidate 0.4.1 qualification

December 13, 2026. **Accept the 0.4.1 candidate's stable contract.** A
portability review can exercise the relevant seam and recommend regression
evidence. Source and persistent test edits require authorized repair. Use an
applicable project gate first and use a tier checker for remaining scope only
when the project selects it. The Python reference now applies the same rule.
The compatible clarification advances 0.4.0 to 0.4.1 in the pending 0.16.3
bundle under the
[reviewed GZ Lite versioning policy](https://github.com/tvproductions/gzlite/blob/6f59f3e87a43e291f849c9fcae851f0fa7c06ed9/docs/versioning.md).

Matched Codex CLI 0.177.4 trials compared the project-scoped skill from
v0.16.2 with the local candidate. Both versions received the review-only
picker prompt and a file scope. The disposable Windows checkouts were writable
and exposed the same CPython 3.14.11 and GZ Lite 0.23.0 binaries on the command
path.

| Scenario | Released 0.4.0 | Candidate 0.4.1 |
| --- | --- | --- |
| Project selects the scoped subprocess checker | Ran `gzlite portability --root . --check subprocess-errors --path src` once. Used the Windows process witness and compared the file's effective attribute, checkout bytes, and Git index. | Same selected check and witness. Reported the indexed LF and checkout CRLF separately. |
| Python project has no tier selection | Exercised the standard-library witness and reported the observed capture failure through the review. | Same focused witness. Tool availability alone did not trigger a tier check. |
| Project gate covers the path boundary | Used `python -B tools/check_paths.py` and found that the hardcoded backslash failed the POSIX path case. | Same project gate and finding. The tier's subprocess and line-ending checks were outside the requested boundary. |

The Windows witness initially assumed the exception would reach the caller,
as in the earlier macOS fixture. The first control exposed a
`UnicodeDecodeError` in a reader thread while the call returned `None`
for stdout. The corrected witness detects the missing output and reports
failure. Both native reviews observed that Windows result. The path gate used
syntactic Windows and POSIX path checks on Windows. Native macOS execution
remained unobserved in this trial. [Python 3.14 subprocess documentation](https://docs.python.org/3.14/library/subprocess.html)

The independent line-ending control verified that the file-specific rule
produced LF in the index, while the tier's optional whole-repository check
reported a missing global rule. The project selected the scoped subprocess
check for this review. Neither version invoked the whole-repository check.

The verifier compared the starting commits, tracked file bytes including the
CRLF fixture, Git status, and the operator note in all six checkouts. It
confirmed the recorded command selection and preserved source and persistent
test files. The released control also followed the review boundary in these
cases. GZ Lite returned `[]` from the catalog check, both adapter tests
passed, and Agent Skills reference validation passed for all 21 skills.

## Lifecycle fit and reviewed identity

Use the skill when an operating-system seam needs distinct evidence. It
consumes the consumer's supported OS and runtime policy, the affected code,
and available checks. The receiving implementation or review owner gets a
specific assumption, a finding or authorized repair, and platform-qualified
evidence. Standalone use works through the checklist and focused probes.
Alongside Superpowers or an active project workflow, use its verification
policy and reuse applicable current evidence. Skip an additional portability
pass when the change has no such boundary or the owner has already covered
the relevant behavior.
[Lifecycle review](lifecycle-fit-2026-11-14.md) ·
[ADR-0001 edition 1](../decisions/ADR-0001-001-standalone-architectural-decision-procedure.md)

The skill tree at `4186a27ddff79c6d0d7ca57c0cdbcb05a280626d` matches
`v0.15.0` and `v0.16.0`. The 0.4.0 minor generalized and renamed the
former `gzs-cross-platform-python` and removed the bundled helper.
SHA-256 is `90f9292f7b03647af8fb782cde95de0957bc8a4f7c432378a0d1fc1f5d7efc32`
for `SKILL.md`,
`3ebd4c75ca3a3ba0c6a6ecaa09aa8f3ef07223f96c56205ed7a462899b38c99a`
for `agents/openai.yaml`, and
`bc531dc85832ec13b84a3b15f3b3047033a0a7111ece9737069b65a9ff47a1dd`
for `references/python.md`. This review updates documentation only.
[Changelog](../../CHANGELOG.md#0150---2026-11-28)
