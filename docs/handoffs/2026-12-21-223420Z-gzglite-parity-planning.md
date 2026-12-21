# GZ Go Lite parity planning handoff

## Resume here

Review the proposed `1.0.0` scope against published GZ Lite behavior. Start
with the [independent parity review prompt](gzlite-parity-review-prompt.md)
and the [draft PRD](../prd-1.0.0.md). The review should identify what holds up,
which applicable capabilities still need work or evidence, and whether the
first proposed increment is the right one. Read the live branch, check
its exact Verify run, and confirm both tiers’ published tags before using
the observations below.

The [first proposed increment](../../BACKLOG.md#proposed-first-increment--repeatable-adopter-verification)
is a pinned adopter verifier workflow with matching local and CI results.
The proposed scope would be a `v0.2.0` minor release if selected. The PRD
remains under review and the maintainer has yet to select the release scope.
Continue the independent review before treating either as approved.

## Decisions and owning records

- The maintainer chose to retain **GZ Lite** and **GZ Go Lite**. Tight
  functional parity with the published Python tier is the current priority.
  Use Go-specific implementation where necessary and preserve the observable
  adopter outcome. Independent improvements remain deferred.
- The maintainer confirmed the release relationship as GovZero canon. The
  next-major [PRD](../prd-1.0.0.md) governs the [roadmap](../roadmap.md) and
  scoped [backlog](../../BACKLOG.md). The selected release scope owns the
  version and acceptance, and the [changelog](../../CHANGELOG.md) records
  publication. Use the [release procedure](../releasing.md#release-workflow-and-skill)
  and `gzs-release` for explicit release work.
- The draft PRD links each of its 13 capability rows to scoped backlog work.
  Those links show planning coverage. Shipped parity requires exact Go
  evidence for each applicable capability and the end-to-end steering case.

## Observed state and evidence

- At 22:34 UTC on December 21, 2026, local and remote `main` matched
  `3d96fa780601d59233843dddb115cb562440ea45` before this save point. The
  planning and governance changes and independent review prompt were local.
  The commit that adds this file is the requested Git save point.
  [Verify on the starting commit](https://github.com/tvproductions/gzglite/actions/runs/50818118418)
- Go Lite `v0.1.0` at `4b5f0fe5bbdd0342e852db61c776fe78b065dedd` was the
  latest published Go release. GZ Lite `v0.31.0` at
  `5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6` was the published comparison.
  [Go release and qualification](2026-12-21-gzglite-0.1.0-post-release.md#published-identity-and-verification) ·
  [GZ Lite release](https://github.com/tvproductions/gzlite/releases/tag/v0.31.0)
- A local replay with the checksum-verified published macOS ARM64 archive
  and Go 1.27.5 passed the installed CLI and adopter scenarios. It covered
  both legacy locks and the verifier failure case. The new adopter CI
  workflow and fresh native discovery still need their own evidence.
  [Baseline replay in the backlog](../../BACKLOG.md#proposed-first-increment--repeatable-adopter-verification)
- The save-point preflight passed on macOS ARM64 with Go 1.27.5. It checked
  tracked Go formatting, `go mod tidy -diff`, `go mod verify`, vet, the full
  Go test suite, build, local documentation links and diff whitespace.

The maintainer authorized this handoff and ordinary Git sync in this
repository. Release candidate distribution and publication follow their
separate authorizations. The independent reviewer’s requested deliverable
is a report.
