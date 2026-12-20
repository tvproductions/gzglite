# GZ Lite

gzlite 0.14.0 is the continuation of GZ Starter. The distribution and CLI are
`gzlite`. The `gz-starter` and `skills-first-starter` commands remain available as
bridge aliases. Existing adopters use the
[migration guide](docs/migrating-from-gz-starter.md) to move to `.gzlite/` and
the `gzl-update` skill.

Starting with 0.16.0, GZ Lite supplies `gzl-update` through its own plugin on
Claude Code and Codex, and through the scoped OpenCode launcher. Earlier
managed copies retire through the reviewed adopter preview.

See shipped changes in the [changelog](CHANGELOG.md) and future milestones in
the [roadmap](ROADMAP.md).

A reusable, project-scoped starting point for **Superpowers + Superpowers Backplane + gz-skills**,
with room for each application's own operational skills and supporting code. Built for work and personal projects under `tvproductions`.

Use **GZ Lite** for `gzlite`. The `gzl` and `gzlite` commands are synonyms.
In conversation, **GZ Starter**, **starter** and
**starter template** also refer to GZ Lite. "Update the starter" requests a
template migration. "Check the starter template" requests a review. Use
canonical names in commands and source records. See [template updates](docs/updating.md).

> **MANDATORY FOR EVERY ADOPTER: dependency maintenance means completed migration.**
> Maintenance requests and a bare `gzs-update-dependencies` invocation MUST migrate
> every in-scope dependency and tool to its **most current stable version**, including
> newer families, and complete verification. Do not stop at a review or offer to
> apply. Review-only requires an explicit check, assessment or no-changes request.
> See the [mandatory maintenance contract](docs/baseline-policy.md#dependency-maintenance-means-completed-migration).

Its primary purpose is consistent engineering across the maintainer's own
projects. It deliberately records personal, strict design and tooling choices;
usefulness to other adopters is welcome, rather than a reason to dilute them.

This repository is the bundle catalog, adoption tool, and guidance home.

The starter supports central uv workspaces: shared tool settings live in the root
`pyproject.toml`, with one root lock/environment and package metadata in members.
[Risk-based verification](docs/engineering/verification-policy.md) keeps local
checks proportional to the diff and affected owners, reserves full gates for
integration/broad risk, and rejects ceremonial test growth. Session startup
checks dependency freshness; separately authorized maintenance performs updates.
These rules are carried in the generated adopter instructions in 0.10.0.

Both lanes follow the [ADR policy](docs/engineering/architectural-decisions.md)
through [immutable-source or repository-local access](docs/adoption.md#architectural-decision-policy-access).

GZ Lite is the [policy alignment source](docs/versioning.md#ecosystem-policy-authority-and-consistency)
for the maintainer's gz-skills and Backplane repositories. Backplane owns
[lite/heavy modes](https://github.com/tvproductions/superpowers-backplane/blob/main/docs/superpowers-backplane/modes.md),
requirements tracking, labeling and backlog and release monitoring.
The template refers to those workflows; it does not implement them.

The publisher's 0.27.0 measurement met the cognitive complexity ceiling of
15. Each adopter qualifies its own runtime and source scope under the
[cognitive policy](docs/engineering/cognitive-integration.md).
[Publisher verification](docs/handoffs/2026-12-17-mandatory-adopter-naming-layout-handoff.md#0270-release-rehearsal)

**This is currently a Python-only template**, for both lite and full/heavy
adoption. Other language baselines, likely including Go, are future work and
are not supported adoption targets yet. Python's policies do not implicitly
define requirements for a future language baseline.

Future guidance will distinguish language, execution/deployment environment and
application type: CLIs, TUIs, web apps and desktop apps. Each supported target
will need explicit requirements and verification extending the shared foundation.
Current CLI guidance does not certify all of those future combinations.

Python projects must meet the [Astral alignment contract](docs/engineering/astral-alignment.md):
`src/` packaging, uv-managed locked execution, centralized Python configuration,
installed-artifact verification and aligned local/hook/CI checks. Adopters should
expect to refactor nonconforming projects; existing layout alone is not an exemption.
Use the [Astral acceptance record](docs/engineering/astral-acceptance.md) and
[worked application/library/workspace migrations](docs/engineering/astral-migrations.md)
to prove the result, including effective configuration and clean installed behavior.
**The starter owns one template-update skill.** Upstream plugins supply
the other engineering skills;
the starter supplies opinionated policy, deterministic configuration and provenance.
Adopters own update review and project operational skills. See the
[repository structure and ownership contract](docs/structure.md). It is
not another development lifecycle or an application framework. Existing projects
can adopt it without replacing their architecture. **xplane-fdau is the primary
reference implementation**, not a template whose domain rules should be copied.

The starter reinforces and highlights the behaviors supplied by gz-skills so
adopters understand the emphasis: keep runtime/dependency choices current through
`gzs-update-dependencies`, use Python-specific workflows for idiomatic code and
portability, and apply them under the project's adopted engineering policy.

The [adopter baseline policy](docs/baseline-policy.md) states allowed version
ranges and tool-selection rules. This checkout's exact pins describe a verified
execution environment; adopters maintain their own current verified selections
within policy. Review policy changes separately from pin refreshes.
Code must also follow relevant idioms and advances of its selected Python family;
a current runtime alone does not satisfy the baseline. Apply the policy through
SP/gz-skills workflows using the [verified Python skill mapping](docs/gz-skills-python.md)
and report gaps in their version-specific review coverage.

**SP-BP is an expected addition to the target SP + SP-BP + gz-skills stack,
but is not ready for normal adoption.** It remains cataloged and pinned for
future work, but the helper explicitly disables it and the default installation
steps omit it. Keep your existing project workflow. This starter does
not supply the missing Backplane implementation or certify the combined stack.

For current SP and gz-skills versions, follow
[checking and adopting upstream updates](docs/adoption.md#getting-current-sp-and-gz-skills).
The bundled pins are a reproducible baseline, not a promise to track latest.

Adopters can add dependencies, extend configuration and select reviewed overrides.
Use `pyproject.toml` or a project-owned `settings.json` for application settings;
Python dependencies still belong in `pyproject.toml` with a project-owned lock.
See [configuration and baseline maintenance](docs/project-configuration.md) for
ownership, freshness review and the helper's current preservation limits.
Adopters maintain the template, SP, SP-BP and gz-skills independently using
[stack maintenance](docs/adoption.md#maintaining-the-adopted-stack), including
tracking SP-BP readiness while it remains disabled.

This checkout configures weekly Dependabot update PRs for its standard Python
project, a separately locked [X-Plane/XPPython3 tool baseline](baselines/xplane/),
and GitHub Actions. See [coverage and remaining manual review](docs/engineering/dependabot.md).
Hosted scans require observation after merge; local configuration does not prove
operation or embedded-host compatibility. Adopters choose starter updates,
independent upstream updates or both, and their own update timing.

## Agent: start here

The template has its own version, independent of its plugins and adopter apps.
`bundle.json` owns `template_version`. `gzlite version` reports it, and new
adoption records both version and full commit SHA. See
[versioning and release policy](docs/versioning.md) and [changelog](CHANGELOG.md).
Start with the [adoption workflow](docs/adoption-workflow.md) to select the
greenfield, brownfield first-adoption, or upgrade procedure.
Verify a published tag and exact commit before adoption; a metadata value
alone is not proof of a release.

Read the target project's `AGENTS.md` and linked authorities, then read
[the adoption workflow](docs/adoption-workflow.md). Identify which path the
user requested before changing files:

| User's goal | Entry |
| --- | --- |
| Adopt into an existing project | [Brownfield first adoption](docs/adoption-0.5.md#brownfield-first-adoption-into-a-working-product) |
| Update an existing adoption | [Template update and rollback](docs/updating.md#canonical-sequence) |
| Backport a preferred structure | [Structure mapping guide](docs/backport.md); make useful changes incrementally |
| Start a new project | [Use this template](https://github.com/tvproductions/gzlite/generate), then adapt the copied starter material to the product |
| Use an already adopted project | Starter outer loop; SP inner development loop; gz-skills supplemental; project-owned skills for domain operations |

**Starter is the outer loop, SP is the inner loop, and gz-skills is supplemental.**
The starter frames the objective, authorized scope, project requirements and
completion conditions, selects the work and assesses overall fulfillment. SP
supplies the development workflow; gz-skills adds specific engineering disciplines
where needed. The starter enhances SP through project context and requirements.
Project operations use project-owned skills. See the
[composition and ownership model](docs/architecture.md#outer-loop-inner-loop-and-supplemental-disciplines).

This checkout enables native SP and gz-skills development workflows and exposes
its own update skill for adopter work. See
[native development skills](docs/structure.md#native-development-skills) for
setup, invocation and the boundary against self-adoption.

## Quick start: an existing or empty project

Use the **gzlite** repository, distribution and command. Select a
[published release](https://github.com/tvproductions/gzlite/releases).
Use 0.15.0 or later for `AGENTS-gzlite.MD`. The `gz-starter` and
`skills-first-starter` commands remain bridge aliases.

The configuration helper requires uv >=0.13.5, Python 3.14, and Git. Use `gh`
to verify published release metadata. Follow the native instructions for your
selected host. The adopter verifier uses the optional `verification` extra.

uv uses a minimum-only compatibility requirement; local and hosted versions
need not match CI's selected 0.14.0. See the
[uv policy](docs/baseline-policy.md#uv-executable-compatibility).

Baseline tools use their latest stable release across tool families, with exact
pins after verification. Explicit Python/host runtime families remain distinct;
an older tool family is not a freshness exemption. Adopters stay current within Python 3.14.x,
or host-compatible 3.12.x for XPPython3-bound code. Use Astral
`python-build-standalone` CPython for project-selected runtimes.
See the [distribution policy](docs/baseline-policy.md#python-distribution).
This starter's execution pin is 3.14.11 (checked December 9, 2026).
Adopters select and verify their own current patch.
For uv releases that predate the managed 3.14.11 download list, use the
[pinned Astral metadata](docs/project-configuration.md#provision-managed-cpython-31411).
Recheck at setup/adoption and scoped maintenance;
an installed older patch is not a freshness check. See the
[baseline rule](docs/engineering/python.md#latest-stable-within-the-selected-family).

```bash
git clone --branch RELEASE_TAG https://github.com/tvproductions/gzlite.git
cd gzlite
uv run --locked gzlite validate
```

Replace `RELEASE_TAG` with the selected tag. Follow the
[release verification steps](docs/migrating-from-gz-starter.md#verify-the-release-and-preview-the-move)
and use the full verified SHA when configuring a project.

GZ Lite writes adopter state under `.gzlite/`. For `.skills-first/` or
`.gz-starter/` state, follow the [adopter migration guide](docs/migrating-from-gz-starter.md).

1. For a new or unadopted Python project, start with the
   [adoption requirements](docs/adoption-workflow.md#shared-requirements).
   For an existing adopter, use the [migration and update guide](docs/migrating-from-gz-starter.md).
2. For first adoption, [preview, apply, and check the managed files](docs/adoption-workflow.md#apply-project-configuration)
   for Codex, Claude Code, or OpenCode. Review and link the generated `AGENTS-gzlite.MD`
   from an existing `AGENTS.md`.
3. Follow [native installation and discovery](docs/adoption.md#repository-owned-installation-and-brownfield-repair)
   and record an explicit lite/heavy selection. Use `localize` for inherited
   activation repair. Native installation and activation are project-scoped.
4. For single-project CPython 3.14, [wire `gzlite verify` into the unittest hook](docs/adoption-workflow.md#configure-the-adopter-verifier).
   Exercise the project gates and record [adoption and release acceptance](docs/adoption-0.5.md#acceptance-and-release-record-required-not-inferred).

See the [command reference](docs/adoption-workflow.md#skills-and-executable-tools)
for the division between skills, the CLI, and project-owned reviews.

You can also [use this repository as a GitHub template](https://github.com/tvproductions/gzlite/generate),
then configure your new checkout from a separate, reviewed starter checkout.
A generated repository inherits the starter files; simplify it for your product
rather than turning this scaffolding into runtime dependencies. Running the copied
helper inside an adopting repo requires an explicit published `--starter-ref`;
the default refuses to mistake an adopting repo commit for a starter revision.

## Backporting an existing project

```bash
uv run --locked gzlite backport --project /path/to/your-project
```

This read-only assessment suggests responsibilities to map onto existing material.
It does not move code or read operational record contents. Use
[backport guidance](docs/backport.md) to build a concrete mapping and apply useful
changes in small verified steps. Preserve current backlog practice while SP-BP
is deferred.

The [adopter instructions](templates/AGENTS-gzlite.MD) provide direct
workflow routing and maintenance obligations. gz-skills supplies `gzs-router`
for its own catalog, including the released Pythonic pattern review/apply pair.
Profile setup remains a separate explicit adopter choice. Existing adopters
reconcile retired starter skill copies using the [migration guide](docs/migration-0.3.md).

## This checkout's bundle

See [bundle.json](bundle.json) for this checkout's exact releases and commit
SHAs. Both native catalogs mirror those pins. For a published template, use
the bundle from its tag.

| Component | Owns |
|---|---|
| [Superpowers](https://github.com/obra/superpowers) | Feature design, plans, implementation, review |
| [Superpowers Backplane](https://github.com/tvproductions/superpowers-backplane), disabled by default | GitHub-backed project workflows |
| [gz-skills](https://github.com/tvproductions/gz-skills) | Portable engineering disciplines |
| Your app | Operational workflows, domain rules, code, evidence |

Verify actual installed revisions and fresh-session discovery for the selected
host. Review active Superpowers and gz-skills independently of deferred
Backplane. The starter does not invoke setup or
select a lite/heavy profile. Explicit selection is required before adoption is
complete; both lanes meet the same Python foundation and required adoption/release
analysis. Heavy retains deferred Backplane in its intended stack.
Approved starter Python policy takes precedence
over upstream profile defaults, including Python 3.14 and retired-tool choices.

## Current scope

- Implemented: immutable bundle catalogs, Codex/Claude/OpenCode v2 project configuration, preview,
  idempotent adoption, conflict preservation, status, project instructions,
  read-only backport assessment, and automated tests.
- Native qualification covers CLI harnesses and tools.
- Claude Code: project-scoped installation and fresh-session discovery pass
  on macOS CLI 2.1.351, with `--add-dir` for discovery from a nested directory.
  [Qualification](docs/evidence/2026-12-17-claude-code-project-discovery.md)
- OpenCode v2: pinned SP/gz-skills package adapters load from project configuration
  on 2.2.0. Backplane remains disabled/deferred; no combined-stack claim follows.
- Antigravity CLI: an opt-in workspace pilot can load the adopter's pinned
  Superpowers and gz-skills sources. Discovery was verified on macOS ARM64
  with CLI 1.6.1. [Workspace setup and verification](docs/adoption.md#antigravity-cli-workspace)
- Fresh-session Windows Codex CLI discovery has a [v0.4.0 acceptance receipt](docs/evidence/2026-10-18-codex-discovery-verified.md),
  including pinned skill bytes and an outside-project control. Other CLI
  harnesses and Backplane conformance require their own runtime evidence.
- No GitHub issue mutation, app migration, global installation, scheduling,
  autonomous jobs, or release publication occurs through `starter.py`.

See [architecture](docs/architecture.md), [adoption](docs/adoption.md), and
[roadmap](ROADMAP.md) for the boundary and remaining work.

## Checks

For everyday work, commit with normal hooks. The unittest hook combines the
checks for affected owners and uses smoke tests for other inputs.
Use [focused checks for bounded dependency updates](docs/engineering/verification-policy.md#verify-dependency-and-tool-updates).
CI runs the [full gate](docs/engineering/verification-policy.md#starter-checkout-gates)
on integration. Run it locally when required evidence is unavailable from CI
or a release gate must pass before a push.

```bash
uv sync --locked --all-groups --extra verification
GZLITE_FULL_TESTS=1 uv run --locked pre-commit run --all-files
uv run --locked gzlite validate
uv build --no-sources
uv run --locked python tools/verify_distribution.py
```

The full gate runs the suite once with locked `unittest-parallel`. The tool uses
Pydantic Settings for its operator inputs. The publisher and both adopter lanes
follow the [mandatory typed settings contract](docs/project-configuration.md#required-typed-settings-boundary).
Verification fails without a valid `settings.json`. Run
`uv run --locked gzl runtime-settings verify --project .` to check the file and
the declared application loader.
Non-gzkit projects started from this
starter carry its required Python engineering standards: uv-managed, pinned
Python 3.14; Ruff check/format, ty, unittest and pre-commit; current idioms;
stdlib-first code and explicit domain/adapter boundaries. See the versioned
[Python engineering policy](docs/engineering/python.md), including the
XPPython3 version exception and on-demand hygiene selections: Ruff C901 plus
cognitive scoring at ceiling 15 and Lizard (retiring Xenon and Radon),
Interrogate, Vulture, Bandit, Coverage.py, Cosmic Ray, deptry, pip-audit and
Import Linter, plus cohesion for adopter class cohesion analysis. These selections
form an adopter minimum standard, independent of the starter helper's own needs.
Adopters own cohesion pins and runtime verification. These deeper checks stay
outside routine hooks and routine CI. Complexipy is retained only to reproduce
its qualification defect. The publisher uses `gz-mindload` on managed
Python 3.14. Standalone Python 3.12 and embedded XPPython3 qualification
remain [deferred](docs/engineering/cognitive-integration.md#completion-still-required).

The starter packages its helper under `src/gzlite/`, uses uv_build,
and pins Ruff, ty and pre-commit in its dev group. The approved four routine hooks
run the same locked commands locally and in CI. Install them in a development
checkout with `uv run --locked pre-commit install`. The old `uv run starter.py`
launcher remains available. Use `uv run --locked gzlite` in current commands.
Regenerate wheel resources with `uv run --locked python tools/package_resources.py`
after changing the bundle, publisher `settings.json`, either catalog, either plugin manifest, instructions
template, update skill or architectural-decision policy. Tests check their
agreement. Wheels require explicit published `--starter-ref` for
configuration because an installed environment has no starter Git provenance.

Cosmic Ray 8.7.0 now has a bounded Windows/Python 3.14.8 synthetic unittest
proof, with killed/surviving mutants and explicit failed-baseline, timeout and
launch-error controls. Its baseline CLI can return zero for a launch error;
inspect structured outcomes as described in [the compatibility evidence](docs/evidence/2026-10-18-cosmic-ray.md).
Other deeper-tool gaps remain outstanding. The configuration helper writes an instructions fragment;
read the full Python policy from a reviewed starter checkout or reconcile it into
project-owned documentation with provenance. Supporting analysis utilities live
in `tools/engineering/`. Shared/local utility ownership still requires a design
decision. Existing Python adopters must reconcile the Astral baseline through
reviewed refactoring or evidenced compatibility exceptions. Preserve public contracts
and numeric thresholds; do not transplant another project's gates.

## Attribution and license

Original starter code and documentation are MIT licensed. Referenced projects
retain their own licenses and owners. The catalogs point to upstream sources;
this repository does not redistribute upstream skills. See [NOTICE](NOTICE).
