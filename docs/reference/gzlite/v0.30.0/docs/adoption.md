# Adoption and native loading

Use the release's full SHA with `gzlite configure` for a first adoption,
`gzlite migrate` for legacy state, or `gzlite freshen` for existing `.gzlite/`
state. GZ Lite 0.16.0 delivers `gzl-update` through the starter plugin and
through the scoped OpenCode launcher. See the [migration guide](migrating-from-gz-starter.md).

Apply the [application configuration contract](project-configuration.md) and
[foundations](engineering/application-foundations.md) in both lanes. Each adopter
identifies its deploying/configuring operator or host, selected location, schema,
precedence, permissions, initialization and upgrade preservation. Validate
supplied/resolved space-free paths before effects. Reconcile existing contracts
through authorized migration or informed departure; helper configuration and the
starter fixture do not prove the adopter's runtime behavior.

For update-skill bootstrap and maintenance, see [canonical template updates](updating.md).
Start with the [adoption workflow](adoption-workflow.md) and [structure contract](structure.md).
Project instructions reference upstream and project-owned workflows directly.
Use the [greenfield/brownfield runbook](adoption-0.5.md) for first adoption and
upgrades. Pre-0.3 skill copies also require the [legacy migration](migration-0.3.md).

## Establish the project boundary

Use a separate reviewed checkout of `tvproductions/gzlite`. Record
its full published commit SHA and review `bundle.json`. The configure helper
uses that checkout's HEAD unless `--starter-ref <full-SHA>` is supplied.
Review the commit before applying. The helper requires a matching release tag:

```bash
git rev-parse HEAD
gh api repos/tvproductions/gzlite/commits/FULL_STARTER_SHA --jq .sha
```

Also read the checkout's declared template version with
`uv run --locked gzlite version`. For a published release, resolve its
`vMAJOR.MINOR.PATCH` tag to the same full SHA and review its changelog. The label
alone does not prove publication. New locks record version and SHA separately;
older unversioned locks require reviewed reconciliation. See
[template versioning](versioning.md). Preserve the adopter app's own version.

Review existing `AGENTS.md`, skill discovery surfaces, plugin configuration,
and gzkit ownership. Existing project authorities remain in place. A conflict
is a request for reconciliation, not permission to remove an existing install.
The starter does not select a gz-skills profile. The pinned gz-skills
supplies `gzs-project-setup`; invoking it and choosing lite/heavy remain separate
explicit adopter decisions required before completed adoption. Neither absent
nor null selection is a completed lane. Preserve starter Python policy over
profile defaults; both lanes require applicable adoption/release analysis.

## Architectural decision policy access

Pending 0.10.0 supplies the mandatory
[ADR policy](engineering/architectural-decisions.md) through either an immutable
source link or a repository-local copy. These commands describe the development
implementation, not a claim that 0.10.0 or its companion ADR contributions are
published/qualified. Before real adoption, verify the released target and its
exact component qualification evidence.

From the reviewed target checkout, preview one selection, review its files, then
apply within the authorized adoption scope (replace the root/SHA placeholders):

```bash
uv run --locked gzlite configure --project /path/to/project --starter-ref FULL_STARTER_SHA --adr-policy link
uv run --locked gzlite configure --project /path/to/project --starter-ref FULL_STARTER_SHA --adr-policy link --apply
```

For a repository-local working policy with its canonical source link retained:

```bash
uv run --locked gzlite configure --project /path/to/project --starter-ref FULL_STARTER_SHA --adr-policy local
uv run --locked gzlite configure --project /path/to/project --starter-ref FULL_STARTER_SHA --adr-policy local --apply
```

Add `--host claude` or `--host opencode` for that host; policy access does not
select a lane or change activation. A new project defaults to link mode if the
flag is omitted. On repeated configure/status, omission preserves the lock's
recorded selection. Local mode writes `.gzlite/architectural-decisions.md`
from the exact packaged policy bytes, usable without GitHub or a starter checkout.
It does not install the portable workflow or make an unreadable approval record
available. Generated instructions identify the working source and immutable URL.

The existing `.gzlite/bundle.lock.json` records policy mode, source path,
original SHA-256 and conditional local path under `adr_policy`, alongside existing
starter repository/version/full SHA. This additive schema-1 provenance is not
architectural approval. `status` is read-only and still reports runtime readiness
unverified. A modified local policy, changed source/hash, mode switch or older
lock without this record requires explicit reviewed reconciliation; the helper
preserves conflicting files rather than overwriting them.

