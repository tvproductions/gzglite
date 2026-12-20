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
   `go install github.com/tvproductions/gzglite/cmd/gzglite@v0.1.0`. Confirm the
   version and payload digest with `gzglite version --json`. Use the full commit
   of the release's annotated tag as `--release-ref FULL_SHA` on every forward
   preview and apply with that executable.
3. Run `gzglite status --project .` to select the operation. Use
   `gzglite freshen --project .` for an existing Go Lite adoption,
   `gzglite migrate --project .` for a recognized legacy adoption, or
   `gzglite configure --project . --host HOST` for fresh adoption. For
   configure, choose `codex` or `claude` and repeat `--host` for both.
   Preview and show the planned changes and findings to the maintainer.
4. If the maintainer approves the exact preview, repeat that command with the
   same options and `--apply --fingerprint TOKEN` from the plan. If the
   fingerprint changes, review the new preview. When the plan has no changes,
   proceed to verification.
5. Review the project diff and run `gzglite status --project .` and
   `gzglite verify --project .`. Check each selected native host in a fresh
   project session for `gzgl-update` and the expected component sources. Check
   project scope from an outside-project session. Report repository checks and
   native discovery by host, including any findings or pending checks.
