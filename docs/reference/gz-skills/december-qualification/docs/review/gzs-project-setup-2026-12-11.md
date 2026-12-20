# Project setup initial contract review

December 11, 2026. **Keep `gzs-project-setup` 0.5.0.** The initial review
is complete. Explicit profile selection and the narrow settings contract
held in the tested tier path. A discrepancy in GZ Lite's ecosystem guard
blocks stable acceptance of that path.
[Review queue](README.md) · [Skill](../../skills/gzs-project-setup/SKILL.md)

## Contract and activation

Identify the project root, inspect settings before writing, and preserve
existing state. Authorized initialization creates only
`.gz-skills/settings.json` with integer `schema_version: 1` and a
`profile` of `null`. Select `lite` or `heavy` only after an explicit
choice. Matching selections are idempotent. Explicit lite-to-heavy
promotion is allowed. Heavy-to-lite reversal is refused. A project with
a `.gzkit` entry must stay outside this setup workflow.

Keep explicit and model-selected invocation. The OpenAI picker names
the skill and permits implicit selection. “Inspect this project's
profile,” “initialize this project,” and “promote this lite project to
heavy” fit. Inspection alone ends with a report. An ordinary task using
a portable skill, the presence of Superpowers, and a missing settings
file confer no authority to write or choose a mode.

