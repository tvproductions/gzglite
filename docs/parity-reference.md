# Implementation reference for feature parity

GZ Lite v0.14.1 is the approved comparison for the planned first Go release.
Use its tests and command implementation as a behavioral witness when drafting
Go acceptance. This reference identifies the existing Python implementation
and the conditions to carry into a Go design review.

| Capability | Behavior to carry into design review | Published source and tests |
| --- | --- | --- |
| Clean adoption and status | Preserve app configuration and project-owned skills. Show the planned writes, use the exact published target identity, and review scope and runtime discovery separately. | [CLI and adoption paths](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/cli.py#L1155) · [Adoption tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_starter.py) |
| Direct migration | Stable, input-sensitive fingerprints; legacy revision recognition; per-host preservation; local edits saved; unsafe state and concurrent edits refused. Treat renamed skill references in project Markdown as review findings. | [Migration](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/migrate.py) · [Migration tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_migrate.py) |
| Freshen | Replace managed configuration and target pins through a reviewed preview; retain unrelated host settings and edited copies; a second apply on the settled tree has no work. | [Freshen](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/freshen.py) · [Freshen tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_freshen.py) |
| Project settings | Exact shape and types; exclusive initial creation and explicit selection; preserve malformed files; reject link and gzkit conflicts, selecting before initialization, and unsupported mode reversal. Check the later gz-skills fallback when reconciling link and filesystem behavior. | [Settings helper](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/project_settings.py) · [Settings tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_project_settings.py) · [Later skill review](reference/gz-skills/december-qualification/docs/review/gzs-project-setup-2026-12-11.md) |
| Portability | Read-only findings; directory and path scope; tracked index line endings; report clean, findings, and invalid invocation separately. The Python subprocess findings stay in the Python comparison unless the Go design identifies an equivalent need. | [Portability helper](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/portability.py) · [Portability tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_portability.py) |
| Skill vendoring | Pinned source and complete tree identity; preview and apply; preserve altered targets; preflight multi-skill installs; preserve the original lock and tree on a failed lock write; scoped propagation reports blocked locks independently. | [Vendoring](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/vendor.py) · [Vendoring tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_vendor.py) |
| Catalog validation | Verify authoring and discovery contracts, version and pin agreement, required router coverage, and harness-specific invocation metadata. Keep these catalog-author checks distinct from adopter verification. | [Catalog checker](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/catalog.py) · [Catalog tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_catalog.py) |
| Release integrity | Compare version mirrors with release entries and immutable annotated tags. Wrong targets, light tags and premature version claims are meaningful failure cases. | [Release check](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/release_check.py) · [Release-check tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_release_check.py) |
| Adoption verification | Prove checked artifacts, valid setup, configured CI and behavioral verification under the correct project and environment. Preserve user settings and report gaps before claiming adoption. Which Go verification commands to include remains a design decision. | [Verification implementation](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/verification.py) · [Verification tests](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_verification.py) |

## Legacy migration cases

The [frozen release data](reference/gzlite/v0.14.1/src/gzlite/resources/release_history.json)
has exact identities for both approved fixture inputs. The untagged Windows
case is `88928b2c6c663e37f739c80376dae42b5d8e5b4e`. History associates it with
release context `v0.3.0` and its own snapshot, `0.3.2-fb451ef629db`. The tagged
case uses `v0.6.0` at `c0a6945b2170e1cf5bee3e80738916f5b62d13a5`. Use both
records to construct invented ordinary Go fixtures and verify that migration
chooses the correct files for each source identity. Keep fixture acceptance
separate from an actual project's migration.
[Parity exclusions](feature-parity.md#parity-exclusions)

The Go migration uses the snapshot’s managed paths and preserves retired
before-images in the worktree’s private transaction journal. The applied
result reports the journal location. It reports old project Markdown references
for review and leaves that guidance in place. An explicit supported host
allows migration while retaining unsupported native configuration. Historical
source conflicts require project reconciliation before approval.
[Go transaction decision](decisions/ADR-0004-002-recover-interrupted-project-changes.md) ·
[GZ Lite migration cases](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/tests/test_migrate.py)

## Release identity and native delivery

The Go bundle matches the [v0.14.1 component pins and activation flags](reference/gzlite/v0.14.1/bundle.json).
Go Lite uses that release's [exact history and schemas](reference/README.md#exact-migration-input)
for offline adoption data. The Go publisher renders both marketplaces from
the same component definition. Each points to the same authored
[Go update skill](../plugins/gzglite/skills/gzgl-update/SKILL.md), following the
local plugin source pattern demonstrated by GZ Lite v0.30.0.
[Codex catalog](reference/gzlite/v0.30.0/host-config/codex-marketplace.json) ·
[Claude catalog](reference/gzlite/v0.30.0/host-config/claude-marketplace.json)

The [Go release design](superpowers/specs/2026-12-20-gzglite-0.1.0-release-design.md#cli-contracts)
uses a tag commit in archives and a canonical annotated tag and committed
payload manifest check for source-installed adoption. Native host discovery
and installed adopter qualification remain release evidence.

## Later parity candidates

The [v0.30.0 changelog](reference/gzlite/v0.30.0/CHANGELOG.md) is a separate
comparison input. It records behavior that appeared after the approved first
Go baseline. Review applicability explicitly before bringing any of it into a
Go release design.

- Native delivery of the tier's update skill and scoped OpenCode launch
  matured after v0.14.1. The [plugin delivery plan](reference/gzlite/v0.30.0/docs/superpowers/plans/2026-12-01-gzlite-0.16.0-plugin-delivery.md)
  and [native discovery evidence](reference/gzlite/v0.30.0/docs/evidence/2026-12-17-native-platform-discovery.md)
  provide host-specific scenarios.
- Preview, apply, and rollback grew into a three-way update for supported POSIX
  worktrees. Check the owning release contracts for preservation, interrupted
  operations, and lock identity before selecting equivalent Go behavior.
  [Later update guide](reference/gzlite/v0.30.0/docs/updating.md)
- Verification evolved toward focused routine checks and full integration
  verification. The policy and failure evidence can inform Go's own commands
  and cadence. [Later verification policy](reference/gzlite/v0.30.0/docs/engineering/verification-policy.md)
- Typed application settings, Python package layout, dependency checks, and
  runtime loader verification are later Python decisions. Compare the shared
  user outcomes before proposing a Go policy or CLI equivalent.
  [Python settings requirements](reference/gzlite/v0.30.0/docs/requirements/2026-12-20-mandatory-python-settings.md)
- The local parity skills in both repositories keep later comparisons
  bidirectional. Record which implementations and release identities were
  actually reviewed. [Parity workflow](feature-parity.md)
