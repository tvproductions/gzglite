# Complete the GZ Lite adopter migration

The maintainer approved this scope on November 30, 2026. One GZ Lite release must
configure a new project and update older adopters through the existing commands.
The governing rename work is [issue #19](https://github.com/tvproductions/gzlite/issues/19).
The published baseline is 0.14.1 at `a1992c659d15ee5b5c7f97ec0cb5989a216c5c58`.
Use the pending 0.15.0 minor because the adopter-facing path and configuration
require reconciliation. Deliver this work before the separate lite records work.

`configure` writes `AGENTS-gzlite.MD`. `migrate` accepts recognized legacy
starter locks. `freshen` accepts existing GZ Lite adoptions. Both plan the new
fragment, retirement of the previous fragment and the known generated Markdown
pointer update under the same fingerprint. Preserve other project instructions
and save edited managed fragments. Refuse a different destination on a rename
and report ambiguous project-owned references for review. Reuse the existing
adoption transaction and release history. Preserve published history and legacy
input compatibility. The existing ADRs retain their ownership and recovery rules.

Use GZ Lite names in live adoption guidance, the shipped verification recipe and
new verifier configuration. Continue accepting the equivalent legacy hook,
workflow and settings. Report ambiguous declarations. Validate the unchanged
legacy fixtures and exercise configure, migrate and freshen through the built
wheel. Verify collisions, stale fingerprints, rollback and a write-free repeat.
