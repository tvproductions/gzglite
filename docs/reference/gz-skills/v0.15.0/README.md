# gz-skills

`gz-skills` is the canonical library for portable GovZero agent skills:
workflows that should behave consistently across projects without belonging to
one project's architecture, runtime, vendor, or agent harness.

## How work proceeds

Start with the outcome: “Fix this failure,” “Update dependencies,” “Review this
change,” or “Commit and push this work.” The agent selects the appropriate
workflow, loads its instructions and completes the authorized task and
verification. You do not need to invoke each internal step. A question asking
which skill to use receives guidance without executing the recommendation.

| Available capabilities | How work proceeds |
| --- | --- |
| gz-skills independently present | Use the relevant standalone discipline and the project's normal development practices. Complete a bounded task without requiring another plugin. |
| gz-skills alongside Superpowers | Follow the installed Superpowers development process. Add GovZero maintenance, analysis, verification or publication disciplines for distinct supporting needs, then continue under the same owner. |

An active project workflow retains its approvals, state, gates and release or
handoff ownership in either case. Avoid running a second plan, debugger, review
or verification sequence over the same unchanged work. These capability cases
do not select lite/heavy or establish integrated heavy readiness.

The [adopter workflow guide](skills/gzs-router/references/workflows.md) explains
typical requests, decision points, expected results and completion. It ships
with `gzs-router`, so agents can read it from an installed plugin or snapshot.
If automatic selection has not been verified in your harness, ask the agent to
use `gzs-router` for your task through its native skill picker/loading mechanism.
Installing a plugin alone does not prove session-start activation. The guide
also supplies an optional entry rule for the adopter's own project instructions.

## Skill catalog

The catalog contains twenty-one workflows distilled primarily from `gzkit`, with
corroborating implementations from other `tvproductions` repositories:

- `gzs-agent-context-diet`
- `gzs-architectural-decisions`
- `gzs-change-review`
- `gzs-cross-platform`
- `gzs-dependency-risk-audit`
- `gzs-git-sync`
- `gzs-hexagonal-architecture-audit`
- `gzs-intent-audit`
- `gzs-plan-audit`
- `gzs-project-setup`
- `gzs-idiomatic-pattern-apply`
- `gzs-idiomatic-pattern-detect`
- `gzs-quality-gate`
- `gzs-release`
- `gzs-repository-hygiene`
- `gzs-root-cause-debugging`
- `gzs-router`
- `gzs-session-handoff`
- `gzs-tech-debt-review`
- `gzs-test-driven-change`
- `gzs-update-dependencies`

