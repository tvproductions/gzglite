---
id: ADR-0019
title: Assign full adopter verification to integration
revision: 1
state: Current
decision_date: 2026-12-19
revision_date: 2026-12-19
approved_by: "project maintainer in this conversation"
approved_revision: 1
approval_ref: "#approval-evidence"
---

# Assign full adopter verification to integration — edition 1

## Scope and context

The [0.28.0 verification scope](../../ROADMAP.md#0280-verification-scope)
requires shorter routine feedback and `unittest-parallel` in both adopter
lanes. The canonical single-project workflows currently run `gzlite verify`
directly and repeat it through the unittest hook. Routine local commits run
the same full gate. [ADR-0010](ADR-0010-003-support-a-posix-adopter-ci-recipe.md)
binds the current workflow steps. [ADR-0003](ADR-0003-001-own-bootstrap-verification-in-the-starter.md)
owns bootstrap applicability and fail-closed test evidence.

## Alternatives

- Use `unittest-parallel` behind both existing calls. This preserves the recipe
  but repeats full discovery and execution in CI and on each local commit.
- Give the installed verifier distinct routine and integration invocations and
  make the full invocation the sole suite owner in canonical integration jobs.
- Hand the whole lifecycle to adopter-owned scripts. This gives projects
  flexibility but leaves the supported single-project workflow without a
  common bootstrap, discovery and coverage-accounting contract.

## Decision

Choose the second option. Keep `gzlite verify` as the full, fail-closed public
invocation. Add a separate routine hook invocation that retains bootstrap and
first-source safeguards and checks affected tests or a project-owned smoke
selection. Keep the suite ownership and successful-test accounting in the full
verifier, using the locked `unittest-parallel` process runner. Retain project
ownership of independent suites, coverage thresholds and dependency groups.

Run the full verifier once per canonical CI job alongside Ruff lint, Ruff
format and ty. The full invocation validates the required hook configuration.
Qualify execution of the routine hook when the hook changes. Preserve the
approved runner sets, archive authentication, exact checkout checks, and legacy
hook and recipe compatibility. Workspaces and XPPython3 keep project-owned
verification, with the runner pinned in their managed development environment.

## Consequences and confirmation

Established adopters review the hook and CI migration together and record
exact-event results. Projects keep their existing hooks and CI until that
migration. Check an invented adopter before and after first implementation.
Exercise a missing or empty suite, a failed case, external or omitted tests,
and an independent suite. Check both recipe variants for one full invocation
per job and preservation of the other routine checks. Hosted runner and
embedded-host evidence require their actual environments. Approval covers the
verification contract. Adopter writes and publication retain their existing
authorization boundaries.

## Approval evidence

On December 19, 2026, the project maintainer selected this exact answer in
response to the request to approve ADR-0019 edition 1 as written:

> I approve ADR-0019 edition 1 as written

The [reviewed edition](approvals/ADR-0019-001-reviewed.txt) has SHA-256
`267656f5a28deb012c38756a0f6588ad4728b7560768a08aa056fe609be9aa8d`.
The current record captures approval metadata and adjusts links for its
directory. The approved decision text is preserved in the reviewed edition.
The new gate replaces the duplicate-execution provision of ADR-0010.
Its authenticated checkout, platform and verification constraints still apply.
