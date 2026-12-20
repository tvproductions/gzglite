# Mandatory Python adopter naming and layout

The maintainer selected the completed naming and layout pilot for mandatory
adopter rollout. The published baseline is `v0.26.0` at
`e262de8495a8c1e75c03095137ad286bb2988f84`. The selected feature drives the
unpublished **0.27.0 minor**. The design below defines the rollout for review.
[Approved pilot](https://github.com/tvproductions/gzlite/blob/e6d01035694eb9b374d52a6f46dd0c8012558519/docs/superpowers/specs/2026-12-17-house-naming-layout-pilot-design.md) ·
[Worked evidence](https://github.com/tvproductions/gzlite/blob/e6d01035694eb9b374d52a6f46dd0c8012558519/examples/field-workspace/README.md) ·
[Version procedure](../../versioning.md#required-version-decision-procedure)

## Approach

Promote the pilot through the existing adopter instructions, Python policy,
and Astral acceptance record. Keep the checks where the pilot proved them.
Ruff checks identifiers. Project-owned unittest checks the package layout
and runtime declarations. The broader Ruff and ty proposal and its rule
quota remain deferred. A shared checker would introduce a new interface and
ownership decision. Projects already own their test scope and import mappings.

## Adopter requirements

1. **Naming.** Both Python lanes enable stable Ruff `N` at the project root
   alongside the current lint baseline. Apply the existing ty contract with
   the target interpreter family. Preserve established import and command
   spellings and framework overrides through the existing exception process.
2. **Layout.** Keep `src/` packaging. Applicable pure-Python workspaces have a
   packaged root, role folders, one root lock, and member folders matching
   their distribution names. Require the project test to reject invalid member
   paths and normalized name collisions. A standalone project remains standalone.
   Adapt the example to actual member roles, so a service can be an application
   without a CLI entry point and a workspace can have a single role. An existing
   unpackaged coordinator needs reviewed reconciliation or an evidenced
   exception. A fabricated root package would misrepresent the product.
3. **Declarations.** Add the project-owned checks to the routine unittest
   entry point. Verify each distribution's own runtime declarations, including
   the root and imports under `TYPE_CHECKING`. Missing direct dependencies,
   optional or dev-only declarations, and incomplete or ambiguous scans fail
   the applicable check. Verify dynamic imports through the reached runtime
   paths and explicit inventory already required by house policy.
4. **Adoption.** New adoptions apply the rules at acceptance. Existing adopters
   review and reconcile when adopting the new policy, preserving public
   contracts, project settings, and existing authorities. A remaining gap
   blocks strict acceptance. Use the existing evidence, owner and revisit
   process for demonstrated compatibility exceptions.

## Acceptance

- Positive controls pass Ruff, ty and the project unittest gate. Deliberate
  naming, layout, and direct-dependency omissions fail through their owning
  checks. Verify the package and its direct requirements from clean installed
  artifacts using the worked migration.
- Check the 3.14 guide and standalone 3.12 applicability. Use static AST
  analysis for the shared declaration checks. Python 3.14's deferred
  annotations offer no benefit to this source-level check and runtime
  reflection would introduce different behavior across the supported families.
  Keep separate embedded-host verification where applicable.
- Verify the installed starter delivers the revised instructions and matches
  the source resources. Retain existing public CLI behavior, four hooks,
  project-owned tests, and the approved configuration boundary in ADR-0002.
- Existing template, package, plugin and lock version mirrors stay at the
  published baseline until the authorized release commit. This scope excludes
  applying migrations to real adopters and publishing the release.

[House policy](../../engineering/naming-and-layout.md) ·
[Astral acceptance](../../engineering/astral-acceptance.md) ·
[Python 3.14 annotations](https://docs.python.org/3.14/whatsnew/3.14.html#pep-649-pep-749-deferred-evaluation-of-annotations)
