# GZ Go Lite

GZ Go Lite (`gzglite`) is the Go counterpart to [GZ Lite](https://github.com/tvproductions/gzlite). It is intended to give Go projects a repeatable way to adopt the GovZero skills stack, maintain their project-scoped configuration, check adoption and portability, and migrate from earlier starter installations. The CLI and Go engineering baseline belong here. [gz-skills](https://github.com/tvproductions/gz-skills) owns the portable judgment skills and their language references.

GZ Go Lite [v0.2.0](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0) is published. It adds a pinned adopter CI workflow, a passing-test requirement once Go source enters the Git index, and managed adopter instructions. See the [adopter verifier guide](docs/adopter-verification.md).

## Adopt GZ Go Lite and load its update skill

Use Git and Go 1.27.5. Verify your platform archive against the release's
`SHA256SUMS`, extract it, put the executable on `PATH`, and compare
`gzglite version --json` with the release manifest.
[v0.2.0 downloads](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0)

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

- **Codex CLI.** Trust the reviewed worktree. From its root, inspect
  `codex plugin marketplace list --json` and confirm the catalog in
  `.codex/config.toml`. If the v0.2.0 snapshot needs fetching, run
  `codex plugin marketplace upgrade gzglite-0-2-0 --json` from the
  worktree. Let Codex resolve the project-enabled plugins, then confirm
  `gzglite:gzgl-update` in a fresh project session.
- **Claude Code.** Trust the reviewed worktree and work from its root so
  Claude reads `.claude/settings.json`. Check
  `claude plugin marketplace list --json`. If registration is missing,
  substitute the configured full commit in
  `claude plugin marketplace add 'https://github.com/tvproductions/gzglite.git#FULL_RELEASE_COMMIT' --scope project`.
  For v0.2.0, install the update skill's plugin with
  `claude plugin install gzglite@gzglite-0-2-0 --scope project`.
  Repeat for `superpowers` and `gz-skills` if enabled and missing.
  Check `claude plugin list --json`, then look for `/gzglite:gzgl-update`
  in a fresh session at the worktree root.

Confirm the skill source in the project and check that the project selection
stays scoped from a separate outside session. If native discovery is
unavailable, follow the CLI workflow in `.gzglite/README.md` or read the
exact release's skill directly.
[v0.2.0 update skill](https://github.com/tvproductions/gzglite/blob/v0.2.0/plugins/gzglite/skills/gzgl-update/SKILL.md) ·
[Observed host coverage](docs/qualification.md#published-native-discovery-on-macos)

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
