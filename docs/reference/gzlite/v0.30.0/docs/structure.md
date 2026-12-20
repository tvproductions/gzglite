# Skill ownership and template maintenance

[Application foundations](engineering/application-foundations.md) and
[project configuration](project-configuration.md) own runtime guidance.
examples/application_foundations is an invented project-owned dev fixture,
sharing the root lock/environment and tool configuration, with separate package
metadata and clean installed-artifact proof. It ships in the source distribution,
not as a starter runtime dependency. Tests remain in the root tests directory.
Portable workflows stay upstream-owned; this adds no generic local skill.

GZ Lite distributes **one adopter update skill**, `gzl-update`. Version 0.6
introduced its predecessor `update-gz-template` under the exception to the
former zero-skills rule. Published 0.5.0 remains skill-free.
Generic engineering, dependency maintenance and project operations remain
upstream- or project-owned. The starter selects and binds
the SP + SP-BP + gz-skills stack through versioned configuration, project
instructions and documentation. SP-BP remains expected, deferred and disabled
until readiness and explicit adoption. Project operational skills remain
project-owned.

The starter reinforces and highlights upstream behaviors so adopters understand
which practices matter here. **Starter is the outer loop, SP is the inner loop,
and gz-skills is supplemental.** The starter supplies the objective, scope,
project requirements and completion assessment around SP's development workflow.
gz-skills adds distinct engineering disciplines as needed. The
[architecture guide](architecture.md#outer-loop-inner-loop-and-supplemental-disciplines)
defines this composition and its ownership boundaries.

The narrow ownership boundary does not make this a neutral template. The
starter deliberately selects uv-managed Python 3.14 (3.12 for XPPython3-bound
code), Astral's Ruff and ty,
unittest and the approved pre-commit checks. Exact verified pins, selected
release families, lockfiles and aligned local/CI targets make dependency choices
reproducible. See [Python policy](engineering/python.md) and the
[configuration contract](project-configuration.md). The required
[Astral contract](engineering/astral-alignment.md) adds `src/` packaging,
centralized Python configuration and necessary adopter refactoring. Pinned ty,
pre-commit and stricter reviewed Ruff rules are configured in this starter;
each adopter must establish its own enforcement and artifact verification.

| Location | Responsibility |
| --- | --- |
| `bundle.json` and native marketplace catalogs | Independent upstream identities, immutable component pins and default activation |
| `src/gzlite/` | Installed helper package, CLI and generated wheel resources |
| `starter.py` | Compatibility launcher for the installed helper |
| `templates/AGENTS-gzlite.MD` | Adopter instructions: workflow routing, baseline policy and maintenance obligations |
| `docs/adoption-workflow.md` and `docs/adoption.md` | Adoption procedure and host verification |
| `docs/baseline-policy.md` | Adopter allowed ranges, selection rules and documented constraint reasons |
| `docs/gz-skills-python.md` | Verified upstream Python workflow coverage and project-policy precedence |
| `docs/engineering/` | Python requirements, version-aware design and analyzer contracts |
| `docs/engineering/architectural-decisions.md` and `docs/decisions/` | Mandatory ADR policy and self-contained architectural decisions/approval provenance; indexes are optional lookup aids |
| `tools/engineering/` | Explicit on-demand analysis utilities and their CLI tests |
| `docs/versioning.md` and `CHANGELOG.md` | Template compatibility, release identity and adopter impact |

The approved source is `plugins/gzlite/skills/gzl-update/SKILL.md`, with a
checked wheel-resource copy. From 0.16.0, configure writes host configuration,
provenance and instructions, and declares the starter plugin for Codex and
Claude. Native managers install plugins separately. The scoped OpenCode
launcher reads the packaged skill. Migrate and freshen save edits when
retiring earlier managed skill copies. Existing app skills
and instructions are preserved, and no lite/heavy profile is inferred. Explicit
selection is required before completed adoption. See the
[greenfield/brownfield runbook](adoption-0.5.md); policy acceptance remains a
project-owned review obligation rather than a helper readiness claim.

Project instructions carry the starter's outer-loop context into SP and select
supplemental engineering skills through gz-skills `gzs-router`.
Generic maintenance stays in gz-skills `gzs-update-dependencies`;
dependency-risk review stays in `gzs-dependency-risk-audit`. This repository owns
the policy binding and adoption helper, not another skill catalog or generic
dependency updater. Supporting utilities remain ordinary tooling, not skills.

The [baseline policy](baseline-policy.md#code-must-follow-its-python-version)
also requires code to observe relevant idioms and advances of its Python family.
gz-skills owns reusable engineering workflows; the starter sets the runtime and
assessment requirement. That dependency is explicit and versioned. The pinned
Pythonic-pattern skills provide partial coverage, not a complete version audit;
missing capability stays visible rather than becoming another starter skill.

## Native development skills

Qualify native integrations through their CLI harnesses and tools. Use fresh
sessions to verify installed revisions, skill discovery and invocation, and
repository scope. Desktop picker and invocation checks are outside the
qualification scope.

The wheel mirrors the bundle, publisher `settings.json`, both catalogs, both plugin manifests, the
instructions fragment, the update skill and its Codex picker metadata, and
the architectural-decision policy.
Configure supports `--adr-policy link|local`; local mode writes the policy under
`.gzlite/` with provenance in the existing bundle lock. Preserve local
edits through the canonical update/reconciliation route. A copied policy is
ordinary documentation, not another skill or a qualification receipt.

This starter uses the upstream development workflows through its checked-in
`.codex/config.toml`, `.claude/settings.json` and `opencode.json`. The trusted
Codex and Claude project settings enable gzlite, Superpowers and gz-skills.
The project settings suppress alternate sources, including the inherited
`gz-skills@superpowers-backplane` activation in Codex, and keep Backplane
disabled. User defaults and unrelated projects retain their settings.

Codex selects the published 0.20.0 catalog at
`f96c1af578ea826b1eb9cb60d5d136af9e44d00f`. Claude selects the published
0.16.0 catalog at `887d5363f44fbb33043138f9a5c347e6b5829705`. Both published
catalogs select SP 7.0.2 and gz-skills 0.15.1, with Backplane 0.4.0 disabled.
The [development bundle](../bundle.json) and [OpenCode source pin](../opencode.json)
declare the current component sources. Verify native discovery for the selected
catalog separately.
On December 9, 2026, fresh Codex CLI 0.175.0 found 37 enabled
skills from the pinned catalog at the checkout root and in `src/`, including
one `gzlite:gzl-update`. The outside control stayed unchanged.
[Published catalog verification](evidence/2026-12-09-codex-0.20.0-catalog.md#publisher-rebind-after-dependency-maintenance)
The [November 19 evaluation](evidence/2026-11-19-instruction-discipline-evaluation.md)
records actual duplicate Superpowers discovery, project-only `localize` repair
and fresh root/src/outside lookup controls on Codex CLI 0.170.0.
Each release gets its own marketplace name, so the new revision can coexist
with older adopter caches. The publisher config names the verified release
explicitly.
When reviewing a new publisher binding, use a disposable checkout and a trusted
isolated Codex profile. Keep the current project config while you prepare the
candidate with invocation-only config and the named marketplace refresh.
Check the exact marketplace and installed plugin revisions and confirm native
discovery from the candidate. Apply the candidate config in the disposable
checkout, then verify fresh root and nested discovery and the outside control.
Keep the prior config for rollback until the check passes. Record this evidence
before accepting a tracked publisher rebind. Follow [ADR-0011](decisions/ADR-0011-001-verify-codex-before-accepting-a-migrated-binding.md).
A relative local marketplace
source of `.` failed when launching the CLI from `src/` on the verified host;
the pinned Git source works from both locations without machine-specific paths.

The `gzlite` plugin exposes the canonical update skill on Codex and Claude.
Use the scoped launcher for OpenCode. Invoke the skill with an explicitly
identified adopter project. The publisher uses these development bindings
without a self-adoption record.

In a trusted checkout, inspect native state:

```bash
codex plugin marketplace list --json
codex plugin list --json
```

If Codex reports a missing manifest, match the marketplace name, canonical
source and full SHA in `.codex/config.toml` against the published tag.
Refresh only that existing snapshot once. Preserve pins and enablement.
For the publisher's current selection use

```bash
codex plugin marketplace upgrade gzlite-0-20-0 --json
codex plugin marketplace list --json
```

Verify fresh root and nested skill paths and the outside control. If the
current session still omits a verified skill, read its project-selected
`SKILL.md` directly and report the session gap. If verification fails,
report the exact failure and use the documented fallback.

[Checkout-local activation](adoption.md#checkout-local-codex-activation)
requires explicit opt-in. Keep this publisher on the tracked binding until
two independent machines pass [qualification](superpowers/specs/2026-12-13-codex-local-activation-design.md#acceptance)
and the maintainer approves a coordinated cutover with recovery on every
checkout. [ADR-0016](decisions/ADR-0016-001-separate-codex-activation-from-git.md)

Native runtime resolution can materialize the configured plugins in its shared
download cache while registration and activation stay project-owned. Follow
[adoption guidance](adoption.md#codex); do not run unscoped install/marketplace-add
commands that change user defaults. If project-scoped resolution fails, report
discovery as pending instead of installing globally or at user scope.

Start a fresh Codex CLI project session and use `/skills` to check discovery.
Invoke `gzlite:gzl-update` with `$`. See
[official skill discovery and invocation](https://learn.chatgpt.com/docs/build-skills).
Verify actual names, source paths and enablement; a config file alone is not
proof. The [October 31 receipt](evidence/2026-10-31-native-development-skills.md)
records native macOS CLI discovery.
The [three-host receipt](evidence/2026-10-31-three-host-repo-scope.md) records
the later Claude/OpenCode installations and brownfield repair. Existing global
copies remain installed; project configuration owns effective selection and
activation. Use `localize --host` for scope repair, not a global uninstall.

## Maintenance ownership

The starter maintainer publishes reviewed baseline changes and describes their
adopter impact. Each adopter must check template releases, upstream components,
runtime/tool versions and baseline-policy changes at adoption, scoped upgrades
and quarterly on-demand maintenance. Record evidence, adopt/defer decisions,
exceptions and revisit conditions in the project's existing authority.

Adopters choose starter updates, independent upstream updates or both, and their
own update timing. The starter permits scheduled scans and reviewed update PRs
for both standard and X-Plane dependency baselines under the
[scanning contract](baseline-policy.md#scheduled-dependency-scanning). This does
not install a scanning service or impose a schedule in adopting projects.

The [completed-migration binding](baseline-policy.md#dependency-maintenance-means-completed-migration)
requires the starter and every adopter to fully migrate the requested maintenance
scope to the most current stable dependencies/tools, including newer stable
families, and verify it. A bare `gzs-update-dependencies` invocation uses update
mode, overriding its portable review-only default here. Do not stop at a review
or offer to apply; only explicit check/freshness/assessment/no-changes requests
are review-only. Preserve exact pins after verification; Python stays within its
N-1 or evidenced embedded-host family. Review tool-family compatibility and adapt
integration during the authorized migration; retain older selections only for
demonstrated incompatibility with owned and dated exception evidence. An exact
patch records a verified run, not a permanent adopter baseline. Adopters reconcile template changes against their own app dependencies, overrides,
instructions and native manager state. New template guidance neither silently
waives existing requirements nor automatically migrates a project. Follow
[stack maintenance](adoption.md#maintaining-the-adopted-stack).

## Design precedents

These precedents support the separation of policy, template provenance and
consumer-managed updates; they do not explicitly prescribe zero agent skills.

- [AGENTS.md](https://agents.md/) puts project conventions, build steps and test
  instructions in ordinary agent-facing Markdown.
- [Cruft](https://cruft.github.io/cruft/) records the template commit in a project
  and uses a separate tool for checking and reviewing updates.
- [Copier](https://copier.readthedocs.io/en/stable/updating/) separates template
  evolution from consumer changes and requires reconciliation of conflicts.
- [NIST's Python template](https://pages.nist.gov/cookiecutter-nist-python/)
  selects an opinionated tooling baseline and delegates template updates to
  Copier or Cruft. Its [update guidance](https://pages.nist.gov/cookiecutter-nist-python/ci.html)
  describes update PRs in the consuming repository.

Our application of those precedents is one template-specific update entry with explicit
policy and adopter-owned review. Their tool choices and scheduling mechanisms
are not adopted here. Existing adopters use the [0.3 migration guide](migration-0.3.md).
