# Detect idiomatic Python patterns

Inspect the candidate's construction, actual callers, public contracts, and
extension points before recommending a form. Use these shapes as review leads.

| Shape | Python form to consider |
| --- | --- |
| A Strategy hierarchy that only dispatches one function | A callable or callable table when construction and subclassing carry no contract. |
| A Singleton that holds immutable shared data | A module-level constant when identity and initialization have no observable role. |
| A Visitor that only selects behavior by a closed data type | Direct dispatch or structural matching when the supported runtime and extension contract permit it. |

Retain classes and dispatch layers that serve supported plugins, domain
concepts, dependency boundaries, or externally visible behavior.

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
