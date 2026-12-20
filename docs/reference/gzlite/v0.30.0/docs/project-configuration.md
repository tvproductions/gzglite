# Project configuration and dependency baseline

The starter supplies a small engineering baseline that projects can extend.
It does not supply a closed application dependency list. Projects may have many
runtime packages, optional features, development groups and local adapters.
Keep those declarations and their ownership when adopting or updating the stack.
The publisher and both adopter lanes use Pydantic Settings at their Python
configuration boundaries.
Use the [0.5 adoption/migration runbook](adoption-0.5.md) for mandatory lanes,
existing managed-file reconciliation and required acceptance evidence.

## Choose the configuration home

Python project metadata, builds, dependencies and supported uv/Ruff/ty settings
belong in `pyproject.toml` under the required
[Astral alignment contract](engineering/astral-alignment.md). Separate native
hook/CI/host files retain their own contracts. Existing projects must reconcile
nonconforming configuration and structure as part of full baseline adoption.
Verify the resulting effective configuration and execution through the
[Astral acceptance contract](engineering/astral-acceptance.md), including uv's
own configuration/override precedence, selected environment and tool provenance.
Centralized declarations alone do not prove that the tools used them.

Every configuring Python project MUST load a real, project-owned `settings.json`
for operator-managed runtime settings under
[ADR-0021 edition 1](decisions/ADR-0021-001-enforce-python-settings-conformance.md).
Keep packaging, dependencies, workspace declarations and supported development
tool configuration in `pyproject.toml`. Every adopter MUST identify its deployed
artifact, configuring operator/consumer, configuration scope/location, input
schema, loading boundary, permissions, startup/reload and upgrade preservation.
Libraries and plugins identify the configuring consumer or host that loads
the required file and supplies validated values.

## Required typed settings boundary

Every adopter and the publisher MUST maintain a project-owned `BaseSettings`
model at the application or configuring consumer boundary. Declare and lock
`pydantic-settings` with uv in the owning package. Read and validate settings
once before application effects, then pass validated values to consumers. Keep
direct reads of application environment and configuration files at the boundary.
Native host files, release records, imported tool configuration and protocol
fields keep their existing authorities. See [ADR-0020 edition 1](decisions/ADR-0020-001-require-typed-python-settings.md).

Document each setting's type, allowed values, default, sources, precedence,
sensitivity, path base and reload behavior. For a reviewed migration, inventory
existing names and values, preserve compatibility and test the actual entry
point with each source, invalid and unknown values, omitted overrides, redacted
diagnostics and installed execution. Record the lock, settings contract and
results in the existing adoption/release record. Treat missing required
verification as an open acceptance item. See the
[worked settings boundary](engineering/pydantic-settings-recipe.md).

The checkout verification entry point is `gzl runtime-settings verify --project .`.
`gzl verify --project .` includes the same gate. Both reject a missing, malformed
or unversioned `settings.json` even before implementation. After source appears,
both require a direct, resolved `pydantic-settings` dependency and a declared
check that reaches the product's loader.

```toml
[tool.gzlite.verify]
settings_check = "sample_app.configuration:check_settings"
```

The check accepts a `pathlib.Path`, calls the product's configuration boundary
and returns an instance of the checkout's `BaseSettings` subclass. A check that accepts a missing
file fails. Keep the nonsecret verification settings at checkout root, or set
`settings_file` to an exact checkout-relative `settings.json` path. When a uv
workspace member owns the model and dependency, set `settings_package` to that
member's checkout-relative `pyproject.toml` and use the standalone gate. Retain
the applicable integration or embedded-host test that calls the actual product
entry point.

For GZ Lite itself, run `uv run --locked gzl runtime-settings check` to validate
the effective vendor and native profile inputs, or replace `check` with `schema`
to see their declared types and environment names. `gzlite` is synonymous with
`gzl`. Both actions are read-only. GZ Lite reads its checkout `settings.json` or
the equivalent installed resource. `GZLITE_CONFIG` may select an explicit
`settings.json` instead. The file must pass validation before documented
environment and API overrides are applied.

