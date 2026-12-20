# Python portability

## Python checks

- Join filesystem paths with `pathlib.Path`. Use `newline=""` for CSV files
  and specify the encoding, usually UTF-8. Write exact-byte fixtures in binary
  mode so the host cannot translate line endings.
- Manage temporary files and directories with context managers. Close files,
  database connections, memory maps, and subprocess handles before cleanup to
  exercise Windows locking. Surface cleanup failures in tests.
- Pass subprocess arguments as a sequence with `shell=False`. Use `sys.executable`
  when the child must use the current Python environment. Select the decoding
  error policy for text captures deliberately. Observe both capture output
  and error reporting on the supported host. A decoding error can appear in
  a reader thread with missing captured output. `UnicodeDecodeError` is a
  `ValueError`. Keep bytes-mode captures in bytes mode by leaving out
  text-only arguments such as `errors=`.

## Tier command

When the project selects GZ Lite and its checker covers the review scope, use
`gzlite portability --root .` from the project root with the applicable
`--check line-endings` or `--check subprocess-errors` selection. The command
emits JSON. Repeat `--path` to restrict the Python source scan to selected
directories. The line-ending check always covers the repository.

- `line-endings` inspects `.gitattributes` and tracked text in the Git index.
  Report repository-wide policy findings separately from the affected file's
  effective attributes and index bytes. Checkout bytes can differ from the
  index.
- `subprocess-errors` checks Python text-mode subprocess captures for a missing
  `errors=` argument. It leaves byte captures alone.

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
