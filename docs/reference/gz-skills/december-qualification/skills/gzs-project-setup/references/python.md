# Python project setup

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

## Heavy Python environment guidance

Resolve the consuming project's governing runtime and engineering authority
before selecting a family, tool assortment or package policy. If the project
has adopted a starter, read its recorded revision and applicable baseline;
that authority supplies the standards. Preserve approved local exceptions.
A mode selection does not adopt a starter or establish a Python/tool baseline.

Report the effective authority, selected family, exact development pin, declared
support range, host constraints and required verification separately. A stored
pin is execution evidence, not the source of policy. If governing policy is
missing, inaccessible or contradictory, keep that decision unresolved and ask
for the missing authority; do not fill it with a library-maintained default.
The rest of a bounded settings operation may proceed where independent of it.

Use only the consuming project's required tools and package choices. Do not
supply a second standard assortment, reintroduce retired analyzers or impose
runtime-package exclusions. Selecting heavy does not authorize unrelated tool
installation, a family change or replacement of approved project dependencies.
Use the project's update workflow or `gzs-update-dependencies` for authorized
reconciliation, preserving its managed-file, environment and verification rules.

For host-bound code, determine the actual loading boundary and inspect the host
interpreter separately. A version pin alone does not prove host orientation.
Verify startup and packages in the real host; the standalone development
environment cannot establish host compatibility. Keep development tools out of
shipped runtime dependencies unless the product actually uses them as libraries.