The extraction evidence and the broader review are in
[`docs/origins.md`](docs/origins.md) and
[`docs/catalog-audit-2026-08-23.md`](docs/catalog-audit-2026-08-23.md).
The packaging comparison with Superpowers and Matt Pocock is in
[`docs/research/skills-library-packaging-methodology.md`](docs/research/skills-library-packaging-methodology.md).
The preserved raw-name summary and user-owned candidate ledger are under
[`docs/inventory/`](docs/inventory/), and the one-by-one review queue is
[`docs/review/README.md`](docs/review/README.md).
Release-facing changes are maintained in [`CHANGELOG.md`](CHANGELOG.md).
The published bundle is [0.14.0](docs/evidence/2026-11-21-0.14.0-release.md). This checkout prepares 0.15.0. The skill list above describes the candidate. See [Unreleased](CHANGELOG.md#unreleased) for the migration and [release scope](docs/roadmap.md) for remaining gates.

## Release management

The 0.8.0 bundle adds `gzs-release` for explicit version recommendations,
release preparation and authorized publication with remote verification. It
follows the consumer's release policy and active orchestrator; it adds no
language, host or lifecycle requirement. `gzs-git-sync` handles ordinary
commit/push save points and, from 0.11.0, follows pending versions through the
owning release procedure when publication authority is established. The release
adds the skill to the tagged canonical
catalog. Native installation and fresh-session workflow execution are separate acceptance evidence.

For this repository's own releases, [the policy binding](docs/release-policy.md)
adopts GZ Lite as the authoritative alignment source, including
new PRDs for future major releases and recurring source consistency checks.
[Backplane owns lite/heavy mode definitions](https://github.com/tvproductions/superpowers-backplane/blob/main/docs/superpowers-backplane/modes.md)
and product continuity. Setup records an explicit choice; it does
not establish Backplane readiness. Portable skills still follow consumer policy.

## Python-version-aware workflows

Release 0.7.0 reinforces project-policy obedience in the existing Python
pattern detect/apply, portability, setup and dependency-update skills. Runtime
signals are resolved from `.python-version`, then `pyproject.toml`, then `.venv`,
with selected patch, support range and installed observation kept distinct.
Relevant idioms, stdlib advances and deprecations are assessed within the task's
scope. The consumer owns its Python family and engineering policy; this release
adds no universal runtime choice or comprehensive modernization audit.

## Catalog expansion history

The `0.3.0` release promotes `gzs-change-review`,
`gzs-dependency-risk-audit`, and `gzs-test-driven-change`. They remain
horizontal disciplines that respect project-owned workflows. Their contracts,
boundaries, and promotion
record are described in [`docs/roadmap.md`](docs/roadmap.md).

## Boundary

This repository owns reusable workflow intent, completion criteria, safety
invariants and language-specific references. Tier packages own deterministic operations. It does not own a consuming project's commands, quality policy, branch
policy, or generated harness mirrors.

The `gzs-` prefix identifies skills whose canonical source and release contract
belong to this repository. Project-local skills use a project or domain prefix;
third-party skills retain their upstream names.

- This ecosystem is a lightweight alternative/cousin to `gzkit`, with no
  designed interoperability, shared runtime or command dependency. A project with
  `.gzkit/` must not initialize `.gz-skills/`; choose one ecosystem.
- `gz-skills` owns portable horizontal disciplines and project profile setup;
  it does not provide a central project lifecycle.
- An active project-owned workflow takes precedence. It may compose a `gzs-*`
  primitive, but the primitive must not bypass its stages, gates, state, locks,
  receipts, or human decisions.
- A consuming project owns its `AGENTS.md`, verification commands, and any local
  adaptation of a skill.
- `.agents/skills`, `.claude/skills`, `.codex/skills`, and `.github/skills`
  are installation surfaces, not authored copies here.

## Project profile

For an adopting repository, use `$gzs-project-setup` after enabling this plugin
for the project. The skill uses the project's tier command or its documented manual fallback to check for `.gzkit/` and initialize
`.gz-skills/settings.json` with `schema_version: 1` and a pending `profile`.
The skill asks whether the project uses `lite` or `heavy`; it never guesses.
Lite leaves work progression with the project. Heavy selects Superpowers Backplane to drive work, design and feature progression once the project has integrated it. Record installation, alignment and native-harness checks separately.
A user may promote lite to heavy; reversal is not yet supported. The settings
file contains no installed-plugin inventory.

## Extension and customization

Adopters may extend the baseline with application dependencies, optional
features, development groups, settings, and project-owned skills or adapters.
Setup and dependency maintenance preserve those declarations and follow the
project's approved policy, including any adopted starter revision, runtime
family and tool assortment. Profile selection supplies no fallback environment
baseline; missing governing authority remains an explicit unresolved decision.

Keep durable workflow customization in project instructions, documented
commands, or a separate project-prefixed skill that composes portable skills.
Keep application configuration in its own namespace or settings file, with
loader precedence and validation defined by the project. The profile settings contract
accepts only `schema_version` and `profile` in `.gz-skills/settings.json`;
additional fields require a designed and tested schema migration. Managed
plugin caches remain upstream-owned; locally modified vendored skills block
automatic replacement until reconciled. Setup does not implement an application
configuration loader or an automatic baseline merge.

Invoking `gzs-update-dependencies` requests completed updates and verification.
An explicit check, freshness review or no-changes request instead leaves pins,
locks and installed environments unchanged and reports current releases and
compatibility evidence.
Its inventory includes evidenced starter/template and agent plugin revisions as
well as runtime packages and development tools. Updates preserve project release
families, extra dependencies, reviewed overrides, and deferred plugins. These
capabilities are included in the 0.6.0 bundle.

## Candidate adopting-project ecosystem

The [lightweight SDD ecosystem proposal](docs/proposals/lightweight-sdd-ecosystem.md)
records the agreed design direction and remaining proof work. It is a candidate,
not a shipped heavy workflow. In that design, `gz-skills` owns project setup,
portable disciplines, and four attributed Matt Pocock skill adaptations within
this catalog. Superpowers owns feature design and implementation workflows;
Superpowers Backplane owns the issue-backed catalog, traceability, derived
roadmap and backlog views, V&V, and releases. Its core logic, CLI/helpers, and
tests are Python. Thin host-specific adapters may use their required language
and delegate to that core; Go is not an implementation language for SP-BP.
Adopting projects own approved
constitution, PRD, architecture, and material ADRs. Existing project documents
are mapped into those shapes and approved, not silently replaced.
The [Python authority guide](docs/guides/heavy-python-environment.md) explains
how setup and maintenance consume each project's governing standard, including
its adopted starter revision. gz-skills supplies no competing runtime family,
fixed tool assortment or package policy. Missing authority remains unresolved;
selecting heavy does not adopt a starter or authorize unrelated installation.

The proposal favors proportionate TDD, BDD, DDD, and hexagonal architecture in
adopting heavy projects. It calls for incremental refactoring guidance rather
than a blanket rewrite. Its first-use routing, compatible plugin set, MPAS
curations, and SP-BP delivery model still need implementation and cross-harness
proof. The supported harnesses are Codex, Claude Code, and OpenCode; each
adopting project verifies only the harnesses it uses. Setup
records only `schema_version` and `profile`.

## Install a released native plugin

Use the project's selected release and one discovery source per scope. The examples use marketplace index commit `57a7f191262926327ba9805296bee097e24ab596`. Both entries at that commit select the published tag `v0.14.0`, which resolves to plugin commit `0cbd2359c64b473d6c109e1296118f2475057fbc`. Keep installation, revision updates and activation separately authorized. Verify the resolved revision and run the router in a fresh project session.

- **Codex.** In the trusted repository's `.codex/config.toml`, configure its Git marketplace and plugin selection as below. Keep existing project entries and user defaults. Verify the resolved source and project enablement in `codex plugin list --json`. If the host cannot install at project scope, leave installation pending.

  ```toml
  [marketplaces.gz-skills]
  source_type = "git"
  source = "https://github.com/tvproductions/gz-skills.git"
  ref = "57a7f191262926327ba9805296bee097e24ab596"

  [plugins."gz-skills@gz-skills"]
  enabled = true
  ```

- **Claude Code.** From the adopting project, register a local checkout of the verified marketplace index commit above with `claude plugin marketplace add <marketplace-index-checkout> --scope project`. Install with `claude plugin install gz-skills@gz-skills --scope project`. Inspect the project's marketplace and enabled-plugin entries and verify the installed revision.
- **OpenCode 2.x.** Place the tagged Git package in the project's `opencode.jsonc` and verify skill loading through the adapter. Follow the [OpenCode installation guide](.opencode/INSTALL.md).

## Vendor snapshots with GZ Lite

Projects that own checked-in skill copies can use the separate GZ Lite 0.14.0 CLI. Use the plugin release commit as the vendor source revision, retain the project lock, and keep a single copy per discovery scope.

```text
gzlite vendor install --project <project> --revision <gz-skills-commit> gzs-quality-gate
gzlite vendor status --lock <project>/gz-skills.lock.json
gzlite vendor update --lock <project>/gz-skills.lock.json --revision <gz-skills-commit>
```

Review the update preview before any authorized apply. A newly named skill requires explicit reconciliation of the old copy and lock entry. A retired ID can remain unavailable while other clean entries update during apply. Preserve local edits. See the [provenance contract](docs/provenance.md).

GZ Lite adopters preview tier updates with `gzlite freshen --project <project> --starter-ref <published-gzlite-commit>`. Projects migrating from GZ Starter use `gzlite migrate` with the same arguments. Select a released tier revision that actually pins the desired bundle. Standalone plugin subscribers update through their native project configuration.

## Future public directory listings

The GitHub repository marketplace and tagged Git package above are available
now. A platform's public directory is a separate discovery channel: adding
this repository as a marketplace does not submit it for a public listing.

- **ChatGPT and Codex:** Follow the [OpenAI plugin submission process](https://developers.openai.com/plugins/deploy/submission).
  Verify the publisher identity and Apps Management access; prepare the public
  listing, support, privacy, and terms URLs; create a **Skills only** draft;
  upload the final skill bundle; add starter prompts and at least five positive
  and three negative test cases. Submit for review, then publish after approval.
  The resulting listing appears in the shared ChatGPT and Codex Plugins
  Directory. Each later directory version also requires review and publication.
- **Claude Code:** Validate the released plugin with
  `claude plugin validate . --strict`, then use the [Claude community marketplace
  submission form](https://code.claude.com/docs/en/plugins#submit-your-plugin-to-the-community-marketplace).
  After review and catalog sync, users can discover it through `claude-community`.
  Anthropic curates `claude-plugins-official` separately; the submission form
  does not apply for that marketplace.
- **OpenCode:** The tagged Git package remains the supported install path.
  For discovery, propose it for the [OpenCode ecosystem list](https://opencode.ai/docs/ecosystem/)
  by pull request; a listing does not change the install command. Publishing
  to the `npm` registry would add a distribution channel and requires an
  explicit change to this repository's release contract before doing so.

Public listings can shorten discovery and personal plugin installation. They
do not replace pinned, reviewable copies in repositories that choose vendoring.
Track each directory's acceptance and published version separately from the
GitHub release; do not claim a listing from a submission or local install.

## Layout

```text
gz-skills/
|-- skills/                 # canonical Agent Skills
|-- adapters/opencode/      # OpenCode 2.x distribution adapter
|-- catalog-check.json      # publisher catalog requirements
|-- docs/                   # provenance and extraction evidence
`-- tests/
```

## Admission rule

A workflow belongs here when its project-independent invariant is clear and a
real implementation demonstrates it. Repetition across projects is strong
evidence, but a mature `gzkit` workflow may qualify when the portable core can
be separated cleanly from GovZero runtime behavior.

Project commands and policy stay behind the consuming project's documented
seams. A tool wrapper, domain workflow, or harness-specific integration does not
become portable merely because several projects copied it.

## Validate

Run these checks at the repository root with the released GZ Lite catalog checker and Node available on the publisher machine.

```text
gzlite catalog check --root .
node --test tests/opencode_adapter.test.mjs
```

Expect an empty catalog findings list and passing adapter tests. Validate each skill directory with the Agent Skills reference validator and check relative links. See [packaging](docs/packaging.md) for native acceptance and release checks.

## License

[MIT License](LICENSE).
