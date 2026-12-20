---
id: ADR-0017
title: Limit lite views to their release boundaries
revision: 1
state: Current
decision_date: 2026-12-14
revision_date: 2026-12-14
approved_by: "project maintainer in this conversation"
approved_revision: 1
approval_ref: "#approval-evidence"
---

# ADR-0017 edition 1 — Limit lite views to their release boundaries

## Scope and context

The maintainer requires a future-facing roadmap and a changelog containing
verified, committed changes that have shipped. The lite changelog renderer
currently displays unassigned entries under `Unreleased`. The lite roadmap
renderer displays every milestone sidecar row, including shipped outcomes.
[ADR-0005 edition 3](ADR-0005-003-own-lite-management-records-in-the-starter.md)
expressly requires unreleased entries to appear during brownfield cutover.
The existing sidecars, artifact ownership, and archival guarantees apply.

## Alternatives

1. Retain generation and rely on contributor instructions. This allows the
   generated view to expose draft entries from existing sidecars.
2. Use existing release evidence to filter the two views. Retain sidecar
   records and historical provenance for reconciliation and recovery.
3. Remove drafts and completed milestones from existing sidecars during an
   upgrade. This would require a data migration and could discard provenance
   and deferrals that still matter to adopters.

## Decision

Choose alternative 2. This decision supersedes ADR-0005 edition 3 only
where it requires displaying unreleased changelog entries and their cutover
confirmation. ADR-0005 continues to own the files, sidecars, data format and
byte-preserving generated regions.

Render changelog entries when their release reference resolves to a published
release. Omit the `Unreleased` heading and its entries. Apply the six
Keep a Changelog categories to new published entries. Preserve the wording,
grouping and provenance of imported published history and retain compatible
reading of existing sidecar categories. The release owner verifies the entry
against committed implementation and verification evidence before publication.
An unassigned entry retained from an earlier view or a cutover keeps its
identity and provenance for reconciliation. Direct current planned work to the
roadmap or the existing issue tracker. Keep the byte-exact historical
changelog archive and generated-view boundaries intact.

In the roadmap view, use membership in a published release to identify shipped
outcomes. Hide those outcomes in the generated view and omit a milestone whose
outcomes have all shipped and which has no remaining deferrals. Keep unshipped
outcomes, future deferrals and unassigned milestones visible. A historical
forecast alone does not prove shipment. Keep the underlying milestone and
release records retrievable. Preserve adopter-authored narrative outside the
generated regions and have the adopter review that narrative under their
existing workflow.

## Consequences and confirmation

Existing lite checkouts may need to rerender verified generated regions after
upgrading. This requires no sidecar schema change. Verify the installed CLI
with an unpublished draft, published entries, a mixed milestone, a shipped
milestone with and without deferrals, and a brownfield import. Preserve the
original bytes and show that each published entry appears once. Confirm
repeat rendering and existing recovery behavior.

## Approval evidence

On December 14, 2026, the project maintainer answered “Approve ADR-0017
edition 1 as proposed” in the approval prompt for the roadmap and changelog
boundary change. The prompt named edition 1 and its proposal path under
`docs/superpowers/specs/`. The reviewed proposal bytes are preserved at
SHA-256 `e4b2a432e366f8a9e8657f8477e27b965a667c67998790686d8ef4f56360f2a8`.
[Reviewed proposal](approvals/ADR-0017-001-reviewed.txt)

The record in this directory captures the approval, updates the heading and
relative link, and states the decision in the present tense. Those
administrative edits follow the reviewed proposal.
