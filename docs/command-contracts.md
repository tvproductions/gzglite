# Adoption and command contracts

These are design inputs for the Go CLI. Its first-release command scope is
approved in [ADR-0001 edition 1](decisions/ADR-0001-001-select-first-release-command-scope.md).
Details from GZ Lite describe the parity reference. The remaining Go design
establishes exact syntax, state, and verification where needed.

The [implementation crosswalk](parity-reference.md) links the exact upstream
commands and tests used for comparison.

## Planned command surface

| Surface | Intended behavior |
| --- | --- |
| `configure`, `status`, `version` | Preview and apply fresh project configuration, inspect repository-managed state and selected hosts, and identify the running CLI. |
| `migrate` | Read a recognized legacy starter lock, identify the source revision, preview the move to `.gzglite/`, and apply the reviewed transformation. |
| `freshen` | Reconcile an existing Go-tier adoption to a reviewed target release, including owned manifests, update guidance, and component pins. Give project-owned findings to the project for review. |
| `localize` | For one recorded host, review and disable verified older update plugins at the project root. Preserve the lock and profiles. Confirm discovery separately in fresh sessions. [GZGL-12](superpowers/specs/2026-12-24-localize-design.md) |
| `project-settings inspect`, `initialize`, and `select` | Inspect settings, initialize when absent, or explicitly select the project mode using the shared settings contract. |
| `portability` | Inspect line endings in the selected Git index and report tracked CRLF and mixed endings in scope. Distinguish clean results, findings, and invalid or unavailable inspection. |
| `vendor` | Offer the reviewed snapshot route when a project uses vendored skills. The reference surface is `list`, `install`, `status`, `update`, and `propagate`. |
| `catalog check` | Validate a skills catalog, including skill inventory, references, router coverage, native invocation policy, and relevant version and pin agreement. |
| `release check` | Check version, package and manifest identities, component pins, and evidence for the exact Go tier release. |
| `baseline diff` and `verify` | Compare existing project artifacts with the Go baseline without writes or code execution. Run the Go checks explicitly through `verify` and report each applicable result. |

[Go-tier scope](https://github.com/tvproductions/gzlite/issues/21) · [Reference command contracts](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#5-gzlite-0140-commands)

## Direct migration and reviewed updates

1. Resolve the target project, its existing state and instructions, and the reviewed target release. The migration path goes directly from recognized legacy GZ Starter or Skills First state into the Go tier.
2. Resolve the legacy revision using the immutable [published release history](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/resources/release_history.json). The plan calls for embedding the same history in GZ Go Lite and tracking it as a verbatim source in the parity manifest. The reference maps legacy repositories and revisions to the configuration they originally wrote.
3. Preview each change and its reason. The GZ Lite reference fingerprints the inputs and full write plan. Applying recomputes the fingerprint, so a changed preimage requires review of a new preview. Apply the same review boundary to the Go design.
4. Preserve project-owned guidance, recognized extra lock keys, extra catalogs, and configured hosts. For tier-owned files, preserve locally edited copies and report where they are saved. Surface old skill references in project-owned Markdown for the adopter to review. The reference refuses unsafe or ambiguous state such as conflicting legacy directories, links, an unreadable or unknown lock, or gzkit ownership.
5. Check the resulting state and lock against the target release. Review the project diff and preserved files. Run verification and check fresh native discovery separately. Preview `freshen` independently of `migrate`.

Exercise the untagged 0.3.2 and tagged v0.6.0 lock shapes with invented ordinary
Go fixtures through the same migration command. A real adopter keeps its own
approval, project instructions, and acceptance process.
[Legacy fixture identities](parity-reference.md#legacy-migration-cases) ·
[Reference migration procedure](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/docs/migrating-from-gz-starter.md)

## Project settings and skill discovery

The shared settings file stays at `.gz-skills/settings.json`. Its two fields are `schema_version`, currently integer `1`, and `profile`, which is `null`, `"lite"`, or `"heavy"`. Initialize an absent profile to `null`; the project explicitly chooses a mode. The reference uses exclusive creation, validates before mutation, and preserves malformed content for reconciliation. Tier migration and profile selection are separate operations. The modes describe Backplane progression. They are separate from the language tier and from the installed component pins.

Native plugins are the primary skill installation path. A project that selects vendoring keeps a pinned source and tree hashes, previews reconciliation, and preserves local edits. Each discovery scope should expose one selected skill source. Verify the installed revision, scope, and fresh-session discovery independently. See the [portable fallback](https://github.com/tvproductions/gz-skills/blob/c1dc0971d5d24ccf40dd98224d8a99033c8d95be/skills/gzs-project-setup/SKILL.md) and [the original tool split](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#53-gzlite-project-settings-inspectinitializeselect-m-move-c-shape).

## Installed verifier

Run `gzglite verify --project .` from the adopted module. A configuration-only
checkout can pass with package checks marked `not_applicable`. Module checks
still run. A regular authored Go file in the Git index activates the owned-test
requirement, including a staged file that has yet to be committed. Root
`vendor/` holds dependency source.

The `test` check then requires a passing test in a package owned by the root
module. A failed test fails the gate. A suite with no test files, only skipped
tests, or no selected tests also fails the gate. A wrapper test with subtests
only satisfies the requirement when a leaf test passes. Read the Go diagnostic
in the `test` check alongside its state.
