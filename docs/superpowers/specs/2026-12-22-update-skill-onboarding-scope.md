# First-time update skill onboarding

**Proposed release:** v0.2.1, compatible correction. **Status:** Scope draft
for maintainer review. The published baseline is
[v0.2.0](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0),
annotated tag object `75fa05d20bde21664aa382c1eda64aeecdf465d5` at commit
`8828fdfe1cfe23c4ee7ca70c232a5c628a843c14`. The installed archive, source
bundle, catalogs and plugin metadata agree on the baseline version.
[Release classification](../../releasing.md#select-and-verify-the-release-scope)

## Adopter outcome

From the install instructions in the release archive, a first-time adopter
can configure a clean Go worktree, complete project-scoped installation,
and find and use one `gzglite:gzgl-update` from the selected release in a fresh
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

## Release contents

Carry the verified first-time procedure into the archive install guide and
align the repository's adopter guide. Show how to verify the archive
identity, preview and apply configuration, resolve the project-pinned
catalog, confirm the skill, and check the outside-project scope. Include
the Claude worktree-root launch instruction from
[GZGL-20](../../../BACKLOG.md#gzgl-20--clarify-claude-code-native-launch-scope).
The existing CLI, managed-state formats and activation behavior support
the proposed scope. Existing adopters can keep their current configuration.

The remaining GZGL-12 work covers brownfield repair, native refresh and
the fallback decision, including a possible managed skill copy under
`.gzglite/`. Platform observations continue under
[GZGL-02](../../../BACKLOG.md#gzgl-02--close-published-native-discovery-gaps).

## Acceptance

- Use the checksummed candidate archive and its shipped instructions as the
  starting point in a clean disposable Go repository for each host. Record
  the installed identity and reviewed configuration result.
- Use fresh project-root sessions with isolated host profiles. Verify one
  effective `gzglite:gzgl-update` from the exact candidate catalog and verify
  its absence outside the project. Exercise its read-only workflow when an
  authenticated session is available. Record startup inventory and
  invocation as separate observations and preserve user settings.
- Qualify the exact candidate commit and tag through the regular publisher
  gates. Reconcile the version across the bundle, catalogs, plugin
  descriptors, install guide, manifest, installed identity and changelog.
  Report the native host and platform coverage separately.

The patch classification depends on the published workflow succeeding with
the corrected instructions. If a replay exposes a required change to the
adoption contract, bring that behavior and its release classification back
for scope review.
