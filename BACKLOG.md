# GZ Go Lite backlog

These scoped work plans derive from the [draft 1.0.0 PRD](docs/prd-1.0.0.md#requirements)
and are grouped by the [1.0.0 roadmap](docs/roadmap.md). Priority reflects
the proposed order for shaping work. The maintainer selects release scope
and assigns work. The status of each item records its selection.
Link selected work to the release scope and carry verified results and
publication disposition back to its work ID.
[Work-to-release procedure](docs/releasing.md#from-product-intent-to-published-change)

Each proposed minor should deliver a bounded adopter outcome. Use the
published Python behavior relevant to that outcome to set acceptance.
Work items can advance through more than one release scope when their
outcomes are independently verifiable. Carry remaining parity work forward
under its owning item and link it to the roadmap. Use compatible patches
to correct shipped commitments.

The parity comparison is published GZ Lite [v0.31.0](https://github.com/tvproductions/gzlite/releases/tag/v0.31.0)
at `5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6`, following the previous review
at [v0.30.0](https://github.com/tvproductions/gzlite/releases/tag/v0.30.0)
(`fc7e640269ba9444f4c1b262b288af8024fb44e1`). The latest Go release is
[v0.2.1](CHANGELOG.md#021---2026-12-23). See the [parity criteria](docs/feature-parity.md)
and [implementation crosswalk](docs/parity-reference.md).

Go Lite `v0.1.0` supplies the shipped starting point for the work below.
The release qualified the installed CLI and adopter checks on all three
hosted targets. Its reviewed adoption, legacy migration, baseline verifier,
shared settings and pinned skill operations are available for reuse. Use
the original release evidence for those claims. Native discovery on an
earlier candidate remains evidence for that candidate.
[Released baseline](CHANGELOG.md#010---2026-12-21) ·
[Exact release evidence](docs/handoffs/2026-12-21-gzglite-0.1.0-post-release.md#published-identity-and-verification)

<a id="proposed-first-increment--repeatable-adopter-verification"></a>

<a id="selected-first-increment--repeatable-adopter-verification"></a>

## Published first increment — repeatable adopter verification

The [v0.2.0 release scope](docs/superpowers/specs/2026-12-21-gzglite-0.2.0-release-scope.md) owns the selected
work, acceptance gates and release evidence. [GZGL-01](#gzgl-01--define-the-installed-verifier-workflow)
delivers the increment. [GZGL-02](#gzgl-02--close-published-native-discovery-gaps)
continues independently against the published archives.

## R1 — Verifiable adoption and skills

### GZGL-01 — Define the installed verifier workflow

**State:** Published in v0.2.0

The pinned adopter CI recipe, owned-test gate, and reviewed managed
instructions shipped in [v0.2.0](CHANGELOG.md#020---2026-12-22). The
[hosted qualification](https://github.com/tvproductions/gzglite/actions/runs/51066574929)
covered all three release targets and both legacy migration shapes. The fresh
and upgraded adopter CI fixtures matched their local replays.
[v0.2.0 scope and evidence](docs/superpowers/specs/2026-12-21-gzglite-0.2.0-release-scope.md) ·
[Implementation plan](docs/superpowers/plans/2026-12-22-gzglite-0.2.0-implementation.md) ·
[Published verifier workflow](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#configure-the-adopter-verifier)

### GZGL-02 — Close published native discovery gaps

**Priority:** Continue as host sessions become available · **State:** Windows discovery recorded on three archives. Partial macOS evidence. Linux open.

Exercise the published artifact in fresh Codex CLI and Claude Code CLI
sessions at the project root, in a nested path and outside the project.
Confirm one effective skill source before and after switching to vendoring.
Record host, platform and artifact identity and preserve user settings.
Open a repair work item for a reproduced defect. Record host combinations
that remain unobserved.

On macOS ARM64, Codex CLI passed the root, nested and outside checks on
v0.1.0 and v0.2.0. Claude Code passed the root and outside checks on both
archives. From a nested start it found the vendored setup skill, while the
root-configured plugins were absent. [GZGL-20](#gzgl-20--clarify-claude-code-native-launch-scope)
owns that finding. Windows AMD64 reproduced the same launch boundary on
v0.1.0, v0.2.0 and v0.2.1. Both hosts found one update skill at the root
and none outside. Claude marketplace registration blocked the vendor
switch on all three archives. The replay continued after restoring the
omitted field in the disposable projects. Repeat the switch after
[GZGL-21](#gzgl-21--preserve-claude-marketplace-settings-during-registration)
and exercise both hosts on Linux AMD64 with each archive verified separately.
[Windows evidence](docs/qualification.md#published-native-discovery-on-windows)

On macOS, the shipped v0.2.1 candidate has root and outside discovery
evidence for both hosts. Nested and vendor-switch checks remain open there.
[v0.1.0 and v0.2.0 archive evidence](docs/qualification.md#published-native-discovery-on-macos) ·
[v0.2.1 evidence](docs/superpowers/specs/2026-12-22-update-skill-onboarding-scope.md#candidate-evidence)

### GZGL-20 — Clarify Claude Code native launch scope

**State:** Worktree-root guidance published in v0.2.1

Claude Code 2.1.355 started without the repository root's project plugin
settings when launched from a nested directory with v0.1.0 and v0.2.0.
The v0.2.1 archive guide tells adopters to launch from the worktree root and
use project-scoped plugin registration and installation. Claude Code 2.1.357
found one native update skill at the root and none outside on macOS ARM64.
Continue broader nested and vendor-switch observations under
[GZGL-02](#gzgl-02--close-published-native-discovery-gaps).
[v0.2.1 evidence](docs/superpowers/specs/2026-12-22-update-skill-onboarding-scope.md#candidate-evidence) ·
[Update skill onboarding and repair](#gzgl-12--repair-activation-and-prove-the-fallback) ·
[Host settings behavior](https://code.claude.com/docs/en/settings#where-claude-code-keeps-the-local-file-in-a-git-repository) ·
[GZ Lite v0.31.0 Claude adoption](https://github.com/tvproductions/gzlite/blob/5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6/docs/adoption.md#claude-code) ·
[Go reproduction](docs/qualification.md#published-native-discovery-on-macos)

### GZGL-21 — Preserve Claude marketplace settings during registration

**State:** Local repair verified on Windows AMD64 · **Owner:** GZGL-12 activation repair

In a fresh project configured with the published v0.2.1 archive, follow
the shipped Claude Code registration instructions. With Claude Code 2.1.332,
`claude plugin marketplace add` at project scope removed the catalog's
`autoUpdate: false` from `.claude/settings.json` while preserving the Git
source and commit. Go Lite reported drift and blocked the reviewed vendor
switch. The same sequence affected v0.1.0 and v0.2.0.
[Windows reproduction](docs/qualification.md#published-native-discovery-on-windows) ·
[Activation repair](#gzgl-12--repair-activation-and-prove-the-fallback)

The [Windows repair replay](docs/qualification.md#windows-registration-repair)
covers fresh registration, reviewed repair of an existing catalog and the
vendor switch. The CLI restores only the omitted policy when the entire
Git source matches the recorded pin. A changed source, an explicit policy
change or a stale fingerprint blocks the edit. The archive guide and
repository guide describe the review. The next candidate needs a replay
with its own published catalog and checksummed binary.

### GZGL-03 — Qualify Go-aware companion workflows

**Priority:** Next · **State:** Proposed

Review published Go skill references and candidate component pins. GZ Lite
`v0.31.0` uses gz-skills `v0.16.4` and Superpowers `v7.1.0`, with Backplane
`v0.4.0` deferred. Verify selected skills guide implementation, review and
verification in fresh and existing Go fixtures. Exercise setup refusal on a
dangling `.gzkit` symlink. Collect installed CLI and adopter results on all
three hosted targets and separate native discovery observations.
[Comparison bundle](https://github.com/tvproductions/gzlite/blob/v0.31.0/bundle.json) ·
[Go companion evidence](docs/qualification.md#companion-evidence-available-now)

### GZGL-08 — Assess additional host compatibility

**Priority:** Later · **State:** Proposed

Deliver scoped OpenCode activation and reproduce the published Antigravity
and Muse Code workspace outcomes in Go. Qualify each host separately. Prove
effective skill source at the root and in a nested path, and use an outside
control. Include the untrusted workspace control where applicable. Record
exact host and artifact identities and keep user settings intact.
[Published host evidence](docs/reference/gzlite/v0.30.0/docs/evidence/2026-12-17-native-platform-discovery.md) ·
[Published Muse evidence](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/evidence/2026-12-20-muse-workspace.md)

Qualify checkout-local Codex activation, guarded native preparation and
discovery after switching from the tracked configuration source.
[GZ Lite Codex activation](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/decisions/ADR-0016-001-separate-codex-activation-from-git.md)

### GZGL-11 — Establish Go adoption completion

**Priority:** Next · **State:** Proposed

Build on shipped project settings and reviewed configure and migrate. In
new, first-time brownfield, and legacy fixtures, prove pending versus explicit
Lite and Heavy selection. Show managed configuration, Go conformance, native
discovery and release eligibility independently. Record Heavy component
readiness separately. Exercise both legacy locks against an exact release
and verify a drifted preview does not write.
[GZ Lite adoption completion](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/baseline-policy.md#required-adoption-lane-and-completion)

### GZGL-12 — Repair activation and prove the fallback

**Priority:** Next · **State:** First-time onboarding shipped in v0.2.1. Windows project refresh, inherited plugin overrides and CLI fallback exercised locally.

Windows evidence covers [Claude registration repair](#gzgl-21--preserve-claude-marketplace-settings-during-registration),
[missing activation and refresh from v0.2.0 to v0.2.1](docs/qualification.md#windows-catalog-refresh)
and a [reviewed CLI update with empty plugin caches](docs/qualification.md#cli-fallback-without-plugins).
The [Windows inherited plugin replay](docs/qualification.md#windows-inherited-update-plugin)
reproduced two update sources at the root despite an `adopted` status. A
reviewed fixture override left one pinned source at each root and preserved
the inherited source outside. A nested Claude launch still selected the
user copy. Authenticated use and candidate replay remain open.

**Next:** Prove authenticated use of `gzgl-update` at the project root on
Codex and Claude Code when isolated signed-in profiles are available.
The [task 3 review](docs/qualification.md#installed-replay-and-invocation-status)
confirmed one pinned source per repaired root. Both saved profiles were
signed out on each host. Replay with the selected candidate's archive and
catalog once the maintainer selects a release scope.

GZ Lite v0.31.0 also repairs companion plugins. Keep that parity work open
until Go can verify ownership and preserve native and vendored activation.
The maintainer owns the managed copy decision.

Advance [R1 project-scoped delivery and acceptance](docs/prd-1.0.0.md#r1--adopt-and-independently-verify-the-go-baseline).
A new adopter can follow the shipped instructions to load and use the update
skill. An existing adopter can repair missing, stale or inherited activation
and refresh to the reviewed source without changing user defaults. When
native discovery is unavailable, the adopter can finish a reviewed update
through the documented CLI route. Reuse the shipped settings, vendoring,
catalog and portability surfaces.

GZ Lite v0.31.0 delivers its own update skill through the tier plugin on
Codex and Claude and through its scoped launcher on OpenCode. Go Lite v0.2.0
has the same publisher-plugin route on Codex and Claude. Its managed
`.gzglite/README.md` explains the CLI workflow, and its vendor switch
accepts skills from the pinned gz-skills component. A published v0.2.0
preview with `--skill-source vendor --skill gzgl-update` rejected the tier
skill as unknown.

Shape the remaining Codex and Claude work in bounded increments from
published Go v0.2.1 and the GZ Lite v0.31.0 procedures. Carry forward
[Claude's root launch guidance](#gzgl-20--clarify-claude-code-native-launch-scope).
Review whether the CLI fallback satisfies the
adopter need or whether to approve a managed skill copy under `.gzglite/`.
For a local copy, specify pinned provenance, preservation of adopter edits,
and how each host discovers one source when switching modes.

Acceptance across GZGL-12

- Start with a fresh Go worktree and the shipped instructions. Preview and
  apply adoption, launch each selected host, and confirm one
  `gzglite:gzgl-update` from the exact selected publisher revision.
- Start with an existing project and a missing, stale or inherited source.
  Preview and apply the project-only repair, reject a stale fingerprint,
  and refresh to a reviewed pin. Verify the effective source in a fresh
  session and verify user settings and the outside control.
- With native discovery unavailable, follow the documented fallback through
  status, reviewed freshen and verification. Exercise the manual
  project-settings procedure when the helper is unavailable.
- Record root and nested observations by host, including Claude's launch
  boundary. Track broader platform evidence in
  [GZGL-02](#gzgl-02--close-published-native-discovery-gaps) and additional
  host activation in [GZGL-08](#gzgl-08--assess-additional-host-compatibility).

The [published v0.2.1 scope](docs/superpowers/specs/2026-12-22-update-skill-onboarding-scope.md#published-outcome)
records the first-time native route and its verification.
Project-only repair, native refresh and the fallback decision stay open
under this item for later increments.
[GZ Lite update skill delivery](https://github.com/tvproductions/gzlite/blob/5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6/docs/adoption-workflow.md#skills-and-executable-tools) ·
[GZ Lite activation repair](https://github.com/tvproductions/gzlite/blob/5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6/docs/adoption.md#repository-owned-installation-and-brownfield-repair) ·
[Go adopter onboarding](README.md#adopt-gz-go-lite-and-load-its-update-skill)

## R2 — Project steering and continuity

### GZGL-04 — Carry scoped Go work through verification and handoff

**Priority:** Next · **State:** Proposed

Exercise the workflow in greenfield, first-time brownfield and existing Go
projects. Link a roadmap outcome to bounded work and release scope, capture
focused and full Go check results and resume from the active or named handoff.
Prove both a fresh local-only save and a handoff with authorized Git sync. Preserve
project-owned records and release history, prove freshness and authorized
sync, and cover the opt-in ability to trace work through publication.
[Published roadmap guidance](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#prepare-or-repair-the-project-roadmap) ·
[Verification policy](docs/reference/gzlite/v0.30.0/docs/engineering/verification-policy.md)

### GZGL-10 — Guide adopters through roadmap and release reconciliation

**Priority:** Next · **State:** Proposed

Deliver Go adopter guidance that connects the project roadmap, work tracker,
release scope, verification records, handoff and published changelog. Exercise
it in new, first-time brownfield and upgrading Go projects. Start with the
project’s next-major PRD and derive its roadmap and scoped work from it. A new project
replaces inherited milestones with its own outcomes. Existing projects reuse
their record owners, move mixed work and draft notes to their governing
records, and preserve published history and starter provenance. Verify a
selected milestone traces to bounded scope and acceptance, and a shipped
claim traces to the actual tagged release. Include an unpublished control
and a partially shipped milestone with remaining work. Verify initial
adopter version guidance and the distinction between baseline policy
changes and pin refreshes in release notes.
[GZ Lite adoption procedure](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#prepare-or-repair-the-project-roadmap) ·
[Published view boundaries](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/decisions/ADR-0017-001-limit-lite-views-to-their-release-boundaries.md)

### GZGL-13 — Deliver opt-in Lite records

**Priority:** Next · **State:** Proposed

Follow the GZ Lite project-owned workflow for requirements, backlog, roadmap,
active work, releases and changelog. Exercise a new set of records, a reviewed
transfer, repeated rendering and verification, and refusal after a conflicting
edit. Prove stable identities, preserved narrative and published provenance,
published-only changelog entries and retention of unfinished roadmap outcomes.
Exercise live `records resume` and `records handoff` with `WORK.md` selectors,
stale revision refusal and Git drift reporting.
[GZ Lite records](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#adopt-the-lite-management-records)

### GZGL-14 — Enforce governing decisions and major release scope

**Priority:** Next · **State:** Proposed

Carry a Go behavior change from scope through Superpowers design, implementation
and review with an applicable gz-skills discipline. Exercise exact-edition ADR
approval and verify source provenance for `--adr-policy link|local`. In a
disposable release, prove an approved scope accepts the matching
PRD and rejects an absent or wrong edition of a required ADR, an unresolved
requirement, and a missing or mismatched version-specific major PRD. Run the
end-to-end PRD acceptance scenario from the installed Go artifact.
[GZ Lite ADR policy](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/architectural-decisions.md) ·
[GZ Lite release safeguards](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/release-guards.md)

## R3 — Reviewed updates, rollback and maintenance

### GZGL-05 — Apply reviewed updates using Go release history

**Priority:** Next · **State:** Proposed

Publish Go-owned base snapshots against exact release identities and exercise
base/local/target updates through the installed CLI. Verify edited guidance,
conflicts, stale approvals, linked worktrees, interrupted apply and effective
skill discovery. Preserve legacy migration provenance.
[Published update procedure](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/updating.md#canonical-sequence)

### GZGL-06 — Roll back a completed Go update

**Priority:** Next · **State:** Proposed · **Depends on:** [GZGL-05](#gzgl-05--apply-reviewed-updates-using-go-release-history)

Preview and restore prior managed state after a completed update. Prove
preservation of later edits or conflict reporting, stale preview refusal and
recovery from an interrupted rollback with the installed artifact. Obtain
Windows results before claiming Windows rollback support.
[Go recovery boundary](docs/decisions/ADR-0004-002-recover-interrupted-project-changes.md)

### GZGL-15 — Complete authorized dependency and stack maintenance

**Priority:** Next · **State:** Proposed

Use the owning Go and companion tools to check current stable toolchain,
module, tool and plugin versions, including new families. Exercise a read-only
freshness check and a separately authorized update through migration and
verification. Record independent component decisions and an owned exception
for an incompatible update. Verify any claimed automatic dependency review.
[GZ Lite maintenance policy](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/baseline-policy.md#dependency-maintenance-means-completed-migration)

## R4 — Brownfield conformance

### GZGL-07 — Qualify brownfield baseline remediation

**Priority:** Later · **State:** Proposed

Use `baseline diff` and `verify` to identify gaps in an invented existing
Go project. Define and exercise a reviewed remediation path covering module
layout, dependencies and actual configuration loading where applicable.
Verify resulting conformance and preserved application behavior.
[Published backport guide](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/backport.md)

### GZGL-09 — Ignore an unreadable inactive split index during inspection

**Priority:** Unscheduled maintenance · **State:** Open finding

Reproduce the reported portability failure with a readable active index and
an unreadable inactive split-index file. Acceptance requires correct read-only
inspection of the active index and a useful failure when active index data
actually cannot be read.
[Handoff finding](docs/handoffs/2026-12-21-gzglite-0.1.0-pre-qualification.md)

### GZGL-16 — Verify bootstrap, focused changes and full integration

**Priority:** Next · **State:** Proposed

Extend the installed verifier locally and in CI with a changed-package check
and a full gate. Carry the single-module bootstrap and owned-test acceptance
cases forward from v0.2.0. Qualify additional suites, fixture
modules and retained upstream documents. Reject invalid scope declarations
and active-scope failures. Reuse the entry points established by
[GZGL-01](#gzgl-01--define-the-installed-verifier-workflow).
[GZ Lite verification policy](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/verification-policy.md#bootstrap-and-implementation-verification-for-adopters)

### GZGL-17 — Qualify Go applications, libraries and module layouts

**Priority:** Later · **State:** Proposed

Agree on the Go-specific baseline additions through the owning design.
Qualify a single-module application, a library and a project
with multiple related modules. Prove effective toolchain selection, module
and package boundaries, direct dependencies, clean builds and installation.
Exercise applicable deeper analysis during adoption and release, and the
behavior-preserving brownfield path in [GZGL-07](#gzgl-07--qualify-brownfield-baseline-remediation).
Define strict hexagonal architecture through the Go design and ADR workflow
and verify its import rules and named exceptions in CI.
[GZ Lite baseline acceptance](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/astral-acceptance.md)

### GZGL-18 — Verify the installed Go application’s settings boundary

**Priority:** Later · **State:** Proposed

Exercise an installed Go application using its project-owned settings loader.
Verify valid, missing and malformed inputs, source precedence, redaction and
preservation of existing configuration. Keep the loader and schema under the
adopting project’s authority. Reject spaced operator-supplied runtime settings
paths and exercise the supported spaced worktree path independently.
[GZ Lite runtime settings](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/project-configuration.md#required-typed-settings-boundary)

## Deferred improvements

### GZGL-19 — Make adoption acceptance inspectable in one place

**Priority:** Deferred while parity work is open · **State:** Proposed improvement for both tiers

Evaluate a read-only view that combines independent adoption observations
while preserving their owners and evidence. Prove distinct missing, failed,
stale and inapplicable results, pending mode, and exceptions with an owner
and revisit condition. Use [GZGL-11](#gzgl-11--establish-go-adoption-completion)
for the published-behavior parity work. Consider this common improvement
through each tier’s own scope and release decision.
[GZ Lite forward proposal](https://github.com/tvproductions/gzlite/blob/v0.31.0/ROADMAP.md#make-adoption-acceptance-independently-inspectable)
