# Hosted release gate implementation plan

> Use Superpowers executing-plans for this change.

**Goal** Make the exact GitHub candidate run and artifact integrity the Go
release gate. Keep native discovery coverage visible in release reporting.

**Decision** [ADR-0005 edition 1](../../decisions/ADR-0005-001-qualify-releases-on-hosted-ci.md)

## Release checker and evidence

- [ ] In the existing release fixture, run the checker with only the six
  installed and adopter rows. Confirm the old checker refuses it.
- [ ] Require exactly one installed and one adopter pass per archive.
  Keep the existing schema and exact identity, environment and retained
  evidence checks. Accept the legacy mixed record by excluding Codex and
  Claude discovery rows from the required count.
- [ ] Exercise missing and duplicate required rows, mismatched tag or archive,
  wrong runner, failing result, and missing or changed retained evidence.
  Run the release package and CLI tests.

## GitHub candidate and publisher procedure

- [ ] Add a final Linux job to the existing candidate workflow. Use the three
  observations artifacts and the single candidate artifact from the same run.
  Restore the exact annotation, assemble the evidence, verify the checksums,
  and run the extracted Linux candidate's release checker.
- [ ] Update the releasing guide, qualification matrix, release notes template,
  and design and roadmap references. Retain historical approved text and
  earlier candidate evidence. State the observed native coverage and open
  combinations in the publication record.
- [ ] Run repository checks, lint the workflow, and commit the reviewed change.
  After candidate distribution approval, dispatch the exact new commit and
  verify all jobs and artifacts. Request publication approval when qualified.
