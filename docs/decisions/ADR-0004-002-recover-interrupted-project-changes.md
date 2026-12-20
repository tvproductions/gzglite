---
id: ADR-0004
title: Recover interrupted project changes
revision: 2
state: Current
decision_date: 2026-12-20
revision_date: 2026-12-20
approved_by: "GZ Go Lite maintainer in the design-review conversation"
approved_revision: 2
approval_ref: "../design.md#adr-0004-edition-2-approval"
---

# Recover interrupted project changes (edition 2)

## Scope and context

[ADR-0001 edition 1](ADR-0001-001-select-first-release-command-scope.md)
requires reviewed changes, refusal after input drift, and preservation of
adopter edits. Configure, migrate, freshen, and vendor apply can edit several
paths. An interrupted process can leave a subset changed. The adopter owns
the worktree, including uncommitted changes, the Git index, and history.

GZ Lite `v0.14.1` requires its records recovery to check every affected path
before writing. GZ Lite `v0.30.0` separately previews pending update recovery
and requires a new fingerprint for apply. Carry those outcomes into GZ Go
Lite's interrupted-write recovery using a local Go-owned journal. Rollback of
a completed update belongs to a later parity milestone.
[GZ Lite records decision](../reference/gzlite/v0.14.1/docs/decisions/ADR-0005-002-own-lite-management-records-in-the-starter.md#decision-and-rationale) ·
[GZ Lite update recovery](../reference/gzlite/v0.30.0/docs/updating.md#undo-or-recover) ·
[Go parity roadmap](../roadmap.md#milestone-sequence)

## Alternatives

1. Preflight all inputs and roll back errors in-process. An abrupt termination
   can strand a partial update and lose originals held in memory.
2. Require a clean tree and use Git commits or stashes as recovery points.
   This retains durable state and puts the tier in charge of adopter Git state.
3. Persist a per-worktree journal and use the original apply token for
   explicit recovery, as proposed in edition 1. This saves a review step and
   gives the adopter less visibility into which files recovery would restore.
4. Persist the journal, preview recovery, and authorize it with its own
   fingerprint. Check every affected path before the first recovery write.
   This adds a review step and binds approval to the restore the adopter saw.

## Decision and rationale

Select option 4. Serialize mutating invocations in each Git worktree with a
process-held exclusive lock in that worktree's Git administrative directory.
Before changing project files, durably record the operation, its approved
apply fingerprint, affected paths, before and after identities, complete
before-images, and transaction state there. Represent a path created by the
operation with an absent before-image. Restrict the journal and backups to
the local user through supported platform semantics. Recheck the reviewed
preimages and filesystem boundaries under the lock before writes. Stage file
replacements beside their destinations and recheck each path before replacing
it. Verify postimages before recording completion. Retain the latest
completion identity and intended recovery copies, including legacy backups
where applicable, and report their locations.

If an apply encounters an error while it still holds the lock, it may restore
from the journal after checking every affected path. Leave the journal pending
if that preflight fails or the restore cannot finish. After interruption,
`status` identifies the pending operation and other tier mutations in that
worktree are blocked until recovery completes.

The explicit recovery workflow has two steps.

1. Invoke the affected operation with `--recover` to preview recovery from the
   local pending journal. Resolve the worktree and, for `vendor update`, the
   affected lock. Use the journal as the source of recovery inputs. Show which
   paths would be restored, removed, or left as they are. Check every affected
   path, including paths already at their before-state. Each must match its
   recorded before or after identity, including absence where recorded, and
   satisfy filesystem boundary checks.
   If any path has an unexpected identity or is unsafe, report the conflicts
   and withhold the fingerprint. Otherwise issue a recovery fingerprint that
   binds the selected worktree, pending journal and recorded state, operation,
   and the ordered paths, observed identities, intended actions and restore
   identities. Preview is read-only. The forward apply fingerprint cannot
   authorize recovery.
2. Invoke `--recover --apply --fingerprint TOKEN` with the reviewed recovery
   fingerprint. Under the worktree lock, recompute the full recovery plan and
   check every affected path before any restoration, removal, or journal
   transition. A conflict or stale fingerprint stops the whole recovery at
   that point. Preserve the journal and report any conflicting paths. Apply
   the matching plan, rechecking each path before changing it. Verify all
   restored identities before marking recovery complete.

If recovery itself is interrupted, or a later per-path check finds a change,
leave the journal pending and use a new preview to recover the remaining
paths. Paths already restored need no further write. A completed forward
transaction is reported as completed. A fresh forward apply after recovery
requires its own new preview. The worktree lock serializes tier commands.
Adopters should pause editors and other writers during apply and recovery.

For `vendor`, each lock and its trees form one transaction under the
worktree lock. `vendor install` and `vendor update` can recover their own
interrupted operation. Recover a pending lock from `vendor propagate` through
`vendor update` for that lock. Project settings use a single validated write
under the same worktree lock and refuse pending multi-file recovery. Apply
and recovery leave Git history, stashes, and the index under adopter control.

## Consequences

Keep recovery data private and outside tracked project content. Explain its
location, retention, and how to reconcile reported conflicts before taking a new
preview. Qualify lock, rename, durability, and access behavior on each supported
platform and refuse layouts that cannot satisfy the transaction contract.

## Confirmation

- On each supported OS, interrupt an apply before the first write, after a
  partial change, and after recording completion. Check status, recovery
  from the first two states, and the reported completion in the third.
- Show that recovery preview is read-only and repeatable on unchanged inputs.
  Reject the original apply fingerprint. Verify that a recovery fingerprint
  becomes stale if observed state changes, even if the new state matches a
  recorded before or after identity.
- After a valid preview, edit one affected path while a different path still
  needs restoration. Confirm the old fingerprint produces zero restoration
  writes or deletions, the journal remains pending, and the adopter edit is
  reported and preserved. Repeat with an unsafe path. Confirm a new preview
  succeeds after reconciliation.
- Interrupt recovery partway, then preview again and restore the remaining
  paths. Verify the full before-state and confirm the Git index and history
  are unchanged. Check that another tier mutation cannot enter during apply
  or recovery and stays blocked while the journal is pending.

## Approval evidence

The maintainer approved edition 2 on December 20, 2026 in direct response to
the request to approve the exact draft.
[Approval transcript](../design.md#adr-0004-edition-2-approval) ·
[Reviewed proposal](../superpowers/specs/2026-12-20-gzglite-0.1.0-decisions/ADR-0004-002-recover-interrupted-project-changes.md)

The SHA-256 of the reviewed proposal is
`4f531eb776446e8d3aca9c05e62a22b458953ab1bd1ac3025ce75c67e3458be7`.
This record adds approval metadata and evidence, adjusts relative links, and
updates the amendment history to record approval. The reviewed decision
text and edition identity are preserved.

## Amendment history

- Edition 1, 2026-12-20. [Initial proposal](../superpowers/specs/2026-12-20-gzglite-0.1.0-decisions/ADR-0004-001-recover-interrupted-project-changes.md).
- Edition 2, 2026-12-20. Proposed after the maintainer requested a draft with a
  separate recovery preview and fingerprint and whole-operation preflight.
  The maintainer approved edition 2 in the design-review conversation.
