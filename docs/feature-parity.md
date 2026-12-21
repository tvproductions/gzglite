# Feature parity with GZ Lite

[GZ Lite](https://github.com/tvproductions/gzlite) serves Python projects and
GZ Go Lite serves Go projects. Monitor GZ Lite's published features and mirror
the user-facing outcomes that fit Go adopters. Use Go's native project
conventions, tools, and verification when choosing how to deliver those
outcomes. Go-originated behavior is available for GZ Lite to assess independently
through Go's public records. Each project owns its own workflows, engineering policy,
implementation, component activation, and releases. The first Go release uses
the exact [GZ Lite v0.14.1](https://github.com/tvproductions/gzlite/releases/tag/v0.14.1)
baseline. Later feature reviews can cite newer versions without changing that
historical baseline. GZ Go Lite will embed its own copy of the published
migration history, with the source revision recorded as provenance.

Use the [implementation crosswalk](parity-reference.md) for the baseline's
command behavior, test cases, and later published changes that may merit a
Go-side review.

Functional parity requires Go adopters to achieve the same applicable
development outcomes from adoption and planning through implementation,
verification, handoff, and maintenance. Go tooling and project conventions
determine how those outcomes are delivered. The [roadmap](roadmap.md#product-increments)
sequences independently testable product increments and keeps applicable gaps
open until the Go tier demonstrates the outcome.

Use published GZ Lite behavior as the starting point when the shared outcome
is uncertain. Keep the tiers' product requirements aligned and document where
Go needs a different implementation. Either tier can propose an improvement
for future work with its own acceptance evidence. Preserve the exact scope and
evidence of work already shipped.

Before claiming functional parity for a pinned GZ Lite release, exercise the
full lifecycle with installed Go artifacts in invented new and existing Go
projects. Carry a scoped change through planning, implementation, focused and
full verification, handoff, resume and release evidence. Exercise a reviewed
update and rollback. Track remaining work in the [backlog](../BACKLOG.md),
report host proof gaps with the release evidence, and record exclusions with
their rationale.

## Review published behavior

When planning or preparing a release that changes a shared CLI, state, migration, catalog, or adopter workflow:

1. Read the other project's public interface, relevant decisions and release notes. Compare the last reviewed counterpart revision with the version or commit being assessed now. Record both exact source identities and distinguish published behavior from draft scope.
2. Decide how the published behavior applies to Go. Preserve a shared format where compatibility requires it. Use an idiomatic Go interface where the workflow calls for one. Document language-specific differences and deferrals with their reasons. Compare side effects, scope, and failure behavior as well as names.
3. Record the disposition in the existing Go design, issue, or release record. Cite the published counterpart evidence and document Go-originated behavior in the owning Go record.
4. Verify Go behavior through Go-owned checks. Reuse applicable public scenarios with local fixtures. Record the differences, the actual platforms checked, and any Go deferrals. Each project releases on its own schedule.

Review stale or deferred items when their governing behavior changes or the owning feature is selected. Use existing work records and releases for the review evidence.

## Initial parity map

The Go-side entries describe intended scope.

| Area | Match where applicable | Language-specific or open |
| --- | --- | --- |
| Fresh adoption | Project-scoped configuration, review before writes, managed state and an update entry point. | Go starter layout, supported runtime and toolchain, and packaging. |
| Migration and freshening | Known lock identity, reviewed fingerprint, preservation of edits, reported drift, and verified resulting state. | Go-tier paths and native plugin identity. Qualify both legacy Go lock shapes. |
| Embedded history | Consume the exact published GZ Lite release-history data and preserve provenance. | Record the source revision and digest of the Go copy when it is packaged. |
| Project settings | Two-field settings schema, explicit mode selection, validation, and preservation on refusal. | Each tier implements the operations locally. |
| Portability | Read-only inspection and actionable results with project scope. | Check tracked line endings in the Git index, with optional directory scope. |
| Vendoring and catalog checks | Immutable skill sources, preserved edits, and validated discovery contracts. | Native manifests and Go install packaging. |
| Verification and releases | Exact artifact identity, installed behavior, project scope, and evidence from each verified host. | Go CI and verification requirements. Python-specific tooling stays with GZ Lite. |
| Existing-project assessment | Assess existing state and preserve project ownership and behavior. | `baseline diff` and `verify` cover assessment and execution. `backport` is deferred. |

[Go-tier scope](https://github.com/tvproductions/gzlite/issues/21) · [Tool ownership ADR](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/decisions/ADR-0008-003-tools-move-to-tier-packages.md)

## Parity exclusions

X-Plane and XPPython3 are outside GZ Go Lite's scope. GZ Lite's separate
Python 3.12 baseline, dependency lock and scans, and embedded-host checks
address requirements of its Python adopter path. GZ Go Lite has one Go
engineering baseline and no simulator-specific adoption, tooling, or
qualification path. Its generic legacy migration still recognizes the approved
tagged `v0.6.0` lock identity through the same path as other recognized locks.
[Published Python baseline](reference/gzlite/v0.30.0/docs/baseline-policy.md#scheduled-dependency-scanning) ·
[Legacy fixture identities](parity-reference.md#legacy-migration-cases)
