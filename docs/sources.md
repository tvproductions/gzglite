# Planning sources

The [transferred reference archive](reference/README.md) contains the public source
files at the cited revisions. The [source catalog](reference/catalog.md) links
each local copy to the original, and the [manifest](reference/manifest.json)
records each file's provenance and checksum.

| Source | What it establishes |
| --- | --- |
| [GZ Lite issue #21](https://github.com/tvproductions/gzlite/issues/21) | Public feature scope and the rationale for a Go tier with direct migration. |
| [November 27 design](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md) and [decisions log](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-decisions-log.md) | Approved language split, historical release sequence, CLI parity reference, and direct Go migration. |
| [gz-skills v0.15.0 implementation plan](https://github.com/tvproductions/gz-skills/blob/1bf0af3e1f83735148579f1f1629436072ea8abe/docs/superpowers/plans/2026-11-27-gz-skills-0.15.0.md) | Portable skills, language-specific references, Go project-settings delegation with fallback, and preserving the two-field settings contract. |
| [Tool ownership ADR-0008, edition 3](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/decisions/ADR-0008-003-tools-move-to-tier-packages.md) | The approved boundary between portable skills and deterministic tier commands. Edition 3 retains the original architectural approval. |
| [GZ Lite v0.14.1 release](https://github.com/tvproductions/gzlite/releases/tag/v0.14.1), [bundle](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/bundle.json), and [release-history data](https://github.com/tvproductions/gzlite/blob/a1992c659d15ee5b5c7f97ec0cb5989a216c5c58/src/gzlite/resources/release_history.json) | The exact first-release parity baseline at `a1992c659d15ee5b5c7f97ec0cb5989a216c5c58`. |
| [November 28 Go design handoff](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/handoffs/2026-11-28-gzglite-design-continuation.md) | Confirmed pins and follow-on reference release, draft provenance, scope and platform questions, and approval boundaries. |

## First-release component pins

The November 28 handoff confirmed use of the exact released GZ Lite `v0.14.1` component selections for the first Go release. The table records that historical decision.

| Component | Release | Exact revision | Enabled in the source bundle |
| --- | --- | --- | --- |
| Superpowers | `v7.0.2` | `22f0b463e7a5e579904dd6211a520321035526f7` | Yes |
| Superpowers Backplane | `v0.3.0` | `39fbe3065c16ac119c4c10a3c2428fda39d57e61` | Deferred |
| gz-skills | `v0.15.0` | `fa8bc11d05d57eb98484cbdae81033ea825db956` | Yes |

The November 27 design grouped the Go references with the Go-tier work. The November 28 handoff clarified delivery order. Publish the first Go tier with the pinned fallback, publish dedicated language references in gz-skills afterward, and adopt the newer skill pin in an aligned Go-tier release. Component release and activation choices stay independent.

## Current companion pins

The [Go bundle](../internal/bundle/payload/bundle.json) owns the release tags,
commit IDs and activation defaults for both generated marketplaces. The
[GZ Lite v0.31.0 bundle](https://github.com/tvproductions/gzlite/blob/5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6/bundle.json)
also selects [Superpowers v7.1.0](https://github.com/obra/superpowers/releases/tag/v7.1.0)
and defers [Backplane v0.4.0](https://github.com/tvproductions/superpowers-backplane/releases/tag/v0.4.0).
Go Lite advances from the comparison bundle's gz-skills v0.16.4 to
[v0.17.0](https://github.com/tvproductions/gz-skills/releases/tag/v0.17.0)
for the ADR guidance and routing used by this project's agent instructions.
The Go CLI uses the same gz-skills revision for vendoring. Adopters review
the preview and fingerprint before applying changes. Track installed behavior
and native discovery under [GZGL-03](../BACKLOG.md#gzgl-03--qualify-go-aware-companion-workflows).

## Standalone draft checkpoint

The public handoffs name the early `2026-11-27-gzg-starter-design.md` and the newer `2026-11-28-gzglite-design.md`. The November 28 handoff records SHA-256 `901198d2638ed9e24aa74f71dae9f195035e5ef7f36ed372f2b82ea484b6abe7` for the newer draft. It says the drafts were kept outside the GZ Lite checkout. The tracked handoff and issue supply the reconstructable scope and unresolved decisions. The draft itself was unavailable when these documents were assembled. The [first-release design](design.md) therefore records the recovered requirements and open questions for review.

## Publisher TOML dependency

Go Lite uses the MIT-licensed `github.com/pelletier/go-toml/v2` v2.4.3 to
validate the complete Codex configuration before and after scoped edits. Go's
standard library has no TOML decoder. The module requires Go 1.21 and adds no
transitive modules or cgo requirement. Review upgrades against the project
configuration fixtures, including malformed TOML, existing comments, and
conflicting plugin sources. Scoped inline-table insertions use the pinned
module’s unstable syntax-tree API to locate the opening brace. Recheck its
byte-range behavior when upgrading. Go module checksums pin the dependency.
[Upstream release](https://github.com/pelletier/go-toml/releases/tag/v2.4.3) ·
[Go dependency policy](decisions/ADR-0002-001-select-go-engineering-baseline.md)

## Publisher module-file parser

The baseline assessment parses adopter module metadata with the Go project's
`golang.org/x/mod/modfile`. The v0.44.0 parser differs from the copy in
Go 1.27.5 only in comments. It supports the same module-file grammar during
read-only assessment without requiring an installed adopter toolchain. The
module requires Go 1.26.0. Its manifest lists `golang.org/x/tools v0.53.0`,
used in upstream zip tests. The CLI imports only pure-Go packages from x/mod
for this parser and adds no transitive compiled module. Go module checksums
pin the download. Review parser behavior against qualified toolchains when
upgrading. The upstream BSD-3-Clause license is at the module root in
`LICENSE`. [Source and license](https://go.googlesource.com/mod/+/refs/tags/v0.44.0/LICENSE)
