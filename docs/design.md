# First-release design

The intended first release is GZ Go Lite `0.1.0`. The recorded scope and approved
decisions below govern the remaining release design.

Review the [0.1.0 release design](superpowers/specs/2026-12-20-gzglite-0.1.0-release-design.md)
and its [decision for interrupted-write recovery, ADR-0004 edition 2](decisions/ADR-0004-002-recover-interrupted-project-changes.md).
The [parity roadmap](roadmap.md) sequences later GZ Lite outcomes for separate
Go review and qualification.
The [post-release handoff](handoffs/2026-12-21-gzglite-0.1.0-post-release.md)
records the published baseline and current resume point.
The [implementation plan](superpowers/plans/2026-12-20-gzglite-0.1.0-implementation.md)
sequences the approved release design for implementation and qualification.

## Approved architectural decisions

The maintainer approved these editions on December 20, 2026.
[GZ Lite issue #21](https://github.com/tvproductions/gzlite/issues/21)

- [ADR-0001 edition 1, command scope](decisions/ADR-0001-001-select-first-release-command-scope.md)
- [ADR-0002 edition 1, Go engineering baseline](decisions/ADR-0002-001-select-go-engineering-baseline.md)
- [ADR-0003 edition 1, distribution and supported platforms](decisions/ADR-0003-001-select-distribution-and-platform-support.md)
- [ADR-0004 edition 2, interrupted-write recovery](decisions/ADR-0004-002-recover-interrupted-project-changes.md)

On December 21 the maintainer approved [ADR-0005 edition 1, hosted release
qualification](decisions/ADR-0005-001-qualify-releases-on-hosted-ci.md). It
replaces the requirement to pass all native host checks before publication.

## Purpose and ownership

GZ Go Lite is the Go tier of the lightweight GovZero portfolio. GovZero
principles govern both its product behavior and its engineering practice. The
CLI previews adoption changes and binds migration and freshening to the inputs
the adopter reviewed. The project preserves human decisions and records
verification evidence for the exact artifacts it qualifies. Start with `gz-atlas`
for GovZero orientation.

Go and Git are prerequisites for the adopter's development environment. Use
the approved Go toolchain for project development, verification, and any
source-run helpers deployed with the tier.

The portfolio's other language tier is GZ Lite. It serves Python projects in
tandem with gz-skills and Superpowers Backplane. The tiers' repositories,
implementations, workflows, component activation, and releases are independent.

The Go CLI makes deterministic project operations repeatable and reviewable
for both new Go repositories and projects that already use the skills stack.
Go module conventions, project layout, tooling, and verification define the
adopter experience. GZ Go Lite monitors GZ Lite's published behavior and
mirrors adopter outcomes that fit the Go ecosystem. GZ Lite `v0.14.1` supplies
the first-release behavioral reference. Use the [parity review](feature-parity.md)
to assess later public changes and document Go's own behavior.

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
- Use the single Go engineering baseline. X-Plane and XPPython3 support belong to GZ Lite's Python path. See [parity exclusions](feature-parity.md#parity-exclusions).
- Cover a fresh Go adopter, direct migration from the earlier GZ Starter state, reviewed updates within the Go tier, project settings, portability, skill vendoring, catalog validation, and release integrity.
- Use the exact `v0.14.1` companion component pins for the first Go release. Superpowers and gz-skills are enabled in that pinned bundle. Superpowers Backplane is pinned with activation deferred. See [the pinned bundle and follow-on sequence](sources.md#first-release-component-pins).
- Preserve the portable fallback supplied by gz-skills `v0.15.0`. The November 28 handoff schedules dedicated Go language references through gz-skills after the initial Go tier release, followed by a later aligned tier pin.
- Qualify both legacy Go lock shapes with disposable fixtures, and exercise a fresh Go repository with the installed CLI. Existing project migrations require the adopting project's authorization.

[Release order](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#3-release-train-m) · [Go design handoff](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/handoffs/2026-11-28-gzglite-design-continuation.md#confirmed-release-scope)

## Release design review

The release design proposes CLI flags, state and output schemas, a recovery
boundary, native manifests, and embedded history provenance. It distinguishes
the implementer's deployed `.gzglite/` support from publisher-only helpers.
Review it against the [command contracts](command-contracts.md) and the
[approved platform matrix](qualification.md#release-matrix).

The design is approved and the implementation plan is ready for review.
Preserve approval of the exact edition for any new architectural decision
before dependent work.
[Release design approval](#release-design-approval)

## Architectural decision approval

Agent transcription from the December 20, 2026 GZ Go Lite design-review
conversation. The three linked proposals were each presented as edition 1.
The human maintainer replied to that review request:

> Now, for your adrs: adr0001, yes; adr-0002, yes; adr-0003, yes.

Each current ADR links to the exact reviewed proposal and records its content
hash. The current records add approval metadata and adjust relative links for
their location in `docs/decisions/`.

### ADR-0004 edition 2 approval

Agent transcription from the December 20, 2026 GZ Go Lite design-review
conversation. After presenting [ADR-0004 edition 2](superpowers/specs/2026-12-20-gzglite-0.1.0-decisions/ADR-0004-002-recover-interrupted-project-changes.md),
the assistant asked, “Do you approve ADR-0004 edition 2 as drafted?” The
GZ Go Lite maintainer replied:

> approve

### ADR-0005 edition 1 approval

Agent transcription from the December 21, 2026 GZ Go Lite release
qualification conversation. The assistant presented [ADR-0005 edition 1
as drafted](superpowers/specs/2026-12-21-adr-0005-001-qualify-releases-on-hosted-ci.md)
and asked, “Do you approve **ADR-0005 edition 1** as drafted?” The maintainer
replied:

> approve as drafted

The [current decision](decisions/ADR-0005-001-qualify-releases-on-hosted-ci.md)
records the reviewed draft's content hash.

## Release design approval

Agent transcription from the December 20, 2026 GZ Go Lite design review. After
the assistant asked, “Do you approve the full `0.1.0` release design as
drafted?” the maintainer replied:

> yes, approve as drafted

The approved text was [the `0.1.0` release design](superpowers/specs/2026-12-20-gzglite-0.1.0-release-design.md).
Its exact reviewed bytes are preserved as Git blob
`fd29e0e2f60c5e9308c4fa1f997ce12eb8c94380`, with SHA-256
`f3f9e695fd83cc616709adcf0dd9f7f4ee780a9bd5898fbf148a22f2c09b052d`.
