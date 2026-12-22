---
name: gzgl-update
description: Review or update a project's GZ Go Lite adoption using an exact target release and a reviewed fingerprint. Use for GZ Go Lite adoption, migration, and release updates.
---

# Update GZ Go Lite

Work from the adopter's Git worktree root and follow the project's instructions.

1. Select the approved release from the
   [GZ Go Lite releases](https://github.com/tvproductions/gzglite/releases).
   Download the archive for the host platform and verify it against the
   release checksums before putting the executable on `PATH`. Run
   `gzglite version --json` and compare the version, commit, and payload digest
   with the release manifest.
2. If the project uses a tagged source install, use the exact tag, for example
   `go install github.com/tvproductions/gzglite/cmd/gzglite@v0.2.0`. Confirm the
   version and payload digest with `gzglite version --json`. Use the full commit
   of the release's annotated tag as `--release-ref FULL_SHA` on every forward
   preview and apply with that executable.
3. Run `gzglite status --project .` to select the operation. Stop for an
   active writer or error. For an interruption, follow the recovery procedure
   below before starting a new preview. Use
   `gzglite freshen --project .` for an existing Go Lite adoption,
   `gzglite migrate --project .` for a recognized legacy adoption, or
   `gzglite configure --project . --host HOST` for fresh adoption. For
   configure, choose `codex` or `claude` and repeat `--host` for both.
   Preview and show the planned changes and findings to the maintainer.
4. If the maintainer approves the exact preview, repeat that command with the
   same options and `--apply --fingerprint TOKEN` from the plan. If the
   fingerprint changes, review the new preview. Proceed to verification only
   after a successful unblocked preview with no changes or a successful apply.
   A blocked or failed operation requires reconciliation first.
5. Review the project diff and run `gzglite status --project .` and
   `gzglite verify --project .`. Check each selected native host in a fresh
   project session for `gzgl-update` and the expected component sources. Check
   project scope from an outside-project session. Report repository checks and
   native discovery by host, including any findings or pending checks.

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
