# Feature parity with GZ Lite

[GZ Lite](https://github.com/tvproductions/gzlite) and GZ Go Lite are counterpart projects. Aim for equivalent user-facing behavior where both language tiers have the same need. Each project owns its runtime, dependency policy, engineering baseline, implementation, and releases. The first Go release uses the exact [GZ Lite v0.14.1](https://github.com/tvproductions/gzlite/releases/tag/v0.14.1) baseline. Later feature reviews can cite newer versions without changing that historical baseline.
Use the [implementation crosswalk](parity-reference.md) for the baseline's
command behavior, test cases, and later published changes that may merit a
Go-side review.

## Review in both directions

When planning or preparing a release that changes a shared CLI, state, migration, catalog, or adopter workflow:

1. Read the other project's public interface, relevant decisions and release notes. Compare the last reviewed counterpart revision with the version or commit being assessed now. Record both exact source identities and distinguish published behavior from draft scope.
2. Decide how the change applies to the other tier. Carry a shared behavior forward, adapt it to the tier's runtime, record why it is language-specific, or defer it with a reason and an owner. A name match is insufficient when side effects, scope, or failure behavior differ.
3. Record the disposition in the existing owning design, issue, or release record. Link the equivalent work from the other repository when follow-up is needed. Review improvements originating in Go for Python applicability as well as reviewing Python changes for Go.
4. Verify equivalent behavior in the projects that ship it. Use the same public scenarios or fixtures where they make sense. Record the remaining differences, the actual platforms checked, and any deferred work. Each project can release on its own schedule with its documented scope.

Review stale or deferred items when their governing behavior changes or the owning feature is selected. Use existing work records and releases for the review evidence.

## Initial parity map

The Go-side entries describe intended scope.

| Area | Match where applicable | Language-specific or open |
| --- | --- | --- |
| Fresh adoption | Project-scoped configuration, review before writes, managed state and an update entry point. | Go starter layout, supported runtime and toolchain, and packaging. |
| Migration and freshening | Known lock identity, reviewed fingerprint, preservation of edits, reported drift, and verified resulting state. | Go-tier paths and native plugin identity. Qualify both legacy Go lock shapes. |
| Embedded history | Consume the exact published GZ Lite release-history data and preserve provenance. | Record the source revision and digest of the Go copy when it is packaged. |
| Project settings | Two-field settings schema, explicit mode selection, validation, and preservation on refusal. | Each tier implements the operations locally. |
| Portability | Read-only inspection and actionable results with project scope. | Select Go-specific checks. Tracked line endings were proposed as the first case. |
| Vendoring and catalog checks | Immutable skill sources, preserved edits, and validated discovery contracts. | Native manifests and Go install packaging. |
| Verification and releases | Exact artifact identity, installed behavior, project scope, and evidence from each verified host. | Go CI and verification requirements. Python-specific tooling stays with GZ Lite. |
| Existing-project assessment | Assess existing state and preserve project ownership and behavior. | Decide the first-release boundary for `baseline diff`, `verify`, and `backport`. |

[Go-tier scope](https://github.com/tvproductions/gzlite/issues/21) · [Tool ownership ADR](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/decisions/ADR-0008-003-tools-move-to-tier-packages.md)
