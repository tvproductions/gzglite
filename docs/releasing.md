# Releasing GZ Go Lite 0.1.0

The maintainer authorizes candidate distribution and publication separately.
This procedure describes pending work. A local build or green workflow alone
does not establish [qualification](qualification.md).

## Prepare the publisher

Use Go 1.27.5 with `GOWORK=off` and `GOTOOLCHAIN=local`. From the module root
run `go run ./cmd/gzgl-release generate`. Review and commit the payload
manifest, both catalogs and both plugin descriptors with any intended
source changes. Check the [component pins and licenses](sources.md).
The archives carry Go's LICENSE, the GZ Lite v0.14.1 history LICENSE and
NOTICE and the pinned go-toml and x/mod licenses in cmd/gzgl-release.
Refresh these copies from the module roots on upgrades. The x/tools
checksums are needed by tidy for upstream x/mod/zip tests. The CLI links
no x/tools code.

Run [verify.yml](../.github/workflows/verify.yml) on the intended commit.
Keep the actual CI run and results separate from fixture declarations.
For rehearsal, use a throwaway clone and its own local annotated v0.1.0
tag. In a clean tagged checkout with no ignored files, use a new output
directory outside the checkout. On Linux or macOS run

```sh
export GOWORK=off GOTOOLCHAIN=local
go run ./cmd/gzgl-release package --tag v0.1.0 --out ../assets
GZGLITE_TEST_MODULE=1 go test -count=1 -v -run '^TestTaggedModule$' ./cmd/gzgl-release
```

The helper builds without cgo or custom Go experiments, with GOAMD64=v1
and GOARM64=v8.0. Start the publisher command itself with the stock Go
toolchain. The module test first downloads and verifies dependencies into an
isolated cache using the checked-out go.mod and go.sum. The versioned install
then uses only a file proxy built from the tagged Git commit. It disables
direct VCS lookup and exempts just the candidate module from checksum
database lookup. It checks the installed version and payload, then requires
a local lookup failure with a fresh cache and missing candidate.
The source install lacks the archive's injected commit. To exercise a
checksummed extracted archive in disposable projects, set
`GZGLITE_TEST_BINARY` to its absolute executable path and run
`go test -count=1 -v ./internal/qualification`. Set
`GZGLITE_PINNED_FETCH=1` to include the live pinned gz-skills fetch, dual-host
switch and recovery. Tests without an extracted executable skip these cases.
The engine test process injects the interruptions. The installed executable
reviews and retries recovery. Package tests supply additional writer,
filesystem and fault coverage.

## Authorized candidate

Ensure the [manual workflow](../.github/workflows/candidate.yml) exists
on the default branch before dispatch. Obtain authorization for the candidate
branch and visibility of the workflow logs, tag object and artifacts to
repository readers. Push the reviewed commit on that branch so native hosts
can resolve it. Dispatch **Qualify candidate** for that branch and confirm
its run SHA. Do not push the tag.

The workflow verifies the three native rows, creates the annotated tag only
in an isolated runner checkout, packages once and checks the tagged module.
Each runner restores the same tag object locally, verifies the checksums,
manifest and archive contents, and runs its own executable. Preserve the
candidate artifact, the three observations artifacts and run URL before
expiry. A new tag object requires fresh qualification.

Restore in a dedicated private checkout with canonical publisher origin at
the authorized SHA. Point CANDIDATE to the downloaded candidate directory.
Inspect the tag contents and compare the object ID to the manifest.
The empty old value below prevents replacing an existing tag.

```sh
obj=$(git hash-object -t tag -w "$CANDIDATE/tag.object")
git cat-file tag "$obj"
git update-ref refs/tags/v0.1.0 "$obj" ""
cp -R "$CANDIDATE/assets" dist
mkdir dist/evidence
```

Verify SHA256SUMS independently before extraction. Retain the installed and
adopter logs verbatim under dist/evidence and review their separate JSON
rows. Verify the actual runner, shell, OS release, Go execution, writer and
recovery results. Resolve blocked rows with the maintainer.

## Private native evidence

For each of windows/amd64 with PowerShell, darwin/arm64 with Bash and
linux/amd64 with Bash, use each of Codex CLI and Claude Code CLI in a fresh
session. Use a disposable Go repository configured from the matching archive
for both hosts. Record user settings before and after. Check project scope,
the exact publisher commit, gzgl-update, Superpowers and gz-skills at the
[approved pins](sources.md#first-release-component-pins), and disabled
Backplane. Check an outside-project negative control. Review and apply a
freshen switch with `--skill-source vendor --skill gzs-project-setup`.
Confirm one vendor lock, both project discovery paths, project-only plugin
disablement and exactly one source per host in new sessions after refresh.
Keep redacted evidence locally and report any blocked combination.

Combine the six automated rows and six actual host observations as one array
in dist/qualification.json. Use the [Observation schema](../internal/release/release.go).
Each row records target, archive sha256, tag_object, kind (installed, adopter,
codex or claude), result, identity from version --json excluding go_version,
evidence basename and evidence_sha256 of the retained nonempty regular file
in dist/evidence. Record environment.os, arch, os_release, shell (pwsh or
bash) and shell_version. Automated rows require runner (windows-2025,
macos-15 or ubuntu-24.04). Host rows require host equal to kind and
host_version. Omit runner outside those images. Record pass only for observed
success. Keep the combined record and all native files private.

Run the extracted `gzglite release check --project .` and review every
record. Require a clean result and maintainer approval before publication.

## Publication and public verification

Only with separate publication authorization, publish that exact tag object
and the six unchanged assets from the candidate. Select the three archives,
release-manifest.json, release-notes.md and SHA256SUMS individually. Never
upload the whole dist directory. Run the extracted
`gzglite release check --project . --published` and confirm the public tag
and downloaded bytes. In a fresh environment with empty module cache and
bin directory run
`go install github.com/tvproductions/gzglite/cmd/gzglite@v0.1.0`.
Compare version --json, repository and payload with the manifest. Exercise
the source install against a disposable project using `--release-ref` with
the full published commit. Retain that public observation separately.
