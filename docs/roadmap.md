# GZ Go Lite 1.0.0 roadmap

This roadmap derives from the [draft 1.0.0 PRD](prd-1.0.0.md) and runs through
that major. Its milestones sequence Go development steering and functional
parity across smaller product increments. Each milestone links to the
[scoped work](../BACKLOG.md) that advances the same PRD requirements. See the
[changelog](../CHANGELOG.md) for published increments.

## Release progression

GZ Lite v0.31.0 is the comparison target for the applicable 1.0.0 outcomes.
Advance toward it through small Go Lite minors. For each increment, start
from the latest published Go release, select a coherent adopter outcome
from the backlog, and compare the corresponding published GZ Lite
workflow. Record the exact reference and qualify the selected behavior
through an installed Go artifact. Carry remaining outcomes forward on the
roadmap. The maintainer selects each release scope.
[Product requirements](prd-1.0.0.md#requirements) ·
[Scope and release procedure](releasing.md#from-product-intent-to-published-change)

<a id="milestone-sequence"></a>
<a id="product-increments"></a>

## Delivered

### Make Go adoption independently verifiable (R1)

[v0.2.0](../CHANGELOG.md#020---2026-12-22) ships the same installed verifier
for local and adopter CI runs and supplies managed instructions through
reviewed adoption and updates.
[Verification work and evidence](../BACKLOG.md#gzgl-01--define-the-installed-verifier-workflow)

### Make the project-scoped update skill usable from first adoption (R1)

[v0.2.1](../CHANGELOG.md#021---2026-12-23) ships first-time onboarding on
Codex and Claude, including Claude's worktree-root launch guidance.
[Published scope and evidence](superpowers/specs/2026-12-22-update-skill-onboarding-scope.md#published-outcome)

## Now

Run both hosts against each published archive on Linux AMD64 when available.
Windows AMD64 reproduced Claude Code's nested launch limitation. Repeat the
[locally verified registration repair](qualification.md#windows-registration-repair)
and vendor switch with the next candidate's own catalog.
[Discovery](../BACKLOG.md#gzgl-02--close-published-native-discovery-gaps) ·
[Claude Code launch scope](../BACKLOG.md#gzgl-20--clarify-claude-code-native-launch-scope)

## Next

Shape project-only activation repair, native refresh, and the reviewed
update fallback. [Update skill onboarding and repair](../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback)

Qualify newer companion skills and continue the other scoped adoption
and host work. [Companion workflows](../BACKLOG.md#gzgl-03--qualify-go-aware-companion-workflows) ·
[Adoption and host work](../BACKLOG.md#r1--verifiable-adoption-and-skills)

### Carry Go product work from scope to handoff (R2)

Maintainers can connect a product outcome to a bounded change and its Go
verification evidence. A successor can resume from that evidence in a fresh
or existing project. Maintainers can bring project-owned Lite records forward
and verify the governing PRD and applicable decisions for a release.
[Steering and continuity](../BACKLOG.md#gzgl-04--carry-scoped-go-work-through-verification-and-handoff) ·
[Records and release controls](../BACKLOG.md#r2--project-steering-and-continuity)

### Review and reverse Go tier updates (R3)

Maintainers can move a working Go project to a published release while
retaining local edits. Published Go snapshots and reviewed application
establish the history that a later rollback uses.
[Reviewed updates](../BACKLOG.md#gzgl-05--apply-reviewed-updates-using-go-release-history) ·
[Rollback](../BACKLOG.md#gzgl-06--roll-back-a-completed-go-update)

### Keep Go dependencies and tools current (R3)

Maintainers can inspect freshness and carry authorized updates through
migration and verification while preserving product constraints.
[Dependency and stack maintenance](../BACKLOG.md#gzgl-15--complete-authorized-dependency-and-stack-maintenance)

## Later

- Qualify the Go baseline for new and existing applications, libraries and
  multi-module projects (R4). Maintainers can exercise focused and full checks,
  bring an existing project into conformance, and verify installed behavior.
  [Go verification and conformance](../BACKLOG.md#r4--brownfield-conformance)
- Qualify scoped OpenCode activation and the published Antigravity and Muse
  Code workspace outcomes (R1).
  [Host compatibility](../BACKLOG.md#gzgl-08--assess-additional-host-compatibility)

## Not now

- Independent improvements are deferred while applicable parity work is open.
  [Deferred proposal](../BACKLOG.md#gzgl-19--make-adoption-acceptance-inspectable-in-one-place)
- Backplane activation awaits a selected Go adopter combination and qualified
  workflow progression.
- Native Muse Code and Antigravity activation await evidence of project-scoped
  installation. Workspace guidance can be evaluated independently.
- X-Plane and XPPython3 support belong to the Python tier.
  [Parity exclusions](feature-parity.md#parity-exclusions)
