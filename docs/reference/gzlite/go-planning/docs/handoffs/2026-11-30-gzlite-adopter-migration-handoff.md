# GZ Lite handoff for adopter migration

## Resume here

Fetch `origin/main`, compare it with the checkpoint commit, and check the
CI run for that exact SHA. Verify the published release and peeled tag. The
published baseline is [0.14.1](https://github.com/tvproductions/gzlite/releases/tag/v0.14.1)
at `a1992c659d15ee5b5c7f97ec0cb5989a216c5c58`. The selected next minor is
**0.15.0** for [adopter migration completion](https://github.com/tvproductions/gzlite/blob/b8d7e65e68d18fed488c555f98b82aeece934f27/ROADMAP.md#selected-0150-adopter-migration-scope--november-30-2026)
under [issue #19](https://github.com/tvproductions/gzlite/issues/19). Follow
the [session-start freshness check](../engineering/verification-policy.md#session-start-freshness-is-a-check).

The 0.15.0 scope is the approved adopter migration. Defer the proposed
planning note for the generated adopter instructions. The existing planning
requirements still apply. The roadmap carries lite records separately, with
its release target to be decided after scope approval.

Release preparation and publication have separate authority. Follow the
[release procedure](../versioning.md#preparing-and-publishing-a-release)
when authorized. Keep the published version in development mirrors. Set the
new version and date the changelog together in the authorized release commit
that will receive the annotated tag.

The [0.15.0 preparation receipt](../evidence/2026-11-30-0.15.0-preparation.md)
records the preflight and subsequent authorized publisher tooling maintenance.
Use the exact candidate CI and release record to verify publication. Preview
each adopter project separately after publication.

## Work carried by this checkpoint

- `c888243` implements `AGENTS-gzlite.MD` for new adoption, migration from
  recognized legacy starter state, and updates of existing GZ Lite adoptions.
  A reviewed fingerprint covers the rename and generated pointer. The helper
  preserves edited fragments, refuses a different destination, and rolls back
  if the replacement or a required saved copy disappears during apply.
  The verifier accepts canonical and equivalent legacy inputs.
  [Approved migration scope](../superpowers/specs/2026-11-30-adopter-migration-completion-design.md).
- `73f7c91` routes the quick start by selected published tag and directs
  existing adopters to `migrate` or `freshen`. Use the
  [adopter rollout guide](../migrating-from-gz-starter.md) after 0.15.0 is
  published. Review and apply each project's own fingerprint.
- `f8117ce` records the [design-stage acceptance case](../../ROADMAP.md#design-stage-adopter-acceptance-case).
  On November 30, the Python verifier accepted a disposable bootstrap fixture
  and its first tested implementation without checking release scope,
  requirement references, or approval records. The planned read-only report
  must expose those obligations and evidence. The Operator decides product
  scope and whether the requirements describe the right product.
- The earlier local candidate used 0.15.0 in its version mirrors.
  The main-branch release-integrity gate rejects that version before a release
  commit. This checkpoint restores 0.14.1 across the package, bundle, lock,
  both catalogs, and wheel resources. Freshen uses the recorded release
  snapshot to establish ownership of the legacy fragment.

## Separate work and evidence

- The [lite records](../../ROADMAP.md#lite-management-records-and-follow-through)
  and the adopter report remain planned. Keep existing project authorities.
  Obtain explicit approval of the proposed
  [ADR-0005 edition 3](../decisions/ADR-0005-003-own-lite-management-records-in-the-starter.md)
  before dependent implementation and review the records feature design
  separately. Use invented projects for public automated tests.
- The [Go design handoff](2026-11-28-gzglite-design-continuation.md) retains
  the separate `gzglite` 0.1.0 scope decisions and approval boundaries under
  [issue #21](https://github.com/tvproductions/gzlite/issues/21). Use its
  confirmed parity pin and recheck live state when resuming that work.
- Historical November 30 migration evidence at `c888243` includes the
  four-hook pass and installed wheel checks for new, legacy, and existing
  adopters. The portability audit reproduced the same 16 subprocess-decoding
  findings as the fetched baseline. The Git sync checks apply to the final
  checkpoint inputs. Release acceptance is separate from that sync.
- The publisher's native bindings still select the published 0.14.1 catalog.
  The [prior host receipt](2026-11-28-gzlite-0.14.1-post-release-handoff.md#publisher-checkout-rename)
  records CLI discovery on macOS and the remaining desktop and Claude Code
  gaps. Keep Backplane disabled and cognitive measurement
  **DEFERRED / UNKNOWN**, with ceiling 15. The embedded XPPython3 runtime
  still needs verification.