For upgrades or mode changes, preserve original/current bytes and provenance;
generate target candidates in a separate empty directory using the explicitly
selected mode. Omission in an empty directory defaults to link, even when the
real adopter uses local mode. Compare old managed content, project edits and
target candidates; reconcile the lock, generated fragment and selected policy
together. Retain applicable project adaptations and canonical source identity.
Preserve any former copy/history during a mode change; do not delete records or
reconfigure forcibly to bypass a conflict. Existing reviewed policy adaptations
may intentionally remain different from generated content: report the helper
conflict and project disposition honestly instead of claiming a managed-byte match.
This is the existing manual update route, not automatic merge/upgrade tooling.

Project instructions must identify its actual ADR collection. Preserve suitable
identities/editions and genuine approval evidence. Decisions remain self-contained;
evidence can be embedded or referenced, and indexes are optional. Reuse approved
choices; obtain separate explicit approval of the exact new/replacement edition
before dependent work. Keep independent authorized work moving. Both lanes use
the same rule; heavy adds no new approval ledger. Check policy access, portable
workflow discovery, native activation and behavioral compliance separately.

## Project dependencies and settings

Inventory the project's dependencies, lock and application settings before
adoption. Use the [configuration and baseline contract](project-configuration.md)
to preserve additions, extensions and reviewed overrides. The configure helper
does not rewrite these files or resolve Python packages. Review baseline
freshness at adoption; changing a shared baseline does not migrate existing
adopters automatically.

