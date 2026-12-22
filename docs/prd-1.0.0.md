# GZ Go Lite 1.0.0 PRD

Status: Draft for maintainer review. The planning horizon is the next major,
`1.0.0`. The published baseline is [Go Lite v0.1.0](../CHANGELOG.md#010---2026-12-21)
at `4b5f0fe5bbdd0342e852db61c776fe78b065dedd`.
The [selected v0.2.0 increment](superpowers/specs/2026-12-21-gzglite-0.2.0-release-scope.md) advances R1
and the single-module portion of R4.

## Product outcome

GZ Go Lite gives maintainers an opinionated, repeatable way to develop and
release Go software under GovZero. Its primary users are maintainers of new
Go projects, working projects adopting the baseline, and projects already
using the stack. They should be able to establish a consistent Go engineering
baseline, direct work from product intent to publication, and keep the stack
current without surrendering control of application design, settings, or
release decisions.

Go Lite supplies project policy, adoption, work selection and acceptance.
Superpowers supplies the development workflow for design, implementation,
testing and review. gz-skills supplies engineering disciplines such as
dependency maintenance and portability. Executable checks establish
repeatable facts, and the project maintainer owns the decisions and the
evidence. Project-owned skills and existing work systems remain usable.
[GZ Lite workflow composition](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/architecture.md#outer-loop-inner-loop-and-supplemental-disciplines)

Use the same product commitments and workflow as the Python tier. Adopt
GZ Lite's established behavior where it fits Go and record the reason for
any adaptation. Follow GovZero in both tiers: the maintainer authorizes
scope and release, adopters control changes to their projects, and claims
of completion identify the evidence. Tight parity is the current product
priority. Keep shared improvements as deferred proposals with their own scope
and acceptance.
[GovZero command doctrine](https://www.gzkit.org/governance/GovZero/command-doctrine/)

The target is functional parity with the applicable outcomes of published
[GZ Lite v0.31.0](https://github.com/tvproductions/gzlite/releases/tag/v0.31.0)
using Go conventions. Review later published upstream changes through the
[parity procedure](feature-parity.md#review-published-behavior) and reconcile
scope changes with the maintainer.

## Requirements

### R1 — Adopt and independently verify the Go baseline

- **Adoption and mode.** Support new projects, first adoption into an existing
  project, and migration or upgrade of prior adopters. Require explicit Lite
  or Heavy selection. Report pending selection, managed configuration, Go
  conformance, native discovery and release eligibility separately. Both
  modes meet the same applicable Go engineering baseline. Report component
  readiness separately from mode selection.
- **Project-scoped delivery.** Provide a verifiable installed CLI and a
  discoverable, project-scoped update entry point. Preserve adopter rules and
  user-scoped settings. Inspect and repair duplicate or inherited activation
  through a reviewed project change. Deliver managed `AGENTS-gzglite.MD`
  instructions linked from `AGENTS.md` and preserve adopter edits through
  reviewed updates.
- **Codex activation.** Track `.codex/config.source.toml` and keep
  `.codex/config.toml` local to the checkout. Guard native preparation and
  verify the local configuration before switching discovery.
  [GZ Lite checkout-local activation](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/decisions/ADR-0016-001-separate-codex-activation-from-git.md)
- **Acceptance.** Show the three adoption paths, a pending mode, refused stale
  input and a qualified adopter. Exercise fresh project-root, nested and
  outside sessions on each host where support is claimed, including the
  effective skill source after switching delivery mode.
  [GZ Lite adoption workflow](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md) ·
  [GZ Lite mode and evidence policy](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/strict-adoption-design.md#mandatory-lanes-and-honest-acceptance)

### R2 — Steer Go work from product intent to publication and handoff

- **Requirements and authority.** Use a next-major PRD to derive the roadmap
  and scoped backlog. Select a bounded release increment, record applicable
  architectural decisions and exact approved editions, and retain
  implementation and acceptance evidence with the owning records. Show the
  expected interface between Go Lite, Superpowers and gz-skills on an actual
  change. Support linked and local ADR policy delivery with source provenance.
- **Verification and continuity.** Run focused checks for the affected Go
  code and full gates for integration or broader risk. Record results once.
  A fresh session can recover scope, blockers, evidence and the next action.
  Distinguish read-only freshness checks from authorized synchronization.
- **Project-owned Lite records.** Provide an opt-in Go workflow to initialize
  or transfer linked requirements, backlog, roadmap, active work, release
  and changelog records. Review changes before applying them and verify
  their resulting views. Preserve existing identities, narrative, published
  history and provenance. Show only published changes in the public changelog
  view and retain unfinished outcomes and deferrals in the forward roadmap.
  Support live `records resume` and `records handoff` with `WORK.md` selectors
  and revision checks.
- **Release discipline and acceptance.** Apply the same release relationship
  to new, brownfield and upgrading adopters. Verify each shipped entry against
  its exact release and governing work. For a major, qualify a release control
  that rejects a missing or wrong version-specific PRD. Exercise the
  end-to-end steering scenario below and prove that an adopted project can
  retain its existing work system. Use `0.0.0` for an unpublished bare scaffold
  and `0.1.0` at first original work. Distinguish baseline policy changes
  from pin refreshes in release notes.
  [GZ Lite verification and continuity](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/verification-policy.md) ·
  [GZ Lite Lite-record ownership](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/decisions/ADR-0005-003-own-lite-management-records-in-the-starter.md) ·
  [GZ Lite release safeguards](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/release-guards.md)

### R3 — Maintain the adopted stack through reviewed changes

- **Stack and dependencies.** Track application, Go Lite, companion and
  toolchain identities independently. Give maintainers an inventory and
  freshness check, per-component adopt or defer decisions, and a workflow
  that carries authorized maintenance through migration and verification.
  Preserve adopter constraints and record incompatible dependencies with
  evidence, an owner and a revisit condition.
- **Updates and rollback.** Verify the exact published target, preview and
  apply a base/local/target update, preserve local edits, recover interrupted
  writes and roll back a completed update. Preserve legacy migration
  provenance and surface conflicts for adopter review.
- **Acceptance.** From a prior release, exercise a read-only assessment,
  an authorized update with an independently selected pin, an update that
  refuses stale or conflicting inputs, and a rollback. Verify managed state,
  application checks and the effective skill source after the change.
  [GZ Lite stack maintenance](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption.md#maintaining-the-adopted-stack) ·
  [GZ Lite reviewed updates](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/updating.md)

### R4 — Deliver and verify an opinionated Go engineering baseline

- **Go foundation.** Establish reviewable rules for effective toolchain and
  module selection, layout and package boundaries, dependency declarations,
  formatting and analysis, local and CI tests, and clean builds. Use the
  approved Go baseline as the starting point. Make the supported module
  and workspace shapes explicit and show how fixture projects and extra
  suites retain their intended scope.
- **Architecture.** Establish the Go equivalent of strict hexagonal
  architecture. Preserve the six parts, use Go interfaces for owned ports,
  keep domain packages free of infrastructure dependencies and use
  hand-written fakes. Enforce import boundaries in CI and maintain a named
  exceptions register.
  [GZ Lite architecture decision](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/decisions/ADR-0006-001-require-strict-hexagonal-architecture.md)
- **Existing project remediation.** Assess existing source, Git state,
  deployment settings and application configuration without writing or running
  project code during assessment. Offer a reviewed path to conformance. Where
  a delivered application has a configuration boundary, verify the actual
  loader with valid and invalid inputs and prove the installed program
  preserves intended configuration behavior. Reject spaces in operator-supplied
  runtime settings paths and retain support for spaced worktree paths.
- **Acceptance.** Verify a clean Go fixture and observable failures for
  baseline gaps, then bring a working Go project into conformance while
  preserving its behavior. Show that the maintained build can be installed
  and run with the selected configuration. Report exceptions with evidence,
  an owner and a revisit condition.
  [Approved Go baseline](decisions/ADR-0002-001-select-go-engineering-baseline.md) ·
  [GZ Lite baseline acceptance](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/astral-acceptance.md) ·
  [GZ Lite application settings requirements](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/requirements/2026-12-20-mandatory-python-settings.md)

## Boundaries and release acceptance

Go module and toolchain conventions define the engineering baseline.
Python tooling, X-Plane and XPPython3 remain in the Python tier. The parity
scope includes scoped Codex, Claude Code and OpenCode workflows, and the
opt-in workspace outcomes demonstrated for Muse Code and Antigravity. Each
claim needs Go qualification. Wider host coverage and Backplane activation
require their own reviewed scope. State which Go project shapes, deployment
environments and hosts the stable release supports, with proof for each claim.

Prove the requirements through installed artifacts in invented Go projects.
Record stable CLI and managed-state commitments and migration guidance.
Apply the [Go release qualification policy](decisions/ADR-0005-001-qualify-releases-on-hosted-ci.md)
and report native observations and gaps for the actual host combinations.
The published Go baseline remains the authority while new policy is reviewed.

### End-to-end development steering

In a disposable Go adopter, start with a requirement for an observable
change to the Go program. Derive the next-major roadmap milestone and scoped
backlog item, select a bounded release increment, and record required design
decisions and their approvals. Implement the change and retain focused and
full Go verification. Hand off to a fresh session that can resume from the
owning records. In the disposable release, trace the changelog entry back
through the exact release revision, scope, verified work and original PRD
requirement. Verify that draft work stays out of the changelog and that any
unfinished outcomes remain on the roadmap with links to the remaining work.

### Functional parity evidence

The comparison below sets the proposed `1.0.0` acceptance baseline using
the published GZ Lite `v0.31.0` workflows and changelog. Each applicable row
requires linked scoped work and observed Go evidence. Update the inventory
as the upstream review finds additional applicable outcomes. Apply Go
conventions to the implementation and preserve the observable outcome.

| Published GZ Lite capability | Proposed Go acceptance contract | Go backlog |
| --- | --- | --- |
| [Managed adoption and migration](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md) | **R1.** From new, brownfield and existing adoption states, inventory the project and preview managed writes against an exact release. Configure or migrate on approval, expose resulting state, preserve project rules and refuse a changed preview. Verify reviewed relocation of inherited activation and both recognized legacy lock forms. | [GZGL-11](../BACKLOG.md#gzgl-11--establish-go-adoption-completion) |
| [Managed adopter instructions](https://github.com/tvproductions/gzlite/blob/v0.31.0/src/gzlite/resources/templates/AGENTS-gzlite.MD) | **R1.** Deliver and link a managed instruction fragment, preserve project-owned guidance and refuse conflicting local edits. Demonstrate three-way reconciliation through reviewed updates. | [GZGL-01](../BACKLOG.md#gzgl-01--define-the-installed-verifier-workflow) · [GZGL-05](../BACKLOG.md#gzgl-05--apply-reviewed-updates-using-go-release-history) |
| [Mode and completion](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/baseline-policy.md#required-adoption-lane-and-completion) | **R1.** Show pending and explicitly selected Lite and Heavy modes without inferring completion from a plugin. Report configuration, conformance, discovery, and release eligibility independently. Both modes enforce the Go foundation. Record Heavy component readiness separately while Backplane remains deferred. | [GZGL-11](../BACKLOG.md#gzgl-11--establish-go-adoption-completion) |
| [Host-scoped skills](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption.md#repository-owned-installation-and-brownfield-repair) | **R1.** In fresh Codex, Claude Code and scoped OpenCode sessions, prove the selected project update and companion skill sources at root and nested paths and use an outside control. Exercise exact pinned-source repair and duplicate-source reconciliation while preserving user settings. Demonstrate opt-in workspace discovery for Muse Code and Antigravity at the scope of the published Python evidence. | [GZGL-02](../BACKLOG.md#gzgl-02--close-published-native-discovery-gaps) · [GZGL-08](../BACKLOG.md#gzgl-08--assess-additional-host-compatibility) · [GZGL-12](../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback) |
| [Shared tools and portable writing paths](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#skills-and-executable-tools) | **R1.** Verify project settings, read-only portability findings, catalog checks and pinned skill source integrity. Demonstrate the documented workflow when the update skill or tier helper is unavailable, preserving shared settings formats and project authority. | [GZGL-12](../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback) |
| [Workflow and ADR ownership](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#shared-requirements) | **R2.** Take a scoped Go change from outer-loop selection through Superpowers design, implementation and review, using gz-skills for the relevant Go discipline. Resolve an architectural choice through exact-edition approval and show that a wrong or missing edition remains an open blocker. Preserve existing decision ownership. | [GZGL-03](../BACKLOG.md#gzgl-03--qualify-go-aware-companion-workflows) · [GZGL-14](../BACKLOG.md#gzgl-14--enforce-governing-decisions-and-major-release-scope) |
| [PRD, roadmap and release policy](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/versioning.md#plan-releases-from-their-governing-work) | **R2.** Derive the next-major roadmap and backlog from a PRD. Select a bounded increment and classify the complete release scope. Show correct version and release identity, prove that a major without its matching PRD fails acceptance, and trace a published changelog entry to verified work. Reconcile inherited records across the three adoption paths. | [GZGL-10](../BACKLOG.md#gzgl-10--guide-adopters-through-roadmap-and-release-reconciliation) · [GZGL-14](../BACKLOG.md#gzgl-14--enforce-governing-decisions-and-major-release-scope) |
| [Opt-in Lite records](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#adopt-the-lite-management-records) | **R2.** Initialize and transfer the six project-owned record types with reviewed preview, validation and repeatable views. Retain adopter-authored narrative, record identities and the original published history. Refuse conflicting edits, keep drafts out of the changelog and leave incomplete milestones visible after partial delivery. | [GZGL-13](../BACKLOG.md#gzgl-13--deliver-opt-in-lite-records) |
| [Handoff, resume and freshness](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/verification-policy.md#handoff-and-resume) | **R2.** Prove a fresh session can load the active or named continuation, verify evidence and resume the next authorized action. Exercise a local-only handoff and one with authorized Git sync. Check session-start freshness without writing. | [GZGL-04](../BACKLOG.md#gzgl-04--carry-scoped-go-work-through-verification-and-handoff) · [GZGL-15](../BACKLOG.md#gzgl-15--complete-authorized-dependency-and-stack-maintenance) |
| [Focused and full verification](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/verification-policy.md#bootstrap-and-implementation-verification-for-adopters) | **R4.** Allow configuration-only bootstrap before authored Go source is tracked. Once tracked, require an actual passing owned test and fail on any failed test. Show changed-package checks during editing and full integration checks in CI, with explicit inventory and test scope for independent fixture modules and extra suites. Accept declared eligible fixture and archive exceptions while rejecting invalid declarations and failures in active scope. | [GZGL-01](../BACKLOG.md#gzgl-01--define-the-installed-verifier-workflow) · [GZGL-16](../BACKLOG.md#gzgl-16--verify-bootstrap-focused-changes-and-full-integration) |
| [Go equivalent of rigorous Python conformance](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/astral-acceptance.md) | **R4.** Qualify Go applications, libraries and projects with multiple related modules using the selected toolchain, module graph, package and dependency boundaries, and clean builds. Exercise idiom, maintainability and architecture review through the owning disciplines, plus applicable deeper analysis at adoption and release. Prove a reviewed brownfield remediation preserves behavior. | [GZGL-07](../BACKLOG.md#gzgl-07--qualify-brownfield-baseline-remediation) · [GZGL-17](../BACKLOG.md#gzgl-17--qualify-go-applications-libraries-and-module-layouts) |
| [Portable Git index inspection](handoffs/2026-12-21-gzglite-0.1.0-pre-qualification.md) | **R4.** Inspect readable active split-index data even when an inactive split-index file is unreadable. Report unreadable active data. | [GZGL-09](../BACKLOG.md#gzgl-09--ignore-an-unreadable-inactive-split-index-during-inspection) |
| [Typed runtime settings and deployment ownership](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/project-configuration.md#required-typed-settings-boundary) | **R4.** For Go applications that load configuration, exercise the actual installed consumer with valid, missing and malformed input. Verify source precedence, preservation of existing settings and redaction of sensitive values. Keep the project as owner of the loader and schema. | [GZGL-18](../BACKLOG.md#gzgl-18--verify-the-installed-go-applications-settings-boundary) |
| [Dependency and stack maintenance](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/baseline-policy.md#dependency-maintenance-means-completed-migration) | **R3.** Compare toolchain, modules, tools and components with their current stable releases, including new families. Complete in-scope authorized migrations and verification, preserve product constraints and supply owned evidence for retained versions. Inventory and qualify automated dependency review where the project claims it. | [GZGL-15](../BACKLOG.md#gzgl-15--complete-authorized-dependency-and-stack-maintenance) |
| [Reviewed updates, exact history and rollback](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/updating.md) | **R3.** Use the exact shipped Go base and target and the local state. Preview edited or retired paths, preserve local changes or report conflicts, refuse drift, handle linked worktrees and distinguish interrupted recovery from rollback of a completed update. Prove runtime and effective source after update and rollback. | [GZGL-05](../BACKLOG.md#gzgl-05--apply-reviewed-updates-using-go-release-history) · [GZGL-06](../BACKLOG.md#gzgl-06--roll-back-a-completed-go-update) |

These are requirements for parity. Claims of delivery require the Go
acceptance evidence for each row and the end-to-end scenario. Record why any
language-specific outcome is outside Go scope. Keep applicable capabilities
with missing evidence open until qualified.

The [roadmap](roadmap.md) and [backlog](../BACKLOG.md) derive from these
requirements. Scope each intervening increment independently and retain its
verification and publication evidence.
