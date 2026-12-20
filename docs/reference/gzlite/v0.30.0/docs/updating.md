# Canonical template updates

Use the [adopter bridge](migrating-from-gz-starter.md) for legacy GZ Starter
state. From an existing GZ Lite adoption, invoke `gzl-update` or preview
`gzlite freshen` and apply the approved fingerprint. Starting with 0.16.0,
load the skill from the `gzlite` plugin on Claude and Codex or through
`gzlite run-opencode`. If the skill is unavailable, follow the migration
guide directly.
For Codex adopters, use [guarded apply](migrating-from-gz-starter.md#prepare-codex-during-a-reviewed-apply)
when the approved migration includes native preparation.

## What an adopter invokes

Accept **GZ Lite**, **GZ Starter**, **starter** and **starter template** as
conversational references to the adopted `gzlite` template. Resolve its source,
version and full SHA from `.gzlite/bundle.lock.json` and the project's adoption
record. Use the adopter bridge for a legacy lock. “Update the starter” selects
template migration. “Check the starter template” selects review. Route both to
`gzl-update` when available. Keep canonical identifiers in source records,
commands and skill invocations.

After the skill is available in a fresh project session:

```text
Use $gzl-update to check this project's adopted starter against the
latest published stable release. Explain policy and migration changes; apply
no updates.
```

To perform a scoped migration instead:

```text
Use $gzl-update to upgrade this project's adopted starter to the reviewed
published target. Preserve project changes, reconcile managed files together,
run the required verification, and report remaining conformance/readiness gaps.
```

The request establishes review versus update mode. Review the proposed changes
and use the approved fingerprint when applying them.
Generic dependency work remains with `gzs-update-dependencies`, under the
mandatory [completed-migration binding](baseline-policy.md#dependency-maintenance-means-completed-migration)
for the starter and every adopter. Maintenance requests and bare dependency-skill
invocations complete the most current stable migration across newer families and
verification; review-only requires an explicit check/freshness/assessment request.
Do not stop a broader authorized maintenance task after a template review or
an offer to apply. A template-only request remains scoped to template migration;
it does not implicitly refresh the whole runtime/tool/plugin stack.

Keep native installation, version updates and enablement separate. For any
authorized plugin update, record and preserve project enablement, user defaults
and duplicate-source overrides. Codex CLI 0.166.0 `plugin add` unconditionally
enables the plugin in user-wide configuration even from a project with a local
marketplace. Do not use it as a project update/reinstall shortcut. Follow the
[scope-preserving update procedure](adoption.md#updates-and-rollback), verify
actual installed revisions and activation separately, and report unsupported
updates as pending instead of changing scope.

## Canonical sequence

1. Read project authorities. Inspect `.gzlite/` and any legacy state before
   opening a record. Follow the [adopter bridge](migrating-from-gz-starter.md)
   for legacy, linked or dual state. Record the starter version and full SHA,
   component pins, explicit lane and local changes. Resolve unknown provenance
   before applying a change.
2. Query canonical published releases. Respect the requested release or select
   the latest stable; resolve the tag's full commit in a separate clean checkout.
   Match tag, HEAD and manifest. Neither main nor a matching version label proves
   published identity. A failed network query leaves latest status UNKNOWN.
3. Read target release notes, intervening changelogs, baseline/versioning and the
   current runbook linked from adoption-workflow. Classify policy versus pin
   changes. Use review mode to report without changing adopter files/environments.
4. For an authorized update, follow the target's brownfield upgrade path:
   original managed content versus current local edits versus generated target
   candidates. Reconcile the lock, host tables, fragment, policy references and
   earlier managed skill copies together. Preserve local guidance, product dependencies,
   lane, behavior and rollback. No force overwrite is provided.
   Review the project's root instructions as part of this reconciliation. Make
   sure they direct agents to `AGENTS-gzlite.MD` and its mandatory
   [session-start freshness check](engineering/verification-policy.md#session-start-freshness-is-a-check)
   at the start of every work session. Reconcile project-owned wording within
   the authorized update.
   For a target requiring [typed settings](project-configuration.md#required-typed-settings-boundary),
   inventory and preserve the existing settings sources, migrate the configuring
   Python package under its locked environment, and verify the installed result
   before accepting the upgrade.
   Include any `adr_policy` selection/provenance and repository-local working
   policy. In a new empty candidate directory, pass the selected
   `--adr-policy link|local` explicitly; omission there cannot inherit the real
   adopter's choice. Compare the original source/hash with project adaptations
   and target policy, preserving the actual working source. A missing older
   policy record requires reviewed reconciliation, never an inferred approval.
   Use the target's [policy-access contract](adoption.md#architectural-decision-policy-access)
   and preserve suitable ADR collections/editions and exact approval evidence.
5. Run the required checks and record actual evidence. Keep file configuration,
   Python conformance and native discovery separate. Changed required inputs
   invalidate affected proof. Report unresolved migration honestly; updating a
   recorded version does not certify acceptance or make every component current.
   Keep ADR-policy access/provenance, portable workflow/native discovery and
   behavioral qualification separate. Use actual owning releases and exact
   combination evidence before propagation; no new ledger or skill installation
   is implied by updated instructions.

The skill is a compact entry to this method, not a resolver, automatic file
merger or conformance engine. Use the installed upstream maintenance skill when
available; its absence does not prevent following the published runbook directly.

When the adopter uses `gzlite verify`, follow the
[existing-adopter migration](adoption-workflow.md#migrate-existing-adopters-from-090-or-later).
Review the hook, CI, independent verifier pin, lock and stale project instructions
together. Keep the original coverage and runtime-design obligations and record
the exact adopter result separately from the producer or native discovery result.

## Review and undo an update

Use this optional path at step 4 when the verified target CLI offers
`freshen --candidate` and `rollback`. It requires a local POSIX Git
worktree with owner-only private storage, locking and directory sync,
a known historical lock in `.gzlite/` and an existing `AGENTS-gzlite.MD`.
Keep Git administration and managed files on the same filesystem for
atomic renames. Pause other writers, including editors, during apply or undo.
Resolve missing history or adapted policy files before proceeding. Use
the [pinned target command](migrating-from-gz-starter.md#verify-the-release-and-preview-the-move)
throughout. Replace ROOT with the same checkout, SHA with the full published
revision and DIR with a new directory under a private parent outside all
worktrees and Git metadata.

```console
gzlite freshen --project ROOT --starter-ref SHA --candidate DIR
gzlite freshen --project ROOT --starter-ref SHA --review DIR
```

Inspect `manifest.json`, including absences, backups, deletions and host
changes. Compare `original/`, `local/`, `target/` and `proposed/`. Edit only
`proposed/AGENTS-gzlite.MD` in UTF-8. Replace each conflict block with the
agreed text, preserving project rules and the entire target ADR policy
paragraph as a visible, separate paragraph. Keep HTML, less-than signs
and code fences after that paragraph so review can verify visibility. Keep
directories at 0700 and files at 0600. Remove editor scratch files and
avoid links. Run review again and inspect the entire proposed diff.
Unresolved conflicts block apply. Export to a new directory if inputs change.

If review reports `requires_native: codex`, obtain separate authority for
[guarded preparation](migrating-from-gz-starter.md#prepare-codex-during-a-reviewed-apply)
and add `--prepare-native codex` to **both** review and apply. Use only the
approved final review fingerprint for HASH. Before switching, apply verifies
the original managed selection and its lock against the published release
so rollback can use that selection.

```console
gzlite freshen --project ROOT --starter-ref SHA --review DIR --apply --fingerprint HASH
```

Record the returned update ID and recovery location privately. A no-op
has no ID. Check the active instructions and retained local differences,
then complete step 5. Verify installation and fresh discovery separately
for each host. Checkout-local Codex activation remains a
[separate operation](adoption.md#checkout-local-codex-activation).

### Undo or recover

Preview undo of the latest successful reviewed update by ID. Verify the
paths and direction. Use the new fingerprint only after approval.

```console
gzlite rollback --project ROOT --update ID
gzlite rollback --project ROOT --update ID --apply --fingerprint UNDO_HASH
```

If interrupted with recovery pending, stay on this CLI. Older versions
cannot enforce the write guard. Preview and approve recovery separately.

```console
gzlite rollback --project ROOT --pending
gzlite rollback --project ROOT --pending --apply --fingerprint RECOVERY_HASH
```

Recovery restores the start of the interrupted operation. An interrupted
undo returns to the updated installation. For either preview reporting
`prepare_native: codex`, add the separately authorized `--prepare-native codex`
to its apply command. Preserve unexpected edits and reconcile manually
before previewing again. Check restored files and host discovery.

Treat both stores as sensitive. Never stage, upload or log their contents.
Retire DIR after review and verification. Recovery survives undo under
`gzlite-updates` in this worktree's private Git directory. Retain it until
the owner explicitly retires recovery. With no pending operation or active
writer, the owner can remove that entire private store to relinquish all
local undo history. Never remove individual records to bypass a refusal.
Losing the worktree's Git storage loses recovery.

## Versioned native marketplace name

The sections below preserve procedures for historical starter releases. For
current releases use the [adopter bridge](migrating-from-gz-starter.md) and the
[canonical sequence](#canonical-sequence) above.

Releases through 0.12.1 publish one shared catalog name, `skills-first-starter`.
Codex caches one checkout per marketplace name, so projects pinned to different
starter revisions overwrote each other's cached copy. Later releases name the
catalog after the release, for example `gz-starter-0-13-0`. Projects on the same
release share a cache slot; other releases never collide.

When `configure` moves a project to such a release, it removes the earlier
starter marketplace entry and its plugin activations, then writes the new
names. It does so only when the entry is exactly what the starter wrote and
every activation still holds the starter default. Anything else stops the
update with nothing written: another source behind an earlier starter name, an
explicit Claude `autoUpdate`, a disabled Superpowers or gz-skills, an enabled
Backplane, or an active earlier activation in `.claude/settings.local.json`.
An earlier activation with no earlier marketplace entry in the same file is a
duplicate suppression and is kept. `localize` keeps the name published by the
release recorded in the project lock, and refuses a lock with no recorded
release. Plugin IDs therefore change once per starter upgrade; review user
or local overrides that name an earlier `@skills-first-starter` or
`@gz-starter-*` identity.

## Relocate legacy starter state

From 0.12.1, both adopter lanes store starter-owned state only in `.gz-starter/`.
The legacy files are `.skills-first/bundle.lock.json`,
`.skills-first/architectural-decisions.md`, and `.skills-first/settings.toml`.
Recognized legacy entries require review even when malformed. Linked or dual
state blocks the helper and verifier.

1. Inventory both directories and active references. Capture the previous Git
   revision and back up affected tracked and untracked files outside both
   locations. Resolve dual state and unsafe links before moving files. Preserve
   unrelated old-directory contents.
2. For a directory-only relocation, move only the reviewed starter artifacts
   to `.gz-starter/`. Update `adr_policy.local_path` and working references when
   applicable. Preserve the actual starter and component sources, policy source
   and hash, local edits, host, and profile.
3. For a template upgrade, generate candidates from the reviewed released target
   with the explicit host and ADR policy. Compare the original, current, and
   candidate files. Reconcile the moved state, fragment, skill, and native
   settings together. Record the target version and full SHA after consuming it.
4. Check that recognized legacy artifacts are gone and working references
   resolve. Run the applicable verifier from 0.12.1 or later and check native discovery. If a
   directory-only move produces a managed-content conflict with the new release,
   record relocation complete and template reconciliation pending. On an exact
   target, require configured status and no writes on a repeated configure.
   Restore the saved paths, contents, and references together for rollback.

## Historical bootstrap for GZ Starter 0.8.0 and earlier

Version 0.6's configure preview includes
`.agents/skills/update-gz-template/SKILL.md`. Apply writes that one owned skill
and refuses conflicting content or symlinked destinations. Wheels carry the
same checked source. Existing app skills are preserved; no upstream skill trees
are copied. This path is the project discovery contract used by the Codex
helper; other hosts' discovery must be verified using their native facilities.
The 0.8.0 helper additionally supports `--host claude` with
`.claude/skills/update-gz-template/SKILL.md` and `--host opencode` with the shared
`.agents/skills` path. `localize --host` repairs activation without changing the
adoption record or installing another update-skill copy. Preserve global copies;
make the project source authoritative through repo-owned overrides.

For 0.5.0 and earlier adopters, either reconcile the complete upgrade or bootstrap
just the skill. The [v0.8.0 release](https://github.com/tvproductions/gz-starter/releases/tag/v0.8.0)
provides `update-gz-template-0.8.0.zip` and SHA256 checksums. Download and verify
those assets, then unpack the ZIP into a disposable review directory. It contains
only `update-gz-template/SKILL.md`. This bootstrap needs no project environment
changes. Alternatively, obtain and verify the release in a separate checkout
and generate candidates using its helper. In either case:

1. Read `templates/skills/update-gz-template/SKILL.md` at the verified release.
   Review its content and inventory any same-name project/global installation.
   Avoid installing duplicate discovery sources.
2. Compare the staged skill with the canonical source at the verified release.
   Review and copy that
   single skill to the corresponding project path only if it is absent and its
   parents are real project directories. Existing content requires reconciliation;
   do not overwrite it to make setup pass.
3. Record the skill's source version/full SHA in the existing project authority.
   A bootstrap is not a completed template migration: keep the adopter's lock
   identifying its actual prior baseline until all managed content is reconciled.
4. Start a fresh project session and verify the skill's name/source and invocation.
   File bytes and helper tests do not prove actual host discovery. For a host
   without verified discovery, point the agent directly to the reviewed SKILL.md
   or this canonical document and report native availability as unverified.

Local edits to the owned skill are protected like edits to the instructions
fragment. A later configure/status may report a conflict; reconcile old/current/
target guidance rather than deleting the edited file. Update bootstrap provenance
when adopting a newer skill. Never publish a new template version or change an
adopter product's own SemVer merely because this skill was added locally.
