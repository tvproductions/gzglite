---
id: ADR-0010
title: Support a POSIX adopter CI recipe
revision: 3
state: Current
decision_date: 2026-12-02
revision_date: 2026-12-14
approved_by: "project maintainer in this conversation"
approved_revision: 1
approval_ref: "#approval-evidence"
---

# Support a POSIX adopter CI recipe — edition 3

## Context and scope

[ADR-0003 edition 1](ADR-0003-001-own-bootstrap-verification-in-the-starter.md)
establishes GZ Lite's ownership of the installed verification command. The
[executable contract at the time](../superpowers/specs/2026-11-21-bootstrap-verification-design-edition-3.md#supported-github-actions-workflow)
accepts a single macOS and Windows recipe. A Python 3.14 adopter whose product
uses Unix-only file locking can run its tests locally but cannot put a macOS
and Linux workflow at the canonical path and pass that recipe check. A
project-owned workflow can supply immediate hosted evidence while the adopter
works toward the supported verification contract.

## Alternatives

1. Retain the existing recipe and rely on project-owned workflows for POSIX
   products. This supplies usable hosted CI but leaves those products outside
   GZ Lite's canonical recipe validation.
2. Add one specifically reviewed macOS and Linux recipe alongside the current
   recipe. GZ Lite maintains two known workflows and can validate each in full.
3. Accept arbitrary project runner sets and user-defined shell steps. This
   covers more products but would require a broader way to establish that the
   exact checkout, locked tools and tests actually ran.

## Decision

Choose alternative 2. Keep the existing macOS ARM64 and Windows x64 recipe as
the default. Add an opt-in macOS ARM64 (`macos-15`) and Linux x64
(`ubuntu-24.04`) Bash recipe for single-project CPython 3.14 adopters in both
lanes. Ship both recipes as installed resources. At
`.github/workflows/verify-python.yml`, select the recipe by its exact supported
job set and validate the complete workflow against that recipe. Keep the
existing allowances for display names, YAML presentation, Python and uv pins,
reviewed archive digests and the legacy command alias.

Both recipes run on pushes and pull requests, with manual dispatch available.
They authenticate the fetch with read-only contents access, verify the exact
event SHA, verify the selected uv archive digest, sync the locked environment,
and run the direct verifier and all four pre-commit checks. Retain rejection of
conditions, filters and other fields that can suppress required checks. Keep
coverage and product-specific provisioning in project-owned jobs or workflows.

Adoption commands preserve project-owned workflow files. Document how to choose
a recipe, run a project-owned gate during migration, and record hosted outcomes
for the exact event SHA. Make the `freshen` finding describe the missing
canonical recipe without inferring whether project-owned CI exists or ran.
Native discovery, lane selection and other adoption requirements retain their
own evidence. ADR-0003 remains the governing ownership decision.

## Confirmation

Exercise both recipes through the installed CLI. Reject an unsupported runner
set, checkout or archive verification changes, and changes that can bypass the
gate. Verify the packaged resources and test the read-only migration diagnostic
with an invented project-owned workflow. On GitHub-hosted macOS and Linux,
capture an exact-event passing gate and confirm a gate failure stays visible.
Keep the existing macOS and Windows qualification evidence tied to its actual
inputs and rerun any checks affected by the implementation. After release,
Framewright can pin the released verifier by full SHA, switch the hook and
canonical workflow together, and verify both hosted jobs on its own checkout.

The proposed release bundle is GZ Lite 0.17.0 → 0.18.0 for the additional
runner combination, its migration guidance and qualification. Release scope
and exact-source evidence remain separate from this decision.

## Edition history

Edition 3, December 14, 2026. Codex redirected the release-scope link to the
tagged roadmap during the artifact-boundary cleanup. The decision and its
edition 1 approval carry forward.
[Edition 2 at 0.24.0](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/docs/decisions/ADR-0010-002-support-a-posix-adopter-ci-recipe.md)

Edition 2, December 13, 2026. Codex repaired two reference paths as part of the
[documentation correction](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#selected-0240-scope--verify-established-adopters-with-independent-unittest-suites).
The approval still applies to [edition 1 as recorded at 0.23.0](https://github.com/tvproductions/gzlite/blob/30427c5581e51d98cb6811907b911dd8a189d034/docs/decisions/ADR-0010-001-support-a-posix-adopter-ci-recipe.md).

Edition 1, December 2, 2026. Drafted in response to the Framewright adoption
report and approved the same day. Administrative capture updated the status,
approval metadata and headings. The reviewed decision text is preserved below.

## Approval evidence

The project maintainer approved the identified edition in this Codex conversation
on December 2, 2026. Agent transcription of the complete approval message:

> I approve ADR-0010 edition 1 as drafted

The [exact reviewed draft](approvals/ADR-0010-001-reviewed.txt) has SHA-256
`47ff516b24ae45580deb82897f3f2725b38c48eb982e8b9b3faf2a800bf473fd`.
