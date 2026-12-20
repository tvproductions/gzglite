# Mandatory Python settings requirements

The maintainer requires Pydantic Settings and a consistent configuration regimen
for the GZ Lite publisher and every Python adopter in both lanes. The requirement
supersedes the opt-in intent of [issue #15](https://github.com/tvproductions/gzlite/issues/15).
[Approved architecture](../decisions/ADR-0020-001-require-typed-python-settings.md)

1. Every project MUST identify the configuration owner for each deployed
   artifact, inventory each supported setting and maintain a single typed
   application settings boundary using `pydantic-settings`. Declare and lock
   the dependency at the owning boundary. Libraries and embedded plugins must
   identify their configuring consumer or host and accept validated settings
   through that interface. Exercise that boundary in the adopter's tests.
2. Document each setting's name, type, allowed values, default, sensitivity,
   allowed sources, precedence, path base, and reload behavior. Apply the
   documented order from model defaults through the one selected file and
   permitted environment overrides to explicitly supplied CLI/API values.
   Reject unsupported fields, values, schema versions and invalid explicit
   paths before performing application work. Keep secrets out of versioned
   files and redact values in diagnostics and validation failures.
3. Read release identity and pin data from their existing authorities. Keep
   application settings, package/tool metadata, release identity, host state,
   and project policy under their respective owners. Derive operational values
   from their authoritative inputs and inventory remaining hard-coded settings.
4. Migrate the publisher's own operator settings first and prove compatibility
   with existing CLI/environment inputs. Update generated guidance, the worked
   reference, and adoption and release acceptance for both lanes. Existing
   adopters need a reviewed migration that preserves behavior, settings and
   host ownership. Record unsupported deployment combinations as open evidence.
5. Verify source precedence, omitted flags, invalid and unknown settings,
   explicit file selection, redaction, independence from ambient process state,
   startup validation, service/library/embedded consumer wiring where applicable,
   and installed-artifact behavior. Record exact locked dependency and managed
   runtime evidence, including the supported embedded family when applicable.
6. Ship `gzl` and `gzlite` as synonymous executable entry points. Put runtime
   settings schema and validation in the CLI. Return structured success and
   a failing exit status for invalid settings so skills and scripts can use
   the same code path as people at a terminal.
7. The publisher and every adopter SHALL load a real `settings.json`. A
   missing or invalid file fails verification, including for a bare scaffold.
   After implementation, the gate must verify that the project's actual
   Pydantic Settings boundary accepts the file. Installing a dependency or
   creating an unused file cannot establish conformance.
   [Executable settings gate](../decisions/ADR-0021-001-enforce-python-settings-conformance.md)

The baseline for this release was `v0.28.2` at `385ef7895dff4e4aed3325bb5cd8e3bae9f777e4`.
The **0.29.0 minor** includes the mandatory file and executable settings
gate in ADR-0021, the
[startup freshness correction](../evidence/2026-12-20-adopter-startup-freshness.md),
and removal of the rolling cutoff hard-coded in the release history builder.
Publisher adoption, generated guidance, and an exercised existing-adopter
migration form the release boundary. Native rebinds, platform qualification and
Backplane activation remain deferred. The tagged release commit reconciles the
version mirrors.

## Candidate evidence

Managed CPython 3.14.11 exercised the publisher and reference with locked
Pydantic 2.14.4 and Pydantic Settings 2.16.4. The vendor control rejected an
invalid cache before invoking Git and gave explicit overrides precedence over
environment values. A preserved settings file from an invented adopter yielded
the same resolved values and source labels under the `v0.28.2` reference and the
typed candidate. The file bytes matched before and after both runs.

The history tool reproduced the packaged history from the verified `v0.28.2`
tag, and the reviewed update test preserved local rules while delivering the
new mandatory startup instruction. Routine Ruff and ty checks, resource parity,
catalog validation, and the published version mirror checks passed. The current
publisher cognitive check measured 1,590 functions at a maximum of 15 with no
violations. The historical failed baseline measured a maximum of 34 with 55
violations. The intervening remediation shipped separately in 0.27.0.
[Historical cognitive baseline](../evidence/2026-12-14-gz-mindload-qualification.md)

The 575-test integration run caught two failures. The entry-point test expected
the previous command list, and the reference CLI read version metadata during
ordinary argument parsing. After correcting both, all 73 tests in the affected
suites passed. The rebuilt reference passed its isolated installed checks. A
clean installation of the rebuilt GZ Lite wheel returned identical version,
settings schema and settings check results from `gzl` and `gzlite`.
The full distribution check also passed its wheel resources, source archive,
installed records, Codex operations, reviewed updates and adopter-verifier runs.

The local Codex session used the tracked 0.20.0 catalog, which still selects
Superpowers 7.0.2 and gz-skills 0.15.1. The published bundle selects 7.1.0 and
0.16.3. Native selection updates and fresh host qualification are separate
from this candidate. Backplane 0.4.0 remains deferred. The local uv 0.13.9
satisfies the compatibility floor. The official stable 0.14.0 is selected
in CI.

## Executable settings gate

ADR-0021 adds a fail-closed checkout gate. The publisher loads its checkout
`settings.json` or the corresponding wheel resource. Explicit missing publisher
settings blocked configure before its handler ran. The installed wheel passed
startup with its own file and rejected a missing explicit selection.

Both adopter commands rejected a missing file. Implemented fixtures rejected a
missing loader declaration, a wrong return type, an application-invalid field,
a loader that ignored file absence, and the lack of a direct settings dependency.
The worker also rejected a loader that returned the dependency's bare
`BaseSettings` instead of a model defined in the checkout. The workspace fixture
exercised the locked member's real model. Installed
adopter verification exercised bootstrap, implementation, the ordinary hook,
and the standalone CLI against the same project. The worked application now
requires its settings file and exposes its real loader to the conformance gate.
The affected application, parser, and verification suites ran 76 cases with
one platform-specific skip and no failures. The targeted follow-up passed the model-ownership,
workspace, strict parsing and publisher precedence controls, and the rebuilt
wheel reached the registered loader in the installed adopter fixture.
Ruff, ty, lock and package-resource parity checks passed. The current publisher
cognitive corpus measured 1,618 functions with zero violations of ceiling 15.
The full publisher gate reached the registered settings loader and ran 585
tests with no failures and two platform-specific skips.

The first hosted run failed while locking the verifier fixtures offline on a
fresh uv cache. A publisher sync from a lock can fetch the wheels without
populating the registry metadata needed to resolve a new fixture lock. Fixture
setup now allows metadata resolution and uses the publisher's installed locked
Pydantic Settings version for its direct dependency. Bootstrap failure,
implemented loader, and workspace member checks passed with an empty uv cache.
[Initial CI run](https://github.com/tvproductions/gzlite/actions/runs/50649179047)

The follow-up CI run passed the full unittest step and reproduced a separate
cold-cache failure in the reference wheel install. The isolated installer now
allows metadata and artifact fetching, with dependency resolution constrained
to the publisher lock. It reports the install diagnostics on failure. The
reference and publisher wheels each passed in an independent empty uv cache.
[Distribution failure](https://github.com/tvproductions/gzlite/actions/runs/50649667637)

## 0.29.0 release preparation

The December 20 candidate starts at `e0bbc503f1b52881658f44d766df424f60e18c3c`.
All three hosted jobs passed on that implementation commit. The candidate
reconciles the bundle, package, lock, both starter plugin manifests, both
catalog names and their packaged copies to 0.29.0. The lock diff changes only
the publisher version. Rebuilding the history through published v0.28.2
matched the checked-in resource byte for byte. The release guard returned zero
findings with a temporary candidate tag in a separate local clone.
[Implementation CI](https://github.com/tvproductions/gzlite/actions/runs/50650073336)

All four publisher hooks passed on managed CPython 3.14.11. Unittest ran 586
tests with two platform skips and no failures. The publisher settings check
reached the declared application loader. Both catalogs and the packaged
resource mirrors validated, and the source-independent wheel and source
archive built with version 0.29.0. The installed-distribution gate passed
against the isolated candidate tree `002e295e5269cfd8d7b9c16ac44dda1f7972c67f`.

The startup inventory matched all 85 registry package versions across the
publisher, worked workspace and standalone X-Plane locks to PyPI. The exact
upstream tags match the bundle's Superpowers 7.1.0, gz-skills 0.16.3 and
deferred Backplane 0.4.0 selections. Managed Python 3.14.11 and 3.12.16 match
their supported family patches. Local uv 0.13.9 meets the declared floor. CI
and the build backend select the current 0.14.0 release. The locked OSV audit
reported zero known advisories and zero skips for 83 publisher and 76
standalone X-Plane dependencies.
[uv](https://github.com/astral-sh/uv/releases/tag/0.14.0) ·
[Astral-managed builds](https://github.com/astral-sh/python-build-standalone/releases/tag/20261215)

The Lizard preflight found one settings lock check at 21. Splitting the
manifest declaration check from lock validation preserved the existing paths
and diagnostics. Six focused settings tests passed. Ruff C901 passed and
Lizard measured 1,703 functions with a maximum of 20 and no violations.
The qualified cognitive check measured 1,619 functions with a maximum of 15
and no violations. The historical failure at 34 with 55 violations remains
in the qualification record. Branch-enabled coverage measured 88% over the
three parent-process settings modules. Cosmic Ray killed 24 parser mutants.
The surviving `is not` to `!=` change is equivalent for the built-in value
types produced by this JSON decoder. All workers finished normally.
[Historical cognitive baseline](../evidence/2026-12-14-gz-mindload-qualification.md)

Deptry and the import contract passed. Vulture flagged five unused parameters
required by the Pydantic Settings callback signature. Bandit reported 65 low
findings and one medium finding. The medium finding is the pre-existing YAML
load call that uses a `SafeLoader` subclass. Interrogate measured 59.2%
docstring presence against its default 80% threshold. The same check measured
59.7% on v0.28.2.

Fresh Codex discovery resolved the tracked publisher catalog at the root and
in `src/`, with no entries from that catalog in the outside control. The
standalone X-Plane check passed on managed Python 3.12.16. Current-bundle
native discovery, Windows CLI qualification and embedded XPPython3 remain
open. Backplane remains deferred.

## Publication

GitHub published **v0.29.0** on December 20, 2026. The annotated tag resolves to
`ba4ba13bcb70795e673c38e70de70d7251209628`. The publisher gate, release-integrity
job and standalone X-Plane job passed on that exact commit. The published
release guard returned zero findings.
[GitHub release](https://github.com/tvproductions/gzlite/releases/tag/v0.29.0) · [Exact-release CI](https://github.com/tvproductions/gzlite/actions/runs/50657140698)
