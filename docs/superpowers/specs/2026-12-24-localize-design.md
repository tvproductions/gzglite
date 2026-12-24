# Repair project plugin activation with `localize`

**Draft for maintainer review, December 24, 2026.** The maintainer selected
the command. The scope and behavior below are proposed for approval.

## Adopter outcome

An existing Go project can select its recorded update plugin in Codex or
Claude Code even when the user has enabled another version. The adopter
reviews the exact project edits and checks discovery in a fresh session.
Other projects keep their own activation.

This advances [R1](../../prd-1.0.0.md#requirements) through the
[roadmap](../../roadmap.md#next) and [GZGL-12](../../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback).
The [Windows replay](../../qualification.md#windows-inherited-update-plugin)
showed why this needs its own check. Both clients loaded two update sources
while the CLI reported `adopted`. Claude listed a single command.

The published Go baseline is [v0.2.1](../../../CHANGELOG.md#021---2026-12-23)
at `76a93efeb5cc72e9b4d4a078dda68ce88e933c7b`. The working bundle at
`48b7860` still says 0.2.1 and has a different payload. Match the full
release identity. Adding a command would be a minor increment under the
[release procedure](../../releasing.md#select-and-verify-the-release-scope).
Release selection and publication remain with the maintainer.

## Approaches

The maintainer selected a separate `localize` command. It gives an adopter
one host and one recorded release to review. It adds a command to document
and qualify. A `freshen --repair-activation` flag would reuse the update
entry point but would require rules for combining repair with a release
change, a host change or a switch to vendored skills. A separate plan also
keeps inherited settings out of ordinary upgrades.
[ADR-0001](../../decisions/ADR-0001-001-select-first-release-command-scope.md#consequences)
deferred the command for the first release.

## Published comparison

GZ Lite v0.31.0 at `5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6` already
ships `localize`. It accepts a project, one host and a reviewed starter
commit. It reads inherited identities, selects the project source and
disables duplicates in project settings, including an existing Claude local
file. It preserves installs, unrelated settings and adoption records.
Its result separates configuration from runtime readiness.
[Adoption procedure](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption.md#repository-owned-installation-and-brownfield-repair) ·
[Command and pin selection](https://github.com/tvproductions/gzlite/blob/v0.31.0/src/gzlite/cli.py#L1059-L1130) ·
[Host overrides](https://github.com/tvproductions/gzlite/blob/v0.31.0/src/gzlite/native_scope.py#L12-L118)

Match that outcome for adopted Go projects. Go uses its existing release
identity, settings ownership, fingerprint and recovery conventions. Python
also supports unadopted projects and OpenCode. Go uses `configure` for first
adoption and qualifies additional hosts under GZGL-08. Use the current Go
Codex worktree file until GZGL-02 qualifies the tracked source workflow.
This leaves those parts of parity open.

## Command and review

Run at the Git worktree root. Select exactly one recorded host, `codex` or
`claude`. The default is a read-only preview.

```sh
gzglite localize --project . --host codex
gzglite localize --project . --host codex --apply --fingerprint REVIEWED_TOKEN
```

Use the existing Go JSON change result, exit codes and recovery flags.
Report the host, locked version and commit, relevant plugin identities by
settings layer, effective configured state, and each proposed key and old
and new value. Show a missing value explicitly. Never print a whole profile
or unrelated settings. Label native discovery as unverified. A clean repeat
preview lists no writes. Blocked previews explain the conflict and give no
apply token.

Require an existing valid Go adoption lock, an owned worktree and a recorded
host. Check the release, components, skill mode and managed host keys against
the recorded release. A matching installed archive supplies its own release
identity. For a tagged Go install, pass the running build's publisher commit
via `--release-ref` as today. The project lock selects the repair pin.
For an older adoption, verify the recorded full commit against its annotated
tag in the canonical repository. Check the manifest's payload digest against
the lock and verify the bundle definition against its manifest entry. Use
the existing isolated Git fetch with no project-supplied remotes. Older pins
therefore need network access on preview and apply. Stop if verification fails.
Keep the recorded release and component pins even when the running CLI is
newer. Use `freshen` separately for a reviewed upgrade.

## What can change

Read only the selected host's user defaults, resolving `CODEX_HOME` or
`CLAUDE_CONFIG_DIR` with the same defaults as Go's skill discovery.
Read the selected worktree settings and, for Claude, the existing
`.claude/settings.local.json` at higher precedence. Consider only the tier
plugin and component names in the verified adoption. Match the complete
plugin name before `@` and retain the exact marketplace identity. Require
an explicit boolean for each relevant activation entry. A missing entry
inherits from the preceding layer. Block a conflicting declaration of the
selected catalog in any layer. Present an unknown owner for reconciliation
if the entry cannot be tied to a managed plugin identity.

1. Restore missing project entries from the recorded baseline. Preserve an
   existing selected catalog's URL, revision and policy. Allow the narrow
   [missing Claude registration policy](../../qualification.md#windows-registration-repair)
   correction when its source matches. Block conflicting source or policy
   edits, ambiguous identities and malformed or unsafe inputs.
2. Restore the selected plugin booleans to the recorded activation. Keep
   Backplane off and respect the adopted vendoring choice for gz-skills.
   For another enabled marketplace identity with the same managed plugin
   name, preview a project-scoped disable. Preserve other catalogs, disabled
   entries and unrelated plugins. Never remove installations or write a
   user file.
3. Put the complete reviewed selection in `.codex/config.toml` for Codex
   or `.claude/settings.json` for Claude. If an existing Claude local file
   contradicts that selection, preview removal of the conflicting plugin
   key so the project value wins. For example, remove a local `false` for
   the selected update plugin. A local `true` would keep the old catalog
   active on the next upgrade. Preserve unrelated local keys and leave an
   absent overlay absent. Flag an existing matching local enablement that
   may need review when its catalog retires.
4. Preserve unrelated bytes, comments, permissions and the adoption lock.
   Reject edits that cannot preserve the surrounding document. Never
   enable a conflicting marketplace to make a preview succeed.

Use a dedicated activation planner alongside the existing Go adoption
operations. Reuse lock validation, native key generation, bounded settings
readers, format-preserving edits and the change engine. Keep ordinary
`configure`, `freshen` and `status` conflict rules intact. Check that
the proposed result satisfies the existing host and overlay validators.

Bind the preview to the worktree, journal generation, selected host, verified
release, lock and all settings read, including absent files. Record project
inputs through the normal change plan. Include an opaque digest of the
resolved user settings location, presence and bytes in the fingerprint.
Keep user contents and absolute profile paths out of output and backups.
Rebuild under the writer lock on apply. Reject changed inputs before writing.
Use the existing private journal and separate recovery preview for interrupted
project writes.

## Acceptance

- Exercise both hosts with isolated profiles in an invented Go repository.
  Cover a clean project, missing activation, an active older user plugin,
  a project duplicate and a conflicting Claude local override. Test native
  and vendored gz-skills, deferred Backplane, unrelated settings and a second
  host that retains its original bytes.
- Reject invalid locks, an unrecorded host, changed source or policy,
  ambiguous ownership, malformed files and unsafe paths. Verify a changed
  profile, project file, overlay or lock invalidates the preview, including
  creation of an absent input. Preserve the intervening edit. Exercise
  recovery between Claude writes, then prove a repeat preview is empty.
- Use an installed CLI against the published v0.2.1 project with inherited
  v0.2.0. Verify exactly one enabled update source at the root at the
  recorded commit. Compare installed skill bytes and actual catalog revision.
  Check user settings digests and an outside inventory before and after.
  Repeat in a nested directory. Launch Claude at the root for acceptance
  and record any nested fallback separately. Record invocation separately
  from source discovery.
- After repairing a conflicting Claude local override, run a reviewed
  `freshen` to a different pin without hand edits. Check that the old local
  key cannot reactivate the retired catalog. Repeat discovery on both hosts
  after catalog refresh. If the user also enables the retiring project pin,
  expect that identity to become inherited again. Repeat the `localize`
  preview at the new pin and verify the outside control.
  Keep candidate qualification open until the selected archive and its
  own catalog are available.

Catalog installation and refresh stay with the host. A managed update skill
copy, additional hosts and changes to the CLI fallback need separate review.
