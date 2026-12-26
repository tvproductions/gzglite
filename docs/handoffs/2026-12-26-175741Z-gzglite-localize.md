# GZGL-12 Windows handoff after the nested Claude replay

## Resume here

Continue [GZGL-12](../../BACKLOG.md#gzgl-12--repair-activation-and-prove-the-fallback)
with a read-only authenticated invocation of `gzgl-update` on Codex CLI and
Claude Code. The maintainer authorized both hosts using the saved isolated
profiles. Both reported signed out at this checkpoint. The maintainer must
complete each host's interactive sign-in before its live check.
[Discovery and invocation evidence](../qualification.md#starting-claude-from-a-nested-directory)

On the same Windows machine, use the disposable copy of saved profile A.
In a fresh PowerShell window, check the fixture before setting either home.
If temporary storage has expired, rebuild the disposable project and caches
using the [Windows controls](../qualification.md#windows-inherited-update-plugin).
Keep credentials and raw diagnostics private. Stop if a host needs a personal
profile change or if the source is ambiguous.

```powershell
$sessionDir = Join-Path $env:TEMP 'gzgl12-live-review'
Set-Location -LiteralPath $sessionDir -ErrorAction Stop
foreach ($file in 'A/codex/config.toml', 'A/claude/settings.json', 'adopter/.gzglite/bundle.lock.json') {
    if (!(Test-Path -LiteralPath $file -PathType Leaf)) { throw "Missing $file" }
}
$env:CODEX_HOME = Join-Path $sessionDir 'A/codex'
$env:CLAUDE_CONFIG_DIR = Join-Path $sessionDir 'A/claude'
codex login status
claude auth status
```

For a signed-out host, the maintainer can run `codex login` or
`claude auth login` in that window. Recheck status in the same environment.
Run the following checks separately for each available host.

1. Start in `adopter` under the session directory. Confirm the verified
   [v0.2.1 control](../qualification.md#reviewed-inherited-plugin-repair)
   matches the lock and reports `adopted`. Check the outside inventory in
   the separate `outside` Git repository before and after the session.
2. Require one enabled Codex path or one loaded Claude plugin directory at
   the project root. Match the catalog commit and `gzgl-update/SKILL.md`
   bytes to the locked v0.2.1 source. Invoke the skill for a read-only
   adoption review. Record the selected path and observed operation separately
   from installation and discovery. Check the project and user settings
   digests again.
3. Recheck the [root launch from a subdirectory](../../cmd/gzgl-release/README.md#start-claude-from-a-subdirectory)
   from `adopter/sub`. Direct nested Claude inherited v0.2.0. The root launch
   selected one pinned v0.2.1 source and preserved the outside v0.2.0 control.
   Record each live result or remaining gap in [qualification](../qualification.md#installed-replay-and-invocation-status)
   and update the owning backlog item.

## Save point

The [previous handoff](2026-12-26-145130Z-gzglite-localize.md) covers the
two-profile repair. Commit `c999d6d` added independent user and project
drift checks, input restoration and file mode comparisons. The installed
control and private CLI cases passed for both hosts. The full Windows Go
workflow passed locally. The later guide edits passed the release packaging,
internal release and qualification package tests, Go build and diff checks.
PowerShell startup diagnostics and Git Bash plugin inventory verified the
documented root launch. Codex discovered the project copy at both depths.
Use the commit adding this handoff as the sync point and check its hosted
Verify run separately.

[v0.2.1](2026-12-23-181741Z-gzglite-0.2.1-post-release.md#published-release)
remains the latest published release. The maintainer still owns the next
[release scope and target](../releasing.md#select-and-verify-the-release-scope).
The selected candidate needs its own archive and catalog replay. Companion
repair and the managed skill copy decision remain under GZGL-12.
