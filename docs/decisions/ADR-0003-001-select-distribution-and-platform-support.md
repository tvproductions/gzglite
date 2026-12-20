---
id: ADR-0003
title: Select distribution and platform support
revision: 1
state: Current
decision_date: 2026-12-20
revision_date: 2026-12-20
approved_by: "GZ Go Lite maintainer in the design-review conversation"
approved_revision: 1
approval_ref: "../design.md#architectural-decision-approval"
---

# Select distribution and platform support (edition 1)

## Scope and context

The [Go handoff](../reference/gzlite/go-planning/docs/handoffs/2026-11-28-gzglite-design-continuation.md#resume-here)
proposes Windows PowerShell CI and leaves macOS, Linux, and native host coverage
open. The frozen GZ Lite `v0.14.1` comparison documents project-scoped Codex,
Claude Code, and an OpenCode route. Later Python-tier observations can inform
test design. The 0.26.0 evidence covers particular macOS ARM64 cases, with
some host checks still outstanding. GZ Go Lite qualification requires its own
artifact and exact pinned stack. [Frozen adoption guide](../reference/gzlite/v0.14.1/docs/adoption.md) ·
[Later Python-tier observations](../reference/gzlite/v0.30.0/docs/evidence/2026-12-17-native-platform-discovery.md)

## Alternatives

1. Ship Windows x64 first. This serves the original Windows migration case and
   keeps the release matrix small. macOS and Linux adopters wait for qualified
   builds.
2. Require one native architecture on each of Windows, macOS, and Linux with
   a bounded native host matrix. This covers the two historical migration
   contexts and a common CI platform, with six native discovery runs.
3. Also qualify macOS Intel, Linux ARM64, and all three reference hosts. This
   broadens access and increases the number of artifact and discovery paths
   to support on the first release.

## Decision and rationale

Select option 2. Require each row before releasing `0.1.0`.

| CLI target | Native CI reference | Shell | Required native skill hosts |
| --- | --- | --- | --- |
| `windows/amd64` | `windows-2025` | PowerShell (`pwsh`) | Codex CLI, Claude Code CLI |
| `darwin/arm64` | `macos-15` | Bash | Codex CLI, Claude Code CLI |
| `linux/amd64` | `ubuntu-24.04` | Bash | Codex CLI, Claude Code CLI |

Runner labels identify the required CLI CI environments. For native host
discovery, a separate real machine or hosted session on the same OS and
architecture is acceptable. Record the exact OS, shell and host versions used.
The runner labels were verified during design review. Access to isolated
native sessions and compatibility with the pinned bundle remain open evidence.
OpenCode activation and its scoped launcher are explicit Go parity deferrals
owned by the Go tier. Desktop clients, WSL and additional architecture or OS
combinations are outside the first release's qualified matrix.
[GitHub runners](https://docs.github.com/en/actions/reference/runners/github-hosted-runners#supported-runners-and-hardware-resources) ·
[Codex marketplace configuration](https://developers.openai.com/plugins/build/plugins#enable-or-disable-a-plugin-for-a-repo) ·
[Claude Code plugin scopes](https://code.claude.com/docs/en/plugins/install#choose-an-install-scope)

Publish versioned archives for each row from the exact annotated release tag,
using the reviewed Go patch with `CGO_ENABLED=0`. Provide a ZIP with
`gzglite.exe` for Windows and `tar.gz` with `gzglite` for macOS and Linux.
Document checksum verification, extraction and placing the executable on
`PATH`. The prebuilt CLI requires Git on `PATH` for repository operations.
Source users may run `go install github.com/tvproductions/gzglite/cmd/gzglite@v0.1.0`
on the supported toolchain. Verify this route separately in a clean module
environment. Go source installation builds its own executable.
[Versioned `go install`](https://go.dev/doc/go-get-install-deprecation)

Publish the `gzglite-0-1-0` native marketplace and `gzgl-update` with the exact
[recorded component pins](../sources.md#first-release-component-pins).
Superpowers and gz-skills are enabled in the proposed adopter release, with
Backplane activation deferred. Keep unsupported host state intact during
assessment. If a migration or update would require regenerating unsupported
host configuration, report the gap and require the adopter to review a
supported target before applying.

## Consequences

Require three separate observations in the [release evidence](../qualification.md).

1. **Installed CLI.** Extract and run the exact candidate archive on each
   target. Confirm version, artifact identity and embedded history. Verify the
   published assets match the qualified candidate. Cross-compilation alone
   supplies build coverage.
2. **Native discovery.** On each of the six host and OS combinations, use an
   isolated project to observe exact component revisions and fresh-session
   discovery of `gzgl-update`, Superpowers, and gz-skills. Include an
   outside-project control and verify user-scoped configuration is preserved.
3. **Adopter qualification.** On each target run fresh adoption, both invented
   legacy lock examples, reviewed updates, and relevant failure cases through
   the installed CLI. Exercise paths containing spaces and non-ASCII names,
   Windows checkout CRLF, and safe filesystem refusal. Run the Go baseline
   checks on a disposable consumer and retain the observed project results.

## Confirmation

All CLI and adopter rows and all advertised native combinations require
observed passing evidence. Record any blocked host or OS and bring a proposed
support change back to review before publishing a narrower matrix. Earlier
Python-tier checks and the installed bootstrap skills provide reference evidence.

## Approval evidence

The maintainer approved edition 1 in the December 20, 2026 design review.
[Approval transcript](../design.md#architectural-decision-approval) ·
[Reviewed proposal](../superpowers/specs/2026-12-20-gzglite-0.1.0-decisions/ADR-0003-001-select-distribution-and-platform-support.md)

The SHA-256 of the reviewed proposal is
`1e2343648fbd98161a939f124131763df167d573b6c7f7bbfce3299dbacbf8a9`.
The current record adds approval metadata, adjusts relative links, and
preserves the approved content and edition identity.

## Amendment history

- Edition 1, 2026-12-20. Reviewed and approved in the design-review conversation.
