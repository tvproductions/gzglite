# Adoption and command contracts

These are planning inputs for the Go CLI. The command names in issue #21
are the intended shared interface. Details from GZ Lite describe the parity
reference. The Go design must establish exact syntax, state, and verification
where the historical planning left them open.

The [implementation crosswalk](parity-reference.md) links the exact upstream
commands and tests used for comparison.

## Planned command surface

| Surface | Intended behavior |
| --- | --- |
| Fresh adoption | Set up the managed project configuration for a new Go project. Carry the reference behaviors for configuration preview, repository-scoped native activation, status, and explicit profile selection into the Go design. |
| `migrate` | Read a recognized legacy starter lock, identify the source revision, preview the move to `.gzglite/`, and apply the reviewed transformation. |
| `freshen` | Reconcile an existing Go-tier adoption to a reviewed target release, including owned manifests, update guidance, and component pins. Give project-owned findings to the project for review. |
| `project-settings inspect`, `initialize`, and `select` | Inspect settings, initialize when absent, or explicitly select the project mode using the shared settings contract. |
| `portability` | Run read-only Go-tier portability checks and return actionable findings. Tracked line endings were the first proposed check. |
| `vendor` | Offer the reviewed snapshot route when a project uses vendored skills. The reference surface is `list`, `install`, `status`, `update`, and `propagate`. |
| `catalog check` | Validate a skills catalog, including skill inventory, references, router coverage, native invocation policy, and relevant version and pin agreement. |
| Release integrity | Check version, package and manifest identities, component pins, and evidence for the exact Go tier release. |
| `baseline diff` and `verify` | Draft candidates for assessment and verification of an existing Go project. The first-release boundary is still open. |

[Go-tier scope](https://github.com/tvproductions/gzlite/issues/21) · [Reference command contracts](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#5-gzlite-0140-commands)

## Direct migration and reviewed updates

1. Resolve the target project, its existing state and instructions, and the reviewed target release. The migration path goes directly from recognized legacy GZ Starter or Skills First state into the Go tier.
2. Resolve the legacy revision using the immutable [published release history](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/resources/release_history.json). The plan calls for embedding the same history in GZ Go Lite and tracking it as a verbatim source in the parity manifest. The reference maps legacy repositories and revisions to the configuration they originally wrote.
3. Preview each change and its reason. The GZ Lite reference fingerprints the inputs and full write plan. Applying recomputes the fingerprint, so a changed preimage requires review of a new preview. Apply the same review boundary to the Go design.
4. Preserve project-owned guidance, recognized extra lock keys, extra catalogs, and configured hosts. For tier-owned files, preserve locally edited copies and report where they are saved. Surface old skill references in project-owned Markdown for the adopter to review. The reference refuses unsafe or ambiguous state such as conflicting legacy directories, links, an unreadable or unknown lock, or gzkit ownership.
5. Check the resulting state and lock against the target release. Review the project diff and preserved files. Run verification and check fresh native discovery separately. Preview `freshen` independently of `migrate`.

The two original Go cases were the `windows-health` untagged 0.3.2 lock and the `xplane-health` v0.6.0 lock. Use invented fixtures to reproduce their shapes. A real adopter keeps its own approval, project instructions, and acceptance process. [Reference migration procedure](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/docs/migrating-from-gz-starter.md) · [Go acceptance inputs](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/handoffs/2026-11-28-gzglite-design-continuation.md#confirmed-release-scope)

## Project settings and skill discovery

The shared settings file stays at `.gz-skills/settings.json`. Its two fields are `schema_version`, currently integer `1`, and `profile`, which is `null`, `"lite"`, or `"heavy"`. Initialize an absent profile to `null`; the project explicitly chooses a mode. The reference uses exclusive creation, validates before mutation, and preserves malformed content for reconciliation. Tier migration and profile selection are separate operations. The modes describe Backplane progression. They are separate from the language tier and from the installed component pins.

Native plugins are the primary skill installation path. A project that selects vendoring keeps a pinned source and tree hashes, previews reconciliation, and preserves local edits. Each discovery scope should expose one selected skill source. Verify the installed revision, scope, and fresh-session discovery independently. See the [portable fallback](https://github.com/tvproductions/gz-skills/blob/c1dc0971d5d24ccf40dd98224d8a99033c8d95be/skills/gzs-project-setup/SKILL.md) and [the original tool split](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#53-gzlite-project-settings-inspectinitializeselect-m-move-c-shape).
