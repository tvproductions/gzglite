# Install GZ Go Lite {{VERSION}}

Use Git and Go 1.27.5. Compare your archive's SHA-256 with the trusted
SHA256SUMS entry before extraction. Use Get-FileHash in PowerShell,
shasum -a 256 on macOS or sha256sum on Linux. Extract to a new directory,
add it to PATH and run `gzglite version --json`. Check the version, commit
and payload against release-manifest.json. Keep the notices alongside it.

In a Git project, preview `gzglite configure --project . --host codex`
or select claude. Review the plan before repeating the command with
`--apply --fingerprint REVIEWED_VALUE`. Run `gzglite status --project .`.
Check skill discovery separately in a fresh project session.

GZ Lite's release history uses GZ-Lite-LICENSE and GZ-Lite-NOTICE.
Go-LICENSE covers Go, go-toml-LICENSE covers the TOML parser and
x-mod-LICENSE covers the Go module parser.
