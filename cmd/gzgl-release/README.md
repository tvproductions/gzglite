# Install GZ Go Lite {{VERSION}}

Use Git and Go 1.27.5. Download your platform archive, `SHA256SUMS`, and
`release-manifest.json` from the [v{{VERSION}} release](https://github.com/tvproductions/gzglite/releases/tag/v{{VERSION}}).
Compare the archive's SHA-256 with the matching entry before extraction.
Use Get-FileHash in PowerShell,
shasum -a 256 on macOS or sha256sum on Linux. Extract to a new directory,
add it to PATH and run `gzglite version --json`. Check the version, commit
and `payload_sha256` against the manifest. Keep the notices alongside the
executable.

## Configure the project

Run these commands from the Git worktree root. Use `--host claude` in both
configure commands for Claude Code, or pass both host flags in both commands
to configure both hosts. Review the preview and substitute its fingerprint
before applying.

```sh
gzglite configure --project . --host codex
gzglite configure --project . --host codex --apply --fingerprint REVIEWED_FINGERPRINT
gzglite status --project .
```

## Load the update skill

### Codex CLI

Trust the reviewed worktree and run Codex from its root. In
`.codex/config.toml`, find the GZ Go Lite entry under `marketplaces`.
Use its name as `CATALOG_ID` and compare its `ref` with the manifest's
commit. Check `codex plugin marketplace list --json`. If Codex needs to
fetch the pinned catalog, run this command from the worktree root with
the configured ID.

```sh
codex plugin marketplace upgrade CATALOG_ID --json
```

Let Codex resolve the project-enabled plugins. Check for the Go Lite plugin
with `codex plugin list --marketplace CATALOG_ID --json`. Compare the
resolved commit with the configured `ref` if the host reports it.
Start a fresh session at the worktree root. Type `$` in the prompt to open
the skill picker and look for one `gzglite:gzgl-update` entry.
[Codex skill picker](https://learn.chatgpt.com/docs/build-skills#how-chatgpt-and-codex-use-skills)

### Claude Code

Trust the reviewed worktree and launch Claude Code from its root so it reads
the project's `.claude/settings.json`. Find the GZ Go Lite entry under
`extraKnownMarketplaces`. Use its name as `CATALOG_ID` and its `source.ref`
as `FULL_RELEASE_COMMIT`. Compare that commit with the release manifest.

Check `claude plugin marketplace list --json`. If the pinned catalog is
missing, substitute the configured commit and register it at project scope.
If the project's update plugin is missing, substitute the configured catalog
ID and install it at project scope.

```sh
claude plugin marketplace add 'https://github.com/tvproductions/gzglite.git#FULL_RELEASE_COMMIT' --scope project
claude plugin install gzglite@CATALOG_ID --scope project
```

Use the same project-scoped install command with `superpowers` or
`gz-skills` if the corresponding project plugin is enabled and missing.
Check `claude plugin list --json` for the plugin from the configured catalog
at project scope. Compare the installed commit with the configured commit
if the host reports it. Check the project settings below, then start a
fresh session at the worktree root and type `/` in the prompt. Look for one
`/gzglite:gzgl-update` entry.
[Claude Code plugin discovery](https://code.claude.com/docs/en/plugins/install#confirm-the-plugin-works)

### Start Claude from a subdirectory

Claude reads shared plugin settings from its launch directory. In a
subdirectory, even one `/gzglite:gzgl-update` entry can point to an older
user install. From anywhere inside the reviewed worktree, use the following
commands to start a fresh session at its root. Your shell returns to the
original directory when Claude exits.

**PowerShell**

```powershell
$root = git rev-parse --show-toplevel
if ($LASTEXITCODE -ne 0 -or !$root) { throw 'Open a Git worktree first' }
Push-Location -LiteralPath $root -ErrorAction Stop
try {
    if (!(Test-Path -LiteralPath .claude/settings.json -PathType Leaf)) {
        throw 'Missing project settings'
    }
    claude
} finally {
    Pop-Location
}
```

**Bash or sh**

```sh
(
    root=$(git rev-parse --show-toplevel) || exit 1
    cd "$root" || exit 1
    test -f .claude/settings.json || { echo 'Missing project settings' >&2; exit 1; }
    claude
)
```

At the root, check `claude plugin list --json` against the project catalog
and commit as described above. If the active source is unclear, stop and
review the plugin scopes before invoking the update skill.

### Review Claude registration

Run `gzglite status --project .`. If the state is `adopted`, continue to
discovery. If Claude registration left `.claude/settings.json` in drift,
compare the project catalog's Git URL and full commit with the reviewed
release. Stop on a different source, an explicit change to the update policy
or any unexplained edits.

Claude Code can omit `autoUpdate: false` when registering the pinned catalog.
Use the CLI for the adopted release and review the preview. Expect one
change restoring the missing `autoUpdate` field to `false` for that catalog.
If the preview blocks or shows other changes, stop and inspect the findings.
Older CLIs through v0.2.1 block this repair. A tagged source install also
needs `--release-ref FULL_RELEASE_COMMIT` on preview and apply.

```sh
gzglite freshen --project .
```

Apply the reviewed fingerprint, then confirm `adopted` before switching skill
sources.

```sh
gzglite freshen --project . --apply --fingerprint REVIEWED_FINGERPRINT
gzglite status --project .
```

### Repair duplicate update plugins

Run `localize` at the root of an adopted worktree with the command that
supports this repair. Choose one host already recorded in the lock. Use
`--host codex` for Codex or `--host claude` for Claude Code.

```sh
gzglite localize --project . --host claude
gzglite localize --project . --host claude --apply --fingerprint REVIEWED_FINGERPRINT
```

Review the selected commit, source layer, file, plugin key and values.
A shared disable also affects teammates who use that older source in the
project. An ignored, untracked Claude local override can be removed for
this checkout alone. Apply only after reviewing every proposed edit.
Run the preview again and expect zero changes. The project keeps its
locked release. Use `freshen` separately for upgrades.

The CLI checks historical tags and catalogs against the Go publisher
during preview and apply. Allow network access for those checks. A tagged
source install also requires `--release-ref FULL_RELEASE_COMMIT` for the
running build on both calls. Reconcile an unknown publisher, an ambiguous
registration, companion conflicts or loose update skills before retrying.

For an interrupted repair, keep Claude's local file ignored and untracked.
Review the offline restore before applying its own fingerprint.

```sh
gzglite localize --project . --recover
gzglite localize --project . --recover --apply --fingerprint RECOVERY_FINGERPRINT
```

Restart the host at the worktree root. From a nested directory, use the
[Claude launch commands](#start-claude-from-a-subdirectory). Check the
pinned source and repeat the outside control below.

### Check project scope

After a release change, repeat the host checks for the new catalog ID and
commit. If `status` reports `adopted` but the picker is empty, check the
new catalog's registration and project plugins again. Confirm that the
previous version is inactive and the new one appears once at the root.
If a user or inherited setting activates a second copy, stop and review its
source with the project owner.

For each configured host, start a separate fresh session outside the
worktree and use the same picker to confirm the project-selected update
skill is absent there.
If native discovery is unavailable, use the CLI maintenance workflow in
the project's `.gzglite/README.md`.

## Notices

GZ Lite's release history uses GZ-Lite-LICENSE and GZ-Lite-NOTICE.
Go-LICENSE covers Go, go-toml-LICENSE covers the TOML parser and
x-mod-LICENSE covers the Go module parser.
