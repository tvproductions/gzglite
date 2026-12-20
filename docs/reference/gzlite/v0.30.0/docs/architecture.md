# Architecture and ownership

## Outer loop, inner loop and supplemental disciplines

**GZ Lite is the outer loop, Superpowers (SP) is the inner loop, and gz-skills
is supplemental.** Apply this composition within the project's existing authority:

- **Starter — outer loop:** frame the objective, authorized scope, project
  requirements and completion conditions; select the work, supply its context
  and assess whether the overall request was fulfilled.
- **SP — inner loop:** carry out development through its applicable design,
  planning, implementation, testing and review workflows.
- **gz-skills — supplemental:** supply a specific engineering discipline when
  needed, supporting the SP workflow or handling a scoped engineering task such
  as dependency maintenance within the starter's outer loop.

The starter enhances SP with project context and requirements. Keep SP's
development workflow intact and compose supplemental disciplines for distinct
needs. Project instructions, configuration and existing planning/evidence records
carry this relationship; workflow implementations remain with their owners.
Project-owned operational skills retain their domain responsibilities.

GZ Lite commands enforce project requirements that have an executable check.
Skills route work to those commands and carry their exit status into the review.
The settings gate uses an adopter-owned loader as its input, so the project
still owns the model and deployment behavior.

### Choose the workflow that owns the request

- Run authorized routine maintenance through the owning maintenance procedure
  when the outcome and constraints are established. Use the project's prescribed
  checks and review the resulting diff.
- For a correction with an established expected result, use the applicable
  debugging, test, and implementation workflows. Reuse governing decisions and
  plans. Verify the corrected behavior at the affected boundary.
- Use Superpowers design when an unresolved choice would change what gets built,
  such as product behavior, a public interface, or a consequential implementation
  decision. Apply the ADR policy where required. If such a choice surfaces during
  maintenance or a correction, pause the dependent work and continue independent
  authorized work.

## Component ownership and delivery

The [architectural decision policy](engineering/architectural-decisions.md)
binds both lanes and this publishing repository. Decisions live in their ADRs
under `docs/decisions/`, with embedded or durably referenced approval evidence.
The [component-binding ADR](decisions/ADR-0001-001-qualify-exact-component-combinations.md)
requires exact-source qualification and preserves independent component ownership.
Use existing Backplane records where applicable; introduce no new ledger. Released portable workflow delivery and exact-source qualification are recorded
in [the combination receipt](evidence/2026-11-15-adr-combination.md); configuration
alone does not establish native/model behavior.

GZ Lite owns one adopter update skill, `gzl-update`, delivered by the
`gzlite` plugin starting in 0.16.0. Generic
engineering and dependency-update skills remain upstream-owned. It owns opinionated
project policy, deterministic adoption tooling, configuration and provenance;
upstream plugins and adopting projects own their skills. See the
[structure contract](structure.md) and [migration guide](migration-0.3.md).

