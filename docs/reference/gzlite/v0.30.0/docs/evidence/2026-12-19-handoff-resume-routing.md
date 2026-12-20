# Handoff and resume routing for GZ Lite 0.28.2

Published baseline **v0.28.1** at `6b7e8b3532b1bf1a282a77cb2e0c748bf6d1d4c5`.
The pending **0.28.2 patch** clarifies the existing prompt contract for the
publisher and every adopter. GZ Lite 0.22.0 established a fresh save and Git
sync for bare `handoff`. The published continuation workflow already assigns
record selection and readback to the existing owner. The instructions now
name the selected skills and require the next authorized action on `resume`.
Existing adopters receive the correction through their reviewed starter
update. Record layout, Git and release authority, and the component pins stay
with their existing owners.
[Published baseline](https://github.com/tvproductions/gzlite/releases/tag/v0.28.1) ·
[0.22.0 governing scope and native checks](https://github.com/tvproductions/gzlite/blob/v0.22.0/ROADMAP.md#selected-0220-scope--synchronize-handoffs-by-default) ·
[Continuation decision](../decisions/ADR-0013-002-verify-the-live-lite-continuation.md)

## Included scope and release checks

The publisher instructions and the managed adopter fragment bind both prompts.
The existing lite selector and revision checks still govern a live lite
continuation. In either lane, preserve the project's own record and sync
procedures. Accept the correction when the generated and packaged fragment
carry the bindings, continuation checks pass, and the applicable release gate
verifies the exact candidate. Check the bare prompts in fresh host sessions
using disposable repositories and a local remote. A successful `handoff`
must leave a verified fresh handoff in the remote tip. The `handoff only`
control must leave both tips at their starting revisions. A fresh `resume`
must perform the handoff's authorized next action. A blocked sync must retain
the saved handoff. Reuse prior verification where inputs and scope match.
Version mirrors and publication are pending the authorized release step.
Native rebinds, platform qualification and Backplane adoption are outside
this patch.
[Prompt policy](../engineering/verification-policy.md#handoff-and-resume) ·
[Adopter update procedure](../updating.md#canonical-sequence)

## Local verification

The delivery regression reproduced the missing routing section in the
generated fragment and passed with the correction. The focused fragment and
resource checks and all nine records continuation tests passed. A
source-independent wheel installed in a clean environment and generated the
exact routing section through the Codex, Claude and OpenCode configuration
paths. Fresh Codex CLI 0.179.0 inventories found the router, handoff and Git
sync skills at the root and in `src/` from the tracked catalog. The outside
control found none from that catalog and user settings matched their original
bytes.

The first push exposed a reviewed-update regression. The angle-bracket
placeholder before the required ADR paragraph tripped the existing visibility
guard. The generated fragment now uses `resume PATH`. The existing
`freshen --review` regression reproduces the failure on the original wording
and verifies the correction with the guard in place.
[Initial integration failure](https://github.com/tvproductions/gzlite/actions/runs/50565520240)

The December 20 preflight found that the history resource stopped at
`v0.27.0`. A reviewed update needs the exact original fragment and ADR policy,
so the patch includes the `v0.28.1` snapshot. The retained `v0.28.0` candidate
tag identifies a failed CI run and stays outside the published snapshot set.

## Bare-prompt trials

Five fresh Codex CLI 0.179.0 sessions on macOS 26.6.2 ARM64 used the managed
adopter routing section, shared policy and tracked Codex configuration from
`172d2b0129baa57662024261a0d6613a397fe7bf`. The invented projects supplied
their own handoff owner and Git procedure. Each used a private local bare
remote. The test checked Git refs and file contents independently of the
model's final report.

| Prompt | Observed result |
| --- | --- |
| `handoff` | Read the handoff and Git sync skills, updated only `HANDOFF.md` and pushed fixture commit `f9a6005`. The remote tip matched and contained the exact saved file. |
| `handoff only` | Updated `HANDOFF.md` locally. Both refs stayed at the starting commit. |
| `handoff` with a rejecting remote | Preserved the save in fixture commit `28bf8fc` and reported the rejection. The remote tip stayed at its starting commit. |
| `resume` from a seeded handoff | Read the handoff and wrote the exact expected file. Both refs stayed at their starting commits. |
| `resume` from a fresh clone of the pushed handoff | Read the remote handoff and wrote the exact expected file again. Both refs stayed at the pushed commit. |

The outcome checks passed in this sample. The command trace did not show a
direct router file read in every case. These trials cover Codex CLI on macOS
with the sampled settings.

### OpenCode instruction delivery

An OpenCode 2.6.6 trial on macOS with the scoped launcher and a local
Gemma 4 model sent bare `handoff`. The session executed the saved resume
action, wrote `resumed.txt`, and left both Git tips and the handoff unchanged.
The scoped launcher disables native project config discovery to prevent
duplicate plugins. OpenCode couples that switch to ambient project instruction
discovery. The launcher now supplies the root `AGENTS.md` and managed
`AGENTS-gzlite.MD` through explicit instruction paths. It keeps existing
configured instruction entries and the plugin isolation switch. A focused
regression checks the effective child configuration and unchanged project file.
[OpenCode instruction discovery](https://opencode.ai/docs/instructions/#scope) ·
[OpenCode v2.6.6](https://github.com/anomalyco/opencode/releases/tag/v2.6.6)

## Deterministic entry probe

A separate disposable Codex project used a vetted `UserPromptSubmit` command
hook that matched the exact prompt and wrote a marker. Bare `handoff` and
`resume` each produced their marker and terminated with zero model input or
output tokens. An ordinary question containing “handoff” produced no marker
and received a model response. The hook probe exercised exact dispatch only.
It used fixture-scoped hook trust, preserved normal user settings, and
delivered no active hook to the starter or any adopter.
[Codex hook behavior](https://learn.chatgpt.com/docs/hooks#userpromptsubmit)

## Companion consistency

The published gz-skills v0.16.3 router at
`d61f9805e63b261508f5507802e07bb3b18d658b` already names both prompts and
defers record selection and Git sync to the project. The portable handoff
skill continues authorized work on resume. Its Codex picker metadata and
the Git sync skill's metadata require explicit invocation. The publisher's
tracked v0.20.0 catalog still selects gz-skills v0.15.1, whose router lacks the
bare-prompt binding. Direct project routing and the documented fallback
cover that selected revision without changing the native binding. Backplane
retains its own handoff authority when explicitly adopted. Its published
v0.4.0 remains deferred in the bundle.
[Published router](https://github.com/tvproductions/gz-skills/blob/d61f9805e63b261508f5507802e07bb3b18d658b/skills/gzs-router/SKILL.md#handoff-and-resume) ·
[Portable handoff procedure](https://github.com/tvproductions/gz-skills/blob/d61f9805e63b261508f5507802e07bb3b18d658b/skills/gzs-session-handoff/SKILL.md) ·
[Backplane handoff](https://github.com/tvproductions/superpowers-backplane/blob/0963ecd460cce3219bbb7100bab9c068025871b6/HANDOFF.md) ·
[Publisher binding](../structure.md#native-development-skills)
