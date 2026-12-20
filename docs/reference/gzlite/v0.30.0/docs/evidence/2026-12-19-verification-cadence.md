# Verification cadence and parallel unittest — December 19, 2026

The published baseline is [v0.27.0](https://github.com/tvproductions/gzlite/releases/tag/v0.27.0)
at `6d6b8bedf0e09e62d25f59578e495f25b7ba2727`. The 0.27.1 lock work
joined the 0.28.0 scope before publication. The selected minor covers focused
publisher and adopter hooks, one parallel verifier per adopter CI job, the
workspace and standalone X-Plane runner pins, and the guarded Git lookup fix.
The original working-tree results below used the 0.27.0 version mirrors and cover
the publisher working tree based on `9c8bde21ae3890bd7ceb31fb0b4b1760799571c9`.
The earlier [hosted run](https://github.com/tvproductions/gzlite/actions/runs/50513287047)
passed on that commit and spent 90 seconds in the pre-commit step on Linux.

## Measured results

- A mixed publisher hook invocation checked all three locks, the generated
  adopter instructions and the routing logic. It passed 45 tests in 7.33
  seconds of hook time. The update transaction hook later passed 43 tests in
  82.62 seconds, including the two selected undo and failure cases.
- The parallel publisher suite ran 561 tests with four module workers in
  769.257 seconds on managed macOS CPython 3.14.11. It passed with two skips.
  The enclosing pre-commit command flagged working-tree edits made during the
  run. Ruff lint, format, ty and the focused hook passed for the later
  routing edits. The suite includes the exhaustive interruption matrix.
- An instrumented run of
  `TransactionCase.test_keeps_user_file_inside_created_directory` passed in
  29.945 seconds. It made 140 `git rev-parse` calls that together took 25.66
  seconds. The update store repeatedly resolves the same worktree's Git
  directory through `codex_recovery.state_dir`. On the full run, the other
  workers finished while one worker was still traversing the nested matrix
  in `TransactionCase.test_interruption`.
- Recovery now reuses Git's worktree resolution while holding the checkout
  lock. Each lookup checks the `.git` marker and the identity of the locked
  directory, retaining the existing privacy checks under
  [ADR-0018](../decisions/ADR-0018-001-isolate-update-review-and-recovery.md).
  The same instrumented test then passed in 2.868 seconds with nine
  `git rev-parse` calls, which took 0.90 seconds. The complete interruption
  test passed in 57.396 seconds, and the two-test transaction hook passed in
  13.67 seconds. The linked-worktree round trip, 16 Codex recovery tests and
  six reviewed-update CLI tests passed. A fresh source-independent wheel
  passed the two guard regressions outside the checkout.
- The worked workspace passed its hooks and reported `field-report: 5` in a
  disposable managed 3.14.11 checkout. Its final unittest hook skipped a
  README-only change and passed both workspace contract tests upon a test
  change. The standalone 3.12.16 X-Plane baseline passed runner success and
  deliberate-failure probes. Embedded XPPython3 remains unverified.
- All three uv locks pin [unittest-parallel 1.8.6](https://pypi.org/project/unittest-parallel/1.8.6/).
  The affected locks checked cleanly under uv 0.13.9. Coverage 7.18.0 was
  added to the worked workspace and was already pinned in the other two
  locks. OSV returned zero known advisories for those exact versions.
  Packaged resource parity and bundle validation passed. The distribution
  verifier passed on the wheel built before the Git lookup fix. The rebuilt
  wheel after that fix passed the targeted installed checks above. Focused
  `gz-mindload` runs scored the hook and the recovery changes, with a maximum
  of 14 against the ceiling of 15. The prior 0.27.0 remediation and the
  historical 60 findings
  remain in the [publisher evidence](../handoffs/2026-12-17-mandatory-adopter-naming-layout-handoff.md#0270-acceptance-follow-up).

## Canonical adopter migration

The maintainer approved [ADR-0019 edition 1](../decisions/ADR-0019-001-assign-full-adopter-verification-to-integration.md)
for the paired hook, recipe and verifier. The local verifier run exercised 50
cases with one Windows-only skip. It covered both recipe shapes, the legacy
hook, focused execution when another module fails, independent suites,
omitted and skipped tests, and unchanged coverage failure propagation. The
normal commit hooks passed at `126fa9b`. Release preflight passed Ruff C901,
Lizard C/C/C (1,663 functions, maximum 20), qualified cognitive scoring (1,579
functions, maximum 15), deptry and the import contract. The targeted suite
passed again after the C/C/C and CLI dependency adjustments.
The clean source-independent 0.27.0-metadata wheel also passed the installed
adopter fixture, including exact dependency metadata and both recipe assets.
That fixture exercised the focused hook, parallel verifier and original
coverage failure outside the publisher checkout.

Hosted CI on the release commit and release acceptance remain open. Fresh
Codex CLI 0.179.0 discovery at the root and `src/` matched
the tracked 0.20.0 marketplace for the selected skills. Other hosts and
Backplane were outside this run.

## v0.28.0 candidate disposition

The local release gate passed on `873dd4a2a00c5e4481feaa60c5b71213cbede872`.
The full run collected 567 cases, skipped two and completed in 509.466 seconds.
The source-independent build, installed distribution, version mirrors and local
release guard passed. The annotated tag points to that commit.

[Exact-commit CI](https://github.com/tvproductions/gzlite/actions/runs/50521961044)
passed release integrity and the standalone X-Plane baseline. Its Linux gate
failed two adopter fixtures during offline dependency resolution. The lock step
needed cached registry metadata for PyYAML. The same failure reproduced with
an empty local uv cache. The fixture setup now resolves its pinned requirements
online. Both failed fixtures and the POSIX product-test fixture then passed
independently with fresh empty caches. Product execution remains locked.

The `v0.28.0` tag is retained as the candidate record. Its failed exact-commit
CI blocks publication. The last published baseline remains v0.27.0.

## v0.28.1 release scope

The maintainer authorized the corrected candidate after the fixture failure.
The change from published v0.27.0 remains a minor release in scope. Version
0.28.1 carries that work and the fixture correction because the immutable
v0.28.0 tag is already assigned to the failed candidate.

The fixture correction at `5f47a79` passed the normal commit hooks and the
three individual cold-cache checks above. The previous full local suite and
installed-distribution check cover the shared implementation. Verify the new
version mirrors and installed artifact locally, then require the full hosted
gate on the exact v0.28.1 commit before publishing.