This repository is the shared policy alignment source for gz-skills and
Backplane; see [the consistency contract](versioning.md#ecosystem-policy-authority-and-consistency).
Those repositories retain local release execution and independent versions.
Backplane owns requirements tracking, labeling, backlog/release monitoring,
handoffs and [lite/heavy definitions](https://github.com/tvproductions/superpowers-backplane/blob/main/docs/superpowers-backplane/modes.md).
The template refers to those workflows without implementing a competing
lifecycle. Its own release records and session handoffs are ordinary project
records, not a generic lifecycle supplied to adopters. Neither companion must
install this template's bundle to consult its policy.

One bundle catalog tracks the starter plugin and three independently
maintained plugins. SP and
gz-skills are enabled by default; Backplane is an expected addition to the target
stack, pinned but deferred pending readiness and explicit adoption. Its two
native marketplace adapters refer to immutable upstream revisions; they do not
contain authored copies of those skill trees.

```text
Project AGENTS and domain authorities
  -> Starter outer loop: objective, scope, requirements, completion
     -> SP inner loop: development workflow
        <- gz-skills: supplemental engineering disciplines
     -> gz-skills: scoped engineering tasks where applicable
  -> project-owned operational skills
  -> existing backlog/handoff and evidence records; SP-BP deferred
```

The adoption helper uses Python with Pydantic Settings at its operator-input
boundary. `gzl` and `gzlite` dispatch the same commands. `configure --host` selects
Codex, Claude Code or OpenCode v2 project settings. `localize --host` repairs
brownfield activation independently of adoption/version migration; it reads
inherited Codex/Claude plugin identities and writes only project overrides.
Existing global installations remain untouched. It previews before writing,
checks all intended files before changing any, preserves unrelated TOML bytes
and existing AGENTS content, refuses conflicting managed files and discovery
copies, and never invokes a native install, remote model, or GitHub mutation.
Existing projects preserve their app layout during configuration, then reconcile
it with the required [Astral baseline](engineering/astral-alignment.md) through
reviewed refactoring or evidenced compatibility exceptions. Empty projects get the same minimal
configuration and entrypoint, rather than a speculative web or database stack.

Application dependency declarations, locks and settings remain project-owned.
The [configuration contract](project-configuration.md) permits additions,
extensions and reviewed overrides and separates shared baseline maintenance from
adopter updates. The helper preserves those files; it supplies no application
settings loader or automatic dependency merge.

`bundle.json` is desired composition. `.gzlite/bundle.lock.json` in an
adopter records selected sources. Neither is a runtime readiness receipt. Actual
loaded skills, native scope, trust, and conformance require a fresh host session.

`bundle.json` also owns the template's independent `template_version`. New
adopter records carry that label alongside the exact starter SHA; neither proves
a published release. The starter's package metadata mirrors its version without
binding an adopter's app version. See [versioning](versioning.md) for compatibility,
immutable release tags and preservation of legacy unversioned records.

FDAU supplies the primary precedent: portable disciplines, separate upstream
Superpowers, project adapters, domain rules, and independently inspectable
verification. Its older checkout/discovery surfaces are evidence, not instructions
to copy them over the native plugin installation contract.

Backplane's current skills companion and the proposed broader Python backplane
are different maturity targets. This starter supports the existing pinned package
without pretending the proposed requirements/traceability/release system has
shipped. gzkit remains a separate ecosystem; its ledger and lifecycle are not
imported here.

Project-specific constraints stay behind project seams. Public catalog and
starter changes must not carry real operational records, credentials, machine
paths, or sensitive source data. Examples and tests use invented fixtures only.

The starter writes an instructions fragment with direct workflow references.
From 0.16.0, configure declares the starter plugin for Claude and Codex.
The scoped OpenCode launcher exposes the same skill from the installed package.
Migrate and freshen retire earlier managed skill copies through reviewed
fingerprints and save local edits. The
read-only `backport` assessment supports an agent-led source mapping and verified
refactoring; it does not relocate app files or impose heavy-profile governance.

The starter owns the [Python engineering binding](engineering/python.md):
required runtime, idiom, tool, architecture and on-demand hygiene standards for
its non-gzkit projects. gz-skills retains portable discipline ownership. The policy is ordinary versioned documentation in `docs/engineering/`;
on-demand analysis utilities live in `tools/engineering/`. Read it from a reviewed
checkout or reconcile it into project-owned documentation with provenance.
Shared-versus-local utility ownership has not been established. Existing-project
adoption remains a preservation-first design task, not an automatic rewrite.

The starter owns its Python tool choices, including Ruff, Lizard and
[`gz-mindload` for the publisher](engineering/cognitive-integration.md),
and its periodic dependency freshness review. gz-skills and SP
remain portable and agnostic; SP-BP should be agnostic too. Backplane is still
expected and deferred. No upstream plugin policy or pin changes follow from
this preference. Each adopting project binds the portable workflows to its
reviewed tool choices and measurements.

Generic dependency maintenance is owned by gz-skills: authorized updates route
to `gzs-update-dependencies`, and dependency-risk assessments route to
`gzs-dependency-risk-audit`. This starter supplies release-family policy, project
bindings, bundle/catalog consistency and preservation requirements. It does not
add a parallel maintenance skill or generic freshness reporter. The selected
gz-skills maintenance skill supplies freshness-only assessment and template/plugin
inventory. The starter's mandatory
[completed-migration binding](baseline-policy.md#dependency-maintenance-means-completed-migration)
overrides older portable review-only defaults for this starter and every
adopter: maintenance and bare maintenance-skill invocations complete the most
current stable migration across families and verification. Only explicit
check/freshness/assessment/no-changes requests remain review-only. This policy
does not modify upstream workflows or unrelated consumers. Starter bindings
preserve approved Python policy over upstream profile defaults; no setup
invocation or profile selection follows from changing the bundle pin.

Scheduled dependency scans and update PRs are permitted for this repository's
standard and X-Plane baselines under the
[scanning contract](baseline-policy.md#scheduled-dependency-scanning). They do
not replace compatibility review or gz-skills' maintenance workflows. Adopters
choose their own update sources and timing; no scanning service is installed by
the adoption helper.
