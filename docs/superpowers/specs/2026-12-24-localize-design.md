# Repair duplicate update plugins with `localize`

**GZGL-12 · December 26, 2026.** The maintainer approved the narrow scope
at `2629d56` for one recorded host and the `gzglite` update plugin. The
[implementation plan](../plans/2026-12-26-localize.md) includes the subsequent
review corrections to source verification, recovery and acceptance.

## What the replay proved

In the [Windows replay](../../qualification.md#windows-inherited-update-plugin),
an adopted v0.2.1 project inherited v0.2.0. Both hosts loaded two update
sources. Claude showed one command. Disabling the older identity in the
project left one pinned source at the root and preserved v0.2.0 outside.
Claude still loaded the inherited copy from a nested directory.

Repair that case while keeping the adopted release. Stop for review when the
source is uncertain. Use `freshen` separately to change versions. Combining
repair with an upgrade would make it unclear which version the operator
reviewed. [ADR-0001](../../decisions/ADR-0001-001-select-first-release-command-scope.md#consequences)
deferred this command for the first release.

This advances [R1](../../prd-1.0.0.md#requirements) through the
[roadmap](../../roadmap.md#next) and [GZGL-12](../../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback).
The published Go baseline is [v0.2.1](../../../CHANGELOG.md#021---2026-12-23).
Compare the archive commit and payload digest against the lock. The
post-release checkout still reports 0.2.1 with a different payload.
Adding a command would be a minor increment under the
[release procedure](../../releasing.md#select-and-verify-the-release-scope).
Release selection and publication remain with the maintainer.

## Published comparison

[GZ Lite v0.31.0](../../releasing.md#from-product-intent-to-published-change)
ships `localize`. It takes a reviewed starter revision and one host, checks
for loose update skills, selects the project release and disables duplicate
plugins by name. It also inspects Claude's local file. It leaves adoption
records and user installs intact and reports runtime readiness separately.
[Adoption procedure](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption.md#repository-owned-installation-and-brownfield-repair) ·
[Command and pin selection](https://github.com/tvproductions/gzlite/blob/v0.31.0/src/gzlite/cli.py#L1059-L1130) ·
[Host overrides](https://github.com/tvproductions/gzlite/blob/v0.31.0/src/gzlite/native_scope.py#L12-L118) ·
[Discovery check](https://github.com/tvproductions/gzlite/blob/v0.31.0/src/gzlite/cli.py#L390-L412)

Go retains that workflow for the update plugin with a reviewed fingerprint.
GZ Lite also changes companion activation. The Windows evidence covers only
`gzglite`. The Go adoption validators already reject ambiguous companion
sources, and vendored gz-skills has its own ownership rules. Preserve those
rules and stop on a companion conflict. Track companion repair separately
under GZGL-12. Use `configure` for first adoption. Keep the Go Codex
worktree file until GZGL-02 qualifies checkout-local activation. Other hosts
remain under GZGL-08. These differences leave full parity open.

## Command and review

Run at the Git worktree root. Select exactly one recorded host, `codex` or
`claude`. The default is a read-only preview.

```sh
gzglite localize --project . --host codex
gzglite localize --project . --host codex --apply --fingerprint REVIEWED_TOKEN
```

Require an existing valid Go adoption lock, an owned worktree and a recorded
host. Check the release, components, skill mode and managed host keys against
the recorded release. A matching installed archive supplies its own release
identity. For a tagged Go install, pass the running build's publisher commit
via `--release-ref` as today. The lock selects the repair pin.
For an older release, fetch its annotated tag from the canonical Go
repository using the [isolated Git environment](../../../internal/bundle/release.go).
Match its full commit and manifest payload digest to the lock. Verify the
bundle definition against its manifest entry. Both preview and apply require
network access for a historical lock or duplicate. Block unavailable or mismatched
evidence. Never fetch a remote named in adopter settings.

## Identify the sources

Read the selected host's inherited settings using the home resolution in
[Go discovery](../../../internal/vendor/discovery.go). Include Claude's
user plugin and marketplace registrations as read-only evidence. Read
project settings and then Claude's existing local overlay. Reject unsafe
paths, malformed values, duplicate keys and profile paths that alias any
write target, including an absent target.

- Require the project's locked `gzglite@CATALOG` to be enabled in its main
  settings with the recorded publisher, Git commit and policy. Route missing
  activation, registration drift and source changes to the existing reviewed
  adoption or refresh procedures. Do not change the catalog to make it fit.
- Reject a conflicting registration for the locked catalog in any layer.
  If the lock or any release input disagrees with the publisher, report
  the identity and stop. Keep the project's reviewed source intact.
- Read explicit booleans for each full plugin identity. Missing keys
  inherit in user → project → Claude local order. Consider an identity if
  it is enabled after layering or explicitly enabled in the primary project
  file. Go's project validator rejects an active project duplicate even
  when the Claude local overlay masks it.
- Only disable an exact `gzglite` identity from a strictly older release.
  Verify the catalog name, publisher URL, full commit and the host's
  `plugins/gzglite` entry against the publisher's annotated tag. Compare
  canonical Go tags, including the leading `v`. Block a foreign namesake,
  a same-version alias or a newer active duplicate. A shared disable for a
  newer release can prevent `freshen` from selecting it.

| Host | Required source evidence in addition to the canonical tag and host catalog |
| --- | --- |
| Codex | The identity's marketplace declaration names the canonical Git source and pins its full commit. |
| Claude | A matching Git declaration pins the full commit, or the known marketplace establishes the canonical URL and its corresponding installed plugin record pins that commit for the applicable scope. |

Require independent publisher verification before editing. Missing Claude
registration is acceptable with a verified pinned declaration. Require all
applicable records to agree even when masked. Reject an unpinned URL,
an unmatched install, a conflicting revision or unreadable evidence.
Report declared and loaded sources separately.

- Leave all other inactive identities and unrelated plugins alone. Preserve all
  companion choices, including vendored skills and deferred components.
  An enabled duplicate companion that fails the host validators blocks
  repair even when the update plugin can be fixed.
- Before proposing edits, inspect the selected host's worktree discovery
  directories. Check `.agents/skills` and `.codex/skills` for Codex and
  `.claude/skills` for Claude. Reuse the directory capture and skill header
  checks in [Go adoption](../../../internal/adoption/skill_source.go).
  A directory named `gzgl-update` or a direct child's `SKILL.md` declaring
  that name blocks repair. Report the path for manual reconciliation.
  Leave the copy intact. Block an unsafe or unreadable discovery surface.

## Exact project edits

Show the host, locked commit, triggering layer, file, exact key, before and
after values and audience for each edit. Evaluate each row against the
original inputs and combine all required edits in one preview.

| Condition | Edit | Who sees it |
| --- | --- | --- |
| An older `gzglite` plugin is enabled in the primary project file | Set that boolean to `false` even if masked locally | Shared project |
| User enables an older plugin and the project key is absent | Add a project disable unless Claude local already sets it to `false` | Shared project |
| Claude local sets the selected plugin to either `true` or `false` | Remove the local key and inherit the locked project's `true` | This checkout |
| Claude local enables a verified older plugin | Remove its local key and apply the rules above to any enabled lower layer | This checkout and any listed project edit |

Keep existing disables for older identities. For a duplicate enabled only
locally, remove just that local entry. Keep an absent overlay absent.
Block any Claude local registration of the selected catalog. Even an exact
copy passes the current [overlay check](../../../internal/adoption/legacy_native.go)
and can survive retirement. Report it for manual reconciliation. Check the
proposed overlay for both current use and [retirement](../../../internal/adoption/freshen.go).

Both primary files can be shared. For example, an inherited-only duplicate
in profile A on v0.2.1 produces this review item for Claude.

```text
Shared project edit · .claude/settings.json
User profile enables gzglite@gzglite-0-2-0
enabledPlugins["gzglite@gzglite-0-2-0"]  absent → false
Sharing this file also disables this source for teammates in the project.
```

Bind that scope to approval even if the file is currently untracked. Only
edit an existing `.claude/settings.local.json` when Git confirms it is both
untracked and ignored. Include that decision in the fingerprint and recheck
on apply. Block a required edit to a shared overlay. Preserve the other
host, user defaults, registries, installs, caches and adoption lock.

## Supported edits and failure behavior

Keep the existing JSON result, exit codes and recovery flags. Use scoped
change descriptions for edits and findings for blockers. Never emit unrelated
settings. Reuse the change journal. Keep the conflict rules of `configure`,
`freshen` and `status` intact. The existing
[native editor](../../../internal/adoption/native.go) adds missing entries
and rejects conflicting booleans. Reuse its insertion paths and add only the
scoped replacements below.

- **Codex.** Write `.codex/config.toml`. Insert a missing identity using
  the existing helper for an ordinary plugin table or a top-level inline
  `plugins` map. In an existing `[plugins."IDENTITY"]` table replace only
  the `true` token of a direct `enabled` assignment. Preserve comments,
  line endings and other fields. Block dotted or inline replacements,
  ambiguous keys and insertions that cannot round-trip.
- **Claude.** Write `.claude/settings.json` and any reviewed local removals.
  Use strict JSON. Add a missing member to `enabledPlugins` or replace only
  its boolean token. Use [existing key removal](../../../internal/adoption/legacy_native.go)
  for local entries. Keep an empty object. Reject duplicate members,
  invalid groups, comments and non-boolean activation values.
- Parse the result again. Compare it with the original plus the reviewed key
  operations. Validate the projected host configuration, preserve unrelated
  bytes and file modes, and refuse the entire plan on any conflict. A repeat
  preview lists zero writes.

Fingerprint the host, release, worktree, journal generation, lock, all project
inputs and discovery directories, including absent inputs. Bind read-only
profile and registry paths, presence and contents through opaque digests.
Omit private paths, raw profiles and unrelated fields from the public result.
Rebuild under the writer lock. Reject changed inputs before writing.
For interrupted Claude edits, recheck the overlay's tracking, ignore and
path safety before issuing a recovery fingerprint and again under the
writer lock before restoring either file. Block a newly shared or aliased
overlay even when its bytes match the journal. Leave both files and the
pending journal intact. After eligibility is restored, require a fresh
recovery review. Recovery uses local evidence and the private journal offline.
Report native discovery as unverified until checked in a fresh host session.
A blocked preview names the layer and conflict and offers no apply token.

## Acceptance

1. Reproduce the edit table for both hosts. Cover user-only and
   project duplicates, an already disabled identity and a clean repeat.
   Check unrelated bytes, permissions, user files, adoption records, the
   second host, native and vendored skill modes and an outside repository.
2. Test profile A with inherited v0.2.0 and profile B without it in the
   same v0.2.1 worktree. Show the shared effect before apply. Require one
   pinned source at each root and unchanged outside inventories. Activate
   v0.2.0 in B afterwards. Confirm the shared disable acts inside and B
   retains v0.2.0 outside. Separately mask A's user-only duplicate with a
   Claude local `false`. Require an empty preview and unchanged shared bytes.
   With an explicit project `true` under that mask, expect only a project flip.
   With only a local `true` for a duplicate, expect just its removal.
3. Block a foreign catalog with the same name, a spoofed catalog URL, an
   active newer duplicate, a matching local catalog, a tracked
   overlay requiring an edit, an invalid lock, a loose copy by name or header,
   unsafe paths and unsupported edits. Assert zero writes. Exercise TOML
   comments, inline and dotted conflicts, and removal of the first, middle,
   last and only member of a JSON object. Refuse stale fingerprints after a
   settings, profile, registration, discovery, Git tracking or lock change,
   including creation of an absent file. Preserve concurrent edits byte for byte.
4. Use one invented history offline. Inherit v0.2.0, adopt v0.2.1 and
   upgrade to a fixture-only v0.3.0. In the Claude overlay enable the oldest
   key. Test the selected key with both `true` and `false`. Interrupt
   after local removal and before the shared write.
   Track the overlay or remove its ignore rule before recovery preview
   and separately after preview. Both cases must refuse restoration with
   zero writes. Restore eligibility, review recovery offline and compare
   both files to their exact originals. Reapply from a fresh preview and
   run reviewed `freshen` to the newest release without manual edits.
   Verify retirement, then enable the retired source at user scope and
   review a separate repair. Check the outside inventory again.
5. Replay the [Windows controls](../../qualification.md#windows-inherited-update-plugin)
   on the published v0.2.1 adoption with inherited v0.2.0. Snapshot the
   original lock, managed guidance and pins before repair. Require identical
   bytes afterwards, even when the running CLI embeds different pins.
   Count enabled Codex skill paths and Claude's loaded plugin directories.
   Two loaded sources fail even when Claude lists one command. For each
   profile require exactly one root source matching the locked commit and
   tagged skill bytes, with unchanged outside controls. Record nested results
   separately. Separate installation, discovery and authenticated use. A
   private test build can exercise the CLI. Candidate qualification requires
   the candidate's own archive and catalog.

Host installation, catalog refresh, companion repair and the managed skill
copy decision remain separate from this increment.
