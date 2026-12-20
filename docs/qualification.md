# First-release qualification

This document collects planned acceptance from the Go handoff and the GZ Lite parity reference. The exact Go design must select the initial support range, CI and release coverage. A result from the Python tier or a standalone skill test can supply background evidence. Go tier acceptance requires the installed Go CLI and its own observed results.

| Scenario | Evidence to collect |
| --- | --- |
| Fresh Go project | Run the installed CLI in a disposable Go repository. Review the configuration preview and resulting project files, state directory, bundle lock, and status. Verify the selected component revisions and run the project's Go checks. |
| Legacy untagged starter revision | Use an invented fixture with the documented 0.3.2 lock shape. Verify historical revision resolution, stable preview, preservation of edits, and direct migration to the Go tier. |
| Legacy tagged starter revision | Exercise the v0.6.0 lock shape through the same reviewed migration. Inspect the rewritten lock, project manifests, and preserved files. |
| Preview and drift | Repeat the same preview and compare outputs and fingerprints. Change one input and verify that applying the former preview stops without writes. Exercise local edits, additional catalogs, unknown revisions, and ambiguous or invalid state. |
| Freshen | Update a Go-tier fixture to a reviewed immutable release identity, independently review its fingerprint, and confirm preserved local edits and reported project-owned findings. |
| Profile settings | Cover a new pending settings file, explicit selection, repeated valid operations, unsupported or malformed input, and the existing gzkit and unsafe filesystem boundaries. |
| Portability | Exercise each selected Go check with clean, finding, and invalid-input fixtures. Confirm that inspection preserves the input files. |
| Skill distribution | Verify the exact advertised catalog and modes. Observe installed source identity, project scope, and fresh-session discovery on each supported native host. Verify the outside-project control and preserve user-scoped settings. |
| Vendoring | Run with a pinned local source fixture, verify tree hashes and lock provenance, and exercise drift preservation and the managed-plugin duplication boundary. |
| Release integrity | Compare the tag, binary or other selected distribution, declared version, embedded data, and component pins. Verify the published artifact in a disposable project and retain the actual host and platform coverage. |

Reviewed previews, deterministic fixtures, preserved history, and refusal cases come from the [GZ Lite migration design and test plan](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/superpowers/specs/2026-11-27-gzlite-rename-and-tool-split-design.md#8-testing-c). The Go handoff proposed Windows CI running PowerShell and left macOS and Linux acceptance open. Establish the supported host and OS combinations during design review, then record installed CLI and native discovery coverage for each observed combination. Use invented fixtures for public verification. Any migration of a real adopter follows that project's authorization and acceptance process. [Go qualification handoff](https://github.com/tvproductions/gzlite/blob/3899da192292561a55b37a2cf053102a409aa53c/docs/handoffs/2026-11-28-gzglite-design-continuation.md#resume-here)
