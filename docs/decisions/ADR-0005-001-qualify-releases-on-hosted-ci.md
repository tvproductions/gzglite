---
id: ADR-0005
title: Qualify releases on hosted CI
revision: 1
state: Current
decision_date: 2026-12-21
revision_date: 2026-12-21
approved_by: "GZ Go Lite maintainer in the release qualification conversation"
approved_revision: 1
approval_ref: "../design.md#adr-0005-edition-1-approval"
---

# Qualify releases on hosted CI (edition 1)

## Scope and context

The release matrix in [ADR-0003 edition 1](ADR-0003-001-select-distribution-and-platform-support.md)
requires passing installed CLI, adopter, and native discovery evidence. The
first Go candidate passed the hosted Go checks, isolated tagged module
installation, and installed CLI and adopter scenarios on all three supported
targets. Fresh Codex CLI and Claude Code CLI sessions observed native discovery
on macOS for that candidate. Four native discovery combinations remain open
across Linux and Windows. The required hosted runners are available from the
maintainer's current workstation. The four open host observations currently
block the release. [Go candidate run](https://github.com/tvproductions/gzglite/actions/runs/50803754285)

GZ Lite `v0.31.0` at `5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6` used
passing exact-commit publisher CI and release-integrity verification. Its
published roadmap kept Windows native discovery open, and its versioning
procedure calls for reporting remaining host gaps in the release notes.
The historical Go behavioral reference, GZ Lite `v0.14.1`, already used
publisher and release-integrity CI. [GZ Lite v0.31.0 CI](https://github.com/tvproductions/gzlite/actions/runs/50680106442) ·
[Versioning procedure](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/versioning.md#preparing-and-publishing-a-release) ·
[Native platform follow-up](https://github.com/tvproductions/gzlite/blob/v0.31.0/ROADMAP.md#close-remaining-nativeplatform-proof-gaps) ·
[Historical CI](https://github.com/tvproductions/gzlite/blob/v0.14.1/.github/workflows/check.yml)

gz-mcp-lsp `v0.5.0` at `3bfda53fcde4456207d1a0e701240ef018f4631b` used
hosted Linux, macOS and Windows validation and a separate checked release
candidate. Go already uses the same three runner images and also exercises
each platform's native executable archive. [gz-mcp-lsp workflow](https://github.com/tvproductions/gz-mcp-lsp/blob/v0.5.0/.github/workflows/check.yml) ·
[Exact-commit CI](https://github.com/tvproductions/gz-mcp-lsp/actions/runs/50550361151)

## Alternatives

1. Continue to require all native discovery observations for each candidate.
   This supplies host evidence for every candidate and ties release timing to
   access to both host CLIs on every platform.
2. Make native discovery a required hosted check. This can replace private
   machines when automated host installation, startup inventories, controls,
   and evidence retention are proven across the matrix. Those hosted checks
   are currently unimplemented.
3. Use hosted candidate qualification and exact artifact integrity for
   publication eligibility. Keep native discovery evidence and its gaps
   visible in release reporting and applicable adopter or native support work.

## Decision and rationale

Select option 3, starting with `v0.1.0`. This replaces the publication
condition in ADR-0003 edition 1 for the six native skill host observations.
ADR-0003 continues to govern supported CLI targets, distribution, companion
pins, and the content of native discovery observations.

Require a successful GitHub candidate workflow for the exact candidate commit.
Require the isolated tagged module check, the installed CLI and adopter
observations for Linux amd64, macOS ARM64 and Windows amd64, and a clean
candidate release check. Keep the identity, environment, evidence checksum,
and passing result requirements on each of the six required observations.
Bind the observations, executable archives and published files to the exact
annotated tag object, commit and reviewed artifact bytes.

Keep actual native discoveries and their logs private. Record test scope,
identities, and results when environments are available. A missing native
observation has no effect on the routine release check. Public release
reporting names the host coverage that was observed and the combinations
that remain open. A native compatibility claim requires evidence from the
host, OS and source under that claim. Release scope and known defects remain
subject to maintainer review.

## Consequences and confirmation

Align `gzglite release check`, the release procedure, and qualification guidance
with the six required observations. Prove that candidate verification succeeds
with those six valid rows and fails for missing, mismatched, or invalid required
evidence. Exercise the revised check through a fresh hosted candidate with its
own commit and annotated tag object. Preserve the earlier candidate and its
native observations with their original identities.

Record the passing run, release checker result and platform coverage. Keep
candidate distribution and publication under separate maintainer authorizations.
Verify the exact published files and the public tagged Go install after
publication.

## Approval evidence

The maintainer approved edition 1 on December 21, 2026.
[Approval transcript](../design.md#adr-0005-edition-1-approval) ·
[Reviewed proposal](../superpowers/specs/2026-12-21-adr-0005-001-qualify-releases-on-hosted-ci.md)

The reviewed proposal has SHA-256
`4498a89f658a103b4da5bfc5cc04ac40b0f37495f7635ca629fd89017a990e89`.
The current record adds approval metadata, adapts the local reference for
this location, and preserves the reviewed decision and edition.

## Amendment history

- Edition 1, December 21, 2026. Approved in the release qualification conversation.
