# Transferred planning and parity references

This archive brings the available public Go-tier planning, GZ Lite's exact
behavioral baseline, its later published changes, and the relevant gz-skills
materials into this repository. Start with the [source catalog](catalog.md) to
browse every file with a link to its original revision. The [manifest](manifest.json)
records the original path, local path, byte count, and SHA-256 for each copy.

| Collection | Where to begin | Role |
| --- | --- | --- |
| GZ Lite v0.14.1 | [Release train](gzlite/v0.14.1/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md) · [Decisions log](gzlite/v0.14.1/docs/superpowers/specs/2026-11-27-gzlite-decisions-log.md) · [Implementation plan](gzlite/v0.14.1/docs/superpowers/plans/2026-11-27-gzlite-0.14.0.md) | First-release parity baseline. Includes the adoption and migration guides, architecture and policy, release receipts, approved ADRs, manifests, schemas, and release history. |
| Go-tier planning | [Issue #21 snapshot](gzlite/issue-21.json) · [Go design handoff](gzlite/go-planning/docs/handoffs/2026-11-28-gzglite-design-continuation.md) · [0.14.1 handoff](gzlite/go-planning/docs/handoffs/2026-11-28-gzlite-0.14.1-post-release-handoff.md) | Go direction, confirmed release order and pins, migration cases, and decisions awaiting review. Includes later public handoffs that track the scope. |
| GZ Lite v0.30.0 | [Changelog](gzlite/v0.30.0/CHANGELOG.md) · [Adopter architecture](gzlite/v0.30.0/docs/architecture.md) · [Command and adoption workflows](gzlite/v0.30.0/docs/adoption-workflow.md) | Separate comparison for later changes. Includes native plugin delivery, POSIX verification, reviewed migration, release and verification policy, runtime settings, and Python naming and layout. |
| gz-skills v0.15.0 | [Catalog implementation plan](gz-skills/v0.15.0/docs/superpowers/plans/2026-11-27-gz-skills-0.15.0.md) · [Public handoff](gz-skills/v0.15.0/docs/handoffs/20261128T012600Z-gz-skills-0.15.0-plan-handoff.md) | Companion baseline selected for the planned first release. Includes the relevant skill bodies and references, archived as source material. |
| gz-skills December qualification | [Go detection and candidate transfer](gz-skills/december-qualification/docs/review/gzs-idiomatic-pattern-detect-2026-12-11.md) · [Project setup review](gz-skills/december-qualification/docs/review/gzs-project-setup-2026-12-11.md) | Public post-baseline qualification and current portable procedure references. Read their observed host and fixture scope before reusing evidence. |

## Reading historical files

The copies preserve upstream bytes. Native manifest copies and historical
instruction or skill entrypoints use archival filenames so their contents are
readable as evidence. Some relative links inside copied files refer to material
outside the transferred set. Use the corresponding original in the
[catalog](catalog.md) to follow those links inside the complete pinned upstream
tree. Each source collection includes the applicable upstream license and any
selected notice.

GZ Go Lite's current design discussion starts with the [proposed design](../design.md),
[command crosswalk](../parity-reference.md), and [open qualification decisions](../qualification.md).
Python-specific policies in the archive tell us what GZ Lite required at the
recorded revision. The Go runtime, implementation, and release still have their
own review and acceptance.

The archived public handoff identifies the standalone November 28 draft by
name and checksum. Searches of the accessible workspace and tracked history
found the public handoff and planning sources. The standalone draft is still
unavailable. See [draft provenance](../sources.md#standalone-draft-checkpoint).

## Exact migration input

The verbatim [v0.14.1 release history](gzlite/v0.14.1/src/gzlite/resources/release_history.json)
and its [schema](gzlite/v0.14.1/src/gzlite/resources/schemas/release-history.schema.json)
are available here. The data has 23 releases, 114 revision records, and 47
snapshots. The [skill snapshot lock schema](gzlite/v0.14.1/src/gzlite/resources/schemas/skill-lock.schema.json)
is archived alongside it. Go Lite embeds all three files verbatim. The
[reference manifest](manifest.json) records their embedded paths, upstream
revision, and SHA-256 values. See the
[Go Lite payload manifest](../../internal/bundle/payload.manifest.json) for
the identity supplied by the executable.
