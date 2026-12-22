# Independent parity review report — GZ Go Lite `v0.1.0` and draft `1.0.0` scope

Review requested by [gzlite-parity-review-prompt.md](gzlite-parity-review-prompt.md)
from [2026-12-21-223420Z-gzglite-parity-planning.md](2026-12-21-223420Z-gzglite-parity-planning.md).
Reviewed against live Git/GitHub state and source in both repositories on
December 21, 2026 (23:33 UTC).

## Verified live identities

- **GZ Go Lite branch:** `main` and `origin/main` matched
  `3e63946d69532c973b2785100e84292e841d20d1` with a clean working tree.
  Hosted [Verify run 50916106961](https://github.com/tvproductions/gzglite/actions/runs/50916106961)
  passed on `3e63946` (superseding run `50818118418` on `3d96fa7` cited in the
  planning handoff). No Go source changed between `v0.1.0` and `3e63946`.
- **Published GZ Go Lite baseline:** `v0.1.0`, annotated tag object
  `3a6dcd61c520451c48c541b84ae66d7410cb5b71` targeting commit
  `4b5f0fe5bbdd0342e852db61c776fe78b065dedd`, published `2026-12-21T13:52:35Z`
  with all six release assets verified via `gh release view v0.1.0`.
  No successor release is selected ([roadmap](../roadmap.md#now)); selection
  awaits maintainer review of the [draft 1.0.0 PRD](../prd-1.0.0.md) and
  proposed first increment.
- **Published GZ Lite comparison:** `v0.31.0`, annotated tag object
  `a3755c2faac89e10d23c6d2a5ea8490dcadc6106` targeting commit
  `5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6`, confirmed as the latest published
  GZ Lite release via `gh release list -R tvproductions/gzlite`. Local
  `../gzlite` `HEAD` (`07d99ad`) contains only post-release handoff and roadmap
  updates.

## Verdict

- **Shipped parity (`v0.1.0` vs. GZ Lite `v0.31.0`):** Solid, deterministic
  foundation for the `v0.14.1`-derived CLI core (adoption, legacy migration,
  project settings, portability, vendoring, catalog/release checks, baseline
  diff/verify, and journaled interrupted-write recovery), qualified across all
  three hosted OS targets. Functional parity with `v0.31.0` is still early:
  Go Lite currently lacks managed adopter instructions (`AGENTS-gzlite.MD`),
  an adopter CI recipe, non-empty test enforcement in `verify`, Go-owned
  release history/three-way updates/rollback, Lite records and live
  continuation, `v0.31.0` companion pins (`Superpowers v7.1.0`,
  `gz-skills v0.16.4`), and fresh native discovery on the published commit.
- **Planning coverage (`docs/prd-1.0.0.md`, `docs/roadmap.md`, `BACKLOG.md`):**
  Well-structured, cleanly linked, and free of unwarranted scope bloat—every
  planned item maps to published `v0.31.0` behavior, and the forward upstream
  proposal is properly deferred (`GZGL-19`). However, the draft PRD omits
  several shipped `v0.31.0` contracts without recording an adaptation or
  exclusion, and the proposed `v0.2.0` first increment has two concrete scope
  mismatches against shipped `v0.1.0` code.

## Priority findings

### 1. [High] `gzglite verify` passes with zero test files (`[no test files]`), conflicting with proposed `v0.2.0` acceptance

- **Go evidence:** `internal/baseline/baseline.go` (lines 310–339) runs
  `go test -mod=readonly -count=1 ./...` and marks exit code `0` as `"passed"`.
  In a disposable Go `1.27.5` fixture containing `go.mod` and `main.go` with
  zero `_test.go` files, `GOWORK=off GOTOOLCHAIN=local go run ./cmd/gzglite verify --project "$tmpdir"`
  exited `0` with:
  `{"check":"test","state":"passed","message":"?   \texample.invalid/notests\t[no test files]"}`.
- **Upstream reference:** GZ Lite `v0.31.0`
  [verification-policy.md](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/verification-policy.md#bootstrap-and-implementation-verification-for-adopters)
  requires authored source to fail unless at least one owned test passes.
- **Mismatch:** [BACKLOG.md](../../BACKLOG.md#proposed-first-increment--repeatable-adopter-verification)
  states for the proposed first increment that *"An authored Go test must
  actually run and fail the gate when broken"*, while deferring "authored code
  without an owned test" to
  [GZGL-16](../../BACKLOG.md#gzgl-16--verify-bootstrap-focused-changes-and-full-integration).
- **Recommendation:** Either enforce non-empty test execution when authored
  `.go` files exist inside `GZGL-01` / `v0.2.0`, or explicitly narrow
  `GZGL-01` acceptance to failing broken tests and state that empty-suite
  rejection waits for `GZGL-16`.

### 2. [High] Managed adopter instructions (`AGENTS-gzlite.MD`) are missing in `v0.1.0`, creating a mismatch in `GZGL-01`

- **Upstream reference:** Published GZ Lite `v0.31.0` ships a 337-line managed
  instruction fragment
  ([AGENTS-gzlite.MD](https://github.com/tvproductions/gzlite/blob/v0.31.0/src/gzlite/resources/templates/AGENTS-gzlite.MD))
  carrying session-start freshness, outer/inner/supplemental workflow routing,
  ADR policy access, handoff/resume prompt rules, and the completed-migration
  dependency binding, with three-way fragment reconciliation on `freshen`.
- **Go evidence:** Shipped `v0.1.0` manages only a 47-line CLI summary
  (`internal/bundle/payload/managed/README.md`), and `freshen` replaces
  `.gzglite/README.md` wholesale while archiving edited originals privately in
  the worktree Git directory (`internal/adoption/configure.go`, lines 130–133).
- **Mismatch:** [BACKLOG.md](../../BACKLOG.md#proposed-first-increment--repeatable-adopter-verification)
  and [GZGL-01](../../BACKLOG.md#gzgl-01--define-the-installed-verifier-workflow)
  require the first increment to *"reconcile managed instructions through a
  reviewed update while retaining local edits."* On `v0.1.0`, local edits to
  `AGENTS.md` survive only because `gzglite` never writes `AGENTS.md`; edits to
  `.gzglite/README.md` are archived rather than merged in place (three-way
  updates are scoped to [GZGL-05](../../BACKLOG.md#gzgl-05--apply-reviewed-updates-using-go-release-history)).
- **Recommendation:** Clarify in the PRD whether Go Lite will ship a managed
  `AGENTS-gzglite.MD` fragment (and which increment owns it), and align
  `GZGL-01` wording with `v0.1.0` replacement-with-journal-backup behavior
  until `GZGL-05`.

### 3. [High] Shipped GZ Lite `v0.31.0` contracts omitted from the draft `1.0.0` PRD

Each item below is published, active behavior in GZ Lite `v0.31.0` with no
requirement, Go adaptation, or documented exclusion in
[docs/prd-1.0.0.md](../prd-1.0.0.md) or [BACKLOG.md](../../BACKLOG.md):

1. **Strict hexagonal architecture (`ADR-0006`):** Published in
   [ADR-0006-001](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/decisions/ADR-0006-001-require-strict-hexagonal-architecture.md)
   (six parts, owned ports, pure domain, fakes-not-mocks, CI import-rule test,
   named exceptions register). Go's
   [ADR-0001 edition 1](../decisions/ADR-0001-001-select-first-release-command-scope.md#consequences)
   explicitly deferred this to *"separately scoped strict-hexagonal work"*,
   yet the draft `1.0.0` PRD drops it silently. Needs a maintainer product
   decision (Go equivalent in R4 vs. documented deferral/exclusion).
2. **Checkout-local Codex activation and guarded preparation (`ADR-0011`, `ADR-0016`):**
   Published in
   [ADR-0016-001](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/decisions/ADR-0016-001-separate-codex-activation-from-git.md)
   and `gzlite codex-activation` / `--prepare-native codex`
   (`src/gzlite/cli.py`, line 1458) to separate tracked
   `.codex/config.source.toml` from ignored local `.codex/config.toml` so
   `git pull` does not strand Codex discovery. Needs a Go product decision.
3. **Live Lite continuation (`ADR-0013` edition 2) and bare prompt routing:**
   Published in `gzlite records resume` / `gzlite records handoff` with
   `WORK.md` prose/execution selectors, optimistic revision checks, and
   `git_drift`
   ([adoption-workflow.md](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#select-the-live-lite-continuation))
   plus bare `handoff` / `handoff only` / `resume` routing (`v0.28.2`).
   [GZGL-13](../../BACKLOG.md#gzgl-13--deliver-opt-in-lite-records) covers
   `init`/`transfer`/`render`/`check` for the six record types, and
   [GZGL-04](../../BACKLOG.md#gzgl-04--carry-scoped-go-work-through-verification-and-handoff)
   covers general handoff/resume, but neither captures the live `WORK.md` CLI
   continuation contract.
4. **ADR policy access and provenance (`--adr-policy link|local`):** Published
   in [adoption-workflow.md](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/adoption-workflow.md#apply-project-configuration)
   and `bundle.lock.json`.
   [GZGL-14](../../BACKLOG.md#gzgl-14--enforce-governing-decisions-and-major-release-scope)
   covers exact-edition approval and major PRD guards, but not policy-access
   delivery/provenance.
5. **Smaller policy items needing explicit Go disposition:**
   - Initial adopter version rule (`0.0.0` unpublished bare-scaffold
     placeholder vs. `0.1.0` on first original work;
     [versioning.md](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/versioning.md#initial-adopter-project-version))
     and policy-change vs. pin-refresh distinction in release notes
     ([baseline-policy.md](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/baseline-policy.md#reproducible-execution-and-maintenance)).
   - Spaced-path behavior: GZ Lite `v0.31.0` rejects spaced operator paths
     ([AGENTS-gzlite.MD](https://github.com/tvproductions/gzlite/blob/v0.31.0/src/gzlite/resources/templates/AGENTS-gzlite.MD)),
     whereas Go Lite deliberately qualifies worktree paths containing spaces
     and Unicode (`internal/qualification/qualification_test.go`, line 47,
     `"Orchard 梨"`). Document this distinction explicitly (or separate worktree
     paths from runtime settings paths in `GZGL-18`).

### 4. [Medium] Hardcoded `0.1.0` version surfaces and `CHANGELOG.md` timing vs. `gzlite` / `gzs-release`

- **Hardcoded version surfaces:** Preparing `v0.2.0` affects more than
  `cmd/gzgl-release` and `candidate.yml` (noted in
  [BACKLOG.md](../../BACKLOG.md#proposed-first-increment--repeatable-adopter-verification)).
  Exact `0.1.0` / `v0.1.0` literals also exist in:
  - `internal/bundle/payload/bundle.json` (line 4)
  - `internal/release/release.go` (lines 30–31)
  - `cmd/gzgl-release/main.go` (line 20)
  - `internal/catalog/catalog.go` (line 132: `github.com/tvproductions/gzglite/cmd/gzglite@v0.1.0`)
  - `plugins/gzglite/skills/gzgl-update/SKILL.md` (line 17)
  - `.github/workflows/candidate.yml` (lines 26–29, 67, 84, 115, 126)
  - `internal/qualification/qualification_test.go` (line 141)
  - `cmd/gzgl-release/README.md` (line 1) and `cmd/gzgl-release/release-notes.md` (line 1)
  Deriving the target version from `bundle.json` across Go code and
  `candidate.yml` removes recurring release drift risk before `v0.2.0`.
- **Changelog timing and `gzs-release` alignment:**
  - `gzs-release` (`govzero-version: "0.1.1"`, byte-identical in `gz-skills`
    `v0.15.0` and `v0.16.4`) delegates lifecycle transitions and gates to the
    owning project, so it fits Go Lite's separate candidate and publication
    authorizations ([ADR-0005 edition 1](../decisions/ADR-0005-001-qualify-releases-on-hosted-ci.md)).
  - However, [CHANGELOG.md](../../CHANGELOG.md) did not exist in the tagged
    `v0.1.0` commit (`4b5f0fe`), was added post-release in `3e63946`, and is
    unchecked by `internal/release/release.go`.
    [docs/releasing.md](../releasing.md#publication-and-public-verification)
    currently specifies updating `CHANGELOG.md` *after publication* so the
    qualified tag object stays unchanged, whereas GZ Lite `v0.31.0`
    ([versioning.md](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/versioning.md#preparing-and-publishing-a-release),
    [release-guards.md](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/engineering/release-guards.md))
    requires the dated changelog entry inside the tagged commit and checks it
    in `release check`. Decide explicitly whether Go Lite includes finalized
    changelog notes in the candidate commit before running `candidate.yml` or
    documents post-publication changelog closeout as a deliberate Go
    difference.

### 5. [Low] Governance grouping mismatch for `GZGL-09`

- [docs/prd-1.0.0.md](../prd-1.0.0.md#functional-parity-evidence) maps
  [GZGL-09](../../BACKLOG.md#gzgl-09--ignore-an-unreadable-inactive-split-index-during-inspection)
  (unreadable inactive split-index portability bug) to **R1** (*Shared tools
  and portable writing paths*), whereas
  [BACKLOG.md](../../BACKLOG.md#r4--brownfield-conformance) places `GZGL-09`
  under **R4 — Brownfield conformance**. Align the grouping.

## Direct answers to the review questions

### 1. Shipped vs. awaiting evidence vs. planned vs. missing

| Observation class | Exact identity | Status and evidence |
| --- | --- | --- |
| Installed CLI (3 hosted OSes) | `v0.1.0` tag `3a6dcd61` → `4b5f0fe5` | **Verified** on `ubuntu-24.04`, `macos-15`, `windows-2025` (Go `1.27.5`), plus isolated tagged `go install` ([candidate run 50814376281](https://github.com/tvproductions/gzglite/actions/runs/50814376281), [post-release handoff](2026-12-21-gzglite-0.1.0-post-release.md#published-identity-and-verification)). Covers all 12 CLI commands (`internal/cli/run.go`, lines 35–53). |
| Adopter qualification (3 hosted OSes) | `v0.1.0` (`4b5f0fe5`) | **Verified for local CLI scenarios** in `TestInstalledAdopterScenarios`: fresh configure, stale-fingerprint refusal, `0.3.2` and `v0.6.0` legacy migrations, `freshen`, `baseline diff`, `verify` (passing and failing tests), `portability`, `project-settings`, `vendor`, dual-host vendoring switch, and journal recovery. **Gap:** `GZGLITE_FIXTURE_CI=1` ran `go test` inside the publisher's candidate job (`internal/qualification/checks_test.go`, lines 167–184)—not an adopter's own GitHub Actions workflow calling `gzglite verify`. |
| Native skill discovery | Prior candidate `ab5895f5` (run `50803754285`); **unobserved on `4b5f0fe5`** | **Awaiting evidence (`GZGL-02`):** Prior macOS ARM64 evidence covers Codex CLI `0.179.0` and Claude Code CLI `2.1.353` startup (before sign-in stopped model call) on `ab5895f5`. Fresh discovery on published `v0.1.0` (`4b5f0fe5`) is open on macOS and unobserved on Linux and Windows. |
| Explicitly planned (unselected) | Draft `1.0.0` PRD / `BACKLOG.md` | `GZGL-01`–`GZGL-18` (and deferred `GZGL-19`). |
| Missing from plan | vs. `gzlite v0.31.0` (`5d28ee37`) | Managed adopter instructions (`AGENTS-gzlite.MD`), `ADR-0006` strict hexagonal decision, `ADR-0016` checkout-local Codex activation, `ADR-0013` edition 2 live `WORK.md` continuation, `--adr-policy link|local`, and `0.0.0` → `0.1.0` initial-version policy. |

### 2. PRD coverage vs. published GZ Lite `v0.31.0`

- All 13 rows in [docs/prd-1.0.0.md](../prd-1.0.0.md#functional-parity-evidence)
  accurately capture core published `v0.31.0` outcomes and preserve the
  X-Plane/XPPython3 exclusion.
- No unwarranted scope was added without an upstream source or Go-specific
  justification.
- Consequential omissions are documented in Findings 2 and 3 and require
  maintainer disposition before approving the PRD.

### 3. Bidirectional traceability

- **Link integrity:** Checked all local links, local anchors, and `gzlite`
  links across `docs/prd-1.0.0.md`, `docs/roadmap.md`, `BACKLOG.md`,
  `CHANGELOG.md`, `docs/releasing.md`, both December 21 handoffs,
  `docs/feature-parity.md`, and `docs/parity-reference.md`: zero broken file or
  anchor links (including `v0.14.1:src/gzlite/cli.py#L1155`, which targets
  `def main`).
- **PRD ↔ Backlog ↔ Roadmap:** All 18 active items (`GZGL-01`–`GZGL-18`) appear
  in the PRD crosswalk; `GZGL-19` is cleanly separated under Deferred / Not
  now. Only mismatch is `GZGL-09` (R1 in PRD vs. R4 in `BACKLOG.md`).
- **Changelog ↔ Publication:** [CHANGELOG.md](../../CHANGELOG.md) accurately
  summarizes shipped `v0.1.0` capabilities and links to the verified GitHub
  release and post-release handoff, though it was committed post-tag rather
  than in `4b5f0fe` (Finding 4).

### 4. Proposed first increment (`v0.2.0`) and `gzs-release`

- **Sequencing:** Directionally strong first increment—delivers high adopter
  value on top of `v0.1.0` while keeping companion pin upgrades (`GZGL-03`) and
  three-way updates (`GZGL-05`) decoupled. Collecting `GZGL-02` native
  discovery asynchronously against `v0.1.0` aligns with `ADR-0005`.
- **Minor classification (`v0.2.0`):** Correct under
  [docs/releasing.md](../releasing.md#select-and-verify-the-release-scope) and
  upstream `docs/versioning.md` because it adds an adopter-facing CI workflow
  and verification guidance.
- **Required scope adjustments before selection:** Resolve Finding 1
  (`[no test files]` behavior), Finding 2 (`GZGL-01` managed-instructions
  wording), and Finding 4 (parameterizing hardcoded `0.1.0` surfaces and
  clarifying `CHANGELOG.md` timing).

## What is sound and should carry forward

- GovZero separation of authority: maintainer scope approval, separate
  candidate dispatch vs. publication authorizations (`ADR-0005`), private
  native evidence with public gap reporting, and read-only `baseline diff` vs.
  explicit-execution `verify` (`ADR-0001`).
- Go baseline and safety foundations: `ADR-0002` (`go 1.27.5`, `GOWORK=off`,
  `GOTOOLCHAIN=local`), `ADR-0004` edition 2 journaled recovery, `os.Lstat`
  dangling `.gzkit` symlink refusal (`internal/worktree/worktree.go`, lines
  110–120), and checksum-verified 3-platform archive plus isolated `go install`
  qualification.
- Parity discipline: X-Plane/XPPython3 excluded cleanly, forward `gzlite`
  proposal cleanly deferred as `GZGL-19`, and no speculative scope bloat.

## Maintainer decisions (recorded after review)

The maintainer confirmed the following direction for the implementing agent:

- **Prime directive — binary-star parity:** Evolve `gzglite` continuously in
  tight coupling with `gzlite`, not as a one-time snapshot against `v0.31.0`.
  Match `gzlite` by default; diverge only when there is a concrete Go-specific
  reason, and document that reason.
- **Required additions to the `1.0.0` PRD (no opt-outs):**
  - `ADR-0006` strict hexagonal architecture (Go-idiomatic equivalent: six
    parts, Go interfaces as ports, pure domain packages, hand-written fakes
    over mocks, CI import-rule enforcement, named exceptions register).
  - Managed adopter instructions fragment (`AGENTS-gzglite.MD`) linked from
    `AGENTS.md`, matching `gzlite`'s `AGENTS-gzlite.MD` model.
  - `ADR-0016` checkout-local Codex activation (`.codex/config.source.toml`
    tracked in Git, `.codex/config.toml` checkout-local and verified before
    switching) plus guarded Codex preparation (`ADR-0011`).
  - `ADR-0013` edition 2 live Lite continuation (`records resume` /
    `records handoff` with `WORK.md` selectors and revision checks) in
    `GZGL-13`, and `--adr-policy link|local` delivery/provenance in `GZGL-14`.
  - Adopter `0.0.0` (bare scaffold) → `0.1.0` (first original work) version
    rule, policy-change vs. pin-refresh release notes, and rejecting spaced
    operator-supplied runtime settings paths (`GZGL-18`).
  - Fix the drift in [docs/releasing.md](../releasing.md#publication-and-public-verification):
    commit GZ Go Lite's dated `CHANGELOG.md` entry in the candidate commit
    *before* dispatching `Qualify candidate` and enforce it in
    `gzglite release check`, matching `gzlite`.
- **Selected `v0.2.0` direction (Option B):**
  - Deliver the adopter verifier guide and pinned GitHub Actions CI recipe
    invoking the installed `gzglite verify`.
  - Deliver the first Go-adapted managed `AGENTS-gzglite.MD` fragment
    alongside the verifier workflow (matching `gzlite`).
  - Update `internal/baseline` so `gzglite verify` fails when tracked authored
    `.go` files exist with zero executed tests (`[no test files]`), while
    preserving bootstrap pass when no `.go` files exist yet.
  - Derive the release version from `internal/bundle/payload/bundle.json` in
    `internal/release/release.go`, `cmd/gzgl-release/main.go`,
    `internal/catalog/catalog.go`,
    `internal/qualification/qualification_test.go`, and
    `.github/workflows/candidate.yml`.
  - Align `GZGL-09` grouping between [docs/prd-1.0.0.md](../prd-1.0.0.md) and
    [BACKLOG.md](../../BACKLOG.md).
  - **Acceptance check:** In disposable new and existing Go repositories, the
    adopter receives `AGENTS-gzglite.MD`, the verifier workflow passes with an
    owned Go test, fails identically locally and in the disposable repository's
    own CI when the test breaks or when all `_test.go` files are removed,
    preserves `AGENTS.md` and unrelated host settings on `freshen`, and passes
    `Qualify candidate` and `gzglite release check` (including in-tag
    `CHANGELOG.md` verification) for `v0.2.0`.

## Evidence limits

- Private native observations and local qualification archives under
  `~/Library/Application Support/GZ Go Lite/qualification/50814376281` and
  `50803754285` were not inspected; published `v0.1.0` claims rely on GitHub
  release metadata (`gh release view v0.1.0`), GitHub Actions runs
  (`50814376281`, `50815474035`, `50916106961`), and the signed-off
  [post-release handoff](2026-12-21-gzglite-0.1.0-post-release.md).
- Live Codex CLI and Claude Code CLI sessions were not executed in this review;
  fresh native discovery on `v0.1.0` (`4b5f0fe5`) remains open (`GZGL-02`).
- Local `../gz-atlas` contains only a two-line `README.md`; GovZero doctrine
  checks relied on the repository docs and published GZ Lite `v0.31.0` canon.
