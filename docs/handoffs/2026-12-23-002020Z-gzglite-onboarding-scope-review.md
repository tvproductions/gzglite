# GZ Go Lite update skill onboarding handoff

## Resume here

Resume the [first-time update skill scope draft](../superpowers/specs/2026-12-22-update-skill-onboarding-scope.md)
for [GZGL-12](../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback).
The maintainer asked to proceed with shaping this increment and reviewed the
draft in chat. The proposed version is v0.2.1. Scope approval and the
acceptance wording are pending.

The draft says an adopter can find and use the skill. Its acceptance treats
invocation as conditional on an authenticated session. The review recommended
making fresh-session discovery the patch gate on Codex and Claude, with
authenticated invocation recorded as a separate observation. If the
maintainer requires proof of use, require an authenticated invocation on both
hosts. Resolve that choice with the maintainer, update the draft to match, and
record approval of the exact scope before starting the Superpowers
implementation plan.

## State and evidence

- [v0.2.0](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0)
  remains the published release. Its annotated tag object is
  `75fa05d20bde21664aa382c1eda64aeecdf465d5` and release commit is
  `8828fdfe1cfe23c4ee7ca70c232a5c628a843c14`. The bundle and plugin version
  mirrors still say 0.2.0. The proposed patch corrects shipped instructions.
  A new adoption behavior would require scope and version review.
- The [macOS qualification record](../qualification.md#published-native-discovery-on-macos)
  covers 24 startup inventories across the v0.1.0 and v0.2.0 archives.
  It records Claude's nested launch boundary, the successful vendored
  companion skill check, and the limit of the global state comparison.
  Raw inventories and archive receipts are private to the maintainer's
  qualification directory. Linux and Windows stay open under
  [GZGL-02](../../BACKLOG.md#gzgl-02--close-published-native-discovery-gaps).
- The [repository onboarding guide](../../README.md#adopt-gz-go-lite-and-load-its-update-skill)
  records the verified Codex and Claude steps. The archive guide and a
  candidate-first replay are the proposed patch work. Brownfield repair,
  native refresh and the possible `.gzglite/` skill copy remain under
  GZGL-12 for later scope.
- The maintainer directed parity to progress in bounded increments across the
  project. GZ Lite v0.31.0 supplies the applicable comparison workflows for
  the 1.0.0 outcomes. [Release progression](../roadmap.md#release-progression)

## Save point

At `2026-12-23T00:20:20Z`, the branch was `main`, aligned with
`origin/main` at `05bc3fa879a639e7081d3160c310675c6c2fc0a7` before this
documentation save point. [Verify passed for that revision](https://github.com/tvproductions/gzglite/actions/runs/51072410313).
The maintainer authorized this handoff and Git sync. The proposed patch
still needs scope approval and the release procedure's separate candidate
distribution and publication authorizations. [Release procedure](../releasing.md)
