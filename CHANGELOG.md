# Changelog

## 0.2.1 - 2026-12-23

### Fixed

- Document how first-time adopters load the project-scoped update skill in
  Codex CLI and Claude Code from the release archive. Launch Claude Code at
  the worktree root so it reads the project's plugin settings.

[Release record](https://github.com/tvproductions/gzglite/releases/tag/v0.2.1)

## 0.2.0 - 2026-12-22

### Added

- Provide a pinned GitHub Actions recipe and a guide for running the installed
  verifier locally and in adopter CI.
- Deliver `AGENTS-gzglite.MD` and its link through reviewed adoption,
  migration, and freshening.

### Changed

- Require a passing test in a project-owned package once authored Go source
  is staged or tracked. Existing adopters can use reviewed `freshen` and
  adopt the pinned workflow when they are ready to apply the new gate.
- Derive release identity from the bundle and require a dated changelog entry
  in the exact candidate commit.

[Release record](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0) ·
[Adopter verification](docs/adopter-verification.md)

## 0.1.0 - 2026-12-21

### Added

- Preview and apply Go project adoption, migrate supported legacy starter
  locks, and review updates to pinned project skills.
- Assess a Go project with `gzglite baseline diff` and run its Go checks with
  `gzglite verify`.
- Configure project-scoped Codex CLI and Claude Code CLI skill delivery or
  switch to vendored skills. Recover interrupted project writes.
- Install published archives for Linux amd64, macOS ARM64 and Windows amd64
  or install the versioned CLI with Go.

[Published release](https://github.com/tvproductions/gzglite/releases/tag/v0.1.0) ·
[Qualification and native discovery coverage](docs/handoffs/2026-12-21-gzglite-0.1.0-post-release.md#published-identity-and-verification)
