# GZ Go Lite parity roadmap

Status: Proposed sequence for review, December 20, 2026.

Ship GZ Go Lite `0.1.0` against the approved GZ Lite `v0.14.1` contract at
`a1992c659d15ee5b5c7f97ec0cb5989a216c5c58`. The catch-up comparison is GZ Lite
`v0.30.0` at `fc7e640269ba9444f4c1b262b288af8024fb44e1`, the latest published
release checked on December 20, 2026. Follow the adopter outcomes as they develop
and implement them in Go's idiom. Each tier owns its decisions, code, and releases.
[First-release reference](https://github.com/tvproductions/gzlite/releases/tag/v0.14.1) ·
[Comparison release](https://github.com/tvproductions/gzlite/releases/tag/v0.30.0) ·
[Archived changelog](reference/gzlite/v0.30.0/CHANGELOG.md)

## Milestone sequence

The sequence gives priority to implementers who need to adopt, verify, and
maintain the tier in their own Go repositories. Later milestones have their own
scope and release decisions. Upstream version numbers identify evidence.

| Milestone | Published behavior to compare | Go outcome and evidence to advance |
| --- | --- | --- |
| **0.1.0 — First qualified adopter release** | `v0.14.1` CLI, historic migration inputs, and the exact companion pins. The approved native marketplace includes first-party `gzgl-update` delivery, an outcome also present in Python `v0.16.0`. | Ship the Go module baseline, reviewed fresh adoption, direct legacy migration, refresh, project settings, portability, and vendor/catalog/release checks. Keep Go Lite support in `.gzglite/`. Require installed CLI and adopter passes on all three hosted targets. Report native discovery coverage and open combinations. [Release design](superpowers/specs/2026-12-20-gzglite-0.1.0-release-design.md) · [Qualification](qualification.md) |
| **1 — Installed support and companion refresh** | `v0.15.0`–`v0.18.2` managed guidance, canonical installed verifier, native update delivery, and exact marketplace repair. `v0.24.0` introduces later portable skill bindings. | Stabilize the adopter's entry points, reconcile edited guidance safely, and qualify a new exact bundle after choosing published Go references in gz-skills. Add pinned native repair when an ordinary fresh host session shows a concrete gap. Prove one selected skill source at the root and nested working directory, with an outside control on each supported host. [Native delivery plan](reference/gzlite/v0.30.0/docs/superpowers/plans/2026-12-01-gzlite-0.16.0-plugin-delivery.md) · [Native evidence](reference/gzlite/v0.30.0/docs/evidence/2026-12-17-native-platform-discovery.md) |
| **2 — Historical updates and reviewed rollback** | `v0.20.0` optionally prepares the exact Codex marketplace during a reviewed apply. `v0.26.0` ships three-way updates and rollback on supported POSIX worktrees. `v0.28.1` tightens Git worktree resolution during update and rollback. | Publish Go-owned template history as Go ships. Move from baseline reconciliation to a reviewed base/local/target merge and explicit rollback of the latest completed update. Keep interrupted-apply recovery as its own behavior. Exercise local edits, conflicts, stale approvals, interrupted updates, Git worktrees, and effective skill discovery. A Windows rollout requires its own observed recovery and rollback results. [Canonical update guide](reference/gzlite/v0.30.0/docs/updating.md) |
| **3 — Verification and project continuity** | `v0.19.0` introduces opt-in structured Lite records, `v0.21.0` adds continuity, `v0.22.0`–`v0.24.0` refine handoff, focused checks and extra test suites, and `v0.25.0` governs release-derived views. `v0.28.1`–`v0.29.0` refine focused versus full checks, resume routing, and freshness. | Provide focused Go checks during editing and full module checks in integration. Give implementers scoped freshness and resume procedures with explicit project authority for synchronization. Pilot optional deterministic Go-owned records and views only where adopters need them. Prove local edits, continuity, published release provenance, and exact CI evidence in an adopter. [Verification cadence](reference/gzlite/v0.30.0/docs/engineering/verification-policy.md) · [Handoff and resume evidence](reference/gzlite/v0.30.0/docs/evidence/2026-12-19-handoff-resume-routing.md) |
| **4 — Go-specific conformance and host pilots** | `v0.27.0` adds Python layout and dependency conformance, `v0.29.0` verifies application settings through the real loader, and `v0.30.0` adds opt-in Antigravity workspace guidance. OpenCode's published project activation is earlier. | Assess Go module boundaries, direct dependency declarations, and native application-config verification against real Go use cases. Qualify OpenCode first when an adopter needs it. Evaluate other hosts from project-scope and duplicate-source evidence. Pilot Backplane only after the exact Go adopter combination and progression are explicitly selected and qualified. [Python naming and layout](reference/gzlite/v0.30.0/docs/engineering/naming-and-layout.md) · [Settings requirement](reference/gzlite/v0.30.0/docs/requirements/2026-12-20-mandatory-python-settings.md) · [Upstream host scope](reference/gzlite/v0.30.0/docs/superpowers/plans/2026-12-09-agy-harness.md) |

## Go-specific dispositions

- Go's module path, internal package layout, formatting, dependency resolution,
  builds, and testing come from Go conventions. Python's `uv`, Ruff, ty,
  `src/` layout, and `pydantic-settings` stay with GZ Lite. Mirror an observable
  engineering outcome when the Go case calls for it.
- Keep X-Plane and XPPython3 in the Python tier across all milestones.
  [Parity exclusions](feature-parity.md#parity-exclusions)
- Keep `gzglite` as the first-release executable. Consider `gzgl` as a later
  convenience alias alongside the `gzl` precedent in `v0.29.0`. A Go release
  with an alias should prove both names reach the same installed behavior.
- Keep application-specific settings and test authority with the adopter.
  A later settings-conformance feature should demonstrate that a shipped Go
  program actually loads and validates its configuration, with Go-specific
  policy reviewed independently of Python's schema and loader.
- Keep `baseline diff` and `verify` as Go's assessment entry points. Assess any
  demand for structural takeover separately, with a real Go case and explicit
  authorization.
- A host pilot earns a supported-host claim through the exact Go artifact,
  scoped installation, fresh discovery, and outside-project control. GZ Lite's
  Windows native discovery gaps and narrow Antigravity workspace experiment
  are useful limits on the comparison. [Published handoff](reference/gzlite/go-planning/docs/handoffs/2026-12-20-185248Z-post-0.30.0-publisher-handoff.md)

At each Go design or release review, compare the last reviewed upstream commit
with the latest relevant published release. Record which adopter behaviors Go
already provides, should mirror next, should adapt, or should defer, with an
owning Go record and the required evidence. Keep release numbering, approvals,
and qualification local. [Parity review](feature-parity.md)
