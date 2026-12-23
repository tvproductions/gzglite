# First-time update skill onboarding

**Selected release** v0.2.1, compatible correction. The maintainer approved
the onboarding patch scope in chat on December 23, 2026. Implementation
follows the [implementation plan](../plans/2026-12-23-gzglite-0.2.1-onboarding.md).
The published baseline is
[v0.2.0](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0),
annotated tag object `75fa05d20bde21664aa382c1eda64aeecdf465d5` at commit
`8828fdfe1cfe23c4ee7ca70c232a5c628a843c14`. The installed archive, source
bundle, catalogs and plugin metadata agree on the baseline version.
[Release classification](../../releasing.md#select-and-verify-the-release-scope)

## Adopter outcome

From the install instructions in the release archive, a first-time adopter
can configure a clean Go worktree, complete project-scoped installation,
and discover one `gzglite:gzgl-update` from the selected release in a fresh
Codex or Claude Code session. This advances
[R1 project-scoped delivery](../../prd-1.0.0.md#r1--adopt-and-independently-verify-the-go-baseline)
and the [first-adoption portion of GZGL-12](../../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback).
[Roadmap outcome](../../roadmap.md#make-the-project-scoped-update-skill-usable-from-first-adoption-r1)

The v0.2.0 archive tells adopters to check discovery. Its instructions end
before the host steps needed to load the skill. The existing configuration,
catalog and plugin already supported that workflow in the macOS trials.
GZ Lite v0.31.0 documents the equivalent first-adoption path for each host.
[Go baseline evidence](../../qualification.md#published-native-discovery-on-macos) ·
[GZ Lite Codex procedure](https://github.com/tvproductions/gzlite/blob/5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6/docs/adoption.md#codex) ·
[GZ Lite Claude procedure](https://github.com/tvproductions/gzlite/blob/5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6/docs/adoption.md#claude-code)

The shared workflow is project-scoped installation from the pinned publisher
catalog, fresh-session discovery, and an outside-project control. Go uses its
checksummed archive or exact-commit source install, reviewed `configure`,
and `gzglite:gzgl-update` as the Go tier's update entry point.

## Release contents

Carry the verified first-time procedure into the archive install guide and
align the repository's adopter guide. Show how to verify the archive
identity, preview and apply configuration, resolve the project-pinned
catalog, confirm the skill, and check the outside-project scope. Include
the Claude worktree-root launch instruction from
[GZGL-20](../../../BACKLOG.md#gzgl-20--clarify-claude-code-native-launch-scope).
The existing CLI, managed-state formats and activation behavior support
the selected scope. Existing adopters can keep their current configuration.

The remaining GZGL-12 work covers brownfield repair, native refresh and
the fallback decision, including a possible managed skill copy under
`.gzglite/`. Platform observations continue under
[GZGL-02](../../../BACKLOG.md#gzgl-02--close-published-native-discovery-gaps).

## Acceptance

- Use the checksummed candidate archive and its shipped instructions as the
  starting point in a clean disposable Go repository for each host. Record
  the installed identity and reviewed configuration result.
- Fresh-session discovery is the native patch gate on both hosts. Use
  project-root sessions with isolated host profiles. Verify one effective
  `gzglite:gzgl-update` from the exact candidate catalog and verify its
  absence outside the project. Verify user settings are preserved. Record
  authenticated invocation of the skill's read-only workflow separately when
  a suitable session is available.
- Qualify the exact candidate commit and tag through the regular publisher
  gates. Reconcile the version across the bundle, catalogs, plugin
  descriptors, install guide, manifest, installed identity and changelog.
  Report the native host and platform coverage separately.

The patch classification depends on the published workflow succeeding with
the corrected instructions. If a replay exposes a required change to the
adoption contract, bring that behavior and its release classification back
for scope review.

## Release status

The maintainer authorized candidate distribution, qualification, and
publication. [v0.2.1 is published](https://github.com/tvproductions/gzglite/releases/tag/v0.2.1).
[Release procedure](../../releasing.md#publication-and-public-verification)

## Candidate evidence

[Qualify candidate run 51373838333](https://github.com/tvproductions/gzglite/actions/runs/51373838333)
passed for commit `76a93efeb5cc72e9b4d4a078dda68ce88e933c7b` and produced
annotated tag object `43d1624e59215286423c32bd9439d04db2a34643`.
The tagged module check and all six installed CLI and adopter observations
passed across Linux AMD64, macOS ARM64, and Windows AMD64. A private
restore of the candidate and the six evidence logs passed the extracted
macOS archive's `gzglite release check` with zero findings.

The native replay used the hosted macOS ARM64 archive at SHA-256
`f529d5d448a37ce6c09906f07914fb68334ee5d6ca48bdf88e21cac5343c02a7`,
macOS 26.6.2 (25G83), and Bash 3.2.57. Separate disposable Go worktrees
followed the archive guide with isolated profiles. Codex CLI 0.180.0 and
Claude Code 2.1.357 each discovered one `gzglite:gzgl-update` at the
worktree root and none in the outside control. Both catalog checkouts
resolved to the candidate commit and both loaded skill files matched
that commit. The checked user settings and isolated profile settings
matched before and after. The loaded Superpowers and gz-skills examples
matched their selected component revisions, and Backplane was absent.

This replay used Codex session inventory and Claude Code startup
inventory. Authenticated invocation and native Linux and Windows
sessions remain unobserved. The candidate assets, six hosted logs, and
raw native receipts are retained in the maintainer's private
qualification workspace.

## Published outcome

The public annotated tag and its commit matched the qualified identities.
The six public release assets matched the qualified files byte for byte.
The extracted macOS archive passed `gzglite release check --project .
--published` with zero findings. The
[qualified changelog](../../../CHANGELOG.md#021---2026-12-23) links to the
published release.

A fresh public `go install github.com/tvproductions/gzglite/cmd/gzglite@v0.2.1`
used empty module cache and bin directories. The executable's version,
repository, and payload matched the manifest. Reviewed configure with the
full published commit passed in a disposable Go project. Status reported
the exact published release and the installed verifier passed the
project-owned test.

The patch delivers first-time onboarding and the Claude worktree-root
guidance. [GZGL-12](../../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback)
owns the remaining repair, refresh, and fallback work.
[GZGL-02](../../../BACKLOG.md#gzgl-02--close-published-native-discovery-gaps)
owns the remaining discovery observations.
