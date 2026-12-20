---
id: ADR-0001
title: Select the first-release command scope
revision: 1
state: Current
decision_date: 2026-12-20
revision_date: 2026-12-20
approved_by: "GZ Go Lite maintainer in the design-review conversation"
approved_revision: 1
approval_ref: "../design.md#architectural-decision-approval"
---

# Select the first-release command scope (edition 1)

## Scope and context

[GZ Lite issue #21](https://github.com/tvproductions/gzlite/issues/21) assigns Go
its own deterministic tier CLI and direct legacy migration. The tool ownership
decision is GZ Lite [ADR-0008, edition 3](../reference/gzlite/v0.14.1/docs/decisions/ADR-0008-003-tools-move-to-tier-packages.md),
which preserves approval of edition 1. The released comparison is GZ Lite
`v0.14.1` at `a1992c659d15ee5b5c7f97ec0cb5989a216c5c58`. Its `backport` performs
a bounded, read-only inventory and its `verify` checks adopter artifacts and
executes required tests. The [Go handoff](../reference/gzlite/go-planning/docs/handoffs/2026-11-28-gzglite-design-continuation.md#resume-here)
left the Go assessment surface and portability rules for this review.
[Frozen Python CLI](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/cli.py)

## Alternatives

1. Ship the shared commands and use project-owned Go checks for assessment.
   This keeps the CLI smaller and leaves existing adopters to assemble baseline
   findings and evidence themselves.
2. Ship `baseline diff` and `verify` alongside the shared commands. Existing
   adopters get actionable findings and can choose when to execute Go checks.
   This adds two contracts to specify and qualify.
3. Also ship the Python-style `backport` inventory. This gives adopters a familiar
   entry point for reviewing structure. It overlaps with `baseline diff`, and the
   Go tier would need to define structural recommendations ahead of takeover work.

## Decision and rationale

Select option 2. The first release has these command responsibilities.

| Commands | First-release responsibility |
| --- | --- |
| `configure`, `status`, `version` | Preview and explicitly apply fresh configuration, inspect repository-owned state and selected hosts, and identify the running CLI. |
| `migrate`, `freshen` | Independently preview and apply reviewed changes. Recompute the full-plan fingerprint on apply, refuse drift, and preserve project-owned edits, extra catalogs, and configured host state. Migrate both known lock shapes directly to `.gzglite/` using the exact published GZ Lite history. |
| `project-settings inspect`, `initialize`, `select` | Preserve the shared two-field schema, explicit profile selection, and malformed-state refusal. |
| `portability` | Inspect tracked line endings in the selected Git worktree. |
| `vendor list`, `install`, `status`, `update`, `propagate` | Support immutable skill snapshots, preview and reconciliation, lock and tree identity, and local-edit preservation. |
| `catalog check`, `release check` | Validate skill catalog contracts and check publisher release integrity. |
| `baseline diff`, `verify` | Assess an existing project against the Go baseline and explicitly run the applicable Go checks. |

`baseline diff --project <root>` reads bounded project and baseline artifacts,
including module metadata and the presence of relevant tier and verification
files. It reports matches, gaps, and checks that still require execution. It
makes zero writes and executes zero project code. Report a recommended root
`.gitattributes` normalization policy as an assessment finding where absent.

`verify --project <root>` checks the declared module baseline and, for an adopted
project, its managed artifacts. It runs the Go checks in
[ADR-0002 edition 1](ADR-0002-001-select-go-engineering-baseline.md), reports each
result, and leaves managed configuration alone. Invoking it authorizes execution
of project test code. CI configuration and any CI results are distinct from the
local checks. Native activation and discovery have their own observations in
[ADR-0003 edition 1](ADR-0003-001-select-distribution-and-platform-support.md).

`portability --root <root>` examines the root's Git index. The first check,
`line-endings`, covers tracked regular text files with suffixes `.go`, `.md`,
`.json`, `.toml`, `.yaml`, `.yml`, `.sh`, and `.ps1`, plus `go.mod`, `go.sum`,
`go.work`, `go.work.sum`, `.gitattributes`, and `.gitignore`. A repeatable
`--path` restricts the scan to named directories inside the root. Report indexed
CRLF and mixed endings as sorted JSON findings with `check`, `artifact`, and
`message` fields and slash-separated repository-relative paths. Ignore untracked
files, links, submodules, binary entries, and working-tree-only CRLF. Exit `0`
for clean, `1` for findings, and `2` for invalid input or unavailable inspection
with a diagnostic. [Git index line-ending information](https://git-scm.com/docs/git-ls-files#Documentation/git-ls-files.txt---eol)

## Consequences

The Go assessment replaces the Python inventory outcomes with a Go-baseline
comparison. Defer the `backport` name, structural prescriptions, and takeover
to separately scoped strict-hexagonal work. The Go portability command uses
the shared index behavior and exit conventions. Its directory scope applies
to line endings, and normalization advice belongs to `baseline diff`. Python
subprocess decoding checks stay Python-specific. Use `configure` and `freshen`
for the first release's project configuration entry points, and defer a
separate `localize` repair command. OpenCode coverage is addressed in ADR-0003.
[Frozen Python portability helper](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/portability.py)

Directory-scoped index findings and the split between baseline assessment and
execution are Go-specific differences recorded here for public comparison.

The full design will define the remaining flags, state and output schemas,
and recovery for interrupted writes. The planned release bundle comes from the
[recorded first-release pins](../sources.md#first-release-component-pins).

## Confirmation

Exercise fresh adoption and both invented legacy lock fixtures through the
installed CLI. Confirm preview stability, refusal after drift, preservation,
and subsequent freshening. Check that baseline assessment reports gaps without
writes, failed Go checks cannot pass verification, and line-ending fixtures
distinguish indexed CRLF from checkout-only CRLF and invalid scope. For the
remaining commands, use the [first-release qualification scenarios](../qualification.md).

## Approval evidence

The maintainer approved edition 1 in the December 20, 2026 design review.
[Approval transcript](../design.md#architectural-decision-approval) ·
[Reviewed proposal](../superpowers/specs/2026-12-20-gzglite-0.1.0-decisions/ADR-0001-001-select-first-release-command-scope.md)

The SHA-256 of the reviewed proposal is
`a5052535eba5c709ac822b7f66169340084b019ad8119888c8b31629200cb2fc`.
The current record adds approval metadata, adjusts relative links, and
preserves the approved content and edition identity.

## Amendment history

- Edition 1, 2026-12-20. Reviewed and approved in the design-review conversation.
