# Development bootstrap

Start with `gz-atlas` for orientation to GovZero principles and the portfolio.
In GZ Go Lite, the maintainer approves consequential choices, the repository
preserves the reviewed intent and evidence, and adopters approve changes to
their own projects. Keep the development procedure proportionate to the work.
[Public GovZero command doctrine](https://www.gzkit.org/governance/GovZero/command-doctrine/)

GZ Go Lite uses Superpowers and gz-skills while its own Go tooling and
engineering baseline are being established. The development workflow applies
to this repository now. The maintainer identifies gz-skills and Superpowers
Backplane as part of normal GZ Lite work today. GZ Go Lite's bootstrap uses
Superpowers and gz-skills. Decisions about Backplane use in the Go project
belong to the Go project's reviewed scope and activation.

## Work in the current session

1. Identify the actual Superpowers and gz-skills capabilities available in the
   current project scope. Confirm which revisions and skills are discoverable
   before relying on a particular workflow. Installation, activation, and
   discovery are distinct operations.
2. Use Superpowers for the owning design, plan, implementation, and review
   workflow. Start from the [recovered Go design](design.md) and surface the
   unresolved choices before dependent implementation. Use the applicable
   architectural-decision procedure for consequential new decisions and preserve
   explicit approval of the exact decision when required.
3. Bring in gz-skills for distinct needs such as an architectural decision,
   change review, intent audit, idiomatic refactor, portability review, or
   handoff. Leave scope, ordering, and verification with the active workflow.
4. Use the [repo-local parity skill](../.agents/skills/gzgl-tier-parity/SKILL.md)
   for shared adopter, CLI, or release behavior. Capture the source contract and
   any Go-specific adaptation in the owning proposal or plan.

Follow the [work-to-release procedure](releasing.md#from-product-intent-to-published-change)
to trace an adopter outcome through scoped work, qualification and publication.

## Establish the Go-owned baseline

The approved [Go engineering baseline](decisions/ADR-0002-001-select-go-engineering-baseline.md)
and [platform policy](decisions/ADR-0003-001-select-distribution-and-platform-support.md)
set the runtime, dependency and module policy, repository checks, CLI distribution,
and release platforms. The implementation plan will attach those checks to
normal Go entry points and run the [release qualification cases](qualification.md)
through an installed artifact. Keep the Go adopter-facing CLI and the publisher's
development tooling in their respective scopes. Go is a prerequisite for
adopter development and the default for helpers on either side. Use standard
Go and Git commands for simple tasks and `go run` for Go helpers distributed
as source. The development stack continues to supply feature workflows and
portable engineering disciplines as the Go tier gains its own capabilities.

The [first-release pins](sources.md#first-release-component-pins) describe the
original adopter bundle decision. The tools available for developing this
repository have their own provenance. A development installation supplies no
evidence that the eventual adopter distribution, supported host set, or combined
stack has been qualified.
