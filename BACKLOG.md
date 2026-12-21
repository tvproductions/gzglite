# GZ Go Lite backlog

These scoped work plans derive from the [draft 1.0.0 PRD](docs/prd-1.0.0.md#requirements)
and are grouped by the [1.0.0 roadmap](docs/roadmap.md). Priority reflects
the proposed order for shaping work. The maintainer selects release scope
and assigns work. All items below are unassigned and unselected.
Link selected work to the release scope and carry verified results and
publication disposition back to its work ID.
[Work-to-release procedure](docs/releasing.md#from-product-intent-to-published-change)

The parity comparison is published GZ Lite [v0.31.0](https://github.com/tvproductions/gzlite/releases/tag/v0.31.0)
at `5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6`, following the previous review
at [v0.30.0](https://github.com/tvproductions/gzlite/releases/tag/v0.30.0)
(`fc7e640269ba9444f4c1b262b288af8024fb44e1`). The Go publication baseline is
[v0.1.0](CHANGELOG.md#010---2026-12-21). See the [parity criteria](docs/feature-parity.md)
and [implementation crosswalk](docs/parity-reference.md).

Go Lite `v0.1.0` supplies the shipped starting point for the work below.
The release qualified the installed CLI and adopter checks on all three
hosted targets. Its reviewed adoption, legacy migration, baseline verifier,
shared settings and pinned skill operations are available for reuse. Use
the original release evidence for those claims. Native discovery on an
earlier candidate remains evidence for that candidate.
[Released baseline](CHANGELOG.md#010---2026-12-21) ·
[Exact release evidence](docs/handoffs/2026-12-21-gzglite-0.1.0-post-release.md#published-identity-and-verification)

## Proposed first increment — repeatable adopter verification

Start from the published `v0.1.0` verifier and the single-module Go baseline.
Use [GZGL-01](#gzgl-01--define-the-installed-verifier-workflow) to deliver
adopter guidance and a CI recipe that invoke the same pinned installed
verifier. Collect [GZGL-02](#gzgl-02--close-published-native-discovery-gaps)
evidence against `v0.1.0` as host sessions become available. Carry any
reproduced repair into its own scoped work.

Accept the increment when a disposable new or existing adopter can follow
the guidance, get matching pass and fail results locally and in its own CI,
and reconcile managed instructions through a reviewed update while retaining
local edits. An authored Go test must actually run and fail the gate when
broken. Record the adopted release identity, exact CI revision and observed
results. Reuse the first-release qualification for both legacy lock shapes
and rerun affected cases against the candidate.

Baseline replay passed with the checksum-verified published macOS ARM64
archive at `4b5f0fe5bbdd0342e852db61c776fe78b065dedd` and Go 1.27.5.
`TestInstalledCLI` and `TestInstalledAdopterScenarios` passed locally,
including the verifier failure case and both legacy lock shapes. The
adopter's CI recipe and fresh native discovery still need their own results.

Focused verification and additional module shapes, companion pin changes,
Lite record tooling and rollback remain separately scoped increments. The
proposal is a minor increment because it adds an adopter-facing CI workflow.
If selected as proposed from `v0.1.0`, the release target is `v0.2.0`. At
candidate preparation, reconcile the publisher helper and candidate workflow
with the selected version and verify the exact annotated tag and assets.
Scope selection, candidate distribution and publication follow the owning
[release procedure](docs/releasing.md#release-workflow-and-skill).

## R1 — Verifiable adoption and skills

### GZGL-01 — Define the installed verifier workflow

**Priority:** First to shape · **State:** Proposed

Specify local and CI entry points using the installed `gzglite verify` and
how reviewed updates reconcile managed guidance. Test fresh, legacy and
existing disposable Go adopters. Acceptance covers successful and failing Go
checks, stable read-only previews, refusal after drift, and preservation of
local guidance and unrelated host settings.
[Published verifier workflow](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#configure-the-adopter-verifier)

### GZGL-02 — Close published native discovery gaps

**Priority:** First to shape · **State:** Open evidence gap

Exercise the published artifact in fresh Codex CLI and Claude Code CLI
sessions at the project root, in a nested path and outside the project.
Confirm one effective skill source before and after switching to vendoring.
Record host, platform and artifact identity and preserve user settings.
Open a repair work item for a reproduced defect. Record host combinations
that remain unobserved.
[Existing evidence](docs/handoffs/2026-12-21-gzglite-0.1.0-post-release.md#published-identity-and-verification)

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

**Priority:** Next · **State:** Proposed

Exercise project-scoped localization of inherited activation and exact
pinned-source repair through a reviewed preview and apply. Confirm rejection
of stale approval, one effective skill source and preserved user settings.
Run the documented update and shared project-settings procedures when the
update skill or tier helper is unavailable. Reuse the shipped settings,
vendoring, catalog and portability surfaces.
[GZ Lite activation repair](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption.md#repository-owned-installation-and-brownfield-repair)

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
and a partially shipped milestone with remaining work.
[GZ Lite adoption procedure](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#prepare-or-repair-the-project-roadmap) ·
[Published view boundaries](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/decisions/ADR-0017-001-limit-lite-views-to-their-release-boundaries.md)

### GZGL-13 — Deliver opt-in Lite records

**Priority:** Next · **State:** Proposed

Follow the GZ Lite project-owned workflow for requirements, backlog, roadmap,
active work, releases and changelog. Exercise a new set of records, a reviewed
transfer, repeated rendering and verification, and refusal after a conflicting
edit. Prove stable identities, preserved narrative and published provenance,
published-only changelog entries and retention of unfinished roadmap outcomes.
[GZ Lite records](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#adopt-the-lite-management-records)

### GZGL-14 — Enforce governing decisions and major release scope

**Priority:** Next · **State:** Proposed

Carry a Go behavior change from scope through Superpowers design, implementation
and review with an applicable gz-skills discipline. Exercise exact-edition ADR
approval. In a disposable release, prove an approved scope accepts the matching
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

Use the installed verifier locally and in CI. Exercise a configuration-only
bootstrap, authored code without an owned test, a passing owned test, a
changed-package check and a full gate. Qualify additional suites, fixture
modules and retained upstream documents. Reject invalid scope declarations
and active-scope failures. Reuse the entry points established by
[GZGL-01](#gzgl-01--define-the-installed-verifier-workflow).
[GZ Lite verification policy](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/verification-policy.md#bootstrap-and-implementation-verification-for-adopters)

### GZGL-17 — Qualify Go applications, libraries and module layouts

**Priority:** Later · **State:** Proposed

Agree on the Go-specific baseline additions through the owning design and
ADR workflow. Qualify a single-module application, a library and a project
with multiple related modules. Prove effective toolchain selection, module
and package boundaries, direct dependencies, clean builds and installation.
Exercise applicable deeper analysis during adoption and release, and the
behavior-preserving brownfield path in [GZGL-07](#gzgl-07--qualify-brownfield-baseline-remediation).
[GZ Lite baseline acceptance](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/astral-acceptance.md)

### GZGL-18 — Verify the installed Go application’s settings boundary

**Priority:** Later · **State:** Proposed

Exercise an installed Go application using its project-owned settings loader.
Verify valid, missing and malformed inputs, source precedence, redaction and
preservation of existing configuration. Keep the loader and schema under the
adopting project’s authority.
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