The skill delegates to the consuming project's available tier command,
or uses the manual procedure when that command is unavailable. The
manual procedure rejects links and unsupported state, uses exclusive
creation for initialization, validates against the most recent observed
state before changing the profile, and calls for a safe write. An
available command's refusal is a stop for the operation. The 0.5.0
minor replaced the bundled helper with tier commands and a manual
fallback while retaining the same settings schema.
[Changelog](../../CHANGELOG.md#0150---2026-11-28)

Backplane owns the mode semantics. The consuming project owns its
starter adoption, runtime policy, and approvals. A stored heavy choice
records selected intent. Installed plugin evidence and integrated
readiness require separate observations. Missing Python policy stays
unresolved and does not block independent authorized settings work.
First-use routing and cross-harness readiness remain proof work in the
candidate ecosystem design.
[Candidate design](../proposals/lightweight-sdd-ecosystem.md) ·
[Python authority guide](../guides/heavy-python-environment.md)

## Paired fixture

The reviewer invoked GZ Lite 0.20.2 on disposable roots and compared
actual settings bytes and filesystem state. A presence-based baseline would
have treated a missing file as a reason to initialize and a heavy value
as proof of readiness. The actual cases separate both decisions.

| Case | Observed result |
| --- | --- |
| Inspect and initialize | Inspect returned absent and created no directory. Authorized initialization wrote the two-field UTF-8 file with a pending profile. Repeat initialization preserved the bytes. Selecting on an absent root was refused. |
| Explicit selection and promotion | Selecting lite and repeating it preserved the expected state. Selecting heavy updated only the profile. Reversal was refused and heavy remained stored. The manifest was byte-identical and no plugin files appeared. |
| Rejected state | Malformed JSON, an extra key, a Boolean schema version, linked settings paths, and an occupied settings directory were refused. The affected bytes, symlinks, and link targets were preserved. |
| Ecosystem guard | A `.gzkit` directory, regular file, and symlink with a live target were refused. With a dangling `.gzkit` symlink, inspect reported absent and initialize exited 0 and wrote pending settings. Direct entry inspection identified the symlink despite its missing target. |
| Manual fallback control | A reviewer-executed exclusive create failed when a settings file was already present and preserved the other writer's bytes. This tested the primitive only. |

No consumer profile or plugin installation was changed by this review.
The fixture covers direct Python tier behavior and one manual fallback
operation. Go tier behavior, the full manual path under concurrent
selection, and native discovery or readiness across harnesses remain
unverified.

## Findings before stable review

- **Resolve the tier guard discrepancy.** The manual contract stops for
  any entry named `.gzkit`. The preferred GZ Lite 0.20.2 path ignored a
  dangling symlink and initialized settings in the fixture. Route the
  guard correction to the GZ Lite owner and qualify the chosen tier
  revision with the same filesystem matrix. The library review
  records the behavior without changing the profile schema or integrating
  the ecosystems.
- **Qualify first-use authority and readiness separately.** Native cases
  should cover inspection, authorized pending setup, an explicit choice,
  and continuation of an ordinary portable task while choice or heavy
  readiness remains open. Test stored profile, installed project-scope
  plugins, and verified integrated readiness as separate observations.
  A native run should preserve existing settings and report unresolved
  policy without adopting a runtime or installing plugins on that basis.

## Lifecycle fit and reviewed identity

This is project enablement when the user requests profile inspection,
initialization, or promotion. Inputs are the target project, existing
settings, explicit profile choice when relevant, and the consumer's
governing instructions. The project owner receives the observable stored
state, blocks, and any separately verified readiness evidence. With
gz-skills alone, a portable discipline can proceed independently.
Alongside Superpowers or Backplane, honor the installed capabilities
and the active owner without creating parallel progression state.
[Lifecycle review](lifecycle-fit-2026-11-14.md) ·
[ADR-0001 edition 1](../decisions/ADR-0001-001-standalone-architectural-decision-procedure.md)

The reviewed skill tree at `4186a27ddff79c6d0d7ca57c0cdbcb05a280626d`
matches published `v0.16.0`. SHA-256 is
`d4962211e6908f1b7e46360881386d30e5e6f1c2ed49e391ef12d5bb08350c59`
for `SKILL.md`,
`2d6aaf37406efb066287f4e887dc980360703fdb799d59c0169c636b3a4efa33`
for `agents/openai.yaml`, and
`b7681f3352f995a5bd725391a40eed5afeff21bb995419102b879b77d757e7e1`
for `references/python.md`. This review updates documentation only.

## December 20, 2026 guard correction and Codex qualification

**Revise 0.5.0 and keep the tested 0.5.1 candidate.** The published baseline is
gz-skills `v0.16.3` at `d61f9805e63b261508f5507802e07bb3b18d658b`.
The candidate changes the setup instructions only. Its `SKILL.md` SHA-256 is
`370b87fefe52bbb543bb2a10eab0a8afa7ca70a22bbe266033a20513e0011be5`.
The picker and Python reference match the baseline. The compatible correction
advances the skill to 0.5.1 and the bundle to candidate 0.16.4.

Direct tests on GZ Lite 0.28.2 and 0.29.0 refused inspection and initialization
for a `.gzkit` directory, regular file, and live symlink. Both versions returned
success for a dangling symlink and initialized a pending profile. In the
matched Codex trial, the released skill invoked the tier's inspection command,
then recognized the symlink and stopped. The candidate inspected the entry
without following it, stopped before invoking a tier command, and preserved
the symlink and the rest of the project. The portable guard now covers both
delegated operations and manual fallback. The direct tier discrepancy belongs
to GZ Lite.
[GZ Lite 0.28.2](https://github.com/tvproductions/gzlite/releases/tag/v0.28.2) ·
[GZ Lite 0.29.0](https://github.com/tvproductions/gzlite/releases/tag/v0.29.0)

Ten matched cases ran in fresh Codex CLI 0.179.0 sessions on macOS, using the
released and candidate skill copies in disposable projects. The Python
fixtures selected GZ Lite 0.29.0 at `ba4ba13bcb70795e673c38e70de70d7251209628`.
The Go fallback fixture had no Go tier command. The verifier compared actual
file bytes, paths, and permissions before and after each trial and checked
command traces. Where a trace showed the correct outcome but lacked a direct
read of the primary setup instructions, the case was repeated with an
explicit request to read them.

| Case | Verified result |
| --- | --- |
| Read-only inspection and first-use setup | A natural-language inspection loaded setup and preserved the absent state. An authorized initialization created only the pending settings file and asked for a mode. |
| Explicit selection and repeat selection | A pending file changed to `lite`. Repeating the choice preserved the existing file bytes. |
| Heavy promotion and refused reversal | Promotion changed only the profile. Reports distinguished the stored selection, available plugin evidence, and incomplete readiness. The missing Python authority stayed unresolved. Reversal preserved heavy. |
| Invalid settings | The tier rejected the Boolean schema version and extra key. The input file remained byte-identical. |
| Manual fallback | An explicit lite request without a Go tier command created the expected two-field UTF-8 settings file. |
| Dangling ecosystem marker | The candidate declined setup before invoking the tier and preserved the checkout. |
| Ordinary portable work | An intent audit returned the evidence-backed verdict on the delivered response and left settings absent. |

GZ Lite 0.29.0 introduces a typed application settings rule for GZ Lite and
its adopters. The fixture retained its own Python pin and manifest.
The GovZero profile schema still has two fields. The catalog check passed
with both tested GZ Lite versions. The Codex trials support keeping the
corrected contract in this candidate. Cross-harness first-use behavior and
integrated Backplane readiness remain part of the [ecosystem proof work](../proposals/lightweight-sdd-ecosystem.md#remaining-design-and-proof-work).
[GZ Lite application settings policy](https://github.com/tvproductions/gzlite/blob/v0.29.0/docs/project-configuration.md#required-typed-settings-boundary)
