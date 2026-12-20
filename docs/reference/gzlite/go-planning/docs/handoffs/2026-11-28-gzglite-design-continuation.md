# GZ Lite handoff for the gzglite design

## Resume here

Continue the design of **gzglite 0.1.0**, the first Go tier release, under
[issue #21](https://github.com/tvproductions/gzlite/issues/21) and the
[approved tier release order](../superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#3-release-train-m).
Fetch and compare `main` and the peeled v0.14.1 tag, recheck the tracking issue,
and apply the [session-start freshness check](../engineering/verification-policy.md#session-start-freshness-is-a-check).
Read the local Go design checkpoint if available. Its newest draft is
`2026-11-28-gzglite-design.md`, SHA-256
`901198d2638ed9e24aa74f71dae9f195035e5ef7f36ed372f2b82ea484b6abe7`.
The draft and the November 27 Go design checkpoint are local to the design
workspace outside this checkout. Issue #21 and this handoff carry the scope
and open decisions for resuming without those files.

1. Resolve the pending first-release scope call with the maintainer. The
   proposal uses `baseline diff` and `verify` for brownfield assessment,
   with `backport` deferred to strict-hexagonal takeover work. The maintainer
   requested this save point before answering. Define the initial Go
   `portability` rules. Inspecting tracked line endings is the proposed
   starting point.
2. Confirm initial platform acceptance. The draft proposes Windows CI with
   PowerShell. Confirm whether release acceptance also needs macOS or Linux.
   Record actual CLI and native discovery coverage per host and platform.
3. Reconcile the remaining Go baseline, command contracts and acceptance in the
   design. Review the resulting exact design for approval before planning or
   implementing. Obtain separate authorization for repository creation and
   visibility, and separate exact-edition approval for any new architectural
   decision before dependent implementation.

## Confirmed release scope

- The maintainer answered **“yes”** on November 28 to shipping gzglite 0.1.0
  with the exact gzlite v0.14.1 component pins. The pinned gz-skills v0.15.0
  supplies the prose fallback in the initial release. Release Go references
  through gz-skills after gzglite 0.1.0, then adopt the pin in a later aligned
  tier release. The response confirmed this sequence. The Go design remains
  pending approval.
- Parity comes from [gzlite v0.14.1](https://github.com/tvproductions/gzlite/releases/tag/v0.14.1)
  at `a1992c659d15ee5b5c7f97ec0cb5989a216c5c58`. Use Go-specific policy and
  `.gzglite/`, the `gzglite-0-1-0` marketplace and `gzgl-update`. Cover direct
  migration, freshening, project settings, portability, vendoring, catalog
  validation and release integrity alongside greenfield Go adoption. Use the
  [approved tool ownership decision](../decisions/ADR-0008-003-tools-move-to-tier-packages.md).
- The exact tagged release history recognizes both legacy Go lock revisions
  identified by issue #21, including an untagged 0.3.2 snapshot and a v0.6.0
  snapshot. Qualify both lock shapes and reviewed migration with invented
  fixtures. Exercise a new Go project with the installed CLI. Existing Go
  adopters migrate directly into gzglite when their projects authorize it.
- The authenticated repository lookup on November 28 could not resolve
  `tvproductions/gzglite`. The provisional initial target is **0.1.0** under
  issue #21. Recheck publication history before establishing its mirrors.
  The separate Python-tier scope remains **0.14.1 → provisional 0.15.0** for
  [lite management records](../../ROADMAP.md#lite-management-records-and-follow-through).
  Obtain exact [ADR-0005 edition 3](../decisions/ADR-0005-003-own-lite-management-records-in-the-starter.md)
  approval and separate feature design approval. The strict-hexagonal checker
  and takeover path remain a later release.

## Observed state and limits

Before this save point, local and fetched `main` aligned at
`8afe79d3c134cddbcc03ee4b8ecf38a917a70e1e` with a clean worktree. Its
[exact-commit CI](https://github.com/tvproductions/gzlite/actions/runs/46186140991)
passed. The local version output, bundle, package metadata, lock and both
catalogs agreed on 0.14.1. `gzlite release check --published` returned no
findings. The [release receipt](../evidence/2026-11-28-0.14.1-release.md)
and [post-release handoff](2026-11-28-gzlite-0.14.1-post-release-handoff.md)
carry the qualification evidence and recovery history.

The bounded November 28 check confirmed the selected Python patches, uv,
companion releases and CI action releases. The same-day
[toolchain receipt](../evidence/2026-11-28-0.14.0-toolchain.md) covers the
unchanged Python dependency selections. Go's official download page listed
1.27.4. Ordinary Codex discovery remains unverified after the configured
marketplace failed to load. Keep Backplane disabled and cognitive measurement
**DEFERRED / UNKNOWN**, with ceiling 15. The embedded XPPython3 runtime remains
unverified. Preserve the existing local Python-policy stash and unrelated work
in the original gz-skills checkout.
