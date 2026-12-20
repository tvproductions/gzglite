# GZ Go Lite development

Start with the [development bootstrap](docs/bootstrap.md) and the
[proposed first-release design](docs/design.md). During bootstrap, use the
Superpowers workflow available in the current session for design, planning,
implementation, and review. Use gz-skills for the distinct portable GovZero
disciplines and preserve the active workflow's approval and evidence.

Use the repo-local [gzgl-tier-parity skill](.agents/skills/gzgl-tier-parity/SKILL.md)
when a feature affects a shared contract with GZ Lite. Document applicable
differences and give each repository ownership of its implementation and
release.

Resolve the open Go design decisions before implementing dependent behavior.
Keep bootstrap tooling distinct from the [planned release bundle](docs/sources.md#first-release-component-pins).
Track installed CLI, native skill discovery, and adopter qualification as
separate observations. Use invented fixtures in public tests and documents.