| Publisher input | Type and fallback |
| --- | --- |
| `GZLITE_VENDOR_REPOSITORY` | Git clone location, defaults to the canonical gz-skills repository. Use Git credential helpers for authentication. |
| `GZLITE_VENDOR_CACHE` | Space-free directory, defaults to `.cache/gzlite/vendor` under the Home directory on POSIX and `gzlite/vendor` under `LOCALAPPDATA` on Windows. |
| `LOCALAPPDATA` | Windows cache base. The fallback is `AppData/Local` under the Home directory. |
| `CODEX_HOME` | Codex configuration directory, defaults to `.codex` under the Home directory. |
| `CLAUDE_CONFIG_DIR` | Claude Code configuration directory, defaults to `.claude` under the Home directory. |
| `OPENCODE_CONFIG_DIR` | OpenCode configuration directory, defaults to `.config/opencode` under the Home directory. |

For the vendor API, an explicit repository or cache argument takes precedence.
Empty environment values use the documented fallback. Relative paths resolve
from the invocation directory. The command reads its inputs per invocation and
loads no dotenv file. The listed inputs describe locations and are unsuitable
for storing credentials.

| Concern | Authority |
| --- | --- |
| Runtime packages | `project.dependencies` in `pyproject.toml` |
| Optional application features | `project.optional-dependencies` |
| Development and on-demand tools | Separate `dependency-groups` |
| Workspace membership and local member dependencies | Root `tool.uv.workspace`, member dependencies and `tool.uv.sources` |
| Exact resolved Python environment | Project-owned `uv.lock` |
| Application runtime settings | Operator/host-owned `settings.json` |
| Plugin sources | Reviewed bundle and native marketplace configuration |
| Adopted template identity | Starter version and exact SHA in `.gzlite/bundle.lock.json` |
| gz-skills profile | Its version-specific `.gz-skills/settings.json` contract |

See uv's official [dependency field guide](https://docs.astral.sh/uv/concepts/projects/dependencies/).
An application `settings.json` is separate from `.gz-skills/settings.json` and
host settings. Preserve the latter files' own schemas and explicit profile
choices. Neither the starter nor uv supplies an application settings loader.

An invented application can define this JSON schema:

```json
{
  "schema_version": 1,
  "output_directory": "products",
  "extensions": {"enabled": ["summary_export"]}
}
```

The configuring application owns the schema. Inventory and migrate any earlier
format under the project's authority. Preserve existing settings during GZ Lite
configuration.

## Location, selection and precedence

Keep mutable settings outside replaceable installed code by default. Declare one
root: explicitly selected project/workspace, per-user application configuration,
service/container provisioning, host/consumer configuration, or explicit portable
deployment. Ownership scope is independent of uv application/library role and
CLI/TUI/web/desktop interface. A Python web server is an application even without
a project.scripts entry. Portable operation needs explicit relocation and
settings-preservation evidence; web delivery alone does not provide it.

Select one file: explicit launch/API path → documented application config-path
variable → one declared scope-specific default. Invalid, empty, missing or
inaccessible explicit selections fail without fallback or implicit scope merging.
The selected default file must exist. Omitted keys can use model defaults.
Resolve relative selections once from a documented invocation base. Services
must not infer an interactive user's home. Use supported OS configuration roots
for per-user scope, including explicit local/roaming choice on Windows. Spaced
OS defaults, including macOS Application Support, require an explicit space-free
root; do not rename directories, strip spaces or silently relocate configuration.

Resolve values as defaults → selected file → documented environment values →
explicit CLI/API overrides. Omitted flags must not erase lower layers. Validate
supplied inputs and resolved values before application effects. Use UTF-8 JSON
with integer schema_version for persistent schemas. Reject duplicate/unknown
owned keys, malformed/nonfinite JSON, unsupported versions and wrong types;
preserve deliberate documented extension namespaces. Scalars/arrays replace,
and only documented object fields merge. Define null/empty/absent semantics
per setting; avoid accidental interpolation or recursive merging. Resolve
file-relative values from the file's parent and other paths from their documented
base. Reading never rewrites operator files or silently migrates their schema.

Reject U+0020 in supplied/resolved paths, parents, symlink targets and paths
encountered during traversal before content access, creation or writing. Quoting
is not an exemption. Preserve input contents containing spaces, leave existing
data intact and offer an actionable alternate-root error.

Inventory each environment variable's type, bounds, default, requiredness,
sensitivity, precedence, path base and reload behavior. Parse booleans from a
closed set and lists with one encoding; absent differs from empty. Ignore
unrelated names. No eval, shell expansion, automatic dotenv discovery or arbitrary
working-directory search. An explicitly selected dotenv workflow documents its
syntax/selection and lets real process variables win. Forward child variables
deliberately and never dump the full environment.

