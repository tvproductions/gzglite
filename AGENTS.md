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
Write an ADR only for an architecture decision that meets the
[gz-skills rule](https://github.com/tvproductions/gz-skills/blob/main/skills/gzs-architectural-decisions/SKILL.md#when-to-write-an-adr).
Record everything else in its own home.
The installed gz-skills skill governs; the link is for reference.
[GZKit section 13](https://github.com/tvproductions/gzkit/blob/main/docs/governance/ieee/requirements-model.md#13-the-taxonomy-the-one-home-w14)
gives the meanings of ADR and ASR.

Follow the [work-to-release procedure](docs/releasing.md#from-product-intent-to-published-change)
at requirements intake, implementation planning, closeout, and publication.
The PRD, roadmap, backlog, scope, verification and publication relationship
is GovZero canon as directed by the maintainer.
At session start, compare the selected scope with the latest published release
and its tag. If a release is pending, report its target and known blocker.
Derive the roadmap and its scoped backlog plans from the next major's PRD.
Trace selected increments through release scope and verification to the
published changelog. A handoff links to the owning record for the next action.
Selected requirements and work drive minors, and compatible fixes drive patches.
For explicit release work, use the portable `gzs-release` procedure with the
[Go publishing workflow](docs/releasing.md#release-workflow-and-skill).

Go is a prerequisite for developing a project with GZ Go Lite. Use the
[approved Go baseline](docs/decisions/ADR-0002-001-select-go-engineering-baseline.md)
and prefer standard Go commands and Go source for development helpers.

Use the repo-local [gzgl-tier-parity skill](.agents/skills/gzgl-tier-parity/SKILL.md)
when a feature affects a shared contract with GZ Lite. Document applicable
differences and give each repository ownership of its implementation and
release. Keep X-Plane and XPPython3 support in the Python tier. See the
[parity exclusions](docs/feature-parity.md#parity-exclusions).

Prioritize tight parity with published GZ Lite. Reuse its workflow and
acceptance behavior wherever it fits Go. Require a concrete Go reason for
differences and retain the same observable adopter outcome. Keep independent
improvements as deferred proposals while the applicable parity work is open.

Resolve the open Go design decisions before implementing dependent behavior.
Keep bootstrap tooling distinct from the [planned release bundle](docs/sources.md#first-release-component-pins).
Track installed CLI, native skill discovery, and adopter qualification as
separate observations. Use invented fixtures in public tests and documents.
