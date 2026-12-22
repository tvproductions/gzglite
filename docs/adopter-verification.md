# Verify an adopted Go project

Use the installed GZ Go Lite v0.2.0 verifier in a checkout with one root Go
module. The verifier supports Go 1.27.5 and later 1.27 patches. Use exactly
Go 1.27.5 locally when reproducing the supplied CI workflow.

## Run locally

Download the archive for your platform. Verify its SHA-256 against the
matching entry in the release's `SHA256SUMS` before extraction. Use the
same platform archive and checksum as CI when comparing runs byte for byte.
Extract into a new directory, add it to your PATH and run these commands
from the adopter checkout. [GZ Go Lite v0.2.0 release](https://github.com/tvproductions/gzglite/releases/tag/v0.2.0)

```sh
gzglite version --json
gzglite verify --project .
```

Compare the first result with `release-manifest.json` for the version, commit
and payload identity. The verifier prints a JSON report with each check's
state and the Go diagnostics. Exit 0 means the applicable checks passed.
Exit 1 means a required check failed or was blocked.

## Use GitHub Actions

Copy the [pinned workflow](examples/verify-gzglite.yml) into your project's
`.github/workflows/`. Set the repository Actions variable
`GZGLITE_ARCHIVE_SHA256` to the trusted SHA-256 for
`gzglite_0.2.0_linux_amd64.tar.gz` from the release. The workflow verifies
the digest before it extracts the archive and runs the same command as local
verification. Review the version and archive digest together when updating
the pin. Keep project-specific checks, coverage commands and schedules in
your own workflow.

## Add the first Go test

A configuration-only module can verify while there are no tracked authored
Go files. With no packages, the report marks vet, test, and build as
`not_applicable` and still checks module metadata. The first `git add` of an
authored `.go` file makes a passing test in a project-owned package required
locally. Committing that source makes the same rule apply in CI.

Add an actual test and run the verifier. One passing test does not cancel a
failure elsewhere in the suite. A suite with no test files, all tests
skipped, or no selected tests fails the test gate once it applies.

Existing v0.1.0 adopters can review `gzglite freshen --project .` to add the
managed instruction fragment and link. Apply the reviewed fingerprint after
checking the proposed changes. Resolve fragment conflicts in the project
before reviewing a new preview.
