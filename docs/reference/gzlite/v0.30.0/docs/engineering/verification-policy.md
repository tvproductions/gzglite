# Risk-based verification

Maintainer direction, November 14, 2026. Applies to the starter and Python adopters
in both lanes. Keep strong engineering evidence while limiting work to changed
behavior and its plausible consumers. Verification effort must not grow with
unrelated repository history.

## Select scope, not ceremony

| Change | Required local evidence |
| --- | --- |
| Human documentation or comments only | Review the diff and references; no new behavioral tests |
| Bounded CSS, markup, labels or layout | Changed-file checks where applicable, relevant existing tests and invented rendered review at affected widths/formats |
| Owning behavior | Owning seam tests; affected caller/compatibility checks when contracts change |
| Shared interface or rule | Affected owners and consumers. Use the settled integration candidate for a broad check. |
| Persistence, recovery, security or consequential decisions | A reached-fault regression and affected consumer checks. Use the settled integration candidate when shared state warrants a broad check. |
| Bounded dependency or tool update | [Changed dependency and consumer checks](#verify-dependency-and-tool-updates) |
| Broad or uncertain dependency, toolchain or verification machinery change | Focused evidence first. Run the full local gate once when required evidence is unavailable from the planned integration job. |
| Routine sync or PR | Normal hooks and affected tests locally. CI owns full integration on the exact commit. |
| First adoption or release acceptance | Full applicable gate on the deliverable |

Keep Ruff check, Ruff format, ty and unittest. The
[publisher hook](../../tools/commit_tests.py) combines the tests for known
owners and uses smoke tests for other inputs. Lock and instruction resources
keep their own focused checks. For deletions or wider impact than the filenames
suggest, run affected consumers explicitly. Empty discovery and failures must
fail. Use the explicit integration invocation for full discovery.

Follow SP verification-before-completion. Check real exit statuses and
report the scope actually run. When an update can affect shipped dependencies,
imports, resources, packaging or entry points, verify a build and the affected
installed behavior. Count exact-commit CI for integration evidence on routine
sync. Keep architectural approval separate.

### Verify dependency and tool updates

Apply this procedure to the publisher and both adopter lanes. Complete the
[latest-stable migration](../baseline-policy.md#dependency-maintenance-means-completed-migration)
and assess verification from the resulting diff.

1. For every affected lock, check that resolution is stable and sync the
   affected dependency groups on the selected managed interpreter. Verify
   the installed versions and run the applicable freshness and advisory checks.
2. Exercise the changed tool through its project entry point, or run tests
   that reach the updated dependency through its consumers. For example,
   after a virtualenv dependency changes, create an environment with the
   locked virtualenv and check the resulting interpreter. Add build and
   installed-artifact checks when the affected dependency reaches those
   paths. Use existing checks and record their observed results.
3. At commit, run the normal hooks once. Count their results toward the
   affected checks and use the project's exact-commit CI for full integration
   when configured. If required CI is unavailable, report the evidence gap.
   When the project has no CI and the work requires integration acceptance,
   run the applicable local integration checks.

Routine bounded updates use this set of checks. First adoption and release
acceptance retain their full applicable gates. A Python family change, shared
build-backend migration or test selection change can affect the entire project.
Use focused checks first and plan one integration run for wider impact. For a
separate full local gate, identify the evidence that job cannot supply, such as
an uncovered host or a release gate that must pass before a push. Record local
maintenance and integration or release acceptance according to the evidence
each requires.

## Bootstrap and implementation verification for adopters

For an ordinary single-project CPython 3.14 adopter, use the installed
`gzlite verify` command through the existing unittest hook category. The
[bootstrap adoption procedure](../adoption-workflow.md#configure-the-adopter-verifier)
owns the immutable development pin and migration. Keep the separate Ruff
check/format and ty hooks. In `.pre-commit-config.yaml`, use this local hook:

```yaml
- repo: local
  hooks:
    - id: unittest
      name: unittest and bootstrap verification
      entry: uv run --locked gzlite verify --project . --focused --
      language: system
      pass_filenames: true
      require_serial: true
      always_run: true
      stages: [pre-commit]
```

The hook checks the bootstrap artifacts and accounts for discovered tests.
It runs modules with changed tests or matching source names. For other paths,
it selects an owned `test_smoke.py` or the smallest discovered module. The
first authored source still requires a real owned suite. Check a representative
hook invocation with changed files. Use `uv run --locked gzlite verify --project .`
for the full locked parallel suite. Run the remaining checks separately when
their evidence is outstanding.
Exit `0` establishes either verified bootstrap artifacts with product tests
explicitly N/A or a required suite with at least one successful adopter test.
Exit `1` reports invalid artifacts, unsupported inputs or a failed required
suite. Exit `2` identifies invalid CLI arguments. Review the printed trigger
paths, discovery omissions and original unittest diagnostics.

A docs/config-only checkout must still have a valid `settings.json`, project
metadata, an exact Python pin, an up-to-date lock, centralized tool settings
and an eligible unittest hook. Any authored source,
executable tooling or test asset makes the adopter suite applicable. This
includes ignored and untracked files. Keep the hook unchanged across the
transition. The implemented verifier also runs the declared Pydantic settings
loader against the selected file and checks that the loader rejects a missing
file. For adopters keeping their own suite, run
`uv run --locked gzl runtime-settings verify --project .` in that same gate.
Review assertions for relevance and preserve coverage commands,
source scope, thresholds and cadence. Source- and test-bearing links, unknown
reparse points and ambiguous or unreadable inputs block verification.

Use `[tool.gzlite.verify]` in the root pyproject for an existing valid
unittest layout. Defaults are `start = "tests"`, `pattern = "test*.py"` and
unittest's implicit top level. `top_level = "."` selects a project root when
the test directory is an importable package. Keep paths inside the checkout.
Discovered local test modules must account for the inventoried candidates.
A package `load_tests` aggregator may return cases from its own inventoried
children. Custom suite execution stays together in a worker. Qualify
process-compatible fixtures and test cases when migrating a dynamic layout.

Starting with 0.24.0, an established adopter can run `gzlite verify` directly
while keeping `uv run --locked python -m unittest discover -s tests` (with or
without `-v`) as its local `unittest` hook. This is supported for the default
discovery settings when authored source, tools, or tests already make the
suite applicable and the checkout uses project-owned CI. The hook must run
on pre-commit with `language: system`, `always_run: true`, and
`pass_filenames: false`, without path filters. Use the verifier hook shown
above for bootstrap and the starter's canonical CI recipe.

Declare separately owned unittest suites under the same root table when
their tests use a different discovery root. The primary hook keeps its
existing selection. A direct verifier run executes every declared suite in
its own process and requires successful inventoried tests in each one.

```toml
[[tool.gzlite.verify.additional_suites]]
start = "tools/engineering"
pattern = "test_*.py"
groups = ["hygiene"]
```

Each `start` must be a distinct, existing project-local directory. Suite roots
must not overlap the primary root or each other. `pattern` and `top_level` use
the same rules as the primary suite. `groups` is optional and selects declared
dependency groups from the same lock for that suite. Cases outside all declared
roots remain subject to the primary discovery check. A failure or missing
coverage in any suite fails verification. Keep existing on-demand commands and
their cadence in the adopter's project instructions.

With GZ Lite 0.23.0, declare independent fixture manifests and copied upstream
Markdown in the same table when they need a different check.

```toml
[tool.gzlite.verify]
fixture_pyprojects = ["tests/fixtures/sample_project/pyproject.toml"]
archived_markdown = ["docs/UPSTREAM-README.md"]
```

Use exact checkout-relative paths with forward slashes. A declared fixture
manifest must be nested and define a named `[project]` or `[tool.uv.workspace]`.
Its tool settings belong to the fixture. Its source and tests still count
toward test applicability and discovery. A declared archive must be nested
Markdown. Keep the package README under the ordinary link check. The verifier
checks fragment-only links within the archive and treats cross-file links as upstream
references without fetching them. Active Markdown keeps its local link checks,
including links into the archive. Check the reported paths when running the gate.

For hosted CI, use one of the [supported shell-only recipes](../adoption-workflow.md#configure-the-adopter-verifier)
at `.github/workflows/verify-python.yml`. Match the selected Python pin and
review the uv version and platform archive digests. The macOS/Windows and
macOS/Linux recipes authenticate before fetching and check the exact event
commit. Each runs the direct full verifier once and the other pre-commit checks
with `SKIP=unittest` scoped to that step. The direct verifier checks hook
eligibility. Legacy hook and recipe pairs remain compatible. Update both
together to switch to the focused hook and parallel verifier.
Preserve additional existing checks in CI and
observe the required jobs for the actual event SHA. CI is optional during
local bootstrap. An actual workflow run supplies the hosted result.

Keep workspace test/coverage aggregation and the XPPython3 reference or host
checks with their original owners. The starter's integration CI runs its
producer suite and installed-distribution checks. A producer pass qualifies the
tool. Each adopter still verifies its exact checkout and separately records
adoption, native readiness and product acceptance.

## Control test cost and repetition

Before planning commits, inspect the hooks, final gates and their wrappers.
Group edits that ship together. When a full suite is needed, identify the
command that owns it and reuse its result at the other gates. Inspect nested
hooks and CI jobs for repeated discovery and execution.

Keep focused red/green cycles at changes in behavior. Between those points,
batch related edits and run a check when its result can change what you do
next. A model, reader, and packaged schema that ship together can have
separate focused test cycles and one commit. Run normal hooks at commit and
any required packaging hygiene on the final candidate. If hygiene includes
the full quality gate, count it for closeout.

Exercise a defect at its public boundary. Prefer extending an existing test
to repeating a workflow for every wrapper. Reserve full render, backup and
recovery exercises for changes that affect those operations. Keep deliberate
failures inside a qualification job that checks the exit code and diagnostic.

Keep full suites off the routine edit, commit, sync and handoff path. Use
focused tests or a small smoke selection locally. Run the full suite once per
required environment on the settled integration candidate. Exact-commit CI
supplies that evidence for routine sync. Before starting a separate full local
run, identify the required evidence that CI cannot supply. Use named checks or
a targeted reproduction to investigate failures. Adoption and release
acceptance retain their required scope.

Reuse a checked result when the relevant inputs and environment match and its
scope covers the requirement. Count it for every gate it satisfies. Rerun when
an affected input changes, when evidence is missing for the required behavior,
or when confirming a failure. For unchanged work link to the existing result.
A handoff, closeout write-up or another wrapper invocation adds no new
verification requirement.

Pin `unittest-parallel` to the latest stable compatible release in the root
development dependencies and lock. Use its process runner for complete suite
execution, with module-level isolation and a worker count suited to the target.
Keep fast focused `unittest` commands available. Confirm the full command
collects real tests, propagates failures and preserves required fixtures and
coverage. A one-module suite may see little speedup. Record any host exception
with its evidence, owner and revisit condition. Workspaces use their root
environment, and XPPython3 qualifies standalone 3.12 and embedded behavior
through their respective owners.

In a project-owned gate, install the selected release with `uv add --dev`
using an exact version, and keep the lock. Replace the full discovery command
with `uv run --locked unittest-parallel -s tests --buffer`, retaining the
project's effective discovery root, pattern, environment and fixture setup.
Check the collected count and confirm a deliberate test failure is visible.
For coverage, migrate execution and preserve the existing source selection,
branch measurement and threshold. Single-project adopters using `gzlite verify`
follow its supported hook and recipe contract above. The verification extra
brings the pinned process runner into their locked development environment.

## Record decisions and evidence once

Use the project's existing records. Put requirements and release scope in
their governing record and approval evidence with its decision. Keep the roadmap
for future outcomes. At publication, record verified, committed user-visible
changes in the changelog. A handoff gives the next action and links to the
decision or evidence that supports it. Keep live progress out of standing
instructions and landing pages. Update another record only when its own
content changes. [Artifact boundaries](../versioning.md#roadmap-and-changelog)

Record the scope, checks, results and material limits once. Link to retained
CI, a lockfile diff, or an existing evidence entry when it proves the claim.
A short entry in the owning record is enough for a routine change. Save a
separate artifact when required evidence would otherwise be lost or someone
needs the raw data to reproduce or review a decision. Keep machine-readable
output when a tool, comparison, or audit consumes it. Retain required approvals,
failed results, exceptions, and exact-candidate acceptance evidence.

### Handoff and resume

These bare prompts apply in the starter and to every adopter in both lanes.
Route them through `gz-skills:gzs-router` and `gz-skills:gzs-session-handoff`
under the project's handoff owner. Load the selected skill sources by name.
If the native host omits them from implicit discovery, read their selected
`SKILL.md` files. Use this procedure directly when those sources are unavailable.

- `handoff` and `handoff + git sync` authorize a fresh handoff and ordinary
  Git sync in the current repository. Write the current state, evidence and
  next authorized action or blocker. Read back the save and verify the selected
  continuation. Then explicitly invoke `gz-skills:gzs-git-sync` and complete
  the project's sync procedure in the same turn. If the handoff owner already
  completed and verified the sync, use that result.
- `handoff only` ends after the fresh local save and readback.
- `resume` or `resume <path>` requests continuation. Read the active or named
  handoff and its governing sources. Compare the saved state with the current
  branch, worktree, release and relevant backlog. Follow the next authorized
  action, applying the owning skills and evidence, until completion or a
  concrete blocker requires input. Treat the handoff's observations as dated
  evidence and verify any standing authorization at its source.

Use the project's Git sync procedure, or its required checks and ordinary Git
when no dedicated procedure exists. Review the outgoing scope, keep normal
hooks, commit, push and verify remote SHA alignment and applicable exact-commit
CI. If Git sync is blocked, retain the saved continuation and report its path
and the blocker. Release publication requires its own authority.

Use the location the user names. Otherwise use the project's existing
continuation record. If there is no such record or the user asks for a separate
checkpoint, use the project's handoff location, with `docs/handoffs/` as the
fallback. Keep session state and resume pointers in the continuation records.
Lead with the next action or blocker and link to the record that governs it.
When an issue closes with checks outstanding, point to the owner and the
next review in the follow-up work.
Reserve `README.md` and `AGENTS.md` for durable project documentation and
instructions. When the user gives no path and there is no active project
continuation, use the owning workflow to select the applicable checkpoint.
In the lite records layout, `WORK.md` is the work and continuation view.
Follow the project's record authority when updating it.

For a lite project that adopts the
[live continuation workflow](../adoption-workflow.md#select-the-live-lite-continuation),
use `gzlite records resume` to inspect the selected target and revision. Use
`gzlite records handoff` with those identities to save and verify the update.
These CLI commands are the local record operations. The conversational
`handoff` prompt continues from the verified save to Git sync, and
`resume` continues from inspection to the next authorized action.
Resolve missing or ambiguous selection, stale observations and pending recovery
at the live record. Use archived checkpoints when explicitly requested or when
the governing workflow calls for one.

## Session-start freshness is a check

Every work session, including a resumed session, MUST begin with one bounded
freshness check. Apply this to the publisher and both adopter lanes. Read project
authorities and verify native skill sources before relying on them for the check.
Complete the check before proceeding with the requested work.

1. Inspect the project's dependency declarations, locks, local runtimes and
   tools, and execution pins for hooks and CI. Compare selected versions with
   current stable releases from official sources under the project's approved
   Python family and host constraints. Include every applicable project baseline.
2. Compare GZ Lite, Superpowers, gz-skills, and Superpowers Backplane independently
   with their official stable releases. Start from recorded version and exact
   SHA, and compare the configured selection and effective native source with
   the recorded pin. Track Backplane's release and readiness even while disabled.
   Follow [stack maintenance](../adoption.md#maintaining-the-adopted-stack).
3. Reuse dated evidence where the inputs and sources still apply. In the first
   progress update after the check, report drift, stale or unavailable evidence,
   the affected selections, and the maintenance needed. Mark unavailable
   comparisons UNKNOWN and continue unrelated safe work. Defer work that needs
   a newer skill source until discovery verifies that source.

Run startup in explicit read-only freshness mode. Use the selected
`gzs-update-dependencies` freshness procedure, or follow these steps and the
stack procedure directly if the skill is unavailable. Reserve changes to pins,
locks, environments and native plugin state for separately authorized maintenance
under the [completed-migration binding](../baseline-policy.md#dependency-maintenance-means-completed-migration).
An already authorized maintenance request proceeds after the startup check.

## Starter checkout gates

When the full local starter gate is required, settle the candidate inputs
before verification. Sync all groups when the environment requires it. Count
normal commit results where their scope matches. For outstanding lint, format
or type evidence, run `uv run --locked pre-commit run HOOK_ID --all-files` for
that hook. For outstanding full-suite evidence, run the standalone full suite.
Use the combined hook command below when all four checks are outstanding.

```bash
uv sync --locked --all-groups --extra verification
GZLITE_FULL_TESTS=1 uv run --locked pre-commit run --all-files
uv run --locked gzlite validate
uv build --no-sources
uv run --locked python tools/verify_distribution.py
```

For a standalone full suite, run `uv run --locked python -m tools.commit_tests --full`.
In PowerShell, set `$env:GZLITE_FULL_TESTS = '1'` for the combined gate and
remove it afterward. The combined gate already runs the parallel suite.

`tools/verify_distribution.py` already exercises the records suite from an
isolated wheel install. Use `tools/verify_records_installation.py` for a host
that still needs that wheel's installed-records evidence. The hosted gate
verifies the exact pushed commit.

Keep the approved routine hooks limited to Ruff check, Ruff format, ty and
unittest. For an analyzer change, explicitly run the checker CLI tests covering
counting, portability, cognitive qualification and consumer gates:

```bash
uv run --locked --group hygiene python -m unittest discover -s tools/engineering -p "test_*.py" -v
```

For bundle changes, verify component pins and both marketplace catalogs. After
changes to any wheel-resource source (the bundle, publisher `settings.json`, either catalog, the adopter
fragment, either starter plugin manifest, the update skill and its Codex picker
metadata, or the architectural-decision policy), run
`uv run --locked python tools/package_resources.py`. Check parity with
`uv run --locked python tools/package_resources.py --check`. The unittest suite
also detects resource drift. Verify configuration, installed revisions, actual
native discovery and Backplane readiness separately.

## Starter Git synchronization

Work and commit directly on `main`. Do not create feature branches unless the
maintainer explicitly requests one. Preserve unrelated work and normal hooks.

When the user requests Git sync, follow this repository-owned procedure whether
or not gz-skills is installed or discoverable. An available upstream workflow
may assist; its absence does not excuse skipping these steps. Follow the user's
requested branch/PR scope. A local commit alone is not a completed sync.

1. Read project instructions and the current handoff. Inspect branch, worktree,
   staged/unstaged changes and upstream. Fetch the intended remote and inspect
   divergence before integrating changes. Preserve unrelated work; resolve
   relevant conflicts without destructive resets or force pushes.
   Before integrating a Codex conversion, follow the
   [first-pull procedure](../adoption.md#checkout-local-codex-activation).
   After integration check converted status even if older skills load.
   Apply only with separate activation and native preparation authority.
   For a changed tracked binding, check the snapshot immediately and use
   [publisher recovery](../structure.md#native-development-skills) if missing.
   Verify that fresh Codex `skills/list` results show enabled
   `gz-skills:gzs-git-sync`, `gz-skills:gzs-update-dependencies`,
   `superpowers:using-superpowers` and `gzlite:gzl-update` from the selected
   marketplace at root and nested paths. Compare installed revisions,
   outside discovery and user settings against the controls. Git Sync requires
   explicit invocation and may be absent from the implicit skill list.
   Report any discovery gap separately from Git alignment.
   [Fast-forward reproduction](../evidence/2026-12-13-codex-sync-replay.md)
2. Review the complete intended diff, including new files. Reconcile metadata,
   locks, catalogs and packaged copies when affected. Put material changes and
   results in their [owning records](#record-decisions-and-evidence-once).
   Stage only the reviewed scope; do not sweep unrelated files into the commit.
3. Use uv satisfying the checkout's minimum and the managed pinned Python.
   Do not replace a supported uv merely because it differs from CI's tested
   selection. If machine uv is below the floor, use a supported version through
   `uv tool run --from uv==<supported-version> uv ...`; record the actual version
   and ensure nested hooks resolve that selection. Use the
   [scope table](#select-scope-not-ceremony). Count normal hooks and run
   only outstanding local checks. Keep failures visible.
4. Commit the reviewed changes with the normal hooks enabled. Push the intended
   branch using an ordinary push. If the remote advanced, fetch, reconcile and
   rerun affected checks before retrying; never overwrite remote work.
5. Verify remote branch SHA equals the intended local commit and observe CI for
   that exact SHA through completion. A prior commit's green run is insufficient.
   Fix failures within scope and repeat affected verification. If observation is
   unavailable, report CI as unverified rather than calling the sync fully
   verified. Recheck the final SHA after any evidence follow-up commit.
6. Confirm local/remote alignment and inspect the remaining worktree. Report
   branch/commit, push status, exact-commit CI link/result and any remaining
   changes or blockers. Reuse the existing CI run and link it where needed.

Report Git synchronization, release acceptance and publication separately.
Sync neither runs every deeper release analysis nor waives missing required
evidence. Known deferred work stays explicit. Do not tag, publish, install
plugins, or modify dependent repositories as an incidental sync action.