For the bootstrap-to-implementation hook, follow the
[adopter verifier procedure](adoption-workflow.md#configure-the-adopter-verifier)
and its reviewed existing-adopter migration. Record the verification tool's
locked source independently of template provenance and native plugin state.

## Repository-owned installation and brownfield repair

Agents MUST use repository-owned settings for all three hosts. Existing global
or user installations MAY remain; they do not own the project's selected versions,
activation or commands. Agents MUST NOT uninstall global copies, rewrite user
defaults or broaden activation as a shortcut. Installation, version updates and
enablement are separate operations. Shared native caches and installation
registries are storage; project activation must remain local.

From a reviewed starter checkout, select the adopter's host on configure:

```bash
uv run --locked gzlite configure --project /path/to/project --host codex --starter-ref FULL_STARTER_SHA
uv run --locked gzlite configure --project /path/to/project --host codex --starter-ref FULL_STARTER_SHA --apply
```

Use `claude` or `opencode` for that host. The managed lock records non-Codex host
selection; legacy records without `host` retain Codex semantics. Status checks
the recorded host. This capability starts with 0.8.0.
Configure preserves existing compatible settings and refuses conflicting adoption
records. It does not install plugins or certify discovery.

For brownfield activation repair, use the separate project-only command:

```bash
uv run --locked gzlite localize --project /path/to/project --host codex --starter-ref FULL_STARTER_SHA
uv run --locked gzlite localize --project /path/to/project --host codex --starter-ref FULL_STARTER_SHA --apply
```

Repeat for each client the project uses. `localize` reads user plugin identities
for Codex/Claude and writes project overrides: the starter source is active,
inherited duplicate sources are disabled locally, and Backplane stays disabled.
Claude's existing local settings layer is repaired too. OpenCode receives local
ID exclusions before its pinned package targets. The command preserves existing
project marketplace sources, unrelated settings, adoption records and adopted
component pins; an unadopted project uses the reviewed starter's component pins.
It does not edit user settings or uninstall anything. OpenCode JSONC is updated
in place while preserving comments and unrelated fields. Ambiguous simultaneous
JSON/JSONC files and v1 adapters require explicit reconciliation.

Agents MUST inspect the preview and diff, run the applicable native procedure
below, and verify inside-project activation plus an outside-project control.
Record actual installed revisions independently of declared refs. Do not call
adoption complete while required runtime evidence is missing or mismatched.
See the [three-host evidence](evidence/2026-10-31-three-host-repo-scope.md).

## Codex

Repository/project scope is required for this stack's installation, marketplace
registration and enablement. Do not use global/user-level installation as the
default or as a fallback. Native download caches may live under the user's home;
that storage location does not authorize user-wide installation or activation.

For [converted projects](#checkout-local-codex-activation), use the separate
activation procedure below. In the default workflow, after configure
preview/apply, `.codex/config.toml` registers the shared Git
marketplace at your reviewed starter SHA and enables SP and gz-skills for that
project. Starting with 0.16.0 it also enables the `gzlite` plugin for
`gzl-update`. SP-BP remains pinned and explicitly disabled. Configure writes
`AGENTS-gzlite.MD` for direct workflow routing and maintenance obligations.
Verify the plugins in a fresh session after native installation.
Commit this project configuration after review;
installation caches remain native-harness state.

Open the project in Codex and review its trust decision. Inventory the existing
plugins and marketplaces before installation:

```bash
codex plugin marketplace list --json
codex plugin list --json
```

Use the catalog name for the selected release, such as `gzlite-0-18-0`. A new
release name needs its own snapshot even when its gz-skills and Superpowers pins
match the previous release. If Codex reports that the configured marketplace
root has no supported manifest, confirm the reviewed source and exact SHA in
the project's `.codex/config.toml`. From the project root, refresh only that
existing pin. The following commands apply to a project pinned to `0.18.0`.

```bash
codex plugin marketplace upgrade gzlite-0-18-0 --json
codex plugin marketplace list --json
```

If the project marketplace is still absent, inspect project-config loading and
trust. If the same components already appear under another marketplace or
through a checkout, reconcile the sources before adding duplicates. The helper
can catch repository-local copies and configuration conflicts.

When the correct marketplace is loaded and duplicate discovery has been ruled
out, let the native runtime resolve the enabled plugins selected by the project's
`.codex/config.toml`, then inspect `codex plugin list --json`. This path has
verified native discovery without an unscoped installation command; see the
[development discovery receipt](evidence/2026-10-31-native-development-skills.md).

Codex CLI 0.166.0's `plugin add` unconditionally enables the plugin in
user-wide configuration, even when invoked from a project with a local
marketplace. Running it from the repository does not make it project-scoped.
Do not use it for project installation, updates or reinstalls. Do not run
unscoped `codex plugin marketplace add` either. The verified CLI 0.166.0 has no
project-scope option for those commands. Use project-owned native configuration
instead. Keep installation, version updates and enablement as separate
operations; authorization to update a version does not authorize activation or
a change of enablement scope.
If a host requires a separate installation action, use it only with verified
repository/project scope. Otherwise record installation/discovery as pending;
do not substitute a global/user install. Preserve existing user defaults.

Start a fresh session. Confirm the actual discovered identities:

- `superpowers:using-superpowers`
- `gz-skills:gzs-router`
- `gzlite:gzl-update` on GZ Lite 0.16.0 and later

Record the selected source of each skill and confirm that the outside control
retains its own selection. If the marketplace or selected skills
remain unavailable, report Codex rollout as pending with the observed error.

For version 0.6, also verify the project-scoped `update-gz-template`
separately from upstream plugin discovery; published 0.5.0 has no such entry.
Verify each identity's owning
plugin and installed source revision; a same-named skill from another marketplace
does not establish this bundle's discovery. Reconcile duplicate sources only in
the adopting project's scope, preserving unrelated installations and user defaults.

Project trust is a prerequisite. The October 18 Windows/CLI 0.163.0 check first
reported the disposable project's layer as disabled for lack of trust. After
the user explicitly approved its native trust entry, a new session loaded the
pair from the published v0.4.0 revision; an outside-project control retained user
defaults and loaded neither starter source. See [verified CLI acceptance](evidence/2026-10-18-codex-discovery-verified.md)
and the preserved [initial UNKNOWN attempt](evidence/2026-10-18-codex-discovery.md).
Review the native project trust decision; never compensate for a skipped project
layer by registering or enabling the bundle globally. Native refresh may cache
configured disabled plugins too; cache presence is not activation or readiness.
Check the actual marketplace checkout SHA and discovered skill source bytes,
not just the configured ref. This CLI proof does not establish desktop UI or
other-harness behavior.

Backplane installation and conformance checks below apply only to a future,
explicitly authorized adoption after readiness review. They are not part of
the default pair.

Read Backplane's pinned [installation/compatibility reference](https://github.com/tvproductions/superpowers-backplane/blob/d0eeee829c491da02351e793544aa16ad96461bf/skills/managing-superpowers-backlog/references/installing-superpowers.md).
Setup verifies GitHub CLI capabilities and actual native issue fields before
backlog operation. Use an authorized disposable issue for mutation scenarios.
Do not infer a right to modify production issues from installation.

Record starter and component revisions, host version, installed source identities,
fresh-session skill discovery, and Backplane compatibility/conformance results.
Report each result as PASS, FAIL, or UNKNOWN. The starter's tests do not replace
host verification. Five Backplane checks are skill structure, native issue
intake, language-neutral verification, lifecycle transitions, and Superpowers
installation. An `UNKNOWN` is not a passing combined-stack claim.

### Checkout-local Codex activation

Opt in per project in either Python lane. Use a separate working directory
on each machine and a trusted, independently verified installation of
`gzlite` that includes `codex-activation`. Run it without relying on skills
or code from the incoming checkout. Replace `ROOT` with the absolute Git
root. Review project trust in Codex before applying.

**Before the first conversion pull**, coordinate all existing checkouts.
A direct pull can delete the tracked file on this transition. Preserve
uncommitted edits privately and reconcile them first. Confirm Git access
to the publisher for the entire conversion. Saving, restoring and applying
all verify the published release online, even with a private backup and
cached plugins. If offline, postpone the first pull. Interrupted transaction
recovery with `--recover --apply` uses only local state.
On each machine,
review the clean tracked file, prior commit and preview. With separate
permission for native verification, substitute that preview's fingerprint
for `HASH` and save the working binding.

```bash
gzlite codex-activation --project ROOT --save-prior
gzlite codex-activation --project ROOT --save-prior --apply --fingerprint HASH --prepare-native codex
```

Require `saved` and retain the returned full commit SHA as `PRIOR`. Keep
`gzlite-codex/prior.json` private under the worktree's Git directory.
This verifies the prior selection only. Qualify the incoming snapshot in
a disposable trusted checkout before integration. In the reviewed conversion
commit, move shared settings to `.codex/config.source.toml`, stop tracking
`.codex/config.toml` and add exactly `/.codex/config.toml` to the root
`.gitignore`. Never commit local values. Keep the first selection unchanged
to separate conversion from an upgrade.

**Immediately after that pull**, if the effective file is absent, restore
the prior selection. Review the restore preview and use its own fingerprint.

```bash
gzlite codex-activation --project ROOT --recover-from PRIOR
gzlite codex-activation --project ROOT --recover-from PRIOR --apply --fingerprint HASH --prepare-native codex
```

If preparation was skipped and there is no backup, inspect the last known
working ancestor with `git show PRIOR:.codex/config.toml` privately and use
its full SHA above. Git cannot restore uncommitted edits. A mismatched
backup or existing file requires manual review. After `restored`, check
drift again.

**Fresh clones and subsequent pulls** use the following preview at startup
and after integration, even when older skills work. A normal pull runs no
activation. In converted projects, configure, migrate, freshen and localize
target the tracked source. Review and commit changes before local activation.
Keep legacy file-only workflows available for `legacy` or `empty` mode.

```bash
gzlite codex-activation --project ROOT
```

Compare desired and effective pins, changes, conflicts and pending checks.
Even `current` leaves discovery unobserved. Review source changes privately.
For adopters, reconcile the source with the recorded starter repository,
version, commit and component selections before activation. Keep inherited
marketplace names out of tracked settings. Suppress machine-specific
duplicates in the local file during reviewed activation. Check the Git
diff for any private settings already present before the conversion.
Bootstrap from source or an ancestral blob accepts the managed selection,
disabled duplicate sources and string settings `model`,
`model_reasoning_effort` and `model_verbosity`. Automatic shared edits
cover binding moves and simple nonconflicting changes to those model
settings. Preserve local comments, private settings and disables. Reconcile
conflicts, unsupported edits or a missing merge base separately.

Only with explicit activation and native preparation authority, use the
latest matching preview fingerprint for bootstrap or reconciliation.

```bash
gzlite codex-activation --project ROOT --apply --fingerprint HASH --prepare-native codex
```

Require `verified` and confirm fresh CLI discovery at root and nested paths,
installed sources, unchanged outside inventory and user settings. Report
Desktop separately. Keep diagnosis and recovery available while deferring
work requiring an unverified selection. For an interrupted transaction run
`gzlite codex-activation --project ROOT --recover --apply` before retrying
with a new preview. Preserve both versions for manual review on concurrent
edits. Never rewind Git or change user defaults to recover. Avoid switching
to branches tracking the effective file, deleting ignored files or evicting
the working snapshot.

## Claude Code

After applying the configuration or update preview, run the following commands
from the adopter root. Trust the reviewed project in Claude Code so Claude can
load the marketplace declared in `.claude/settings.json`. Confirm the versioned
marketplace and full Git SHA, then inspect installed plugins and their scope.

```bash
claude plugin marketplace list --json
claude plugin list --available --json
```

With project-scoped installation authorized, install each missing plugin from
the confirmed marketplace. Replace `GZLITE_CATALOG` with the catalog name in
the project settings, for example `gzlite-0-15-0` for release 0.15.0.

```bash
claude plugin install superpowers@GZLITE_CATALOG --scope project
claude plugin install gz-skills@GZLITE_CATALOG --scope project
# For GZ Lite 0.16.0 and later
claude plugin install gzlite@GZLITE_CATALOG --scope project
```

Claude Code's default installation scope is user. If the pinned marketplace
is missing, resolve its project registration before installing. Report unsupported
or unverified project registration as pending. Backplane remains deferred.

Run `claude plugin list --json` again. Check the installed revisions and project
scope even when the settings already say `true`. When the list shows an
installation from another checkout, check its `projectPath` in Claude's
`plugins/installed_plugins.json` before acting on it. Start a fresh Claude
session at the adopter root and verify the project instructions and plugin
skills load. If Claude uses `CLAUDE.md`, ensure it reaches the project's
`AGENTS.md` and the linked `AGENTS-gzlite.MD`. Check `/gzl-update` for a
copied skill on 0.15.0 or `/gzlite:gzl-update` for the plugin from 0.16.0.
Record the observed scope, revisions and discovery. See the
[three-host receipt](evidence/2026-10-31-three-host-repo-scope.md).

## OpenCode

Use OpenCode v2. Superpowers and gz-skills own their v2 adapters. GZ Lite
configures the exact sources selected in [the bundle](../bundle.json).
Generate project `opencode.json` using `configure --host opencode`, or repair
existing activation using `localize --host opencode`. The project `plugins`
array contains full-SHA Git package specifications for the active pair.
Backplane's OpenCode lifecycle remains deferred and MUST NOT be activated.

Do NOT run `opencode plugin add` or `plugin remove`: the 2.2.0 CLI defines those
as global configuration operations. Maintain version selections by reviewing
the repository's config/lock and using its upstream maintenance workflow.
On OpenCode 2.2.0, repository configuration alone cannot override an inherited
plugin with the same ID: native resolution retains the earlier source and marks
the project copy as a duplicate. Agents MUST use the starter's scoped launcher:

```bash
uv run --locked gzlite run-opencode --project /path/to/project
uv run --locked gzlite run-opencode --project /path/to/project -- plugin list
uv run --locked gzlite run-opencode --project /path/to/project -- api skill.list
```

Run these from the reviewed starter environment. The launcher performs substantive
configuration reconciliation: it retains ordinary user preferences, excludes
inherited plugin declarations, uses the repo's config directory and explicit
project file, restores explicit project skill paths, and starts a private server.
The launcher explicitly loads the root `AGENTS.md` and `AGENTS-gzlite.MD`
when present, so project rules and managed workflow routing reach the session.
From GZ Lite 0.16.0 it adds `gzl-update` from the installed package. A plain
`opencode` launch does not receive that path.
It writes no user settings and persists no copied preferences/secrets. It blocks
global plugin add/remove and attachment to a shared server. This is a native
environment workaround, not a patched OpenCode distribution. System-managed
policy still applies. Existing global plugins remain installed for other projects.
The tested inherited-source fixture loads the correct local pin through this
route; plain native startup failed that brownfield test. Do not claim plain
startup is scope-correct on this host version.

Keep the server running while missing
packages install in the background. An immediate one-shot list may be empty
before loading completes. Inspect the native state after startup:

```bash
uv run --locked gzlite run-opencode --project /path/to/project -- plugin list
uv run --locked gzlite run-opencode --project /path/to/project -- api skill.list
```

Require SP and gz-skills to be active, verify their source targets and entry
skills, then inspect an outside project. Its state must retain the user's own
defaults. The tested 2.2.0 server reports the exact pinned package SHAs and no
starter skill leakage outside. See
[OpenCode v2 configuration](https://dev.opencode.ai/v2/docs/plugins).

## Antigravity CLI workspace

An existing adopter can opt in to Antigravity CLI (`agy`) discovery of
Superpowers and gz-skills through a workspace manifest. The December 20
qualification covers CLI 1.6.1 on macOS ARM64. Use a separate pilot checkout
of the adopter with its existing `.gzlite/bundle.lock.json` and rules. Use the
normal development checkout for commits, hooks and `gzlite verify`. The
verifier inventories executable files even inside Git-ignored component
checkouts. Keep Backplane disabled. Native management and `gzl-update`
discovery in Antigravity require separate qualification.
[Workspace qualification](evidence/2026-12-20-agy-workspace.md) ·
[Approved workspace approach](decisions/ADR-0012-001-provision-additional-harnesses-at-repository-scope.md)

### Stage the locked sources

1. Read the `superpowers` and `gz-skills` entries in the adopter's lock. Confirm
   their canonical repositories (`https://github.com/obra/superpowers` and
   `https://github.com/tvproductions/gz-skills`) and record each full `revision`.
   Use the adopter's selected revisions throughout.
2. Add `/.gzlite/native/agy/` to the pilot's Git exclude file. Find it with
   `git rev-parse --git-path info/exclude`. Confirm `git ls-files --
   .gzlite/native/agy/` returns no paths. Keep the staging directories inside
   the pilot with no symbolic links along those paths.
3. From the pilot repository, run this POSIX shell example for each component.
   Substitute its name, canonical repository and full revision from the lock.
   If the destination already exists, verify its origin, exact `HEAD`, clean
   status and `skills/` directory before reusing it. Stop on a mismatch.

   ```sh
   (
     set -eu
     root=$(git rev-parse --show-toplevel)
     cd "$root"
     component=superpowers
     repository=https://github.com/obra/superpowers
     revision=REPLACE_WITH_LOCKED_REVISION
     test "${#revision}" -eq 40
     case "$revision" in *[!0-9a-f]*) exit 1 ;; esac
     checkout=".gzlite/native/agy/$component/$revision"
     for path in .gzlite .gzlite/native .gzlite/native/agy "${checkout%/*}" "$checkout"; do
       test ! -L "$path"
     done
     git check-ignore -q -- "$checkout/"
     test ! -e "$checkout"
     printf 'Staging %s\n' "$checkout"
     git init -q "$checkout"
     git -C "$checkout" remote add origin "$repository"
     git -C "$checkout" fetch --depth=1 origin "$revision"
     git -C "$checkout" switch --detach FETCH_HEAD
     test "$(git -C "$checkout" remote get-url origin)" = "$repository"
     test "$(git -C "$checkout" rev-parse HEAD)" = "$revision"
     status=$(git -C "$checkout" status --porcelain --untracked-files=all --ignored)
     test -z "$status"
     test ! -L "$checkout/skills"
     test -d "$checkout/skills"
   )
   ```

#### Recover from interrupted staging

If a fetch or checkout fails after the command prints `Staging …`, inspect the
directory shown in that line. A failed fetch can leave an initialized Git
directory with no `HEAD`. Confirm the directory was created by that attempt,
that it contains no work you need to keep in place, and that no active
manifest entry references it. Move just that directory to a fresh location
outside the pilot and rerun the command with the same lock values. Keep the
moved copy until the retry passes the origin, revision and clean-tree checks.
If the command stopped at an existing destination before printing `Staging …`,
check the existing checkout against the lock before deciding what to do with it.

### Enable and verify workspace discovery

Review the pilot root's `.agents/skills.json` before editing. For each locked
component, keep a matching entry or replace its older staged path and record
that prior path for rollback. Add an entry only when the component has none.
If multiple bindings exist for a component, resolve them before activation.
Keep one entry per locked component and preserve unrelated entries and fields.
Replace the example placeholders with the staged SHAs, and review the manifest
diff before starting the CLI. Keep the Codex marketplace and project rules intact.

```json
{
  "entries": [
    {"path": ".gzlite/native/agy/superpowers/SP_REVISION/skills"},
    {"path": ".gzlite/native/agy/gz-skills/GZ_SKILLS_REVISION/skills"}
  ]
}
```

Point each entry directly at its `skills/` directory. Antigravity scans each
entry one level deep. Keep the project's existing `AGENTS.md` and any
`GEMINI.md`. The CLI reads rules at the starting directory and in ancestors
through the repository root. Keep required rules within the documented
24,000-byte expanded-file limit and 20,000-token aggregate budget for always-on
rules. Verify that the session received the required instructions. If
`AGENTS.md` links to `AGENTS-gzlite.MD`, have the session read that file and
verify it used the project copy.
[Antigravity discovery](https://antigravity.google/docs/customization-discovery/) ·
[Antigravity rule limits](https://antigravity.google/docs/rules/#size-limits-and-token-budgets)

Start fresh `agy` sessions at the pilot root, in a nested project directory and
in an unrelated Git checkout. Run `/skills` and open the entries to inspect
their source paths. At the root and nested directory, require the selected
skills to resolve to the verified staged trees. For the qualified revisions,
the workspace inventory contains 15 Superpowers and 21 gz-skills entries.
The outside session must show none of the pilot's paths. Check existing rules
and user settings against their pre-pilot state. If also using Codex, verify
its effective sources independently in the same pilot. A conflicting personal
skill can take precedence in the CLI. Record the effective source and leave
workspace acceptance pending if it differs from the lock.
[Antigravity precedence and `/skills`](https://antigravity.google/docs/customization-discovery/#which-customization-wins)

### Update, roll back or opt out

Use the [reviewed update sequence](updating.md#canonical-sequence) to update the
adopter's GZ Lite lock. Bring the verified adopter revision into the pilot
and preserve its local manifest edits. Stage the new component revisions in
new directories. Keep the prior verified directories and record the two prior
manifest paths. Change only the two entries and repeat the root, nested and
outside checks. If discovery fails, restore the prior entries only when they
match the restored adopter lock. Otherwise remove the two entries and leave
Antigravity discovery pending until the lock and staged sources agree.

To opt out, remove just the two added entries. If you created the manifest for
the pilot and it contains only those entries, remove that file. Open a fresh
session and verify the staged source paths are absent. Remove the unused
checkouts after confirming that no manifest references them and that they
contain no local changes.

## Getting current SP and gz-skills

Check the bundle at the adopter's published GZ Lite revision, then compare
its exact pins with live upstream releases. Backplane remains disabled.
Review its readiness and compatibility before any future enablement.
[Bundle](../bundle.json) · [Publisher maintenance scope](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#selected-0211-scope--dependency-maintenance)

From a shell with authenticated GitHub CLI, obtain each latest published release
and resolve its tag to a full commit SHA:

```bash
sp_tag=$(gh api repos/obra/superpowers/releases/latest --jq .tag_name)
sp_revision=$(gh api "repos/obra/superpowers/commits/$sp_tag" --jq .sha)
gzs_tag=$(gh api repos/tvproductions/gz-skills/releases/latest --jq .tag_name)
gzs_revision=$(gh api "repos/tvproductions/gz-skills/commits/$gzs_tag" --jq .sha)
printf 'SP: %s %s\nGZS: %s %s\n' "$sp_tag" "$sp_revision" "$gzs_tag" "$gzs_revision"
```

Review the release notes and installation guidance at each exact revision:
[SP releases](https://github.com/obra/superpowers/releases) and
[gz-skills releases](https://github.com/tvproductions/gz-skills/releases).
A failed query is not proof that a release is absent. Resolve network or access
errors before choosing a version. Do not run upstream bootstrap scripts blindly.

Latest published release and latest development commit are different choices.
For an explicitly requested development version, resolve `commits/HEAD` through
the same repository API, review its changes, and record its full SHA with release
set to null and status identifying an unreleased development snapshot. Never put
`main`, `HEAD`, or a moving tag in the catalog's revision field. gz-skills v0.8.0
ships project setup; inspect the selected version's profile contract and retain
an explicit user profile choice. Preserve approved starter Python policy over
upstream defaults. Proposals are not shipped
capabilities just because they appear on main.

To adopt newer versions in the shared starter:

1. Change each selected component's release, revision and accurate status in
   `bundle.json`. Keep SP-BP disabled. Updating SP or gz-skills does not depend on
   Backplane's old compatibility baseline while Backplane is deferred.
2. Change the corresponding full SHA in both native catalogs:
   `.agents/plugins/marketplace.json` and `.claude-plugin/marketplace.json`.
   Keep upstream ownership and plugin names intact.
3. Run the repository's tests, bundle validation and lint/format checks. Publish
   the reviewed starter revision and record host verification separately.
4. For a new adopter, configure from that reviewed starter checkout, then follow
   the active host's native installation steps above. For an existing adopter,
   review the configuration/lock/entry-skill diff as described below; the helper
   deliberately refuses to overwrite older managed files.
5. Use the installed host manager's supported update/reinstall operation after
   reviewing its current help. Verify the selected marketplace source, actual
   loaded revision and fresh-session skill discovery; a manager saying “updated”
   or a changed lock alone does not prove that the newest selected source loaded.
   Retain the prior pins for rollback.

Do not edit cached upstream skills, duplicate their installation under a second
marketplace, or silently update unrelated projects. To use a project-specific
version ahead of the shared baseline, record it in a separately reviewed catalog
and reconcile the existing discovery source explicitly. Do not leave the shared
bundle lock claiming one revision while another is installed.

## Maintaining the adopted stack

Adopters maintain four independent sources: this starter template, SP, SP-BP and
gz-skills. A copied template, pinned bundle or installed plugin does not establish
freshness. Both lanes MUST begin every work session with the bounded
[startup freshness check](engineering/verification-policy.md#session-start-freshness-is-a-check)
for all four sources and the project's own dependency and tool baseline.
Review the same scope at adoption, scoped upgrades and quarterly on-demand
maintenance alongside the [Python baseline](project-configuration.md#keep-the-baseline-current).
Adopters choose whether to reconcile updates from this starter, maintain their
dependencies directly from upstream, or combine both approaches. They own update
timing and project compatibility verification. The starter maintains a reviewed
baseline; its [scheduled scanning policy](baseline-policy.md#scheduled-dependency-scanning)
covers standard and X-Plane cases independently and imposes no adopter schedule.

Route authorized dependency/tool updates through gz-skills'
`gzs-update-dependencies` and dependency-risk reviews through
`gzs-dependency-risk-audit`, subject to project scope and authorities. The source
inventory and native adoption requirements below are the starter's binding to
those portable workflows. The pinned gz-skills maintenance skill supplies
freshness-only reporting and template/plugin inventory. Review mode leaves pins
and environments unchanged. This starter adds no competing command and does not
select a lite/heavy profile or invoke setup as part of a bundle update.

Before assessment or migration, apply the mandatory
[completed-migration binding](baseline-policy.md#dependency-maintenance-means-completed-migration).
It owns mode selection, authorized scope, newer-family migration, compatibility
exceptions, rollback and verification requirements for this starter and both lanes.
If the requested scope is already current and verified, state that no upgrade
was needed. The binding preserves independent upstream skill ownership and
unrelated consumers.

1. Read `.gzlite/bundle.lock.json`, project configuration and native manager
   inventory. Record the adopted starter SHA, component SHAs, selected versions
   and actual loaded sources. A generated template also carries copied files;
   inventory project changes before comparing them with newer starter material.
2. Check official upstream sources independently:
   [starter](https://github.com/tvproductions/gzlite),
   [SP releases](https://github.com/obra/superpowers/releases),
   [SP-BP releases](https://github.com/tvproductions/superpowers-backplane/releases)
   and [gz-skills releases](https://github.com/tvproductions/gz-skills/releases).
   Assess the latest stable release, including new families, against project
   compatibility policy. Review family changes and record any retained older
   release as an explicit exception; an old range is not proof of freshness. For sources with no
   published release, record that fact and a reviewed full published commit SHA;
   label it as an unreleased snapshot. A successful query with no release is
   different from an authentication/network failure. Never record moving branches
   or tags as immutable revisions.
3. Record findings in the existing project decision or handoff authority:
   checked date, selected/latest release or SHA, evidence links, compatibility
   findings and independent adopt/defer decisions for all four. Record a reason
   and revisit condition for a retained older revision. Use the
   [evidence rule](engineering/verification-policy.md#record-decisions-and-evidence-once)
   for supporting artifacts. Adopt applicable guidance while preserving the
   project's scaffold edits.
4. For maintenance/update mode, complete the migration. For a starter-template
   change, preview the concrete diff from a separate reviewed newer starter
   checkout. Review changelog changes to baseline policy as well as dependency
   versions. Reconcile instructions, managed lock/configuration and
   project policy references together; preserve app dependencies, settings, overrides,
   profile choices and native manager state. The helper refuses differing managed
   files: there is no force overwrite or automatic template migration. Run project
   checks, use the host's supported update operation and verify fresh-session
   discovery. Retain the earlier configuration and source pins for rollback.

Review SP and gz-skills without waiting for SP-BP. Track Backplane's updates and
readiness even while disabled; a newer revision or first release alone does not
authorize activation or prove compatibility. Its remaining host acceptance
limitations remain until independently verified and adoption is explicit.
Python/tool-family preferences stay in the starter/project binding; do not edit
the upstream plugins to impose them.

## Updates and rollback

Before any native plugin update, record the selected and actual installed
revisions, project enablement, user defaults and any duplicate-source overrides.
Choose a version-update operation that preserves those settings. Inspect its
side effects before execution; an install/reinstall command is not automatically
a scope-preserving updater. In Codex CLI 0.166.0, do not substitute `plugin add`:
it enables the plugin user-wide regardless of the project's local marketplace.
Use reviewed project configuration and native resolution, then compare actual
installed revisions and effective enablement with the recorded state. Verify
outside-project behavior too. A requested update must leave disabled plugins
disabled and project-only plugins project-only. If native resolution cannot
deliver the requested revision without changing scope, report the update as
pending; do not broaden activation or claim success from an advertised ref.

Components remain separately owned. Do not update upstream Superpowers as a
side effect of a Backplane update. Review candidate revisions and compatibility,
change `bundle.json` and both catalogs together, then run the repository checks
and affected host tests before publishing the starter change.

The configure helper intentionally refuses an existing different lock or
marketplace revision. For an adopter update, review a diff of the new lock,
marketplace ref and instructions fragment; commit the accepted configuration
change, then use a verified scope-preserving native version-update route. No
force-overwrite or automatic update command is shipped. Preserve the prior refs
and restore the prior reviewed configuration and plugin revisions if verification
fails. Recheck discovery after either update or rollback.

To remove the stack, first inspect whether other projects use the cached plugins.
Remove this project's enablement/configuration after review. Use native plugin
removal only for installations no longer needed; never delete shared caches by
hand. Preserve app skills, operational records, and unrelated configuration.
