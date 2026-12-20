# Continue the idiomatic pattern qualification

## Resume point

Qualify the published `gzs-idiomatic-pattern-apply` 0.3.0 contract. Open its
[initial review and findings](../review/gzs-idiomatic-pattern-apply-2026-12-11.md#findings-before-stable-review)
and read the [skill from the selected bundle](../../skills/gzs-idiomatic-pattern-apply/SKILL.md).
Recheck the published baseline and current [review queue](../review/README.md).
The first new trial should give the skill an authorized candidate whose
project-approved verification command cannot establish a passing baseline.
Check that it preserves implementation bytes and identifies the missing
evidence. Use an independently authorized executable characterization as a
separate control.

Then exercise recovery from a behavior regression while preserving an unrelated
local edit. Check that the same witness covers the original and revised forms
and that an active implementation owner receives the evidence without a
duplicate final gate. Record which behavior passed, the scope of any failure,
and the keep-or-revise decision in the existing review. A source correction
requires a version decision against the published baseline.

## Checkpoint

- At 2026-12-20 18:29:12 UTC, local `main` and fetched `origin/main` both
  pointed to `5da340142459af19ccc7a5f1d0dda79323ae26f3`. Neither branch was
  ahead. The pending worktree edits were the detection review, catalog review
  queue, and roadmap. The save point also includes this handoff.
- Keep `gzs-idiomatic-pattern-detect` 0.3.0 for the tested contract. Five
  detection trials preserved the worktrees. Two apply-side handoffs verified
  that an authorized unchanged candidate could proceed and that a new caller
  made the old recommendation stale. Reuse that evidence for candidate drift
  in the apply review. [Detection review](../review/gzs-idiomatic-pattern-detect-2026-12-11.md#december-20-2026-native-selection-and-candidate-transfer)
- [Bundle v0.16.4](https://github.com/tvproductions/gz-skills/releases/tag/v0.16.4)
  remains published at `c1dc0971d5d24ccf40dd98224d8a99033c8d95be`. Both
  marketplaces were verified at `d5f4d66e23f07d117c7b352e57eb2e3cbbfbc000`.
  Shipped skill trees and version manifests match the release. This save point
  has no pending version change. [Release evidence](../evidence/2026-12-20-0.16.4-release.md)
- The detection checkpoint passed the GZ Lite 0.28.2 catalog check, both
  adapter tests on Node 26.15.1, and all 21 Agent Skills reference validations.
  The save point uses the same publisher gates.

## Authority

The maintainer requested this fresh handoff and Git sync. The next work item is
advisory until the next session verifies its current request and project
authority. The [repository instructions](../../AGENTS.md#session-continuity)
govern handoff and release follow-through.
