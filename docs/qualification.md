# First-release qualification

This document collects planned acceptance from the Go handoff and the GZ Lite
parity reference. Go tier acceptance requires the installed Go CLI and its
own observed results. Python tier and standalone skill observations supply
reference evidence.

## Release matrix

[ADR-0003 edition 1](decisions/ADR-0003-001-select-distribution-and-platform-support.md)
defines `windows/amd64` with PowerShell, `darwin/arm64`, and `linux/amd64` as
the release targets. [ADR-0005 edition 1](decisions/ADR-0005-001-qualify-releases-on-hosted-ci.md)
requires a passing installed CLI and adopter observation on each of those
three hosted runners. Record the exact archive identity, environment and
retained evidence for each result. Qualify the fresh Go consumer with the
commands in [ADR-0002 edition 1](decisions/ADR-0002-001-select-go-engineering-baseline.md).
Record native discovery when usable host sessions are available. Report the
observed Codex CLI and Claude Code CLI combinations and remaining gaps with
each release.

## Scenarios

| Scenario | Evidence to collect |
| --- | --- |
| Fresh Go project | Run the installed CLI in a disposable Go repository. Review the configuration preview and resulting project files, state directory, bundle lock, and status. Verify the selected component revisions and run the project's Go checks. |
| Legacy untagged starter revision | Use an invented fixture with the documented 0.3.2 lock shape. Verify historical revision resolution, stable preview, preservation of edits, and direct migration to the Go tier. |
| Legacy tagged starter revision | Use an invented ordinary Go repository with the v0.6.0 lock shape. Exercise the same reviewed migration and inspect the rewritten lock, project manifests, and preserved files. |
| Preview and drift | Repeat the same preview and compare outputs and fingerprints. Change one input and verify that applying the former preview stops without writes. Exercise local edits, additional catalogs, unknown revisions, and ambiguous or invalid state. |
| Interrupted-write recovery | Under [ADR-0004 edition 2](decisions/ADR-0004-002-recover-interrupted-project-changes.md#confirmation), exercise recovery preview and apply, reject stale and forward fingerprints, show zero recovery writes when a path conflicts at preflight, and recover remaining paths after a second interruption. |
| Freshen | Update a Go-tier fixture to a reviewed immutable release identity, independently review its fingerprint, and confirm preserved local edits and reported project-owned findings. |
| Baseline assessment | Compare a disposable Go project with the baseline. Observe matches, gaps, and checks requiring execution. Confirm assessment makes zero writes and executes zero project code. |
| Go verification | Run the approved Go checks on a disposable consumer with actual Go source and a test. Observe explicit failure for an unsupported toolchain, formatting drift, and a failed test. |
| Profile settings | Cover a new pending settings file, explicit selection, repeated valid operations, unsupported or malformed input, and the existing gzkit and unsafe filesystem boundaries. |
| Portability | Exercise each selected Go check with clean, finding, and invalid-input fixtures. Confirm that inspection preserves the input files. |
| Skill distribution | Verify the exact advertised catalog and modes. Observe installed source identity, project scope, and fresh-session discovery on each supported native host. Verify the outside-project control and preserve user-scoped settings. |
| Switch to vendoring | In a project configured for Codex and Claude, preview and apply the pinned copies, one vendor lock, and the project plugin settings together. Show one selected source per host, refusal after drift, and restoration of both the skill files and host settings after interruption. |
| Vendoring | Run with a pinned local source fixture, verify tree hashes and lock provenance, and exercise drift preservation and the managed-plugin duplication boundary. |
| Release integrity | Compare the tag, binary or other selected distribution, declared version, embedded data, and component pins. Verify the published artifact in a disposable project and retain the actual host and platform coverage. |

Reviewed previews, deterministic fixtures, preserved history, and refusal
cases come from the GZ Lite migration design. Use invented fixtures for public
verification. Migration of a real adopter follows that project's authorization
and acceptance process.
[GZ Lite migration test plan](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#8-testing-c)


## Published native discovery on macOS

On December 22, 2026, separate disposable Go repositories and isolated
profiles exercised the published macOS ARM64 archives on macOS 26.6.2
(25G83), Bash 3.2.57 and Go 1.27.5. Each archive and manifest matched
the published checksums. The installed identities matched the published
commits and the manifests matched the annotated tags.

| Release | Publisher commit | macOS ARM64 archive SHA-256 |
| --- | --- | --- |
| [v0.1.0](https://github.com/tvproductions/gzglite/releases/tag/v0.1.0) | `4b5f0fe5bbdd0342e852db61c776fe78b065dedd` | `4598a1a41e50dd8a8d539c6a11d37b855f3fc3a92657037c245dc959e5920703` |
| [v0.2.0](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0) | `8828fdfe1cfe23c4ee7ca70c232a5c628a843c14` | `928d6e14d16f5db0c39f4654e9cd8817e0d74e308b5d2c265eda8efa13fff8a0` |

In each repository, the installed CLI previewed and applied dual-host
configuration for the full release commit. The hosts installed or refreshed
their project marketplace at that commit. The `gzgl-update`,
`superpowers:brainstorming` and `gzs-project-setup` skill files matched their
publisher sources at the release and [component pins](sources.md#first-release-component-pins).
Superpowers Backplane was disabled. Each CLI then previewed and applied
`freshen --skill-source vendor --skill gzs-project-setup`. This produced
one lock with two discovery paths and disabled the gz-skills plugin in both
project configurations. The regular Codex and Claude settings files and the
isolated profile settings matched before and after. Claude Code's separate
global state file changed during setup, before the first discovery session.
The file was checked by digest, so the specific change is unknown.

Both releases produced the same discovery results in fresh sessions.
Codex used the app-server session inventory. Claude Code used the startup
inventory from CLI print mode.

| Host and launch directory | Native configuration | After vendoring |
| --- | --- | --- |
| Codex CLI 0.179.0, root and nested | One gz-skills setup skill, plus `gzgl-update` and Superpowers | One setup skill from `.agents/skills/`. The Go Lite and Superpowers plugins remained discoverable. |
| Claude Code 2.1.355, root | One gz-skills setup skill, plus `gzgl-update` and Superpowers | One setup skill from `.claude/skills/`. The Go Lite and Superpowers plugins remained discoverable. |
| Claude Code 2.1.355, nested | The three project plugins and their skills were absent. | One setup skill from the root's `.claude/skills/`. The project plugins were absent. |
| Both hosts, outside repository | None of the project skills | None of the project skills |

Claude Code's documented shared settings lookup follows its launch
directory. Its project skill lookup also checks parent directories through
the repository root. [Settings lookup](https://code.claude.com/docs/en/settings#where-claude-code-keeps-the-local-file-in-a-git-repository) ·
[Skill discovery](https://code.claude.com/docs/en/skills) ·
[Go adopter guidance work](../BACKLOG.md#gzgl-20--clarify-claude-code-native-launch-scope)

Raw inventories, reviewed fingerprints and checksum comparisons are
retained privately under `native-published.HMawuJKr` in the maintainer's
qualification directory.

## Published native discovery on Windows

On December 24, 2026, each Windows AMD64 archive ran in its own disposable
Go repository with isolated host profiles on Windows build 26300, PowerShell
7.6.11 and Go 1.27.5. Each archive and manifest matched the published checksums.
The annotated tag, publisher commit, installed CLI payload and both marketplace
checkouts matched the release identities.

| Release | Publisher commit | Windows AMD64 archive SHA-256 |
| --- | --- | --- |
| [v0.1.0](https://github.com/tvproductions/gzglite/releases/tag/v0.1.0) | `4b5f0fe5bbdd0342e852db61c776fe78b065dedd` | `3c07add9c96fabc879ef1501c994736c99b72006265d388df5521aaee7878e3b` |
| [v0.2.0](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0) | `8828fdfe1cfe23c4ee7ca70c232a5c628a843c14` | `bf2d53770f485defe576416f097c62ac5a0fdb9a3f500c14210f0686011fb670` |
| [v0.2.1](https://github.com/tvproductions/gzglite/releases/tag/v0.2.1) | `76a93efeb5cc72e9b4d4a078dda68ce88e933c7b` | `ec51c843d80fceb0773334ab622680e2ffa4ec68c4de5e55c4b2c800e5c1abe9` |

**Registration blocked the first switch on every archive.** Claude Code's
project-scoped marketplace registration removed `autoUpdate: false` from the
managed marketplace entry. The pinned source and ref survived. A second
v0.2.1 project configured only for Claude changed from `adopted` to `drifted`
immediately after registration, before plugin installation. The vendor
preview refused the conflicting key. [GZGL-21](../BACKLOG.md#gzgl-21--preserve-claude-marketplace-settings-during-registration)
tracks the repair.

Restoring only the missing field in each disposable project returned the
project to `adopted`. The reviewed `freshen` fingerprint then applied the
switch to vendored `gzs-project-setup`. One lock reported both copies current.
Both project configurations disabled the gz-skills plugin. A repeat preview
returned zero changes.

Each cell below held across all three releases. Fresh Codex app-server
inventories and Claude Code startup inventories checked the update skill,
Superpowers brainstorming and gz-skills project setup. Both hosts' installed
skill files matched the pinned sources. Backplane stayed disabled.

| Host and launch directory | Native | Vendored after settings repair |
| --- | --- | --- |
| Codex CLI 0.180.0, root and nested | One of each from plugins | Update and brainstorming from plugins, one setup from `.agents/skills/` |
| Claude Code 2.1.332, root | One of each from plugins | Update and brainstorming from plugins, one setup from `.claude/skills/` |
| Claude Code 2.1.332, nested | All three absent | Only the project's vendored setup |
| Both hosts, outside the worktree | All three absent | All three absent |

Regular user settings and isolated profile settings retained their digests.
Claude Code's separate isolated state file changed. Authenticated skill
invocation and Linux AMD64 discovery remain open. The maintainer's private
qualification directory holds the inventories, checksums and reviewed
fingerprints under `native-windows-20261224`.

## Windows registration repair

On December 24, 2026, the [Windows archive checks](#published-native-discovery-on-windows)
were repeated in new worktrees with separate profiles. Claude Code 2.1.332
could not install the update plugin directly from a declared but unregistered
catalog. Neither a fresh startup nor `claude plugin list --available --json`
made the pinned catalog available. Project registration and installation
resolved the expected commit but left the missing policy on each release.

Each published CLI blocked the first `freshen` preview. To isolate the change,
three private test builds used the modified reconciliation code with each
original release's payload and catalog commit. Each preview proposed one
change in `.claude/settings.json` to restore the omitted `autoUpdate: false`.
Changing the commit after preview blocked application and preserved the edit.
With the reviewed input restored, the fingerprint applied just that field.
Each original archive then reported `adopted`, completed the reviewed vendor
switch, and offered zero changes on repeat.

All 36 fresh-session inventories matched the Windows table above.
The project copied the pinned setup skill to both paths under one current
lock. User settings retained their digests. Claude's isolated state file
changed. The next candidate still needs its own archive and catalog replay.

An additional Claude-only v0.2.1 project exercised policy repair and vendoring
in a single reviewed plan. The regression test first exposed a mismatch
between the edited JSON and the in-memory document used to validate plugin
changes. After the fix, the preview disclosed both edits. The four-path apply
restored the policy, disabled the native gz-skills plugin and installed one
current setup skill. The published CLI reported `adopted` and an empty repeat
preview. A fresh root inventory showed one project setup skill and one plugin
update skill. The outside control had neither.

## Windows catalog refresh

In an isolated v0.2.0 project, Codex and Claude Code each discovered zero
update skills with empty plugin caches. Fetching the declared catalog in
Codex and completing project-scoped registration, installation and the
[reviewed policy repair](#windows-registration-repair) in Claude produced one
update skill per host. A reviewed v0.2.1 archive `freshen` updated both host
files and the lock. Both root inventories returned to zero until the hosts
loaded the new catalog.

After project refresh, both catalog checkouts resolved to the v0.2.1 commit.
Fresh root sessions each found one update skill from v0.2.1. Claude listed
the v0.2.0 project installation as disabled. Both outside controls remained
empty of project skills at all four steps. The published CLI reported
`adopted` with no repeat edits. Regular and isolated user settings retained
their digests. Claude's separate isolated state changed. The two registrations
used the private repair builds described above. Native discovery and skill
execution remain separate observations.

## Windows inherited update plugin

On December 24, 2026, a disposable Windows AMD64 Go worktree used the
[v0.2.1 archive](#published-native-discovery-on-windows) with Go 1.27.5,
PowerShell 7.6.11, Codex CLI 0.180.0 and Claude Code 2.1.332. The cached
archive and manifest matched the release checksums. The annotated tag, CLI
and project lock agreed on the release identity. Separate profiles reused
copies of the catalog and plugin caches from the Windows refresh run. Both
hosts' update skill files matched the tagged sources for
[v0.2.0](https://github.com/tvproductions/gzglite/tree/v0.2.0/plugins/gzglite/skills/gzgl-update)
and [v0.2.1](https://github.com/tvproductions/gzglite/tree/v0.2.1/plugins/gzglite/skills/gzgl-update).

The only inherited plugin enabled in each test profile was
`gzglite@gzglite-0-2-0`. The project enabled `gzglite@gzglite-0-2-1`.
Fresh Codex app-server inventories reported enabled skill paths. Claude
Code startup logs identified the plugin directories loaded alongside the
command inventory. The outside control was a separate Git repository.

| Launch directory and settings | Codex update sources | Claude update sources |
| --- | --- | --- |
| Root, clean profile | Project v0.2.1 | Project v0.2.1 |
| Outside, clean profile | None | None |
| Outside, inherited plugin | User v0.2.0 | User v0.2.0 |
| Root, inherited plugin | User v0.2.0 and project v0.2.1 | Both loaded, one command listed |
| Root, project override | Project v0.2.1 | Project v0.2.1 |
| Nested, project override | Project v0.2.1 | User v0.2.0 |
| Outside, project override | User v0.2.0 | User v0.2.0 |

With both sources loaded, Claude listed one `gzglite:gzgl-update` command.
Its name alone could not identify the selected revision. The published CLI
reported `adopted`, and both `configure` and `freshen` previewed zero edits.

A private fixture preview disabled only `gzglite@gzglite-0-2-0` in the
project's Codex plugin table and Claude `enabledPlugins` map. Its fingerprint
covered the proposed files, both settings layers, Claude's plugin and
marketplace records and the adoption lock. Adding an adopter comment to the
project TOML invalidated both that preview and the CLI's separate empty
`freshen` preview. Both stale applies refused the write. After a new review,
the fixture applied the two overrides and retained the comment. The resulting
files matched the preview. Both isolated user settings files and the lock
retained their digests. Status reported `adopted`, the repeat `freshen`
preview was empty and local `verify --project .` exited zero.

Launch Claude Code at the worktree root. A nested launch still exposed the
inherited skill after the root passed. This replay covers discovery with
primed caches. Authenticated invocation and a shipped project-only repair
remain open under [GZGL-12](../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback).

## Reviewed inherited plugin repair

GZGL-12 passed the Windows AMD64 project-root replay on a private build
from `4b1cbf3eb27c1e99b506bee406c28e972c43b668`. Both CLIs reported
0.2.1. The publisher tag and control payload identified the adoption.
The later executable verified that older project's definition and component
pins against the published tag. Its version label alone could not identify
the project. The private build used Go 1.27.5 and PowerShell 7.6.11.

| Input | SHA-256 |
| --- | --- |
| Published v0.2.1 Windows AMD64 ZIP | `ec51c843d80fceb0773334ab622680e2ffa4ec68c4de5e55c4b2c800e5c1abe9` |
| Extracted control CLI | `67097847d65ac20ddcc5567faa29539e319467991b4a48ff97d64b7530057e9a` |
| Private CLI | `8fc20ee1bea163e24c4136ed16c07bedcd40b4eef39305890b8c4fa9e403ec37` |
| Private embedded payload | `c215023e36a9005c17e3a72d2acd67dc84b9a0d054e8410a501d64e28f34e942` |

The cached ZIP and release manifest matched the published checksums.
The annotated tag, peeled commit, manifest, extracted CLI and new project lock
agreed. The [installed test](../internal/qualification/localize_test.go)
first used the control for both executable paths. It configured both
hosts and rejected the unknown command. With the private build as the test
binary, both host cases passed against the published control. Each refused
a stale review, applied the reviewed edit, preserved the original lock,
instructions, README and user settings byte for byte, reported adoption and
proposed zero further edits.

A separate shared adoption used two isolated profiles with primed plugin
caches. Catalogs, descriptors and skill files matched the
v0.2.0 and v0.2.1 tags. Each row used a fresh process. Codex CLI 0.180.0
reported enabled paths through the app server's `skills/list` response. Claude Code
2.1.332 startup diagnostics identified plugin directories used for skill discovery. The replay compared
the update skill file at each source against its tag.

| Settings in the shared worktree | Root, both hosts | Nested Codex | Nested Claude | Separate Git control, both hosts |
| --- | --- | --- | --- | --- |
| A inherited v0.2.0 before repair | Both versions | Both versions | v0.2.0 | v0.2.0 |
| B started clean | v0.2.1 | v0.2.1 | None | None |
| A applied once per host | v0.2.1 | v0.2.1 | v0.2.0 | v0.2.0 |
| B shared that checkout | v0.2.1 | v0.2.1 | None | None |
| B enabled v0.2.0 afterwards | v0.2.1 | v0.2.1 | v0.2.0 | v0.2.0 |

Each apply inserted one shared disable for `gzglite@gzglite-0-2-0`.
Only the two reviewed host settings files changed. User settings and all
managed pins retained their digests across CLI writes. After B enabled the
older source outside, both profiles still proposed zero edits for each host.
Launch Claude at the project root. The nested session inherited user scope.

The offline tests cover private override eligibility, interrupted recovery
and a subsequent reviewed upgrade on invented history.

### Installed replay and invocation status

On December 26, 2026, the [task 3 review](superpowers/plans/2026-12-26-localize.md#task-3-prove-the-installed-result-for-both-profiles)
checked all 18 saved inventories across two profiles, three launch locations
and three stages. All eight cached update skill files matched their tagged
Git blobs. Across the repair, only the two project settings digests changed.
Enabling the inherited plugin later in B changed only B's two user settings.

The [pushed handoff](https://github.com/tvproductions/gzglite/actions/runs/51964046221)
passed hosted verification. On Windows AMD64, the v0.2.1 control ZIP matched
`SHA256SUMS` and the manifest matched the local annotated tag and commit.
The extracted executable matched the control digest above. A private build
from `d8848a3` used the same embedded payload as the earlier private build.
Its executable SHA-256 was
`30b6121f9ba1ef2ac1e9ffa1f74e8bc8f47f7ff2dbe05ce1cac5605b538477e1`.

Both host cases passed `go test -v -count=1 ./internal/qualification -run '^TestInstalledLocalize$'`
with the control in both slots and then with the private build. The expanded
test invalidated the fingerprint independently through user and project edits.
Each refusal preserved the edit. After restoring the input, the test checked
the exact approved change and an empty repeat. The observed Go file modes
and managed bytes survived each check.

#### Starting Claude from a nested directory

The December 26 Windows replay used a disposable copy of profile A and a
fresh v0.2.1 adoption. After the two reviewed disables, all six managed files
and settings matched the saved project. The published CLI reported `adopted`.
The project lock selected the v0.2.1 commit. Both hosts' cached update skill
files matched the Git blobs at v0.2.0 and v0.2.1.

Claude Code 2.1.332 loaded one inherited v0.2.0 directory on a direct nested
launch. The [PowerShell root launch](../cmd/gzgl-release/README.md#start-claude-from-a-subdirectory)
from that same directory loaded one v0.2.1 directory in startup diagnostics.
PowerShell restored the starting directory and stopped before launch outside
Git or without project settings. Git Bash reported one enabled v0.2.1 plugin
with the same root selection. The separate Git control loaded v0.2.0.
Codex CLI 0.180.0 reported one enabled v0.2.1 path at root and below it and
one v0.2.0 path outside.

**Authenticated invocation remains open on both hosts.** Codex and Claude
reported signed out with disposable copies of each saved profile's settings.
With an isolated signed-in profile, start at the worktree root and invoke
`gzgl-update` for a read-only review. Compare the loaded path and skill bytes
with the lock, count every loaded source and recheck the separate Git control.
Repeat with the candidate's own archive and catalog when selected.

## CLI fallback without plugins

In a separate Windows Go repository with empty plugin caches, the checksummed
v0.2.0 CLI configured both hosts. Following the manual path without calling
the initialization helper, exclusive creation of `.gz-skills/settings.json` with
`{"schema_version":1,"profile":null}` left the profile pending. The installed
CLI subsequently read it without modifying it.

Following the managed guide, the v0.2.1 archive previewed changes to the two
project host files and adoption lock. Applying the reviewed fingerprint
preserved project guidance and the pending profile. Status reported
`adopted`, the next preview had no changes and `verify --project .` exited
zero. Local tests ran. Hosted CI and native discovery still required separate
execution. [Fallback work](../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback)

## Companion evidence available now

- The published gz-skills review observed Codex CLI 0.179.0 selecting the
  idiomatic-pattern detector for a Go package in a mixed-language fixture.
  The review used project evidence, and the package test passed on Go 1.27.5.
  The observation covers portable skill behavior for that fixture.
  [Archived detection review](reference/gz-skills/december-qualification/docs/review/gzs-idiomatic-pattern-detect-2026-12-11.md#december-20-2026-native-selection-and-candidate-transfer)
- A separate project-local Codex trial loaded the apply skill from published
  gz-skills v0.16.4. On macOS with Go 1.27.5, it removed a private wrapper
  around `strings.TrimSpace` and kept the existing `DisplayName` entry point.
  The same `go test -count=1 -v ./labels` passed ASCII, Unicode, blank, and
  empty-input cases before and after. `go test -count=1 ./...` passed in both
  packages. Only `labels/display.go` changed. This trial qualifies the shared
  refactor workflow at that seam.
  [Published skill source](https://github.com/tvproductions/gz-skills/blob/c1dc0971d5d24ccf40dd98224d8a99033c8d95be/skills/gzs-idiomatic-pattern-apply/SKILL.md)
- The project-setup skill's manual fallback wrote the expected two-field Go
  project settings when the tier command was unavailable. Go CLI behavior
  remains a separate acceptance case.
  [Archived setup review](reference/gz-skills/december-qualification/docs/review/gzs-project-setup-2026-12-11.md)


## Paired adopter verification for v0.2.0

Replay the [adopter verifier workflow](adopter-verification.md) in invented
new and upgraded single-module repositories. Before publication, acquire
the authorized candidate archive through project-approved storage and use
the copied workflow's checksum, identity check, and verifier command.
Use the exact same platform archive and Go patch in the local replay and
each fixture's GitHub Actions run. The v0.2.0 pair used macOS ARM64. When
repeating this check, use one workflow run in each fixture repository.
Install once, replay the committed scenarios, and upload one report with
a separate commit and result for each case. Record the archive digest, installed
identity, fixture commit, Go version, run URL, verifier exit code and
`test` state for each scenario in the selected release evidence.

| Fixture | Expected exit | Expected test state |
| --- | --- | --- |
| Configuration-only module | 0 | `not_applicable` |
| First authored Go source with no tests, staged locally and committed in CI | 1 | `failed` |
| Passing owned test | 0 | `passed` |
| Passing and failing tests together | 1 | `failed` |
| All test files removed | 1 | `failed` |
| Suite with only skipped leaf tests | 1 | `failed` |
| Compiled suite with zero selected tests | 1 | `failed` |

For the upgrade fixture, use the checksummed published v0.1.0 binary to
configure the project before the reviewed candidate freshen. The hosted
publisher matrix's local-project replay still supplies its six required
installed and adopter evidence rows. The paired fixture jobs record the
adopter-owned CI results.
[Selected scope and evidence](superpowers/specs/2026-12-21-gzglite-0.2.0-release-scope.md#acceptance-and-release-evidence)
