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
