# GZ Go Lite instructions

Run the installed `gzglite verify --project .` from the Git worktree root.
Use one root Go module and Go 1.27.5 or a later Go 1.27 patch. Use the same
pinned verifier in local development and the adopter's GitHub Actions
workflow. See the [adopter verifier
guide](https://github.com/tvproductions/gzglite/blob/v0.2.0/docs/adopter-verification.md).

Once authored Go source is staged or tracked, verification requires a
passing test in a project-owned package. Run the verifier after changes to
the source, tests, or module metadata.

Preview adoption, migration, and freshening. Review the full change before
applying its fingerprint. Keep project-specific instructions in `AGENTS.md`
and resolve any reported conflict in this managed fragment before retrying.
