# GZ Go Lite project support

Go Lite tracks this project's adopted release, component pins, and managed
paths in `bundle.lock.json`. Run these commands from the Git worktree root.

- `gzglite status --project .` reports the recorded release, host selection,
  and any drift or interrupted operation.
- `gzglite baseline diff --project .` inspects the Go engineering baseline.
- `gzglite verify --project .` runs the approved Go checks, including the
  project's Go tests. Use Go 1.27.5 or a later Go 1.27 patch.

For an update, install the exact target release and check
`gzglite version --json`. Preview with `gzglite freshen --project .`, then
review the changes and findings. Apply the reviewed plan with
`gzglite freshen --project . --apply --fingerprint TOKEN`. With a tagged
`go install` build, supply `--release-ref FULL_SHA` on both commands using
the full commit of the target's annotated release tag.

The project host configuration uses Codex CLI or Claude Code CLI for native
discovery. Open a fresh session in this worktree and check that `gzgl-update`
and the selected Superpowers and gz-skills sources are discoverable. The
Superpowers Backplane pin is recorded with activation deferred.

Verification builds packages into a temporary directory. When Go reports
exactly `go: no main packages to build`, verification retries the read-only
build with output sent to the system null device. That build must pass too.

## Interrupted changes and private originals

Pause writers and check status after an unexpected exit. The separate
`last_transaction` field identifies the last completed or recovered operation,
its forward fingerprint and private journal location. Match the fingerprint
before deciding whether the change finished. Completed updates have no
automatic rollback.

For `interrupted`, run the reported `recovery_command` as an argument list
to preview restoration. Save conflicting edits privately and reconcile each
reported path with its recorded original or intended result. Preview again
and review every restoration and removal. Only with approval, repeat the
recovery command with `--apply --fingerprint RECOVERY_TOKEN` using the new
recovery fingerprint. Recheck status and start a new forward preview.

The worktree's Git directory holds `gzglite-journal.json`, including original
bytes that may be sensitive. Later transactions retain previous journals as
`gzglite-*.json`. Keep them private and out of version control. There is no
automatic expiry. Preserve the current journal and keep archived originals
until the maintainer has reviewed the result and approved secure disposal.
