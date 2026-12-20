# Changelog

This file records shipped changes. See the [roadmap](ROADMAP.md) for future
milestones and the [release policy](docs/versioning.md#roadmap-and-changelog)
for entry requirements.

## 0.30.0 — December 20, 2026

### Added

- Document opt-in Antigravity CLI workspace discovery on macOS ARM64. Stage
  the adopter’s exact Superpowers and gz-skills revisions, verify effective
  skill sources, and roll back the workspace manifest entries independently.

### Changed

- Include the exact published v0.29.0 template snapshot for reviewed updates.

[Scope and verification](docs/superpowers/plans/2026-12-09-agy-harness.md#selected-documentation-work)

## 0.29.0 — December 20, 2026

### Added

- Add `gzl` as a synonym for `gzlite` and expose the publisher's settings schema
  and validation through `runtime-settings`.

### Changed

- Require a valid `settings.json` for the publisher and both Python adopter
  lanes, including bare scaffolds. Implemented adopters declare and lock
  `pydantic-settings` and register their own settings loader. Use
  `gzl runtime-settings verify --project .` to verify the file and exercise
  the loader with the same check used by `gzl verify`.

### Fixed

- Restore the mandatory dependency, tool and stack freshness check at the
  start of every adopter session, including resumed sessions.
- Generate reviewed update history through the verified published release
  selected for the build. This release includes the exact v0.28.2 snapshot.

[Scope, migration and verification](docs/requirements/2026-12-20-mandatory-python-settings.md)

## 0.28.2 — December 20, 2026

### Fixed

- Route bare `handoff`, `handoff only`, and `resume` through the current
  project's handoff workflow in both adopter lanes.
- Load the root project instructions and managed adopter fragment in the
  scoped OpenCode launcher.
- Embed the exact v0.28.1 template history for reviewed updates from the
  published baseline.

[Scope and verification](docs/evidence/2026-12-19-handoff-resume-routing.md)

## 0.28.1 — December 19, 2026

### Changed

- Run focused unittest checks during routine publisher and adopter commits.
  Adopters update the hook and canonical CI recipe together. Each migrated CI
  job runs the full verifier once and keeps the other pre-commit checks.
- Pin `unittest-parallel` 1.8.6 for full publisher and adopter suites. The
  verification extra supplies the runner for single-project adopters. The
  worked workspace and standalone X-Plane baseline pin it in their dev groups.
- Refresh filelock to 4.7.0 and python-discovery to 1.9.15 in the three locks.

### Fixed

- Resolve the worktree's Git directory once while holding the update or
  rollback lock. Reject a replaced Git directory or changed worktree pointer
  during the operation.
- Embed the exact v0.27.0 template history for reviewed adopter updates.
- Resolve fixture dependencies from a fresh uv cache during CI setup.

[Verification and migration evidence](docs/evidence/2026-12-19-verification-cadence.md)

## 0.27.0 — December 18, 2026

### Changed

- Require Python naming, package layout and direct runtime dependency
  declaration checks for both adopter lanes. Existing projects reconcile
  these requirements when adopting the release.
- Refresh the publisher, standalone X-Plane and worked workspace tooling.
  Select uv and uv_build 0.14.0, Ruff 0.17.8, ty 1.5.0 and Codex CLI
  0.179.0 for qualification.

### Fixed

- Embed the exact v0.26.0 adoption history so projects on that release can
  prepare and apply a reviewed update and roll it back.

[Release scope and verification](docs/handoffs/2026-12-17-mandatory-adopter-naming-layout-handoff.md)

## 0.26.0 — December 17, 2026

### Added

- Preview a three-way template update, apply the approved candidate, and roll
  back the latest reviewed update on supported POSIX Git worktrees. Reviewed
  apply and rollback can verify the Codex installation and fresh discovery.

### Fixed

- Include the exact managed instructions and policy history through v0.25.0
  so recent adopters can review an update against their recorded release.

### Changed

- Refresh both Python locks and select uv and uv_build 0.13.17 and Codex CLI
  0.178.0 for qualification. The supported Python families and minimum uv
  requirement remain unchanged.

[Release scope and preflight](docs/evidence/2026-12-16-0.26.0-release.md)

## 0.25.0 — December 14, 2026

### Changed

- Keep the roadmap focused on future milestones and deferrals. Use the changelog
  for verified, committed changes when they ship. Earlier GZ Lite release scopes
  and draft notes remain available through pinned historical links.
- Generate lite changelogs from published releases. Legacy drafts retain their
  sidecar records and archived provenance.
- Hide shipped outcomes in generated lite roadmaps while retaining unfinished
  outcomes and open deferrals. Existing lite adopters review and rerender the
  views using their existing records and ownership.
  [Adopter procedure](docs/adoption-workflow.md#adopt-the-lite-management-records)

[Release scope and preflight](docs/evidence/2026-12-14-0.25.0-release.md)

## 0.24.0 — December 14, 2026

### Added

- Let an established adopter keep its direct unittest hook when running standalone
  verification. Let it declare separately owned suites and their locked dependency
  groups so verification runs and accounts for those tests as well.

### Changed

- Restore the current `gzl-update` and `.gzlite/` instructions in the update
  runbook.
- Route feature behavior and acceptance to the requirements or design in the
  publisher instructions. Apply the existing ADR policy to consequential
  delivery choices.
- Check hook and final-gate costs while planning commits. Keep focused test
  cycles and reuse applicable hook evidence at closeout.
- Select gz-skills 0.16.3 in the bundle, both catalogs, and the OpenCode source
  pin. The update clarifies handoff fallback, review boundaries, and test-first
  workflows. Existing adopters reconcile through the normal template update.
  [gz-skills release](https://github.com/tvproductions/gz-skills/releases/tag/v0.16.3)
- Run the publisher's checkout-local activation qualification with Codex CLI
  0.177.4. [Codex CLI release](https://github.com/openai/codex/releases/tag/rust-v0.177.4)

### Fixed

- Repair decision links and point historical references to their original sources.

[Release verification and limitations](https://github.com/tvproductions/gzlite/releases/tag/v0.24.0)

## 0.23.0 — December 13, 2026

- Let adopters identify independent fixture manifests and copied upstream
  Markdown by exact path in `gzlite verify` settings. Keep fixture source and
  tests in verification and validate local links in active docs.
  [Configuration](docs/engineering/verification-policy.md#bootstrap-and-implementation-verification-for-adopters) ·
  [Issue #30](https://github.com/tvproductions/gzlite/issues/30)
- Select gz-skills 0.16.2 in the bundle and both catalogs. It clarifies
  read-only hygiene audits and context measurements, and preserves mirrors
  when their generator cannot be verified. [Upstream release](https://github.com/tvproductions/gz-skills/releases/tag/v0.16.2)

## 0.22.0 — December 13, 2026

- Focus the publisher's local unittest hook on single-area changes and
  use exact-commit CI for routine integration checks. Keep full discovery
  for shared or unknown changes and all-files runs.

- Refresh filelock from 4.5.1 to 4.5.3 in both Python locks. Existing
  adopters should review the managed instructions and lock changes during
  their normal update. [Acceptance evidence](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#0220-release-preflight)
- Add opt-in [checkout-local Codex activation](docs/adoption.md#checkout-local-codex-activation)
  for both Python lanes. Check drift at startup and after Git sync. Keep
  the publisher's tracked binding and [missing snapshot recovery](docs/structure.md#native-development-skills)
  pending separate cutover approval.
- In the publisher and both adopter lanes, bare `handoff` saves the
  continuation and runs Git sync. `handoff only` requests a local save.
  [Handoff policy](docs/engineering/verification-policy.md#handoff-and-resume)
- Keep feature requirements and acceptance criteria in their governing records
  and reserve ADRs for consequential choices about how to deliver them.
  [ADR policy](docs/engineering/architectural-decisions.md#recognize-reuse-and-align)

## 0.21.2 — December 12, 2026

- Block publisher major releases, including 1.0.0, when the exact candidate
  lacks a committed PRD linked from the matching release scope.
  [Release guard](docs/engineering/release-guards.md)
- Select uv 0.13.15 in starter CI and both adopter recipes, and uv_build
  0.13.15 for builds. The built-in Astral catalog provisions the selected
  Python patches for both baselines. Adopters using the updated recipes can
  review and retire the previous download override.
  [Maintenance evidence](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#december-12-2026-uv-maintenance)
- Refresh both locks to virtualenv 21.17.5 and python-discovery 1.9.12.
  [Lock refresh evidence](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#december-12-2026-lock-refresh)
- Notify the maintainer when a publisher release is pending at session start.
  [Publisher instructions](AGENTS.md)

## 0.21.1 — December 12, 2026

- Refresh both Python locks with filelock 4.5.1, grimp 3.21 and virtualenv
  21.17.4. Keep the existing Python patches and select Astral managed build
  20261211 for both baselines.
- Select Superpowers 7.1.0 in the bundle, both catalogs and the OpenCode
  source pin. Its streamlined design and branch workflows still operate
  under each project's instructions. Existing adopters review their own
  managed runtime and native bindings before applying the refresh.
  [Maintenance scope](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#selected-0211-scope--dependency-maintenance)
- Include the published 0.20.x and 0.21.0 snapshots in the adopter migration
  history.

## 0.21.0 — December 11, 2026

- Keep project decisions and verification results in their existing owning
  records. Link to retained CI and evidence, and create a separate artifact when
  review or reproduction requires it. [Evidence policy](docs/engineering/verification-policy.md#record-decisions-and-evidence-once)
- Require Astral `python-build-standalone` CPython for project-selected
  development, CI and deployment runtimes in both adopter lanes. Record the
  distribution source during acceptance. XPPython3's embedded runtime stays
  host-owned. [Distribution policy](docs/baseline-policy.md#python-distribution)
- Route routine maintenance and corrections to their owning workflows. Use
  Superpowers design when an unresolved decision would change the outcome.
  [Workflow routing](docs/architecture.md#choose-the-workflow-that-owns-the-request)
- Select gz-skills 0.16.0 for `handoff` and `resume` routing. GZ Lite defaults
  to a local save for a bare `handoff`. Use `handoff + git sync` to request
  synchronization, or use the project's explicit authorization for that prompt.
  Resume from the project's active continuation. [Handoff and resume](docs/engineering/verification-policy.md#handoff-and-resume) ·
  [gz-skills release](https://github.com/tvproductions/gz-skills/releases/tag/v0.16.0)
- Add `gzlite records handoff` and `gzlite records resume` for a selected lite
  continuation. Opt in through `WORK.md` with a prose section or an existing
  execution entry. Saves verify the observed revision and use the existing
  records journal. [Adopter procedure](docs/adoption-workflow.md#select-the-live-lite-continuation)
- Refresh Ruff to 0.17.7, ty to 1.4.0, and filelock, idna, and virtualenv in
  both Python locks. Update the CPython 3.14.11 provisioning override to
  Astral's 20261210 build metadata.
  [Maintenance evidence](docs/evidence/2026-12-11-dependency-maintenance.md)

## 0.20.2 — December 10, 2026

- Update the tested uv and uv_build pins to 0.13.14. Both adopter CI recipes
  select the official archives and verify their matching SHA-256 digests.
  Managed CPython 3.14.11 still uses Astral's pinned download metadata with
  this uv release. [Provisioning guidance](docs/project-configuration.md#provision-managed-cpython-31411) ·
  [Maintenance evidence](docs/evidence/2026-12-10-uv-0.13.14-maintenance.md)
- Both updated recipes passed clean provisioning and their adopter gates on
  hosted macOS ARM64, Linux x64, and Windows x64. Embedded XPPython3 and native
  discovery of the new catalog require separate verification.
  [Release handoff](docs/handoffs/2026-12-10-gzlite-0.20.2-release-handoff.md)

## 0.20.1 — December 10, 2026

- Move the standard runtime to managed CPython 3.14.11 in the starter and both
  adopter CI recipes. Use Astral's pinned download metadata with uv 0.13.13 and
  correct the recipe checksums for that uv release. Adopters who select those
  inputs should reconcile their root uv settings, runtime pin and CI together.
  [Provisioning guidance](docs/project-configuration.md#provision-managed-cpython-31411)
- Refresh virtualenv, distlib, filelock, pip, platformdirs, python-discovery and
  parso in both locks. The standalone X-Plane baseline continues on CPython
  3.12.16.
  [December 9 maintenance](docs/evidence/2026-12-09-dependency-maintenance.md) ·
  [December 10 lock refresh](docs/evidence/2026-12-10-dependency-maintenance.md)
- Both adopter recipes passed on hosted macOS ARM64, Linux x64 and Windows
  x64 runners. Embedded XPPython3 and ordinary Codex Desktop cold start
  remain unverified. Backplane stays disabled and cognitive measurement
  remains deferred and unknown.
  [Acceptance evidence](docs/evidence/2026-12-10-dependency-maintenance.md#patch-acceptance)

## 0.20.0 — December 8, 2026

- Add `--prepare-native codex` to fingerprint-reviewed `migrate` and `freshen`
  applies. Prepare the exact project marketplace and verify the expected skill
  sources before completing the file transaction. Leave Codex readiness pending
  on a file-only apply that changes discovery.
  [Adopter procedure](docs/migrating-from-gz-starter.md#prepare-codex-during-a-reviewed-apply)

- Include the published 0.19.0 snapshot in the adopter migration history.
- Refresh both tooling baselines to ty 1.3.0, update uv and uv_build to 0.13.13,
  and pin the publisher's setup-uv action to v10.4.2. Refresh filelock, idna,
  python-discovery, SQLAlchemy and virtualenv in both locks. Keep the uv
  compatibility floor at 0.13.5.
  [Release evidence](docs/evidence/2026-12-08-0.20.0-preparation.md)
- Use managed CPython 3.14.10 under an approved exception for this release.
  Astral had merged support for CPython 3.14.11, and stable uv could not yet
  install it. Ordinary Codex Desktop startup and Backplane still require
  separate qualification.
  [Runtime exception and verification limits](docs/evidence/2026-12-08-0.20.0-preparation.md)

## 0.19.0 — December 3, 2026

- Add the installed `gzlite records` workflow for six lite management
  documents and six JSON sidecars, with reviewed changelog migration,
  deterministic rendering and interrupted-write recovery.
- Include the published 0.18.2 snapshot in the adopter migration history.
- Lite adopters can follow the [records adoption procedure](docs/adoption-workflow.md#adopt-the-lite-management-records)
  to inspect a candidate, verify preserved changelog history and record
  authority transfer. See the [0.19.0 preflight](docs/evidence/2026-12-03-0.19.0-preparation.md)
  for host and dependency evidence.

## 0.18.2 — December 3, 2026

- Display `gzl-update` as **GovZero Update GZ Lite** in the Codex skill picker.
- Include the published 0.18.1 snapshot in the adopter migration history.
- See the [release preflight](docs/evidence/2026-12-03-0.18.2-preparation.md)
  for verification and remaining host limits.

## 0.18.1 — December 2, 2026

- Clarify that `gzlite freshen` reports the state of managed repository files
  and pins. Carry native skill verification through `gzl-update` even when
  the repository reports `current`.
- Document how Codex users refresh a missing snapshot of the exact pinned
  marketplace and verify the selected skills in a fresh project session.
- Include the published 0.18.0 snapshot in the adopter migration history.
- See the [release preflight](docs/evidence/2026-12-02-0.18.1-preparation.md)
  for verification and remaining host limits.

## 0.18.0 — December 2, 2026

- Add a reviewed macOS/Linux CI recipe for single-project Python 3.14
  adopters in both lanes. The existing macOS/Windows recipe remains the default.
- Clarify the `gzlite freshen` finding for a missing canonical workflow and
  document how adopters can verify a project-owned workflow during migration.
- Include the published 0.17.0 snapshot in the adopter migration history.
- See the [release preflight](docs/evidence/2026-12-02-0.18.0-preparation.md)
  for the verified runner pair, dependency evidence, and remaining limits.

## 0.17.0 — December 2, 2026

- Strengthen the existing ty gate on the standard and standalone X-Plane
  baselines with strict equality, blocking warnings, explicit cast and branch
  checks, and rule-specific suppression guidance for both adopter lanes.
- Run the full configured ty scope from the pre-commit hook, including when
  Python tool configuration changes without any Python file edits.
- Enforce strict generic narrowing, typed generic arguments and sound annotated
  returns. Enable return inference across the configured Python scope.
- Include the published 0.16.0 snapshot in the adopter migration history.
- Existing adopters reconcile their own locked ty settings and verify the hook
  and CI. The standalone Python 3.12 baseline passed. Embedded XPPython3 and
  fresh native discovery remain unverified for this release.
- See the [release preflight](docs/evidence/2026-12-02-0.17.0-preparation.md)
  for freshness, checks, and remaining analyzer findings.

## 0.16.0 — December 1, 2026

- Deliver `gzl-update` through the `gzlite` marketplace plugin on Claude Code
  and Codex and through `gzlite run-opencode` on OpenCode. New adoption
  configures native delivery. Reviewed migrations retire earlier copies and
  save edited files under `.gzlite/migrated/`.
- Check both plugin manifest versions in the release guard and verify their
  packaged copies through the installed-artifact gate.
- Document the Claude Code handoff from pinned marketplace to project-scoped
  installation and fresh-session discovery. [Claude Code procedure](docs/adoption.md#claude-code)
- Refresh both publisher baselines to ty 1.0.0 and uv-build 0.13.12. Select
  uv 0.13.12 in CI and the packaged verifier workflow and setup-uv v10.4.1
  in publisher CI. [Release preflight](docs/evidence/2026-12-01-0.16.0-preparation.md)

## 0.15.0 — November 30, 2026

- Write `AGENTS-gzlite.MD` for adopters and reconcile both legacy and current
  adoptions with a reviewed fingerprint. Update the generated link, save
  edited fragments, and refuse conflicting destination files.
- Use `gzlite` in active adopter instructions and the verification recipe.
  Continue to read equivalent legacy verifier hooks, workflows and settings.
- Align the publisher's Codex, Claude Code, and OpenCode development bindings
  with the published 0.14.1 catalog. Use the GZ Lite names in the publisher's
  setup instructions.
- Select gz-skills v0.15.1 and Backplane v0.4.0 in the 0.15.0 catalogs.
  Backplane remains disabled. Refresh ty, Coverage.py, cyclonedx-python-lib,
  and python-discovery in both locked publisher baselines.
- Use `gzlite migrate` for recognized legacy locks and `gzlite freshen` for
  existing GZ Lite locks. Review the planned fragment rename and link update
  in each project's [adoption preview](docs/migrating-from-gz-starter.md).
- See the [release preparation receipt](docs/evidence/2026-11-30-0.15.0-preparation.md)
  for verification and remaining limits.

## 0.14.1 — November 28, 2026

- Select gz-skills v0.15.0 at `fa8bc11d05d57eb98484cbdae81033ea825db956` in
  the bundle and both catalogs.
- Update the managed adopter fragment to use `gzs-cross-platform`,
  `gzs-idiomatic-pattern-detect` and `gzs-idiomatic-pattern-apply`. Both
  `gzlite migrate` and `gzlite freshen` report old names in project-owned
  `AGENTS.md`, `CLAUDE.md` and Markdown under `docs/` for manual review.
- Record the published 0.14.0 snapshot so `gzlite freshen` can distinguish an
  untouched managed fragment from an edited one during the upgrade.
- Require the running bundle to match the tagged bundle when writing a new
  adoption or moving an existing adoption to that tag.
- Use `gzlite freshen` for a 0.14.0 adoption and review the reported references.
  For legacy starter state, use the
  [adopter bridge](docs/migrating-from-gz-starter.md).
- See the [release evidence](docs/evidence/2026-11-28-0.14.1-release.md) for
  verification and remaining limits.

## 0.14.0 — November 28, 2026

- Rename the project, distribution, CLI and marketplace to gzlite. Retain
  `gz-starter` and `skills-first-starter` as CLI bridge aliases.
- Move project state to `.gzlite/` and replace the update skill with
  `gzl-update`. Use the [adopter bridge](docs/migrating-from-gz-starter.md)
  for fingerprint-reviewed migration and refresh.
- Add `project-settings`, `portability`, `vendor` and `catalog check`.
  Preserve historical source snapshots for legacy lock revisions.
- Verify the dated release, version mirrors and annotated tag with
  `gzlite release check`. Use `--published` to verify GitHub release records.
- Refresh the locked tooling in both supported Python families. See the
  [toolchain receipt](docs/evidence/2026-11-28-0.14.0-toolchain.md).

- Verify that adopter target pins point to a publisher's annotated release tag
  and that the tagged commit declares the matching bundle version. Known
  untagged legacy revisions remain eligible as migration sources.

## 0.13.0 — November 27, 2026

- Name the native marketplace after each starter release, for example
  `gz-starter-0-13-0`, instead of the shared `skills-first-starter`. Codex
  caches one checkout per name, so projects pinned to different starter
  revisions overwrote each other. `configure` retires earlier starter tables
  that still hold starter defaults and stops on differing project choices.
  Plugin IDs change once per upgrade. [Update note](docs/updating.md#versioned-native-marketplace-name)
- Adopters: rerun `configure` at the 0.13.0 SHA through the update skill.
  Reconcile any entry it names (a fork, an explicit `autoUpdate`, a disabled
  Superpowers or gz-skills, an enabled Backplane, or an active earlier
  activation in `.claude/settings.local.json`), then verify fresh-session
  discovery. [Release evidence](docs/evidence/2026-11-27-0.13.0-release.md)
- Refresh ty to 0.0.108, coverage to 7.17.5, charset-normalizer to 3.5.3,
  filelock to 4.3.1, and python-discovery to 1.9.7 in both Python baselines.
  [Maintenance evidence](docs/evidence/2026-11-23-dependency-maintenance.md)

## 0.12.1 — November 22, 2026

- Store starter-owned state in `.gz-starter/`. Configure, status, activation
  repair, and verification detect legacy state before continuing. Existing
  adopters relocate reviewed artifacts while preserving provenance, local
  policy changes, and unrelated files. [Migration procedure](docs/updating.md#relocate-legacy-starter-state)

- Clarify brownfield first adoption, activation repair, and template upgrades.
  Use a verifier-capable release in the examples and show how to set up the
  unittest hook before running the adopter gate.

- Refresh the standard and X-Plane dependency locks to filelock 4.3.0.
  [Candidate verification](docs/evidence/2026-11-22-0.12.1-candidate-acceptance.md)

## 0.12.0 — November 21, 2026

- Add the optional `gz-starter[verification]` development extra and
  `gz-starter verify --project .`. A locked, preparatory checkout can pass with
  product tests marked N/A. The same hook requires adopter-owned unittest
  cases as soon as source, executable tooling, or test assets appear.
- Check the adopter’s lock, hook, and supported workflow, preserve genuine
  unittest diagnostics, and report missing or omitted test modules. Independent
  coverage thresholds remain effective.
- Supply a shell-only macOS and Windows workflow and a reviewed migration for
  existing adopters. The new path supports single-project CPython 3.14. Keep
  workspace and XPPython3 verification with their existing project commands.
- Refresh the transitive `virtualenv` pin from 21.15.11 to 21.15.12 in the
  standard and X-Plane reference locks.
- Verify the installed artifact and the single manual hosted qualification on
  macOS ARM64 and Windows x64. The jobs assert expected failure exits and
  diagnostics within green runs. Release acceptance remains conditional under
  the standing cognitive measurement deferral. [Release evidence](docs/evidence/2026-11-21-0.12.0-release.md)

## 0.11.6 — November 21, 2026

- Grade locked Python invocations alongside task outcomes in instruction-delivery
  replay. Record direct interpreter calls as failures and retain unknown trace
  evidence. See the
  [release receipt](docs/evidence/2026-11-21-0.11.6-release.md).

## 0.11.5 — November 21, 2026

- Refresh coverage 7.17.3 → 7.17.4 and the locked certifi, decorator, PyYAML and
  virtualenv dependencies in both Python baselines. See the
  [0.11.5 maintenance receipt](docs/evidence/2026-11-21-dependency-maintenance.md).
- Shorten starter and adopter agent instructions. Route conditional procedures
  to their governing docs and keep the Git sync ritual under verification policy.
- Restore the applicability guard in the adopter guidance and record the first
  deterministic instruction-delivery cases and matched native pilot.
- Verify the Git test-before-edit check directly from saved native JSONL traces.
- Pin gz-skills 0.14.0 across shipped catalogs and project-owned development
  bindings. It includes context-diet 0.2.0 and its behavioral eval procedure.
  Preserve the existing adoption contract and activation choices.
- Bring the new eval utilities within the Lizard ceiling while keeping their
  verdicts and CLI contract. The
  [release receipt](docs/evidence/2026-11-21-0.11.5-release.md) records the
  native install checks, replay and remaining behavioral limits.

The bootstrap-verification correction remains in design review for proposed 0.12.0.

## 0.11.4 — November 20, 2026

Compatible patch fixing duplicate Superpowers discovery in this checkout.
It also clarifies starter/SP/gz-skills workflow ownership in repository and
generated adopter guidance.
The instruction cleanup consolidates maintenance detail, binds check scope to
SP's fresh verification discipline and separates active handoff authority from history.
Adopters review the clarified instruction fragment and reconcile it with their
project authority; preserve existing SP workflows and project-only activation.
Ruff/platformdirs pins require owning-tool lock refreshes. Setup-uv changes only
the starter's two CI jobs. Keep cognitive qualification DEFERRED / measurement
UNKNOWN and the recorded native/model/embedded limits. See the
[release receipt](docs/evidence/2026-11-20-0.11.4-release.md).

- Refresh Ruff 0.17.5 -> 0.17.6 and platformdirs 4.14.7 -> 4.14.8 in both
  independent Python baselines. Pin setup-uv 10.4.0 to its verified source SHA.
  Preserve the approved Python families, uv floor/backend and component selections.
- State the composition explicitly: starter is the outer loop, SP is the inner
  development loop, and gz-skills is supplemental. Align the architecture,
  repository instructions and generated adopter fragment; enhance SP with project
  context and requirements while preserving its workflow and upstream ownership.
- Consolidate repeated maintenance instructions behind explicit read-before-work
  pointers while retaining the mandatory migration contract in each entry point.
  Keep the existing policy/procedure authorities and their requirements. Align
  scoped verification with SP, distinguish dated evidence from fresh results,
  and identify one current handoff resume point above historical accounts.
- Disable inherited `superpowers@superpowers-dev` in this project's Codex
  configuration through the existing `localize` helper. Fresh native discovery
  lists one selected copy per skill from both root and src; inherited user
  activation remains available outside the project. No component or policy changes.
- Continue the instruction-discipline evaluation with current November 2026
  Anthropic, OpenAI/Codex/ChatGPT and primary research sources. Record measured
  discovery results separately from model behavior in the
  [evaluation](docs/evidence/2026-11-19-instruction-discipline-evaluation.md).
- Record the authorized six-case Codex/Claude
  [discipline pilot](docs/evidence/2026-11-19-discipline-pilot-results.md),
  including approval controls, preserved failed checks, a managed-Python miss,
  instruction-retrieval limits and the excluded sandbox-reset diagnostic.
- Complete the bounded instruction-discipline evaluation across its seven
  scenario families. Record the negative qualification result, repeated Python
  invocation violations, incomplete adopter binding, verification limits and
  demonstrated fixture trust/cache corrections in the
  [final assessment](docs/evidence/2026-11-19-discipline-evaluation-results.md).
- Complete the sampled adopter instruction link and verify retrieval in a fresh
  target session. Run the previously denied locked verification paths and all
  four hooks through explicit session-only permissions. Preserve original
  failures and record the [corrections](docs/evidence/2026-11-19-discipline-corrections.md).
  Withdraw ADR-0004's proposed enforcement subsystem after maintainer review of
  the starter's lightweight scope. Preserve the Python requirement and observed
  failures; no enforcement implementation or activation is included in 0.11.4.

## 0.11.3 — November 19, 2026

Compatible maintenance patch; no baseline policy, public interface or activation
change. Adopters may reconcile the refreshed tool pins with their own locks and
environments. Retain cognitive DEFERRED / measurement UNKNOWN and native/embedded
qualification limits. See the [release receipt](docs/evidence/2026-11-19-0.11.3-release.md).

- Refresh both Python baselines to ty 0.0.107, Import Linter 2.17 and transitive
  virtualenv 21.15.9. Preserve Python families, baseline policy, routine hooks,
  uv minimum-only compatibility and component activation. See the
  [November 19 maintenance receipt](docs/evidence/2026-11-19-dependency-maintenance.md)
  for exact candidate inputs, compatibility controls and remaining limits.

## 0.11.2 — November 18, 2026

- Refresh both dependency locks to filelock 4.2.12, platformdirs 4.14.7,
  python-discovery 1.9.6 and virtualenv 21.15.8. Preserve existing direct tool
  pins and Python families; see the
  [November 18 maintenance receipt](docs/evidence/2026-11-18-dependency-maintenance.md).

- Refresh execution pins to uv/uv_build 0.13.9 and ty 0.0.105 in both Python
  baselines and the packaged reference fixture. Preserve minimum-only uv
  >=0.13.5, exact Python families, routine hooks and component activation.
  This is a compatible maintenance patch; see the
  [post-release maintenance receipt](docs/evidence/2026-11-17-post-release-maintenance.md).

- Refresh release-specific freshness evidence for all 77 registry projects and
  retain zero known vulnerabilities/skips across each 75-package locked audit.
  Preserve cognitive DEFERRED / measurement UNKNOWN and native/embedded limits;
  see the [release receipt](docs/evidence/2026-11-18-0.11.2-release.md).

## 0.11.1 — November 17, 2026

- Correct stale rename/ADR backlog entries using the published 0.10.0/0.11.0
  evidence. Distinguish delivered naming/layout guidance and path rejection from
  deferred Ruff/ty enforcement and adopter migration; retain the other open work.
  Refresh active release/continuation pointers and rename migration guidance.
  This is a compatible documentation correction, with no new adoption requirement.

- Refresh candidate-specific official freshness evidence for all 77 registry
  packages, both Python baselines, components and CI Actions; no selection needs
  migration. Both exact-lock security audits cover 75 registry packages with no
  known vulnerabilities or skipped packages. Retain the source-identical deeper
  analysis and cognitive/native/embedded limits in the
  [release receipt](docs/evidence/2026-11-17-0.11.1-release.md).

## 0.11.0 — November 17, 2026

- Complete release analysis: reduce the reference loader's cyclomatic complexity
  without changing behavior, analyze its dependencies independently, deliver
  py.typed with installed consumer checks, and select verified detect-secrets
  1.5.0 for on-demand repository scans. Keep the four routine hooks unchanged.

- Complete [November 17 dependency maintenance](docs/evidence/2026-11-17-starter-maintenance.md)
  in both Python baselines: update Lizard to 1.26.1 and refresh CacheControl,
  filelock, SQLAlchemy and virtualenv locks. Requalify the existing complexity
  contract with unchanged Python corpus scores and passing checker regressions.
  Retain current runtime, tooling, CI action and component selections.

- Deliver application foundations and house-style guidance, API and CLI
  rejection of spaced paths, and a CLI/library reference fixture. The fixture
  exercises root-owned checks, package installation and preservation on reinstall.
  [Implementation evidence](docs/evidence/2026-11-17-application-foundations.md)

## 0.10.0 — November 15, 2026

- Select released gz-skills 0.13.0 (21 skills, ADR procedure/template and router
  0.7.0) and Backplane 0.3.0 (existing-checkpoint ADR integration). Preserve
  independent component ownership and disabled Backplane. Reconcile both
  catalogs, development sources, policy availability guidance and packaged copies;
  qualify exact sources through the [combination receipt](docs/evidence/2026-11-15-adr-combination.md).

- Update gz-skills from 0.11.0 to immutable released 0.12.0 in the bundle,
  both catalogs, OpenCode source, current guidance and packaged resources.
  Review router 0.6.0 and dependency update 0.5.0 without changing project
  ownership, publication authority or disabled Backplane. Recheck all 76
  registry projects, both approved Python patches and CI actions; retain
  current package/runtime pins and unchanged locks. Bind Codex/Claude development
  sources to the published catalog commit, preserving activation and duplicate
  overrides. Reuse pending 0.10.0.
  See the [maintenance receipt](docs/evidence/2026-11-15-starter-maintenance.md)
  for verification and native-binding/qualification limits.

- Execute the canonical `gz-starter` repository/local-checkout and distribution/
  CLI migration in pending 0.10.0. Use the new source for helper output and the
  owned update skill; retain old origin recognition, command/import/native IDs
  and immutable provenance. Regenerate locks/resources without dependency
  upgrades, rebuild the relocated environment/hooks and verify installed aliases.
  Document downstream migration; no release publication is implied.

- Use **GZ Starter** as the short display/conversational name, alongside
  **starter** and **starter template**. Preserve canonical repository, package,
  command and skill identifiers during this save point; refresh the packaged
  adopter instructions. The maintainer subsequently selected the canonical
  **gz-starter** rename: book the repository/folder, public-identifier and
  downstream migration scope in pending 0.10.0, with compatibility and acceptance
  gates explicit. The execution follow-up above performs the canonical migration; downstream
  adopter propagation remains project-owned follow-up work.

- Make cognitive qualification a starter-wide documented delivery deferral for
  both adopter lanes at the maintainer's November 14 direction. Retain ceiling
  15, eventual independent qualification, known findings and all other gates;
  record DEFERRED / measurement UNKNOWN and conditional acceptance without strict
  conformance claims. Missing shared-engine delivery alone no longer blocks
  progression or needs an adopter-specific waiver. Update policy, acceptance,
  instructions and packaged copy; reuse pending 0.10.0 for this acceptance-policy
  change. Record the planned separately maintained gzkit extraction with eventual
  PyPI/uv distribution and the selected small API-plus-CLI first release, with
  MCP/plugin integration deferred; exact package design, implementation and
  publication remain pending. See the [policy](docs/engineering/cognitive-integration.md#starter-wide-qualification-deferral).

- Recheck the complete dependency surface after gz-skills 0.11.0 was published
  later on November 14. Select its immutable release in the bundle, both catalogs
  and OpenCode configuration; reconcile current guidance and packaged resources.
  Review Git sync release follow-through, stage-aware gate applicability and
  preserved dependency-update authority without granting starter publication.
  All 76 registry packages checked and both Python baseline patches are already
  current; uv resolution leaves both locks unchanged. Reuse pending 0.10.0 and
  preserve disabled Backplane, ADR/cognitive/host gaps and native activation.
  Bind Codex/Claude development marketplaces to the resulting published catalog
  commit, preserving enablement and duplicate-source overrides. See the
  [follow-up receipt](docs/evidence/2026-11-14-starter-maintenance.md#later-explicit-maintenance-invocation).

- Complete the separately authorized November 14 maintenance pass: refresh both
  baseline locks, uv/uv_build 0.13.8, Ruff 0.17.5, ty 0.0.104, Complexipy 9.0.0,
  Cosmic Ray 8.9.0, coverage 7.17.3 and Lizard 1.26.0. Select immutable SP 7.0.2,
  gz-skills 0.10.1 and released Backplane 0.2.0; keep Backplane disabled.
  Preserve Python 3.14.10/3.12.16 families, uv >=0.13.5 support and centralized
  pyproject.toml configuration. Revalidate analyzer compatibility without lowering
  thresholds or claiming cognitive/ADR/native-host acceptance. Reuse pending
  0.10.0; no tag/release or automatic adopter propagation. See the
  [maintenance receipt](docs/evidence/2026-11-14-starter-maintenance.md).

- Add maintainer-directed risk-based verification to pending 0.10.0: affected/
  focused local checks, full integration/broad-risk gates, proportional process
  and meaningful test-cost requirements. Clarify central uv workspaces with
  root `pyproject.toml` tool settings, one lock/environment and member package
  metadata; prohibit competing Astral configuration files. Session startup is
  a bounded freshness check, with migration in separately authorized maintenance.
  Bind both adopter lanes and the starter; refresh generated instructions.
  Scope starter hooks to changed Python files and relevant helper inputs, and
  reserve full CI for PR/main/manual checkpoints. Preserve existing component
  pins and pending ADR qualification/release gaps; no automatic adopter update.

- Clarify that adopter agents accept **starter** and **starter template** as
  conversational names for `gz-skills-first-starter`, including template update
  and review requests. Resolve the recorded adoption source, retain canonical
  identifiers and preserve the user's requested scope/mode. Refresh packaged
  instructions; include this clarification in pending 0.10.0.

- Change the dependency-maintenance authorization/completion policy for this
  starter and every adopter in both lanes: maintenance/update/upgrade/freshen
  requests and bare `gzs-update-dependencies` invocations must fully migrate the
  requested scope to the most current stable upstream versions, including newer
  dependency/tool families, and verify the result. Explicit check/freshness/
  assessment/no-changes requests alone remain review-only. Override the portable
  skill's default through starter/adopter bindings; preserve unrelated consumers.
  Replace review-and-offer endings across instructions, adoption and engineering
  guidance and regenerate packaged copies. Preserve Python N-1/host exceptions,
  product requirements, native scope, rollback and thresholds; older selections
  require demonstrated incompatibility and owned, dated exception evidence.
  This is an adopter policy change for pending 0.10.0, not a pin refresh or
  patch-only clarification. No extra version bump, publication, dependency
  upgrade or native installation is performed by this documentation correction.
  See [candidate evidence](docs/evidence/2026-11-13-dependency-maintenance-binding.md).

- Implement mandatory project ADR routing and `configure --adr-policy link|local`.
  New projects default to immutable links; omission on repeat preserves the
  recorded choice. Local mode copies exact packaged policy bytes and records
  original source/hash/path in the existing lock. Preserve edited policies,
  reject symlinked destinations and roll back failed writes. Older locks/mode
  changes require reviewed reconciliation. Package the policy as the sixth
  authoritative resource; verify both modes from clean installed wheels for
  all three helper hosts. This is helper behavior, not portable-skill discovery
  or trio behavioral qualification. Keep companion pins and activation unchanged.
  Correct the inherited exclusive-create failure path so partial write/close
  failures clean up the owned file while preserving a concurrent replacement;
  review regression and final 72-test suite pass with the full repository gate.
  Exact-commit Linux CI exposed immediate file-identity reuse during that cleanup;
  require matching attempted-write content as well as identity before removing
  the failed file. A deterministic identity-reuse case protects the concurrent
  replacement on every test host; retain the failed CI evidence in the handoff.

- Apply ADR practice to the three publishing repositories and adopters. Preserve
  independent decision, requirement, work, evidence and release identities, and
  require separate explicit approval of each new or replacement architectural
  decision.

## 0.9.0 — November 8, 2026

Release **0.9.0**, compared with published 0.8.0: minimum-only uv compatibility,
native-host idempotence fixes and release-planning/policy-authority corrections.
The adopter policy change governs the minor increment. See the
[release acceptance receipt](docs/evidence/2026-11-08-0.9.0-release.md).

- Refresh both independent locks using uv 0.13.7: Ruff 0.17.4, ty 0.0.99,
  uv_build 0.13.7, Coverage 7.17.2, Import Linter 2.16 and Cosmic Ray 8.8.0,
  plus compatible transitive updates. CI tests uv 0.13.7 while the supported
  minimum remains >=0.13.5. Python stays 3.14.10 / 3.12.16. These are tested
  execution-pin refreshes, separate from adopter policy changes.
  Retain Lizard 1.24.3 for its explicit counting contract, historical complexipy
  reproducers and existing plugin selections pending separate qualification.
  The receipt names current upstream targets, owners and revisit conditions;
  retained selections are not described as latest.

- Clarify the existing release-planning contract: PRDs guide majors, selected
  work/requirements drive minors, and fixes drive patches. Require explicit
  release-scope accounting during planning, closeout and release preparation;
  preserve initial-release scope, compatibility gates and publication authority.
  Carry the correction in adopter instructions and the migration runbook.
  See the [cross-project audit](docs/evidence/2026-11-01-release-planning-audit.md)
  for local adopter findings, corrections and verification limits.

- Make the release-planning correction actionable at requirements intake,
  planning and closeout: derive the target from the published baseline and
  complete pending scope, reuse a valid target, reconcile mirrors immediately,
  bound the first-release outcome and fail incomplete version decisions. Supply
  worked version arithmetic and a compact record for existing planning authorities.

- Clarify Python policy ownership across the starter and its companions: current
  ordinary projects use 3.14, X-Plane/XPPython3-bound code uses supported 3.12,
  and portable gz-skills workflows consume the project's governing standard.
  Record the corrected unpublished gz-skills candidate separately from selected
  0.8.3; keep SP-BP's independent tooling binding and unrelated consumers intact.
  No plugin pin/update, release or complete cross-repository acceptance follows.

- Adopt maintainer-approved minimum-only uv compatibility: both baselines require
  `>=0.13.5` without an upper bound, while CI retains tested 0.13.6. Stop forcing
  supported callers to match CI's exact uv. Reconcile internal/adopter guidance
  and packaged instructions; preserve Python pins, package locks and uv_build.
  This is an adopter policy change, separate from a tool-pin refresh; reconcile
  it in the next minor release under the existing 0.x contract. No release is
  published by this change. Record the prior Dependabot failures and rejected
  retries. Fresh hosted scans now pass for both Python baselines and Actions
  on e918dbb using updater uv 0.13.7. Ten real PRs have inspected scope and green
  CI; none are merged. Compatibility/analyzer acceptance remains per update.

- Reconcile the roadmap with delivered 0.8.0 three-host support and current
  component selections. Order remaining adoption/upgrade/platform work, define
  completion evidence, and record observed Dependabot uv failures separately
  from unverified update-PR behavior. Preserve deferred upstream ownership and
  existing release exceptions; no runtime or policy requirements change.

- Fix repeated native-host configuration on Windows: compare discovery surfaces
  using slash-separated identifiers. Cover Windows path semantics for all three
  hosts and normalize the scope-repair test's relative paths.

## 0.8.0 — October 31, 2026

See the [release receipt](docs/evidence/2026-10-31-0.8.0-release.md) for current
inputs, deeper checks, native scope evidence and explicit retained limitations.
The standing cognitive-engine exception continues; no strict acceptance is claimed.

- Release-specific freshness review adopts uv/uv_build 0.13.6, ty 0.0.95 in
  both independent environments, setup-uv v10.3.3 at its full SHA, and gz-skills
  v0.8.3 in both catalogs. Remove the old interpreter-metadata override because
  uv 0.13.6 embeds both selected patches. Python families, exact patches, Ruff,
  four hooks and deferred Backplane are unchanged. These are reviewed pin
  refreshes, separate from the adoption policy and native-helper changes below.

- Release template 0.8.0 as a coherent minor: three-host project configuration,
  brownfield activation repair and mandatory adopter discipline. Add
  `configure --host codex|claude|opencode` and project-only `localize` preview/apply.
  Preserve global installations, user settings, adoption records and adopted
  component pins during scope repair. Preserve OpenCode JSONC comments; repair
  Claude local overrides and suppress inherited duplicate sources locally.
  Keep Backplane disabled. This is an additive helper/adapter capability and
  policy bundle; reviewed pin refreshes are listed separately above.
  Add `run-opencode` for 2.2.0's demonstrated duplicate-ID precedence failure:
  reconcile preferences in memory and run a private native server with repo-owned
  configuration. Plain startup fails the inherited-source fixture; the scoped
  route loads the project pin without editing user settings or OpenCode itself.

- Explain 0.1.0 as the first substantive release's versioned public-contract
  commitment. Separate plugin installation, version updates and enablement;
  prohibit Codex CLI 0.166.0 `plugin add` as a project update/reinstall shortcut
  because it unconditionally enables the plugin in user-wide configuration.
  Require preserved activation scope and separate actual-revision verification.

- Permit 0.0.0 only as an unpublished bare-scaffold placeholder; require 0.1.0
  as soon as original work is added and prohibit releasing that work as 0.0.0.
  Check metadata/runtime/release agreement during adoption. Preserve
  published history. Require freshness reviews to end with a concrete upgrade
  recommendation and offer, and execute already-authorized updates. These are
  adopter policy clarifications, not tool/plugin pin refreshes.
- Replace the incomplete Claude registration guidance with checked CLI commands
  using explicit `--scope project` for marketplace and plugin installation.
  Native macOS project installation and inside/outside discovery pass; other hosts remain unverified.

- Require repository/project-scoped plugin installation, marketplace registration
  and activation for adopters and starter development. Remove unscoped Codex
  install commands from the default path; use project configuration and native
  resolution. Report unsupported scope instead of falling back to global/user
  installation; distinguish shared download storage from activation scope.

- Enable native SP/gz-skills development discovery for this trusted checkout
  through project native configuration and the immutable 0.8.0 preparation catalog.
  Expose the canonical `update-gz-template` source through a repository skill
  symlink for adopter work. Keep user defaults, deferred Backplane and template
  self-adoption separate. Native macOS CLI discovery passes; desktop picker and
  Windows symlink checkout behavior remain unverified. See the
  [receipt](docs/evidence/2026-10-31-native-development-skills.md).

- Require direct `gh` commands for GitHub operations and direct `git` commands
  for repository operations in the adopter instructions, starter AGENTS.md and
  Python policy.
  Prohibit Python wrappers for routine CLI calls; reserve Python for substantive
  processing in the prescribed locked, uv-managed environment. Regenerate the
  packaged adopter instructions; runtime, tool and plugin pins are unchanged.

## 0.7.1 — October 26, 2026

The maintainer explicitly directed release without waiting for the gzkit-owned
engine, whose arrival has no promised date. Consumer preparation ships now;
actual engine integration/qualification remains open and unscheduled in issue #1.
The cognitive exception continues at ceiling 15, without a strict-acceptance claim.
See the [release receipt](docs/evidence/2026-10-26-0.7.1-release.md).

- Refresh Ruff 0.17.2 to 0.17.3 in both independent uv baselines after official
  release review; keep the selected rule families and four routine hooks intact.

- Prepare the consumer boundary for the cognitive engine the maintainer says is
  coming from gzkit: 42 independently specified fixtures, fail-closed source
  inventory/ceiling checks and installed-engine provenance. This is not a private
  scorer or a completed cognitive fix. Engine selection, qualification, corpus
  measurements and removal of the release exception await a separately reviewed
  upstream candidate, without holding this patch release.

## 0.7.0 — October 26, 2026

Published at the maintainer's explicit direction with cognitive qualification
deferred to planned 0.7.1. The cognitive ceiling remains 15; neither complexipy
nor the proposed shared engine is certified. This exception permits this release,
not a strict-acceptance claim or automatic adopter waiver. See the
[candidate freshness and acceptance receipt](docs/evidence/2026-10-26-0.7.0-release.md).

- Refresh root ty to 0.0.92. Pin the already-required Interrogate, Vulture,
  Bandit, Coverage.py, deptry, pip-audit and Import Linter in both hygiene groups.
  Keep all deeper analysis outside the four routine hooks and routine CI.
  Add the real CLI-to-execution-wrapper import boundary and clarify production
  docstrings; retain and review analyzer findings instead of suppressing them.
- Refresh the standard interpreter to Python 3.14.10, verified against the
  October 25 security release. Both baselines use the pinned official Astral
  download metadata while retaining required uv 0.13.5 and separate Python families.

- Permit scheduled dependency scans and reviewed update PRs for independent
  standard Python and X-Plane/XPPython3 baselines. Adopters choose starter and/or
  upstream updates and their own timing. This is a maintenance-policy correction,
  not a release-wide pin refresh or automatic adoption of updates.
- Configure weekly Dependabot jobs for standard Python, the independently locked
  X-Plane/XPPython3 tool baseline and GitHub Actions. Add Python 3.12.16 standalone
  tool probes and CI coverage without changing the four routine hooks. Hosted bot
  operation, root build-only update PRs and embedded-host compatibility remain
  unverified; Python/uv execution pins and plugin catalogs need separate review.
  See [scope and evidence](docs/engineering/dependabot.md).
- Fix clean Linux provisioning of X-Plane's Python 3.12.16 by pinning Astral's
  newer interpreter download metadata in that project's uv configuration;
  retain uv 0.13.5 and exact runtime requirements. Exclude local project identities
  from bot package lookups. Initial hosted scans completed successfully; actual
  update-PR generation and simulator compatibility remain unverified.
- Establish this template as the shared policy alignment source for gz-skills
  and Backplane, with source consistency checks and prospective major-release
  PRDs for independently versioned components. Delegate lite/heavy definitions,
  requirements tracking, labeling, backlog/release monitoring and handoffs to
  Backplane; retain independent versions, consumer policies and readiness gaps.
- Define this repository's Git sync ritual in AGENTS.md, independent of installed
  skills: scoped review, checks, hooked commit, normal push, exact-commit CI and
  explicit separation of sync completion from release acceptance.
- Confirm the user-directed Python N-1 policy for ordinary GZ projects: stay
  one stable minor behind (currently 3.14), with the latest verified patch.
  Latest-tooling requirements and the host-controlled runtime exception remain
  distinct. Assess gzkit's scorer as a candidate for a tiny shared package.

The [latest-toolchain receipt](docs/evidence/2026-10-24-latest-toolchain.md) records
actual updates and checks. Strict cognitive acceptance remains blocked.

- Require latest stable baseline tooling across tool families for this starter
  and both adopter lanes. Older family ranges/pins are not freshness exemptions;
  stale or unknown required evidence blocks acceptance. Keep the explicit Python
  runtime-family policy and evidenced compatibility exceptions visible.
- Refresh execution to Python 3.14.9, uv/uv_build 0.13.5, Ruff 0.17.2, ty 0.0.91,
  complexipy 8.1.0 and Lizard 1.24.3, with setup-uv v10.3.2. Resolve transitive
  locks through uv; pre-commit/Cosmic Ray and the routine hook set are retained.
  Update SP to released v7.0.1 at its exact tag commit in both catalogs; retain
  current gz-skills and explicitly deferred Backplane.
- Enforce source-independent builds in the existing CI artifact check with
  `uv build --no-sources`, matching local acceptance guidance.
- Add a cognitive qualification canary: complexipy 8.1.0 scores nine keyword
  conditional expressions zero. The compatibility probe must fail rather than
  certify that analyzer. Independent cognitive qualification/replacement remains
  open; this candidate is not eligible for an unqualified strict release.

- Record a read-only [tooling freshness review](docs/evidence/2026-10-24-tooling-freshness.md):
  the released Python/uv/build/ty/complexipy/Lizard selections have newer
  same-family releases. Report newer Ruff/CI-action families and SP independently;
  no upgrades or compatibility claims are made by this review.

- Clarify uv initialization by existing metadata: use init for new ordinary
  projects without pyproject, preserve/reconcile existing or template-generated
  metadata, and explicitly migrate brownfield code/dependencies. Replace weak
  greenfield “prefer” wording with the canonical packaged initialization path.

- Make this repository's tooling-maintenance routine explicit in AGENTS.md:
  read-only freshness review before starter release preparation, inventory of
  execution/CI/plugin pins, dated evidence and explicit retain/update decisions.
  Keep upgrades scoped and verified; no pins, environments, hooks or schedules
  change as part of this instruction update.

## 0.6.0 — October 24, 2026

- Add the single template-owned `update-gz-template` skill as the canonical
  entry for adopter update review and migration. This scoped ownership exception
  replaces zero authored skills; generic dependency maintenance stays in gz-skills.
- Configure previews/seeds the project `.agents/skills/update-gz-template/SKILL.md`,
  compares its content, preserves local edits, rejects symlink/duplicate destinations
  and rolls back prior writes on skill creation failure. Package the source skill
  with checked wheel resources and verify installed behavior outside the checkout.
- Add canonical update/first-bootstrap guidance for pre-skill adopters. Existing
  adopters must reconcile the new managed skill alongside fragment/lock/host files;
  adding a skill alone does not upgrade provenance or establish conformance.

This is an adoption-capability minor, not a compatible-fix patch. No runtime/tool/
plugin pin or file schema changes. Published v0.5.0 remains immutable.

Verification: 39 adoption tests, the four routine checks, skill validation,
bundle/both catalogs, source-independent build and isolated installed seeding,
complexity checks, and a twelve-command disposable 0.5-to-0.6 upgrade proof.
See the [release receipt](docs/evidence/2026-10-24-0.6.0-release.md). Fresh-session
host discovery and broader conformance automation remain separately unverified.
The GitHub release records exact-commit CI and supplies a portable skill ZIP
for existing adopters alongside the source/wheel assets.

## 0.5.0 — October 24, 2026

- Clarify Python-only scope for both adoption lanes; other languages, likely
  including Go, remain future work. Make adopter MAJOR.MINOR.PATCH rules explicit,
  including public contract/deprecations, 0.x classification and independent
  product versions. Pass the clarification through packaged adopter instructions.
  Record the maintainer's personal consistency purpose and future guidance by
  language, environment and CLI/TUI/web/desktop application type.

- Implement maximum applicable Astral acceptance guidance following a Projects-
  focused uv documentation review. Bind requirement/evidence records, effective
  uv/Ruff/ty configuration, exact selected environments, executable provenance,
  source-independent builds and clean installed behavior to adoption guidance.
  Reconcile workspace root/member semantics, namespace/coordinator applicability
  and the approved Ruff selection. Pass the contract through adopter instructions
  and regenerate the wheel resource. This minor release delivers the expanded
  adoption obligations; existing adopters require reviewed reconciliation.
- Execute invented flat-application, typed-library and workspace migrations on
  Windows with pinned Python 3.14.8/uv 0.13.1. Retain 64 command records, typing
  positive/negative controls, separate member installations and eight matching
  artifact inventories from four source-independent builds. Record the starter's
  effective configuration and bounded acceptance, preserving wider unknowns.
  Helper behavior, dependency pins, the four hooks and CI contract are unchanged.

- Clarify the user-directed release-planning policy for this starter and
  adopting projects, passing it through baseline policy and adopter instructions:
  every major release, including 1.0.0, always requires a newly written PRD;
  minor releases bundle
  related changes, with SP-BP intended to assist once ready and explicitly
  adopted; patches remain compatible fixes and clarifications. Preserve the
  existing 0.x compatibility rules and published release identities.
- Preserve the original Astral assessment, follow-up evaluation and uv review as
  historical evidence, with current implementation and continuation links. Add
  no generic conformance checker, maintenance skill, lifecycle or routine gate.

- Require explicit lite/heavy selection before completed adoption, with the same
  applicable Python foundation in both lanes. Preserve heavy's intended Backplane
  composition and report its current deferred readiness separately.
- Require applicable deeper analysis at adoption and release acceptance, plus
  on demand. Keep the four routine hooks and routine CI unchanged. Missing,
  failing or stale required evidence blocks strict acceptance; exceptions remain
  conditional, never 100% conformance.
- Add a single greenfield/brownfield runbook covering first adoption, old-starter
  upgrades, disposable target candidates, three-way managed-file reconciliation,
  preserved local edits/provenance, rollback and explicit completion records.
- Resolve temporary test-fixture roots before comparing with the helper's
  canonicalized paths. This fixes six macOS subtest failures without changing
  helper behavior, file schemas, runtime/tool pins or plugin pins.

Adopter impact: this is a policy/adoption minor. Reconcile instructions and
provenance together using [the 0.5 runbook](docs/adoption-0.5.md); do not merely
change the version string or expect configure to overwrite old records. Existing
products keep their own versions and public behavior. New adopters must select a
lane and establish the Python baseline; generated host files alone are insufficient.
Both lanes follow SemVer and require a new PRD for every major including 1.0.0.

Verification and limits: the [release receipt](docs/evidence/2026-10-24-0.5.0-release.md)
records locked sync, four routine
hooks/35 adoption tests on macOS without a TMPDIR workaround, twelve analyzer
contract tests, bundle/both catalogs, normal and source-independent builds,
isolated installed CLI checks, complexity checks, bounded macOS Cosmic Ray
compatibility and disposable first-adoption/upgrade scenarios.
The GitHub release identifies the exact commit and remote CI result. Required
broader analyzer compatibility/freshness, real-adopter migration and fresh-session
host acceptance remain separately scoped; no unqualified baseline conformance
is certified. Automatic lane/evidence/PRD validation and three-way upgrade merging
remain design work. Backplane is still disabled; there is no dependency refresh,
package-registry upload or downstream-project mutation in this release.

## 0.4.1 — October 18, 2026

- Verify disposable v0.4.0 Codex CLI discovery on Windows/0.163.0. Preserve
  the initial UNKNOWN/trust-rejection receipt; after explicit user approval of
  only that project's native trust entry, fresh model sessions load the intended
  SP/gz-skills pair, all 35 discovered skill files match pinned Git blobs and an
  outside-project control preserves defaults. Native installed/cache state can
  include disabled Backplane; it remains disabled and absent from discovery.
  Desktop UI, other harnesses and Backplane readiness remain separate proofs.
  Correct the stale acceptance instruction expecting a
  starter-authored `skills-first-start` skill; verify only upstream identities
  and their exact owning sources.
- Verify the next selected on-demand tool: pin Cosmic Ray 8.7.0 from its 8.x
  family in `hygiene`, with uv-generated transitive resolutions. No baseline
  selection or routine gate changes; this completes a bounded compatibility
  proof for an already-selected tool.
- Add an explicit disposable-source/unittest probe for Windows/Python 3.14.8:
  two killed and two intentionally surviving mutants, source restoration and
  passing post-run tests. Failed-baseline, timeout and launch-error controls
  expose the baseline CLI's zero exit for an incompetent launch. Inspect stored
  worker/test outcomes rather than trusting exit zero or the report's kill count.
  No score gate, application mutations or new hooks/CI steps are introduced.
- Preserve the published v0.4.0 tag and historical receipts. An authorized
  adopter pilot is the next adoption milestone; other analyzer/platform proofs and
  analysis-utility ownership remain open. See [compatibility evidence](docs/evidence/2026-10-18-cosmic-ray.md).

Adopter impact: compatible verification and guidance corrections for existing
baseline commitments; no new required tool selection, routine gate, managed-file
schema or helper behavior. Cosmic Ray is now pinned in the on-demand hygiene
group after its Windows/Python 3.14.8 proof. Its baseline CLI can return zero on
a launch error, so inspect structured outcomes. No adopter migration or plugin
update is performed by this release.

Verification: 35 routine adoption tests, twelve explicit analyzer tests, the four
approved hooks, bundle/both catalogs, locked sync/lock check, source/wheel build
and isolated installed CLI checks. The implementation commit passed Ubuntu CI;
release metadata is verified before tagging. Codex CLI discovery evidence uses
published v0.4.0 and unchanged component pins; it does not establish fresh-session
acceptance of every later starter revision. Desktop UI, other harnesses,
Backplane readiness and remaining deeper-tool proofs stay open.

## 0.4.0 — October 18, 2026

- Complete the next code backlog item: refactor adoption validation, configuration
  rendering, write planning and rollback into bounded functions. Preserve public
  behavior and error messages; add public-helper checks for failed replacement,
  later-write rollback, concurrent-file preservation and disabled alternate
  plugin sources. Simplify the analyzer's scope validation without changing its
  fail-closed contract. All source/tests/utilities pass the existing on-demand
  cyclomatic/cognitive checks. See [before/after evidence](docs/evidence/2026-10-18-complexity-remediation.md).
  No pins, thresholds, hooks or CI gates change for this refactor.
  Latest verification is 35 routine adoption tests and
  twelve explicitly run analyzer tests, plus the routine and artifact checks.

- Policy change: require maximal documented Astral alignment for Python project
  layout, packaging, configuration, environments and verification. Full adopters
  must refactor nonconforming structure/configuration; preservation during helper
  configuration does not waive the baseline. Compatibility exceptions require
  evidence, an owner and revisit condition. Preserve behavior, data and existing
  authorities during migration. Pass the requirement through adopter instructions.
- Migrate the starter implementation to `src/skills_first_starter`, uv_build and
  an installed console command. Retain `starter.py` as a compatibility launcher.
  Include checked generated bundle/catalog/instruction resources in wheels and
  exercise installed behavior outside the checkout with explicit SHA provenance.
- Establish project-locked Ruff/ty/pre-commit and the four approved routine hooks,
  shared with CI. Add reviewed UP/B/SIM/RUF lint families; fix their findings and
  type-check all Python source/tests/utilities. Deeper analyzers remain on demand.
- Document Cargo-style workspace membership, shared locks and environments,
  explicit editable dependency edges and member command selection. Keep this
  single-package starter a standard uv project. Align CI with Astral's reviewed
  immutable checkout/setup-uv action examples and explicit tool/runtime pins.
- Fix the compatibility probe's Windows legacy-locale source decoding, cover it
  with an explicit regression, add LF normalization and explicit subprocess
  decoding. Preserve historical receipts and visible existing complexity debt.
- Pin refresh within Ruff's selected 0.15 family: 0.15.18 to 0.15.22. Select uv
  and uv_build 0.13.1, pre-commit 4.7.0 and required ty 0.0.89. ty is beta with no
  stable release; record this compatibility exception and revisit on stable
  release or the next scoped maintenance. Python remains 3.14.8. Other analyzer
  and plugin pins, profile choices and Backplane deferral remain unchanged.

Adopter impact: this minor release changes the baseline adoption
contract and supersedes the unpublished 0.3.1/0.3.2 candidates. Reconcile generated
instructions and provenance explicitly; migrate packaging/imports, tool config,
hooks and CI with rollback evidence. Configuration-only helper use still
preserves project files and reports remaining adoption work. No package-registry
publication is included. See the
[alignment contract](docs/engineering/astral-alignment.md) and
[migration receipt](docs/evidence/2026-10-18-astral-alignment.md).

Verification on managed Python 3.14.8 / Windows: 31 adoption tests, eleven
explicit analyzer tests, four approved pre-commit hooks, Ruff/ty, bundle and both
catalogs, lock consistency, source/wheel builds and isolated installed CLI checks.
New packaging utilities meet existing complexity ceilings; the refreshed
Ruff/complexipy/Lizard probe passes without waiving CLI legacy debt. Static
portability checks pass; on-demand uv audit reports zero known vulnerabilities
in 17 third-party packages. Remote CI and native loading remain unobserved.

Release verification supersedes those earlier candidate limits: the final
implementation commit passed the Ubuntu routine/artifact CI gate. The release
metadata commit is verified with the same locked local gate before tagging.
Native skill loading, macOS execution, Cosmic Ray compatibility and other
deeper-tool proofs remain unverified; SP-BP stays deferred and disabled.

## 0.3.0 — 2026-10-11

- Establish the zero-skill ownership contract: this template authors and
  distributes no agent skills. SP + SP-BP + gz-skills remains the intended stack,
  with SP and gz-skills active and SP-BP deferred/disabled pending readiness and
  explicit adoption. Project operational skills remain project-owned.
- Move adoption instructions into `docs/adoption-workflow.md`, Python policy and
  references into `docs/engineering/`, and on-demand analysis utilities and their
  CLI tests into `tools/engineering/`. Preserve the existing Python/tool policy
  and analyzer semantics. Remove all starter `SKILL.md` packages.
- Configure now writes host configuration, provenance and project instructions
  without installing a front-door skill or creating skill discovery directories.
  Instructions route directly to upstream/project workflows and require review
  of template releases, dependency updates and baseline-policy changes.
- Add the structure/ownership contract, supporting design precedents and an
  explicit migration guide. Correct stale copied guidance about gz-skills v0.6.0
  maintenance and setup capabilities without invoking setup or selecting a profile.
- Clarify that adopters stay current within Python 3.14.x, or host-compatible
  3.12.x for XPPython3-bound projects. Exact execution pins are refreshed verified
  selections rather than permanent adopter patch requirements. XPPython3's
  embedded runtime remains host-controlled and requires separate validation.
- Add `docs/baseline-policy.md` as the adopter version-range/selection authority,
  separate from checkout-specific execution pins. Release guidance distinguishes
  policy changes from pin refreshes; unsettled tool families remain explicit gaps.
- Require relevant code to observe the selected Python family's idioms, stdlib
  advances and deprecations through bounded evidence-backed review. Delegate
  reusable workflows to SP/gz-skills while keeping runtime policy starter-owned;
  the pinned Pythonic-pattern skills do not prove complete version-audit coverage.
- Inspect seven relevant gz-skills instruction bodies and verify their Git blob
  hashes against the pinned release; document Python pattern, portability,
  environment/maintenance and debt/change-review coverage and its limits.
- Reinforce upstream runtime/engineering-policy obedience while leaving runtime
  discovery in gz-skills. Record the separately authorized neighboring-source
  reinforcement as released v0.7.0 at `6ebf803e4a2775d3742c84984a03548275b7c926`,
  selected consistently by the bundle and both native catalogs. Tagged installs
  passed in disposable Codex/Claude configuration and the uvx snapshot installer.
- Correct the relocated analyzer test fixture to write Python source as UTF-8;
  Windows' legacy locale encoding otherwise invalidates its Unicode cases.

Adopter impact: reconcile older managed records and project instructions; retire
legacy starter skills only after reviewing and preserving project edits. Configure
blocks legacy starter skill names in all four inspected discovery surfaces before
any writes and preserves their contents. It never performs an automatic migration.
Keep prior pins/configuration for rollback and preserve application skills,
dependencies, overrides, profiles and native manager state.

Verification: 28 routine unittest tests, bundle/both-catalog validation and pinned
Ruff lint/format checks on Python 3.14.8, plus the relocated analyzer's ten public
CLI tests. Template metadata/lock changes select 0.3.0; SP/SP-BP and runtime/tool
pins are retained. The independent gz-skills update is recorded above.
The relocation requires no new Python 3.14 APIs; concurrency, annotation,
compression and template-string opportunities are deferred as unnecessary here.
Historical evidence retains its original paths/hashes and failures. Fresh-session
host loading, ty/pre-commit enforcement and the other documented gaps remain
unverified or pending. The GitHub release identifies the full verified template
commit and CI outcome; native loading evidence remains separate.

## 0.2.0 — 2026-10-11

- Adopt gz-skills v0.6.0 at exact commit
  `e722e808647481c4c9d2feab61f1843aa8e0b19a` in the bundle and both native catalogs.
  Its nineteen-skill catalog adds project setup and Pythonic pattern review/apply;
  maintenance now supports freshness-only review and starter/plugin inventory.
- Update guidance that previously described these released capabilities as
  proposals. Preserve approved starter Python 3.14 and retired-tool policy over
  upstream profile defaults. SP and deferred/disabled SP-BP pins are unchanged.

Adopter impact: existing managed locks and front-door skills require reviewed
reconciliation; configure refuses to overwrite older records. Keep prior pins
for rollback, preserve app files and explicit profiles, and use the native host
manager only when its update is authorized. This release does not invoke project
setup, select lite/heavy, install plugins or migrate other projects.

Compatibility review: gz-skills' Python CLI now requires >=3.13, compatible with
the starter's pinned 3.14.8. Native plugin consumption does not require that CLI.
The pin change needs no new Python APIs; concurrency, annotation introspection,
compression and template-string machinery are deferred as unnecessary here.
See [the update assessment](docs/evidence/2026-10-11-gz-skills-0.6.0.md).

Verification: 25 unittest tests, bundle/both-catalog validation and Ruff 0.15.18
check/format passed on Python 3.14.8. uv lock refresh changed only the starter
version; a subsequent lock check passed. Release notes identify the full release
commit and its GitHub CI result. Starter-specific fresh-session loading remains unverified;
upstream installation evidence does not prove this combined bundle loads.
ty/pre-commit and the other documented tooling gaps remain outstanding.

## 0.1.0 — 2026-10-11

Initial versioned template baseline; earlier untagged development commits did not
establish a published release.

- Immutable native catalogs for independent SP and gz-skills sources; SP-BP
  remains pinned, pre-release, deferred and disabled.
- Preview/apply/status adoption with conflict preservation, idempotence and a
  starter-owned front door; read-only structural backport assessment.
- Python 3.14 family policy with exact patch 3.14.8, baseline configuration
  guidance permitting project additions/extensions/overrides, and maintenance
  routing to gz-skills.
- Explicit UTF-8 reads and preservation of existing host TOML line endings.
- Starter version and exact revision in new adopter records, plus a read-only
  `version` command and version-bearing configure/status/validate output.

Adopter impact: reconcile older managed files from a reviewed starter checkout.
Unversioned starter records retain their existing SHA and require review; the
helper does not overwrite them or invent version provenance. App dependencies,
settings and explicit profiles remain project-owned.

Verification: 25 unittest tests, bundle validation (including both native
catalogs), Ruff 0.15.18 check and format check passed on Python 3.14.8.
The GitHub release notes identify the exact verified release commit.
gz-skills v0.5.0 remains its latest published release as checked October 11;
newer upstream main changes are not included in this baseline.
Native host discovery and
end-to-end installation remain unverified; ty/pre-commit enforcement and other
documented Python tooling gaps remain outstanding. This version does not certify
combined-stack compatibility or SP-BP readiness.
