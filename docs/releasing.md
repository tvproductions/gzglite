# Releasing GZ Go Lite

The maintainer authorizes candidate distribution and publication separately.
Require a successful candidate workflow for the exact commit and tag object.
Its final release check verifies the candidate bytes and six required evidence
rows. [Hosted release decision](decisions/ADR-0005-001-qualify-releases-on-hosted-ci.md)

## Release workflow and skill

Use GZ Lite's scope and version decision model. The next-major PRD sets
direction, the roadmap sequences outcomes and the backlog supplies the scoped
work. The selected release record binds the exact work and acceptance gates
to one pending version. Check that record against the published tag at session
start and surface any pending target and blocker.

For explicit release advice, candidate preparation or publication, use the
portable `gzs-release` procedure from the development binding confirmed for
the current session. If native discovery is unavailable, follow this owning
procedure directly. Superpowers owns feature development, the Go tooling and
hosted workflow qualify the candidate, and the maintainer authorizes candidate
distribution and publication separately. Go Lite's `gzgl-update` skill guides
adopters through installing and updating from published releases.
[GZ Lite workflow ownership](https://github.com/tvproductions/gzlite/blob/v0.31.0/docs/versioning.md#ecosystem-policy-authority-and-consistency) ·
[Portable release procedure](https://github.com/tvproductions/gz-skills/blob/v0.16.4/skills/gzs-release/SKILL.md)

## From product intent to published change

The maintainer confirmed this release relationship as GovZero canon. Go Lite
follows the policy established in GZ Lite `v0.31.0` at
`5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6`. Go Lite owns its records, version
selection and release authority. [Published versioning policy](https://github.com/tvproductions/gzlite/blob/5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6/docs/versioning.md#roadmap-and-changelog) ·
[Approved publication boundaries](https://github.com/tvproductions/gzlite/blob/5d28ee37ea3d1aa06ee041713977ebcc42c5c7d6/docs/decisions/ADR-0017-001-limit-lite-views-to-their-release-boundaries.md)

1. **Next-major PRD → roadmap and backlog.** The PRD defines the next major's
   product outcomes, requirements, exclusions and acceptance. The
   [roadmap](roadmap.md) derives its milestones from those requirements and
   sequences them through that major. The [backlog](../BACKLOG.md) derives its
   scoped work plans from the same requirements. Link each milestone to the
   work that fulfills it. Promote an outcome to **Now** when its scope and
   success condition are selected and linked.
2. **Backlog segment → release scope.** Select the work that together delivers
   a bounded increment toward the major. Link the PRD requirements, selected
   work and its roadmap outcome from the release
   design or release record. The work records link back to that scope once
   selected. Use one pending release target for the selected bundle.
3. **Release scope → implementation and evidence.** Develop and verify the
   selected work. Record the implementation revision, commands, observed
   results and limits with the work or release. Reconcile actual changes and
   evidence against the selected scope. A handoff links to the next action or
   blocker in the owning record so a successor can resume from current evidence.
4. **Qualified changelog → published release and roadmap reconciliation.**
   Commit the dated [changelog entry](../CHANGELOG.md) with the release link
   and any adopter action before qualifying the candidate. Confirm exact
   tag and release membership at publication. Link shipped work to
   publication, retire a fully shipped roadmap outcome and keep any
   unfinished outcome tied to its open work.
   Retain the scope and evidence for future review. At the major boundary,
   start the next roadmap and scoped backlog from the next major's PRD.

### Select and verify the release scope

At requirements intake, implementation planning and closeout, reconcile the
same scope record. Establish the actual published version, annotated tag and
commit from Git and the release. Check the changelog and applicable Go version
mirrors, including installed `version --json`, bundle and plugin/catalog
metadata. Record any missing publication evidence as unknown.

| Release kind | Governing work |
| --- | --- |
| Major, including `1.0.0` | A newly written PRD for that major defines outcomes, requirements, boundaries and compatibility. |
| Minor | A coherent selected bundle of requirements and work advances the product. During `0.x`, use a minor for new obligations or adoption changes requiring reconciliation. After `1.0`, use a minor for compatible additions or deprecations. |
| Patch | A compatible correction or clarification restores an existing commitment. Link the underlying defect and its acceptance check. |

Classify the complete selected diff from the published baseline using the
highest applicable increment. After `1.0`, an incompatible public contract
change requires a major. Consider commands and output, managed state,
preservation and conflict behavior, baseline requirements and adopter guidance.
Reuse a valid pending target. Reconcile version mirrors at release preparation.

Keep the following in the owning release design or release record:

- Published baseline and exact revision, pending target and release kind.
- Roadmap outcome, linked governing PRD, requirements/work items or defects,
  and the measurable release acceptance gates.
- Included completed work and evidence, included remaining work, and
  deferred or excluded items.
- Compatibility and migration impact, version mirror checks, unresolved
  decisions and publication status.

Select scope before dependent implementation planning. Resolve gaps in the
scope, required PRD, classification or evidence before claiming the affected
planning, closeout or release step is complete. Keep approved scope changes
with the maintainer. Use the release record for draft notes and the Go
maintainer's existing authorization steps for candidate and publication.

For the published `v0.1.0` control, trace the
[approved adopter scope](superpowers/specs/2026-12-20-gzglite-0.1.0-release-design.md#purpose-and-scope)
through the [implementation plan](superpowers/plans/2026-12-20-gzglite-0.1.0-implementation.md)
and [release evidence](handoffs/2026-12-21-gzglite-0.1.0-post-release.md#published-identity-and-verification)
to the [changelog entry](../CHANGELOG.md#010---2026-12-21). The existing scope
and work plan preserve the first release's history.

## Prepare the publisher

Use the approved target and release record for the current candidate.
Beginning with the [v0.2.0 scope](superpowers/specs/2026-12-21-gzglite-0.2.0-release-scope.md),
commit the dated entry for the target in `CHANGELOG.md` before tagging the
candidate and dispatching **Qualify candidate**. Use the applicable Added,
Changed, Deprecated, Removed, Fixed or Security headings. Include the exact
release link and any required adopter action. Qualification and
`gzglite release check` must verify the release entry in the tagged commit.
Record the actual publication status in the release scope.

The version in `internal/bundle/payload/bundle.json` drives the generated
catalogs, publisher helper and candidate workflow. Compare the installed
identity, both native plugin descriptors, the install instructions and
manifest with the selected version and exact annotated tag.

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
For rehearsal, use a throwaway clone. Create an annotated tag from its
embedded bundle version in that clone only. Use a clean tagged checkout
with no ignored files and a new output directory outside the checkout.
On Linux or macOS run

```sh
export GOWORK=off GOTOOLCHAIN=local
version=$(go run ./cmd/gzgl-release version)
tag="v$version"
git tag -a "$tag" -m "GZ Go Lite $version"
git checkout --detach "refs/tags/$tag"
go run ./cmd/gzgl-release package --tag "$tag" --out ../assets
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
`go test -count=1 -v ./internal/qualification`. The v0.1.0 upgrade scenario
also uses `GZGLITE_TEST_PREVIOUS_BINARY` for the checksummed predecessor
executable and `GZGLITE_TEST_PREVIOUS_SHA256` for its archive digest. Set
`GZGLITE_PINNED_FETCH=1` to include the live pinned gz-skills fetch, dual-host
switch and recovery. Tests without an extracted executable skip these cases.
The engine test process injects the interruptions. The installed executable
reviews and retries recovery. Package tests supply additional writer,
filesystem and fault coverage.

## Authorized candidate

Ensure the [manual workflow](../.github/workflows/candidate.yml) exists
on the default branch before dispatch. Obtain authorization for the candidate
branch and visibility of the workflow logs, tag object and artifacts to
repository readers. Push the reviewed commit on that branch. Dispatch
**Qualify candidate** for that branch and confirm its run SHA. Do not push the tag.

The workflow runs Verify on all three platforms, creates the annotated tag
in an isolated runner checkout, packages once, and checks the tagged module.
Each exercise runner restores the same tag object, verifies the checksums,
manifest and archive contents, and runs its own executable. A final job
assembles the six installed CLI and adopter rows and runs the extracted
candidate's release check. Preserve the candidate artifact, the three
observations artifacts and the successful run URL before expiry. A new tag
object requires fresh qualification.

Restore in a dedicated private checkout with canonical publisher origin at
the authorized SHA. Point CANDIDATE to the downloaded candidate directory.
Inspect the tag contents and compare the object ID to the manifest.
The empty old value below prevents replacing an existing tag.

```sh
tag="v$(go run ./cmd/gzgl-release version)"
obj=$(git hash-object -t tag -w "$CANDIDATE/tag.object")
git cat-file tag "$obj"
git update-ref "refs/tags/$tag" "$obj" ""
cp -R "$CANDIDATE/assets" dist
mkdir dist/evidence
```

Verify SHA256SUMS independently before extraction. Retain the installed and
adopter logs verbatim under dist/evidence and combine their six JSON rows as
one array in dist/qualification.json. Use the [Observation schema](../internal/release/release.go).
Each required row records target, archive sha256, tag_object, kind (installed
or adopter), result, identity from version --json excluding go_version,
evidence basename and evidence_sha256 of the retained nonempty regular file
in dist/evidence. Its environment records the actual runner, OS, architecture,
OS release, shell and shell version. Review Go execution, writer and recovery
results, then confirm the extracted candidate's
`gzglite release check --project .` passes on the retained record.

## Private native evidence

When suitable sessions are available, use Codex CLI and Claude Code CLI in a
disposable Go project configured from the matching archive. Record the actual
OS, shell and host versions, project scope, exact publisher commit,
`gzgl-update`, Superpowers and gz-skills at the
[approved pins](sources.md#first-release-component-pins), and disabled
Backplane. Record user settings before and after and check an outside-project
control. Review and apply a freshen switch with
`--skill-source vendor --skill gzs-project-setup`. Confirm one vendor lock,
both project discovery paths, project-only plugin disablement and exactly
one source per host in new sessions after refresh.

Keep detailed native observations private, with their actual candidate and
host identities. Report observed combinations and gaps in the GitHub release
notes. The release check uses the six hosted rows for publication eligibility.

## Publication and public verification

Only with separate publication authorization, publish that exact tag object
and the six unchanged assets from the candidate. Select the three archives,
release-manifest.json, release-notes.md and SHA256SUMS individually. Upload
only those assets. In the GitHub release description identify the passing
candidate run, native discovery coverage, and open combinations. Run
the extracted `gzglite release check --project . --published` and confirm
the public tag and downloaded bytes. In a fresh environment with empty module cache and
bin directory run
`go install "github.com/tvproductions/gzglite/cmd/gzglite@$tag"`.
Compare version --json, repository and payload with the manifest. Exercise
the source install against a disposable project using `--release-ref` with
the full published commit. Retain that public observation separately.

After confirming publication, verify the release link in the qualified
changelog entry and reconcile the backlog and roadmap against the published
scope. The historical `v0.1.0` changelog entry was added during closeout.
