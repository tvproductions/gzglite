# Independent review of GZ Go Lite parity

Review GZ Go Lite’s progress toward functional parity with GZ Lite. Work as
an independent reviewer. Test the current reasoning against the source and
evidence. Give credit for conclusions that hold up and identify any material
gaps, overstatements, unnecessary requirements, or sequencing problems you
can substantiate. It is fine to agree with the current approach.

## Maintainer direction

GZ Go Lite is the Go version of GZ Lite. The immediate goal is tight parity
in the outcomes maintainers can achieve when steering Go development. Use
published GZ Lite behavior as the guide and carry it over wherever it fits
Go. Explain any Go-specific adaptation and how it preserves the outcome.
Keep X-Plane and XPPython3 in the Python tier. Improvements for either tier
can be proposed as future work. Preserve the scope and evidence of work
already shipped.

The maintainer established the release relationship as GovZero canon. The
next-major PRD governs the roadmap and the scoped backlog. The roadmap runs
through that major. The backlog divides its requirements into bounded work.
Selected release scope binds an increment to a version and measurable
acceptance. Actual verification stays with the owning records. The changelog
shows shipped changes, and a handoff points to the next action or blocker.
Review whether decisions, adopter permissions and release authority stay
with their owners. [GovZero command doctrine](https://www.gzkit.org/governance/GovZero/command-doctrine/)

## Start with the evidence

- Read the repository [instructions](../../AGENTS.md) and
  [development bootstrap](../bootstrap.md). Start orientation in the
  maintainer’s `gz-atlas` checkout if available. Use the repo-local
  [tier parity skill](../../.agents/skills/gzgl-tier-parity/SKILL.md).
- Inspect the live Go Lite working tree, including untracked files, and
  distinguish it from `HEAD`, the published release and any earlier
  candidate. The planning documents were still local when this prompt was
  written. Check the Git and release identities yourself.
- Start the product review with the [draft 1.0.0 PRD](../prd-1.0.0.md)
  and its parity crosswalk. Follow the links into the [roadmap](../roadmap.md),
  [backlog](../../BACKLOG.md), [changelog](../../CHANGELOG.md),
  [release procedure](../releasing.md), and [post-release handoff](2026-12-21-gzglite-0.1.0-post-release.md).
- Use the `../gzlite` checkout from the Go Lite repository root if
  available. The current comparison references published GZ Lite `v0.31.0`
  at `5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6`. Check whether it is still
  the relevant published comparison. Read the tagged source for adoption,
  engineering, verification, updates and release behavior. Keep upstream
  forward plans and design proposals distinct from shipped capabilities.
  [GZ Lite v0.31.0](https://github.com/tvproductions/gzlite/releases/tag/v0.31.0)
- The Go release under review is `v0.1.0` at
  `4b5f0fe5bbdd0342e852db61c776fe78b065dedd`. Check material claims against
  the exact tag, source, tests, and release evidence. Record the identity and
  limits of any checks you run. [Go Lite v0.1.0](https://github.com/tvproductions/gzglite/releases/tag/v0.1.0)

## Questions to answer

1. What can a Go adopter already do with the shipped version? What is
   implemented but awaiting evidence, explicitly planned, or still missing
   from the plan? Track installed CLI behavior, adopter qualification and
   native discovery as separate observations tied to exact identities.
2. Does the PRD capture the applicable published GZ Lite outcomes and their
   acceptance conditions? For any consequential difference, explain whether
   Go needs an equivalent implementation, a documented language exclusion,
   or a product decision. Look for omitted capabilities as well as scope
   added without a source or Go-specific justification.
3. Can you trace applicable PRD requirements through the next-major roadmap
   and scoped backlog to testable acceptance? Can you trace the changelog’s
   claims back to an actual publication? Sample the relationships in both
   directions and follow up wherever the samples expose a gap.
4. Is [repeatable adopter verification](../../BACKLOG.md#proposed-first-increment--repeatable-adopter-verification)
   a useful first increment? Check its dependencies, success and failure
   cases, and the rationale for the proposed `v0.2.0` if that scope is
   selected. Recommend a different order if the evidence supports it.
   Check the role of `gzs-release` against GZ Lite policy and the actual
   Go candidate and publication gates.

## Report back

Give a short verdict on shipped parity and planning coverage, then list
material findings in priority order. Cite the upstream source and exact Go
file, line, test, or release evidence for each finding. Identify what is
sound and should carry forward. End with the smallest next increment or
decision you recommend and its acceptance check. State any evidence you
could not obtain and how that limits the verdict.

This is a review request. Use disposable fixtures for any verification.
Leave both repositories’ project files, scope decisions, tags and releases
untouched. The deliverable is your review report.