One adapter resolves settings at application/host initialization; domain logic
receives finished values. Explicit reload is separate work. Expose redacted
winning-source diagnostics when useful. See [application foundations](engineering/application-foundations.md)
and the [worked reference](../examples/application_foundations/README.md).

## Additions, extensions and overrides

Add app dependencies to the existing project declarations. Extend optional
features and dependency groups without replacing unrelated entries. Keep routine
tools separate from on-demand hygiene, which remains outside hooks and CI gates.
The standard-library preference requires a reason for additional packages, not
a prohibition on them. Record purpose, compatibility and resource cost at the
appropriate project seam.

Projects may select newer compatible tool versions or different package sources.
Review the changed version constraint or source in project metadata and resolve
the project lock. For transitive incompatibilities, distinguish constraints that
narrow supported requirements from uv overrides that replace requirements; an
override needs evidence that the resulting combination works. Consult uv's
[resolution guide](https://docs.astral.sh/uv/concepts/resolution/). Record the
reason, affected packages, compatibility checks and rollback version in project
decisions. Do not discard a dependency conflict to make adoption appear successful.

Application settings defaults, extensions and explicit overrides belong to the
project loader. Document its precedence, collection merge/replacement behavior,
schema validation and handling of invalid values. Apply the selection/precedence
contract above to new work; preserve established behavior through reviewed
migration or an informed departure. The starter helper does not load application
runtime settings or interpret the example file above.

Dependency and configuration flexibility does not silently waive the starter's
required Python engineering standards. Preserve existing-project authorities and
report adoption gaps; for new starter projects retain Python 3.14, the approved
routine checks and the documented XPPython3 host exception. Project-specific
plugin revisions require a reviewed catalog and consistent lock/discovery sources,
as described in [adoption](adoption.md#getting-current-sp-and-gz-skills).

## Keep the baseline current

Use the [adopter baseline policy](baseline-policy.md) for allowed version ranges
and selection rules, independently of the reviewed checkout's exact execution pins.

Generic maintenance workflows belong in gz-skills. Use its discovered
`gzs-update-dependencies` for authorized dependency/tool updates and
`gzs-dependency-risk-audit` for risk assessments. This document supplies project
policy and source locations. The starter supplies no competing maintenance skill
or generic freshness-report command. The pinned gz-skills v0.12.0 maintenance
skill supports freshness-only review and template/plugin source inventory.
The [completed-migration binding](baseline-policy.md#dependency-maintenance-means-completed-migration)
requires maintenance/update/upgrade/freshen requests and bare
`gzs-update-dependencies` invocations to complete migration to the most current
stable upstream versions, including newer families, with verification. It
overrides older portable review-only defaults for the starter and every
adopter. Do not stop at a report or offer to apply; ordinary migration steps
need no further permission. Only explicit check/freshness/assessment/no-changes
requests use review-only mode and leave pins and environments unchanged.
Apply the guidance below as this project's binding, preserving
its approved Python family, retired tools and explicit profile choices over
upstream defaults.

The required baseline rule is **latest stable tooling**, including review of
new stable tool families. An older family is not a freshness exemption. Python's family is 3.14.x normally and 3.12.x for XPPython3-bound
projects. Exact patches record verified execution choices; adopters must refresh
them rather than retain the starter's patch indefinitely. The embedded XPPython3
runtime remains host-controlled; document limitations and validate it separately.
At setup/adoption and scoped
maintenance, verify the latest patch from official sources, test it, and record
an exact runtime pin shared by local execution and CI. For other baseline Python
tools, assess the latest stable upstream release across families under the tool's
versioning scheme; an old range requires an evidenced exception, not a current claim. An installed version, minor-only
selector or old lock does not establish freshness. Review tool-family changes
and adapt integration within authorized maintenance; keep Python-family policy.
Retained older versions require demonstrated incompatibility and an exception
with evidence, accepted-by authority, owner and dated revisit condition.
See the [Python baseline rule](engineering/python.md#latest-stable-within-the-selected-family).

The starter's Python pin is 3.14.11, checked December 9, 2026 against the
[official release](https://www.python.org/downloads/release/python-31411/).
`requires-python` describes the allowed 3.14 family; `.python-version` selects
the exact execution patch. The [0.7.0 release receipt](evidence/2026-10-26-0.7.0-release.md)
records the candidate's tool refreshes, retained selections and exceptions.

A minimum supported version, a tested exact pin and the latest available release
are different facts. The current exact tool pins are reproducibility anchors;
they are not established oldest-supported versions or a claim to be latest.
Do not turn them into unbounded `>=` requirements without testing the intended
support range. Adopters may add bounded requirements and retain exact resolutions
in their own lock; shared baseline changes do not automatically migrate them.

The uv executable is explicitly different: use a minimum-only compatibility
requirement, currently `>=0.13.5` here, with CI's selected 0.14.0 recorded separately.
Do not force supported local or hosted uv to match CI. The minimum and tested
patches have compatibility evidence; admission of newer versions is a policy
choice, not a claim that every future release was tested. See the
[uv policy](baseline-policy.md#uv-executable-compatibility). Exact Python and
package/build-backend locks remain unchanged.

At setup/adoption, before each release, scoped tool upgrades and quarterly
on-demand maintenance:

1. Inventory Python, uv, runtime/dev/hygiene packages, CI/hook tool versions, the
   adopted starter revision and pinned SP/SP-BP/gz-skills releases. Check current official release and compatibility
   evidence; do not infer freshness from a copied template or release age alone.
2. Record the checked date, baseline pin, latest release, supported minimum if
   tested, Python/platform risks, evidence links and adopt/defer decision.
   A selected but unverified tool is a gap, not a supported baseline dependency.
3. In maintenance/update mode, migrate affected family constraints, declarations,
   exact pins, locks, backends, hook/CI pins, commands, configuration and guidance
   together; adapt integration while preserving required product behavior. Plugin
   bundle changes also update both native catalogs.
   Run the required project checks on the actual pinned interpreter; verify
   changed analyzers separately and retain honest legacy measurements.
4. Review the adopter's diff independently. Preserve additional packages,
   settings, profiles and authorities; keep the previous lock/pins for rollback.
   Record host discovery separately from configuration validation.

A maintenance request requires executing these steps, not merely reporting them.
The helper itself remains a preservation/configuration tool and performs no
implicit dependency upgrade or scheduled review. The Python policy's
[freshness procedure](engineering/python.md#periodic-dependency-freshness-review)
supplies the detailed assessment. No fresh package-release inventory is claimed
by this documentation change. Python 3.14's new concurrency, compression and
template APIs are not needed for this preservation contract; retain the existing
stdlib implementation rather than adding loader or resolver machinery.
Adopters also follow [stack maintenance](adoption.md#maintaining-the-adopted-stack)
for the template and all three independently owned plugins, including deferred
SP-BP.
Use the template's [versioning contract](versioning.md) and changelog when
reviewing a release; keep its version distinct from the adopter app's version
and retain the exact starter SHA.

### Provision managed CPython 3.14.11

The adopter recipes pair uv 0.14.0 with CPython 3.14.11. This uv release
provisions Astral build 20261215 from its built-in catalog. Remove the
download override once the selected uv provisions CPython 3.14.11 from an
empty managed Python directory.

Older supported uv releases can use an already provisioned interpreter.
If a clean runner uses a uv release that lacks the matching download, add
this key to the project's existing `[tool.uv]` table.

```toml
python-downloads-json-url = "https://raw.githubusercontent.com/astral-sh/uv/842fd50e899158d2430aecbea1e4801f0c8d1c24/crates/uv-python-managed/download-metadata.json"
```

The fallback metadata identifies build 20261211 and its checksums.
[uv 0.14.0 release](https://github.com/astral-sh/uv/releases/tag/0.14.0) ·
[Managed build release](https://github.com/astral-sh/python-build-standalone/releases/tag/20261215)

## What is resilient today

`starter.py configure` previews its managed paths, preserves unrelated host TOML,
and refuses conflicting managed records. It leaves application `pyproject.toml`,
`uv.lock`, `settings.json` and other project files untouched on preview, apply and
repeat adoption. Tests exercise this at the public configure seam, including a
project with many invented dependency declarations and explicit overrides.
They prove file preservation, not resolution or compatibility of those packages.
Adoption reads managed text as UTF-8 and retains existing host TOML line endings;
the regression test also simulates a legacy Windows default encoding.

There is no automatic baseline merge, app settings loader, dependency resolver
integration or adopter migration command. Changed starter-managed files require
reviewed reconciliation; fresh-session skill discovery remains unverified by file
checks. The starter now configures pinned ty and the approved pre-commit checks;
adopters must configure and verify their own enforcement. Other gaps remain in
the [roadmap](../ROADMAP.md#python-engineering-policy-follow-up).
