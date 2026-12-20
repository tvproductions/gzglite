---
id: ADR-0002
title: Select the Go engineering baseline
revision: 1
state: Current
decision_date: 2026-12-20
revision_date: 2026-12-20
approved_by: "GZ Go Lite maintainer in the design-review conversation"
approved_revision: 1
approval_ref: "../design.md#architectural-decision-approval"
---

# Select the Go engineering baseline (edition 1)

## Scope and context

GZ Go Lite owns its publisher toolchain and the baseline proposed to Go
adopters. Choosing native Go module, layout, and test conventions lets a fresh
adopter develop and verify its code through standard Go commands. The
[November 28 handoff](../reference/gzlite/go-planning/docs/handoffs/2026-11-28-gzglite-design-continuation.md)
observed Go `1.27.4`. On December 20 the stable download list showed `1.27.5`
and the repository's macOS ARM64 development session reported `go1.27.5`.
That is a toolchain observation. The actual Go-tier project and consumer checks
await implementation. [Go release history](https://go.dev/doc/devel/release#go1.27.0)

## Alternatives

1. Qualify the Go 1.27 family and pin one supported patch for publisher builds
   and CI. One matrix serves the initial Go tier and fresh adopters. Projects
   on older families need a separate decision to qualify against this baseline.
2. Qualify both upstream-supported families, 1.26 and 1.27. This can cover more
   existing adopters and adds a second qualification path on each release OS.
3. Set an exact Go patch requirement for every invocation. This reduces local
   variation and requires synchronized updates for teams already on a newer
   patch in the same family.

## Decision and rationale

Select option 1. Start with Go **1.27** and floor **1.27.5** for the publisher
module and the fresh-adopter baseline. Use `go 1.27.5` in those modules and
pin `1.27.5` exactly in initial CI and release builds. Set `GOTOOLCHAIN=local`
for qualification and Go invocations initiated by `gzglite verify`, and check
the effective version. Accept later 1.27 patches for local project verification.
Recheck the latest 1.27 patch before release, review any pin and floor update,
and rerun the matrix on the selected patch. Support for another Go family needs
its own acceptance evidence and decision. [Go toolchain selection](https://go.dev/doc/toolchain)

Use one root module in the publisher, named `github.com/tvproductions/gzglite`,
with the executable entry point at `cmd/gzglite`. The fresh adopter selects its
own module path. Support a single root module for first-release baseline
verification. Report workspace and multi-module layouts for project-owned
verification. Use `GOWORK=off` for the publisher and supported single-module
invocations to prevent workspace inheritance. Preserve existing adopter
module paths, dependency policy, and toolchain directives during migration.

Start with the standard library. Evaluate additional modules and tools for
a concrete need and record their source, version, transitive cost, and
maintenance implications. Keep publisher dependencies and any Go-based
development tools in module metadata at reviewed versions. Track `go.sum`
where dependency checksums exist. Keep publisher release builds independent of
local replacements, workspace overlays, and cgo. Git is the repository tooling
dependency. The publisher's local scripting language remains an open decision
for a demonstrated need. [Go module conventions](https://go.dev/doc/modules/gomod-ref)

Use the following checks from the selected module root in publisher CI and
for full verification of the fresh-adopter baseline.

- Run `gofmt -l` on tracked project Go source and require an empty result.
- Require `go mod tidy -diff` and `go mod verify` to pass.
- Run `go vet -mod=readonly ./...` and `go test -mod=readonly -count=1 ./...`.
- Run `go build -mod=readonly -o <scratch-dir> ./...` with an existing temporary
  output directory outside the checkout.

Record each check and fail verification on a failed or blocked required check.
Use normal Go caches and module resolution for dependency-bearing projects.
The fresh-adopter fixture must exercise the installed CLI and these commands with
actual Go source and an observable test. Capture changes to tracked project
files during qualification, including `go.mod` and `go.sum`.
[Go module maintenance commands](https://go.dev/ref/mod#module-commands)

## Consequences

Migration and freshening remain possible on existing configurations apart from
Go-baseline qualification. A project whose toolchain, workspace or dependency
setup falls outside the selected checks gets an explicit qualification gap and
keeps its own acceptance procedures. The prebuilt CLI follows
[ADR-0003 edition 1](ADR-0003-001-select-distribution-and-platform-support.md).
Only source builds and Go verification require a Go toolchain.

## Confirmation

Record the effective Go version and passing checks on each supported OS. On a
disposable consumer, confirm a passing application test and observable failures
for a missing or unsupported toolchain, formatting drift, and a failed test.
Confirm module and workspace settings stay intact after migration.

## Approval evidence

The maintainer approved edition 1 in the December 20, 2026 design review.
[Approval transcript](../design.md#architectural-decision-approval) ·
[Reviewed proposal](../superpowers/specs/2026-12-20-gzglite-0.1.0-decisions/ADR-0002-001-select-go-engineering-baseline.md)

The SHA-256 of the reviewed proposal is
`444e4503d3980f46764b6f673aca36eddbf261096a66fc074b23ae864faef1d0`.
The current record adds approval metadata, adjusts relative links, and
preserves the approved content and edition identity.

## Amendment history

- Edition 1, 2026-12-20. Reviewed and approved in the design-review conversation.
