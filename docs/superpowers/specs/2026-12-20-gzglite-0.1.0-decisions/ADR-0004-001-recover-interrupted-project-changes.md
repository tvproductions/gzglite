---
id: ADR-0004
title: Recover interrupted project changes
revision: 1
state:
decision_date:
revision_date: 2026-12-20
approved_by:
approved_revision:
approval_ref:
---

# Recover interrupted project changes (proposal, edition 1)

## Scope and context

[ADR-0001 edition 1](../../../decisions/ADR-0001-001-select-first-release-command-scope.md)
requires preview, refusal after input drift, and preservation of adopter edits.
Configure, migrate, freshen, and vendor apply can edit several paths. An
interrupted process can leave a subset of those paths changed. Each adopting
repository owns its worktree and Git state, including uncommitted local edits.

## Alternatives

1. Preflight all inputs and roll back errors in-process. The design is smaller,
   but abrupt termination can strand a partial project and the only preimages
   may be in memory.
2. Require a clean tree and use Git commits or stashes as recovery points.
   Git retains durable state, but this conflicts with adopters using the tool
   alongside existing edits and would make the tier operate on their Git state.
3. Persist a bounded per-worktree journal for reviewed file changes, with an
   explicit recovery action. This retains the needed before-images and works
   with an adopter's uncommitted edits. It adds persistence and filesystem
   behavior to qualify on the supported platforms.

## Decision and rationale

Select option 3. Serialize mutating invocations for each Git worktree with a
process-held exclusive lock in its Git administrative directory. Record the
operation, approved fingerprint, owned paths, before and after identities,
complete before-images, and completion state there before changing project
files. Restrict journal and backup access to the local user through supported
platform semantics. Record newly created paths as absent preimages. Recheck
reviewed preimages and filesystem boundaries under the lock before writes.
Stage file replacements beside their destinations and recheck each preimage
before replacing it. Preserve originals and verify postimages before
acknowledging completion. Keep the latest completion identity and intended
recovery copies after a completed operation. Return their paths and retain the
legacy backup when applicable.

If an operation fails, restore from the journal when on-disk paths still
match their recorded preimage or operation-issued postimage. For interrupted
invocations, `status` reports the unfinished operation. Further mutations stop
until the same command is invoked with `--recover --fingerprint TOKEN` for that
journal. Recovery restores the previous files and removes created paths only
when their observed state still belongs to the operation. It is repeatable
after interruption. If user edits, unknown identities, or unsafe paths appear,
preserve all evidence and report the paths that require reconciliation.
An already completed transaction is reported as completed. Use a new preview
after recovery to request a new apply.

For `vendor`, each lock and its trees are one transaction under the worktree
lock. `vendor install` and `vendor update` can recover their own interrupted
operation. For project settings, use a single validated write under the same
worktree lock and refuse any pending multi-file recovery. Leave Git history,
stashes, and the index under adopter control during apply and recovery.

## Consequences

The journal contains local preimages and is worktree-local under Git's
administrative directory. Expose its location and explain recovery and retention
in the adopter guidance. Keep transient state outside tracked content. Reuse the
same mutation protocol for the affected commands. Treat platform-specific lock,
rename, durability, and access behavior as release qualification, including
refusal when the worktree's layout cannot satisfy the transaction contract.

## Confirmation

On each supported OS, terminate an apply before the first write, after a
partial change, and after the completion record. Confirm the correct status,
repeatable recovery, and preservation of a later adopter edit. Exercise a
second mutating invocation during apply and show that it cannot enter the
transaction. Verify the Git index and history remain unchanged.

## Amendment history

- Edition 1, 2026-12-20. Initial proposal for review.
