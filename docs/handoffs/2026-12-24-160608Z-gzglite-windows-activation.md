# Windows activation and Claude registration handoff

## Resume here

Continue [GZGL-12, existing adopter acceptance](../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback)
on Windows AMD64. The maintainer asked to continue general backlog work and
deferred Linux for now. Begin with a disposable v0.2.1 worktree and isolated
Codex and Claude Code profiles. Recheck the [archive identity and Windows
controls](../qualification.md#published-native-discovery-on-windows).

1. Capture a clean root session and an outside control for each host. Record
   the effective update skill path and commit. Seed one inherited or duplicate
   source at a time in the isolated profile and repeat both observations.
   Launch Claude Code at the worktree root.
2. Identify which scope supplies each copy. Compare with the
   [published GZ Lite activation procedure](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption.md#repository-owned-installation-and-brownfield-repair).
   Preview a project-only correction. Change the input after review and prove
   stale approval leaves the edit intact. Review a new fingerprint before
   applying any correction in the fixture.
3. Expect exactly one update skill from the selected commit at the root,
   unchanged user defaults and an outside control matching its original
   inventory. Stop if ownership is ambiguous or the remedy needs user-wide
   edits. Record that limitation under GZGL-12. The maintainer owns the
   decision on a managed update skill copy.

## Evidence to carry forward

- [Windows catalog refresh](../qualification.md#windows-catalog-refresh)
  found zero update skills in both hosts immediately after the v0.2.0 to
  v0.2.1 settings update. Loading the new catalog restored one per host.
  Check a fresh host inventory even when the CLI reports `adopted`.
  [CLI fallback](../qualification.md#cli-fallback-without-plugins) passed
  locally with empty plugin caches and retained the pending project profile.
- [GZGL-21](../../BACKLOG.md#gzgl-21--preserve-claude-marketplace-settings-during-registration)
  adds reviewed restoration of a missing `autoUpdate: false` only for the
  recorded Claude Git source. Direct installation from a declared but
  unregistered catalog failed. See the [archive instructions](../../cmd/gzgl-release/README.md#review-claude-registration)
  and [Windows repair replay](../qualification.md#windows-registration-repair).
  The three test builds used historical release payloads. The combined
  repair and vendor-switch regression now passes. Recheck the chosen
  candidate with its own archive and catalog when authorized.
- [Companion pins](../sources.md#current-companion-pins) and Go module
  checksums changed in this save point. The enabled plugins installed in
  isolated Windows profiles. Backplane remains deferred. The archive
  inventories exercised the older shipped pins. [GZGL-03](../../BACKLOG.md#gzgl-03--qualify-go-aware-companion-workflows)
  owns workflow qualification of the new set.
- The Windows gate passed with Go 1.27.5, including formatting, module
  checks, vet, uncached tests, build, catalog validation and regeneration.
  The private Windows qualification workspace holds checksummed inventories
  and fingerprints under `native-windows-20261224/registration-repair/`.
  Those files are local to the maintainer's machine. Authenticated invocation,
  candidate replay and the remaining [GZGL-02](../../BACKLOG.md#gzgl-02--close-published-native-discovery-gaps)
  combinations remain open.

## Save point and authority

Observed at `2026-12-24T16:06:08Z` UTC on `main` at
`b5c408bb78bdd5eab88472fe56972ee3ecde55f9`. The fetched `origin/main`
matched. Twenty tracked files had unstaged edits before this handoff.
Use the commit introducing this file to recover the reviewed change set.

[v0.2.1](../../CHANGELOG.md#021---2026-12-23) remains the latest published
release. The current bundle still reports 0.2.1 despite its changed payload.
Use the checksummed archive for published behavior. The maintainer requested
this handoff and Git sync. Future scope, version selection, candidate dispatch
and publication remain with the maintainer under the [release procedure](../releasing.md#select-and-verify-the-release-scope).
