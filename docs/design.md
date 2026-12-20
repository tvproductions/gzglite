# Proposed first-release design

**Target:** GZ Go Lite `0.1.0`. This document reconstructs the recorded scope and decisions. It is the starting point for review of the Go design.

## Purpose and ownership

The November 27 plan gave the GovZero skills stack a permanent Go tier. The Go CLI should make deterministic project operations repeatable and reviewable. It should cover both starting a Go project and updating a project that already uses the skills stack. The Go project owns its runtime, tooling, verification policy, and product code. GZ Lite supplies a reviewed behavioral reference for shared features.

| Owner | Responsibility |
| --- | --- |
| GZ Go Lite | Go adoption and reconciliation policy, CLI, Go engineering baseline, managed project configuration, native distribution, and `gzgl-update`. |
| GZ Lite | Python-tier implementation and policy, plus the historical release data published for shared migration provenance. |
| gz-skills | Portable engineering skills and language references. Projects can use these independently. |
| Superpowers and Superpowers Backplane | Their development workflows and progression. Each retains its own release and adoption authority. |
| Adopting project | Product decisions, local edits, project scope, mode selection, verification, and approval of changes. |

The [approved tool ownership ADR](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/decisions/ADR-0008-003-tools-move-to-tier-packages.md) places the deterministic helpers in the language tiers and preserves a standalone prose path in gz-skills.

## Recorded first-release scope

- Implement the Go tier from the behavioral reference in GZ Lite `v0.14.1`. Use `gzglite` for the CLI, `.gzglite/` for tier state, `gzglite-0-1-0` for the first release marketplace, and `gzgl-` for tier skills, starting with `gzgl-update`.
- Cover a fresh Go adopter, direct migration from the earlier GZ Starter state, reviewed updates within the Go tier, project settings, portability, skill vendoring, catalog validation, and release integrity.
- Use the exact `v0.14.1` companion component pins for the first Go release. Superpowers and gz-skills are enabled in that pinned bundle. Superpowers Backplane is pinned with activation deferred. See [the pinned bundle and follow-on sequence](sources.md#first-release-component-pins).
- Preserve the portable fallback supplied by gz-skills `v0.15.0`. The November 28 handoff schedules dedicated Go language references through gz-skills after the initial Go tier release, followed by a later aligned tier pin.
- Qualify both legacy Go lock shapes with disposable fixtures, and exercise a fresh Go repository with the installed CLI. Existing project migrations require the adopting project's authorization.

[Release order](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#3-release-train-m) · [Go design handoff](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/handoffs/2026-11-28-gzglite-design-continuation.md#confirmed-release-scope)

## Decisions still open in the design

| Decision | Recorded proposal or question |
| --- | --- |
| Assessment of an existing Go project | Use `baseline diff` and `verify` for the first release. Defer `backport` and structural takeover to separate strict-hexagonal work. The maintainer had yet to resolve this scope call when the handoff was saved. |
| Portability rules | Start with tracked-file line-ending inspection. Specify Go-specific checks, input scope, findings, and exit behavior before treating it as the first-release contract. |
| Distribution and host coverage | The draft proposed Windows CI with PowerShell. Confirm whether macOS or Linux must also pass before release, which native hosts to qualify on each OS, and how users install the Go CLI. |
| Go engineering baseline | Set the supported Go family and patch policy, tool and dependency policy, module conventions, and project verification commands for an actual Go consumer. |
| Local development scripts | Choose script tooling when the repository has a concrete need. Python remains an option. The Go adopter-facing CLI and local development scripts are distinct decisions. |
| Command and artifact parity | Settle the Go command and state contracts, shared history fixture, native manifests, parity records, and release evidence against the exact Python-tier reference. |

The handoff calls for reviewing the reconciled Go design before implementation. Where the reconciled design requires a new architectural decision, preserve approval of the exact decision edition before dependent work. [Unresolved decisions and authority](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/handoffs/2026-11-28-gzglite-design-continuation.md#resume-here)
