# Python dependency maintenance

## Python dependency inventory

Inspect `pyproject.toml`, `uv.lock`, and any requirements or constraints files.
Include runtime dependencies, optional features, all development and on-demand
groups, build backend pins, package sources, constraints, overrides, and tool
version floors. Preserve additions beyond an adopted baseline.

## Project Python version and policy

For Python work, read project instructions and adopted policy before selecting
idioms, APIs or runtime targets. Resolve version evidence from the relevant
project's `.python-version` first, `pyproject.toml` second, and `.venv` third.
The version file records an execution selection; `requires-python` declares a
support range; the environment supplies an observed installed version. Use later
signals for fallback and consistency checks, not to override declared policy.
Inspect `pyvenv.cfg` and the environment interpreter when available; do not
create, activate or update an environment just to discover its version.

Reconcile these signals with tool/CI targets and the actual validation
interpreter. Report absent, ambiguous or conflicting evidence; do not infer
freshness from an installed version or a minimum supported version from one pin.
For host-bound code, inspect the host runtime separately; a development
interpreter does not establish the host's version or installed packages.

Within this skill's existing task scope, observe the selected family's current
Python idioms, stdlib advances and deprecations using versioned official
documentation. Preserve the project's tested support range and public behavior;
record concrete benefits, risks and adopt/defer/retain decisions. Follow project
policy over upstream defaults. A runtime upgrade alone does not establish code
currency, and this guidance does not authorize a broad modernization campaign or
turn this skill into a comprehensive Python-version audit.

## Adopted heavy Python profile

If the repository has selected `heavy` in `.gz-skills/settings.json`, or has
an equivalent approved Python environment standard, compare that profile with
the actual manifests, `.python-version`, lock, CI, and installed development
tooling. In update mode, profile reconciliation includes adding missing required
tools, correcting dependency-group placement, refreshing stale constraints and
locks, and aligning CI and documentation. Do not limit the pass to packages
already declared. Read project-specific exceptions before treating a difference
as drift.

An approved project or adopted starter policy defines the effective baseline.
Resolve the recorded authority and applicable revision before selecting runtime
families, tools, package permissions or gate cadence. Preserve its approved
exceptions, additional packages, optional features, development groups, sources
and compatibility constraints. A mode selection does not itself adopt a starter
or supply an environment standard.

Record authority, selected family, exact execution pin, supported range, host
constraints, required tools and verification commands as separate findings.
Where governing policy is missing, unavailable or contradictory, report that
requirement UNKNOWN and request the missing decision. Do not substitute an
internal default, infer policy from the installed runtime, or interpret an
unavailable adopted source as permission to choose another baseline. Continue
independent authorized inventory while leaving dependent changes unresolved.

Use the project's required assortment when reconciling missing tools. This
portable skill owns no fallback Python family, fixed tool list or runtime-package
allow/deny policy. Never replace a project's declarations with a library-owned
baseline or reintroduce tools the project has retired. Keep application settings
in their owning schema, not the minimal gz-skills profile file.

Refresh patches within the approved runtime family unless governing project
policy or the user authorizes a family migration. Distinguish package support
from development execution and host interpreter compatibility. Inspect actual
host-bound loading behavior; a development pin alone does not establish that a
project loads in a host.
Keep development tools outside shipped runtime dependencies unless the product
uses them as libraries. Preserve project manager compatibility requirements
separately from an exact tested CI version; do not impose a matching-version
rule the governing policy does not require.

The project defines quality commands, thresholds, exceptions and mutation scope.
Reconcile required packages in their existing groups and lock without inventing
new numeric gates, removing approved dependencies or expanding public support
claims without evidence. If a binding constraint prevents reconciliation,
preserve the working state and name the unresolved item; do not claim readiness.
