# GZGL-12 handoff after the Windows localize replay

## Resume here

Review the Windows repair evidence for [GZGL-12](../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback).
Compare [task 3 of the approved plan](../superpowers/plans/2026-12-26-localize.md#task-3-prove-the-installed-result-for-both-profiles)
with the [two-profile results](../qualification.md#reviewed-inherited-plugin-repair).
The private build passed at the worktree root. The next question is whether
an authenticated session uses the locked update skill on each selected host.
Record invocation separately from installation and discovery.

When the maintainer authorizes a live check, use the [Windows controls](../qualification.md#windows-inherited-update-plugin)
in a disposable checkout with an isolated, authenticated profile. Start at
the root. Match the loaded update skill's path and bytes to the pinned commit.
Expect exactly one source per host and the original inventory in a separate
Git repository. Count Claude's loaded directories even if it lists one command.
If credentials are unavailable, record that host as open. Stop on ambiguous
ownership or any need to change a real user profile.

## What passed

- The maintainer approved the [single-host repair](../superpowers/specs/2026-12-24-localize-design.md)
  and revised plan, then selected a local merge to `main`. `localize`
  disables a verified older `gzglite` source for one recorded host.
  A shared override affects teammates inheriting the same source.
  [Review and offline recovery](../../cmd/gzgl-release/README.md#repair-duplicate-update-plugins)
- The Windows replay used a private CLI built from
  `4b1cbf3eb27c1e99b506bee406c28e972c43b668` against projects
  configured with the checksummed v0.2.1 archive. The installed
  test rejected stale approval on both hosts, preserved the lock and managed
  files, and returned zero edits on repeat. Both profiles loaded only v0.2.1
  at the root, including after the second enabled v0.2.0 at user scope.
  The outside controls retained their user behavior. Nested Claude still
  selected the inherited copy. Launch Claude at the root.
- [Offline regressions](../../internal/adoption/localize_test.go) cover
  interrupted repair, changes to Git tracking and ignore rules, scoped Claude
  installs and a reviewed upgrade using an offline release fixture. Use the
  [installed replay](../../internal/qualification/localize_test.go) with both
  executable paths for historical publisher checks. The default suite skips
  this opt-in case. Rebuild private binaries and disposable profiles on a
  new machine.

## Save point and authority

Observed at `2026-12-26T14:51:30Z`. Local `main` at `4d2f8a00dcebc9544b0f8afa956b05c421f53ee7` had a clean worktree
and was nine commits ahead of fetched `origin/main` at `48b78603fb619ee22e9432826cf1ff1e1bdf2df8`.
Use the commit that adds this file to recover the complete save point.
[Windows verification](../../.github/workflows/verify.yml) passed on the
merged code with clean formatting and module checks, vet, uncached tests,
build and Git diff checks. Check the pushed revision's hosted run separately.

[Published v0.2.1](2026-12-23-181741Z-gzglite-0.2.1-post-release.md#published-release)
remains the control. The private CLI also reports 0.2.1 with a different
commit and payload. Use the release manifest and `version --json` to tell
them apart. The maintainer has yet to select the next
[release scope and target](../releasing.md#select-and-verify-the-release-scope).
A candidate needs its own archive and catalog replay. Companion repair and
the managed skill copy decision stay with [GZGL-12](../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback).

The maintainer authorized this handoff and Git sync. Candidate builds,
publication and changes to shared parity scope require separate decisions.
