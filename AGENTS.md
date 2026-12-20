# GZ Go Lite development

GZ Go Lite is a GovZero project. Apply GovZero principles to product behavior
and to design, implementation, verification, maintenance, and release. Start
GovZero orientation in the maintainer's `gz-atlas` workspace. Use the published
[GovZero command doctrine](https://www.gzkit.org/governance/GovZero/command-doctrine/)
as a public reference. Keep decisions, verification evidence, and release
authority with the owning project and its human maintainer.

Start with the [development bootstrap](docs/bootstrap.md) and the
[proposed first-release design](docs/design.md). During bootstrap, use the
Superpowers workflow available in the current session for design, planning,
implementation, and review. Use gz-skills for the distinct portable GovZero
disciplines and preserve the active workflow's approval and evidence.
Keep GZ Go Lite's architectural decisions in [docs/decisions](docs/decisions/).

Go is a prerequisite for developing a project with GZ Go Lite. Use the
[approved Go baseline](docs/decisions/ADR-0002-001-select-go-engineering-baseline.md)
and prefer standard Go commands and Go source for development helpers.

Use the repo-local [gzgl-tier-parity skill](.agents/skills/gzgl-tier-parity/SKILL.md)
when a feature affects a shared contract with GZ Lite. Document applicable
differences and give each repository ownership of its implementation and
release. Keep X-Plane and XPPython3 support in the Python tier. See the
[parity exclusions](docs/feature-parity.md#parity-exclusions).

Resolve the open Go design decisions before implementing dependent behavior.
Keep bootstrap tooling distinct from the [planned release bundle](docs/sources.md#first-release-component-pins).
Track installed CLI, native skill discovery, and adopter qualification as
separate observations. Use invented fixtures in public tests and documents.
