# GZ Lite post-release handoff

## Resume here

Start in the `gzlite` publisher checkout. Run `git fetch origin main --tags`,
review any divergence, and inspect GitHub Actions for the exact live
`origin/main` SHA. Compare the peeled annotated `v0.19.0` tag with the exact
source commit and hosted checks recorded in its GitHub release. Run
`uv run --locked gzlite release check --published`. Treat later main commits
as separate verification checkpoints.
[Release](https://github.com/tvproductions/gzlite/releases/tag/v0.19.0) ·
[Git synchronization procedure](../engineering/verification-policy.md#starter-git-synchronization)

## December 3 save point

- Selected **0.18.2 → 0.19.0 / minor** for the lite records workflow.
  Release preparation includes the published 0.18.2 migration snapshot,
  refreshed dependency evidence and focused preflight corrections. The
  maintainer separately authorized the release commit and publication.
  The GitHub release records exact-candidate acceptance and host limits.
  [Selected scope](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#selected-0190-scope--lite-management-records) ·
  [Release preflight](../evidence/2026-12-03-0.19.0-preparation.md)
- Published **0.18.1 → 0.18.2 / patch**. The new Codex picker label is
  **GovZero Update GZ Lite**, with identifier `gzlite:gzl-update`. The wheel
  carries the picker metadata and the published 0.18.1 migration snapshot.
  The bundle, package, lock, plugin manifests and both catalogs agree.
  Dependency and component pins were verified against official releases.
  [Release scope](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#selected-0182-scope--codex-skill-picker-label) ·
  [Release preflight](../evidence/2026-12-03-0.18.2-preparation.md)
- All three CI jobs passed at `d0445f7a41153415d01c5f0b803117c3b1261546`.
  The published-release guard returned zero findings. The GitHub source archive
  matched all 372 file and symlink entries from the tagged Git archive.
  GitHub reported immutable releases disabled.
  [Tagged publisher CI](https://github.com/tvproductions/gzlite/actions/runs/47047832227)
- Publisher follow-up `91dffeb` binds the project Codex configuration to
  `gzlite-0-18-2`. The project-scoped
  `codex plugin marketplace upgrade gzlite-0-18-2 --json` resolved the exact
  tagged SHA. Fresh Codex CLI 0.173.0 app-server processes found 37 enabled
  skills from that catalog at the root and in `src/`, exactly one enabled
  update skill, zero duplicates from the catalog and zero discovery errors.
  Its installed skill and picker metadata matched the tagged source. An
  outside control found zero skills from that catalog. A fresh terminal
  session rendered **GovZero Update GZ Lite** when typing `$gzl`.
  [Publisher development settings](../structure.md#native-development-skills)
- Claude still selects 0.16.0. The desktop picker, combined OpenCode discovery,
  embedded XPPython3 and 0.18.2 rollout to real adopters remain unverified.
  Backplane remains disabled. Cognitive measurement is **DEFERRED / UNKNOWN**
  with ceiling 15. Interrogate remains at 64.3% against its 80% threshold.
  [Conditional release evidence](../evidence/2026-12-03-0.18.2-preparation.md#verification-and-limits)

## December 2 checkpoints

On December 2, 2026 CST, the publisher was clean before this handoff update.
Local `main` and `origin/main` matched at
`42e2930ad90d9cd94066850d3bd8544d698f2374`. All three CI jobs passed on that commit.
The release preflight records the same-day freshness evidence for the shared
runtime, action, component and dependency inputs.
[Main checkpoint CI](https://github.com/tvproductions/gzlite/actions/runs/47035579500) ·
[Freshness evidence](../evidence/2026-12-02-0.18.1-preparation.md#freshness-and-audit)

The December 2 continuation verified live `main` at
`24df88ce01de790c469a436d42d3c76668d7c267`. All three CI jobs passed on that
SHA. The remote annotated tag peeled to the release SHA above and the
published-release guard returned zero findings. The isolated Codex CLI
qualification below passed. At that checkpoint the publisher selected
`0.16.0`. Real-adopter rollout and other native activation changes have
separate scope.
[CI for the continuation checkpoint](https://github.com/tvproductions/gzlite/actions/runs/47040440248)

## Codex CLI qualification for 0.18.1

On December 2, the maintainer authorized a disposable adopter with an
isolated Codex profile. `gzlite configure --host codex` generated project-owned
settings for `gzlite-0-18-1` at `c8ca6c40b5e12dc73d0a204b5d038623466a3b07`.
Codex CLI 0.173.0 initially reported a missing marketplace manifest. The
project-scoped `codex plugin marketplace upgrade gzlite-0-18-1 --json`
resolved the snapshot at the exact release SHA and populated the isolated
cache. The profile configuration still contained only the adopter trust entry.
[Host procedures](../adoption.md#updates-and-rollback) ·
[Codex missing-snapshot recovery](../adoption.md#codex)

| Component | Installed source | Effective enablement |
| --- | --- | --- |
| GZ Lite 0.18.1 | `c8ca6c40b5e12dc73d0a204b5d038623466a3b07` (`gzl-update` bytes matched the release tag) | Enabled |
| Superpowers 7.0.2 | `22f0b463e7a5e579904dd6211a520321035526f7` | Enabled |
| gz-skills 0.15.1 | `217ae5eca2817b21c7668093929c9848b5ec60d8` | Enabled |
| Backplane 0.4.0 | `0963ecd460cce3219bbb7100bab9c068025871b6` | Disabled |

Three fresh app-server processes queried `skills/list` with `forceReload`.
The adopter root and `src/` returned the same 37 enabled source paths from
the isolated cache for `gzlite-0-18-1`, with 21 for gz-skills, 15 for
Superpowers, and one for `gzlite:gzl-update`. Both scopes had zero duplicate
enabled skill names and zero discovery errors. The outside repository returned
zero skills from the catalog and zero discovery errors. Model invocation,
desktop discovery, other native hosts, and real-adopter rollout remain
unverified for 0.18.1. The publisher and ordinary user profile retained their
settings.

The ordinary publisher profile was also rechecked with Codex CLI 0.173.0.
Its `gzlite-0-16-0` snapshot resolved to
`887d5363f44fbb33043138f9a5c347e6b5829705`. Fresh app-server processes
found 37 enabled skills at the root and in `src/`, with a single
`gzlite:gzl-update`, no duplicate enabled names and no discovery errors.
The outside repository found zero skills from that catalog. The desktop
automation tool denied access to the Codex app
(`com.openai.codex`), leaving the desktop picker unverified.
For a future desktop check, open a fresh local Codex chat for the publisher and
search for **GovZero Update GZ Lite** from `gzlite-0-18-2`. Record the count
and source. Use a separate desktop session to check the disposable 0.18.1
adopter's catalog.

## Earlier 0.18.1 publication

- Published **0.18.0 → 0.18.1** as a patch for adopter update verification.
  `gzlite freshen` explains the managed scope of `current`, and `gzl-update`
  requires fresh native discovery before reporting rollout complete. The
  release includes the published 0.18.0 snapshot for migrations.
  [Release scope](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#selected-0181-scope--adopter-update-verification) ·
  [Release preflight](../evidence/2026-12-02-0.18.1-preparation.md)
- All three publisher jobs passed on `c8ca6c40b5e12dc73d0a204b5d038623466a3b07`.
  The published-release guard returned zero findings, and all 369 file and
  symlink entries in the downloaded GitHub archive matched the Git archive.
  GitHub reported immutable releases disabled.
  [Tagged publisher CI](https://github.com/tvproductions/gzlite/actions/runs/47035254649)

## Earlier 0.18.0 evidence

- Published **0.17.0 → 0.18.0** as a minor release under ADR-0010 edition 1.
  Single-project CPython 3.14 adopters can use the new macOS/Linux verification
  recipe or the default macOS/Windows recipe. `gzlite freshen` distinguishes
  the absence of the canonical recipe from evidence of hosted checks.
  The bundle, package, lock, both plugin manifests and both catalogs were
  verified for the release.
  [Approved decision](../decisions/ADR-0010-003-support-a-posix-adopter-ci-recipe.md) ·
  [Release preflight](../evidence/2026-12-02-0.18.0-preparation.md)
- All three publisher jobs passed at the tagged SHA. The published-release
  guard returned zero findings. The downloaded GitHub source archive matched
  all 367 files and symlinks in the Git archive. GitHub's immutable-release
  setting was disabled at publication.
  [Tagged publisher CI](https://github.com/tvproductions/gzlite/actions/runs/46862351283)
- The private POSIX fixture passed on hosted macOS ARM64 and Ubuntu x64.
  Both used the exact fixture event SHA, checked their uv archive, and
  passed the project gate. The installed verifier preserved the reached
  assertion in the negative control. The qualified recipe and executable
  inputs match the published release.
  [Hosted qualification record](../superpowers/plans/2026-12-02-posix-adopter-ci.md#hosted-qualification--december-2-2026)
- On December 2, all 76 registry selections and the selected runtime, Action,
  and component pins matched official stable sources. Both locked dependency
  exports returned no known advisories. Reuse that evidence while the inputs
  and review date remain applicable.
  [Freshness and audit evidence](../evidence/2026-12-02-0.18.0-preparation.md#freshness-and-dependency-evidence)

## Framewright migration and remaining adoption checks

Framewright migrated from GZ Lite **0.17.0 to 0.18.0** in pushed commit
`91770678f8c42094de75b197fbe4a597ca5f2a94`. Its starter lock and dev verifier
both pin `37b34c6cc0944cf77cc6cc89d2fd3ab445c37766`. The canonical macOS/Linux
workflow and the project-owned Python gates passed on that exact commit, as
did the Ubuntu synthetic render smoke test.
[Canonical workflow](https://github.com/tvproductions/framewright/actions/runs/46866868898) ·
[Project workflow](https://github.com/tvproductions/framewright/actions/runs/46866868984)

Framewright's migration record reports 27 passing local tests, four passing
hooks, a passing local synthetic render, and isolated Codex CLI discovery of
37 enabled skills inside the project and zero from that marketplace outside.
[Framewright migration handoff](https://github.com/tvproductions/framewright/blob/91770678f8c42094de75b197fbe4a597ca5f2a94/docs/handoffs/2026-10-14-framewright.md#migration-save-point)

In the ordinary profile on Codex CLI 0.173.0, the `gzlite-0-18-0` marketplace
snapshot was missing. `codex plugin marketplace upgrade gzlite-0-18-0 --json`
from Framewright resolved the snapshot at the pinned release SHA. A fresh
`skills/list` with `forceReload` returned 37 enabled skills from that catalog,
including one `gzlite:gzl-update`, at the root and in `src/`. The outside
control returned zero from that catalog. Desktop discovery, explicit lane
selection and deeper adoption checks remain open. Preserve the six unrelated
local edits when resuming Framewright's adoption work.

## Other open scope

- GitHub had three open issues on December 2. The Go tier awaits first-release
  scope and platform decisions. The Pydantic Settings recipe is unscheduled.
  Cognitive engine integration awaits an upstream candidate. Issues #19 and
  #20 were closed as completed.
  [Go tier #21](https://github.com/tvproductions/gzlite/issues/21) ·
  [Pydantic Settings #15](https://github.com/tvproductions/gzlite/issues/15) ·
  [Cognitive engine #1](https://github.com/tvproductions/gzlite/issues/1)
- The last recorded real `gz-mindload` observation was 0.15.0. Its rollout
  and fresh-session checks have separate approval and evidence.
  [Prior adopter observations](2026-12-01-gzlite-0.16.0-plugin-delivery-handoff.md#evidence-from-gz-mindload)
- Strict-hexagonal follow-up, lite records, and the Go tier retain separate
  scope. The maintainer approved the lite records design and implementation
  on December 3. The CLI provides `init`, `check`, `render` and `recover`.
  At synced candidate `823f579`, hosted Linux passed all three jobs and
  Windows x64 passed all 17 installed records tests. The Windows wheel
  matched the macOS-qualified wheel. Resume at the implementation
  checkpoint for release scope and acceptance.
  [Roadmap](../../ROADMAP.md#lite-management-records-and-follow-through) ·
  [Approved ADR edition](../decisions/ADR-0005-003-own-lite-management-records-in-the-starter.md) ·
  [Implementation plan](../superpowers/plans/2026-12-03-lite-records-adoption.md) ·
  [Go tier handoff](2026-11-28-gzglite-design-continuation.md)
