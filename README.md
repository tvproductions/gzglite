# GZ Go Lite

GZ Go Lite (`gzglite`) is the Go counterpart to [GZ Lite](https://github.com/tvproductions/gzlite). It is intended to give Go projects a repeatable way to adopt the GovZero skills stack, maintain their project-scoped configuration, check adoption and portability, and migrate from earlier starter installations. The CLI and Go engineering baseline belong here. [gz-skills](https://github.com/tvproductions/gz-skills) owns the portable judgment skills and their language references.

GZ Go Lite [v0.2.0](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0) is published. It adds a pinned adopter CI workflow, a passing-test requirement once Go source enters the Git index, and managed adopter instructions. See the [adopter verifier guide](docs/adopter-verification.md).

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
