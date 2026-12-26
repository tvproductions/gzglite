# GZ Go Lite

GZ Go Lite (`gzglite`) is the Go counterpart to [GZ Lite](https://github.com/tvproductions/gzlite). It is intended to give Go projects a repeatable way to adopt the GovZero skills stack, maintain their project-scoped configuration, check adoption and portability, and migrate from earlier starter installations. The CLI and Go engineering baseline belong here. [gz-skills](https://github.com/tvproductions/gz-skills) owns the portable judgment skills and their language references.

GZ Go Lite [v0.2.1](https://github.com/tvproductions/gzglite/releases/tag/v0.2.1)
ships first-time update skill onboarding for Codex CLI and Claude Code.
See the [adopter verifier guide](docs/adopter-verification.md) for local and
CI verification.

## Adopt GZ Go Lite and load its update skill

Use Git and Go 1.27.5. Verify your platform archive against the release's
`SHA256SUMS`, extract it, put the executable on `PATH`, and compare
`gzglite version --json` with the release manifest.
[v0.2.1 downloads](https://github.com/tvproductions/gzglite/releases/tag/v0.2.1)

From the Git worktree root, preview configuration for your host. Use
`--host claude` for Claude Code or both host flags for both hosts.
Review the preview before applying its fingerprint.

```sh
gzglite configure --project . --host codex
gzglite configure --project . --host codex --apply --fingerprint REVIEWED_FINGERPRINT
gzglite status --project .
```

A tagged `go install` build also needs `--release-ref FULL_RELEASE_COMMIT` on
preview and apply. Use `freshen` for an existing Go Lite adoption and
`migrate` for recognized legacy starter state. The reviewed change writes
adoption state and a maintenance guide under `.gzglite/`. The project's
native configuration pins the catalog that delivers `gzglite:gzgl-update`.

If two update plugins load in an adopted project, review
`gzglite localize --project . --host codex` or select `--host claude`.
Check the [shared settings and recovery steps](cmd/gzgl-release/README.md#repair-duplicate-update-plugins)
before applying the fingerprint. This command requires a build that includes GZGL-12.

- **Codex CLI.** Trust the reviewed worktree and run Codex from its root.
  Find the GZ Go Lite entry under `marketplaces` in `.codex/config.toml`.
  Use its name as `CATALOG_ID` and compare its `ref` with the release
  commit. Check `codex plugin marketplace list --json`. If the pinned
  catalog needs fetching, run
  `codex plugin marketplace upgrade CATALOG_ID --json` from the
  worktree with the configured ID. Let Codex resolve the project-enabled
  plugins and check `codex plugin list --marketplace CATALOG_ID --json` for
  the Go Lite plugin. Compare the resolved commit with the configured `ref`
  if reported. In a fresh session at the root, type `$` to open
  the skill picker and look for one `gzglite:gzgl-update` entry.
- **Claude Code.** Trust the reviewed worktree and work from its root so
  Claude reads `.claude/settings.json`. Find the GZ Go Lite entry under
  `extraKnownMarketplaces`. Use its name as `CATALOG_ID` and its
  `source.ref` as `FULL_RELEASE_COMMIT`. Compare that commit with the
  release commit. Check `claude plugin marketplace list --json`. If
  registration is missing, substitute the configured commit in
  `claude plugin marketplace add 'https://github.com/tvproductions/gzglite.git#FULL_RELEASE_COMMIT' --scope project`.
  If the project's update plugin is missing, substitute the configured ID in
  `claude plugin install gzglite@CATALOG_ID --scope project`.
  Repeat for `superpowers` and `gz-skills` if enabled and missing.
  Check `claude plugin list --json` for that catalog and project scope.
  Compare the installed commit with the configured commit if reported.
  Run `gzglite status --project .` again. If registration removed
  `autoUpdate: false` from that catalog, review the
  [project settings repair](cmd/gzgl-release/README.md#review-claude-registration)
  before switching skill sources.
  From a subdirectory, use the
  [PowerShell or shell launch instructions](cmd/gzgl-release/README.md#start-claude-from-a-subdirectory).
  A direct nested launch can load an older user plugin under the same name.
  In a fresh session at the root, type `/` and look for one
  `/gzglite:gzgl-update` entry.

Use the same picker in a separate fresh session outside the worktree to
confirm the project-selected update skill is absent. After an upgrade,
repeat the root and outside checks against the new catalog ID. A clean
`status` can precede plugin installation. If the new update skill is missing,
repeat the project registration and installation checks above for the new
commit. If the old source is still active or two sources appear, stop and
review their scopes before changing any settings.

When native discovery is unavailable, follow the CLI workflow in
`.gzglite/README.md` or read the exact release's skill directly.
[v0.2.1 update skill](https://github.com/tvproductions/gzglite/blob/v0.2.1/plugins/gzglite/skills/gzgl-update/SKILL.md) ·
[Observed host coverage](docs/superpowers/specs/2026-12-22-update-skill-onboarding-scope.md#candidate-evidence)

## Project documentation

| Document | Contents |
| --- | --- |
| [First-release design](docs/design.md) | The `0.1.0` proposal, approved scope, and decisions for review. |
| [Draft 1.0.0 PRD](docs/prd-1.0.0.md) | Next-major product outcomes, requirements, and acceptance. |
| [Roadmap](docs/roadmap.md) | Milestones through 1.0.0 derived from the PRD. |
| [Backlog](BACKLOG.md) | Scoped work plans derived from the PRD and grouped by roadmap milestone. |
| [Changelog](CHANGELOG.md) | Verified changes in published Go releases. |
| [Development bootstrap](docs/bootstrap.md) | Use Superpowers and gz-skills while establishing the project-owned Go tooling. |
| [Adopter verification](docs/adopter-verification.md) | Local and GitHub Actions verification with the pinned Go Lite executable. |
| [Adoption and command contracts](docs/command-contracts.md) | Intended CLI, project state, migration behavior, and owner boundaries. |
| [Feature parity with GZ Lite](docs/feature-parity.md) | Fixed first-release baseline, ongoing review of changes in both projects, and recorded differences. |
| [Local parity skill](.agents/skills/gzgl-tier-parity/SKILL.md) | Review shared behavior during design, implementation, or release work. |
| [Qualification plan](docs/qualification.md) | What to verify for a fresh Go adopter, both legacy migration cases, native discovery, and release acceptance. |
| [Implementation reference](docs/parity-reference.md) | Exact-version commands and tests, legacy migration inputs, and later parity candidates. |
| [Transferred reference archive](docs/reference/README.md) | Original planning, baseline policies, evidence, schemas, manifests, and verbatim migration history. |
| [Planning sources](docs/sources.md) | Exact historical sources, component pins, and the missing draft checkpoint. |

The original Go-tier work is recorded in [GZ Lite issue #21](https://github.com/tvproductions/gzlite/issues/21). The first release used [GZ Lite v0.14.1](https://github.com/tvproductions/gzlite/releases/tag/v0.14.1) as its behavioral baseline. Each project owns its implementation, engineering policies, and releases. The [parity review procedure](docs/feature-parity.md) records how they stay aware of each other as they evolve.
