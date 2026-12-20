---
id: ADR-0021
title: Enforce Python settings conformance through the GZ Lite CLI
revision: 1
state: Current
decision_date: 2026-12-20
revision_date: 2026-12-20
approved_by: project maintainer in this conversation
approved_revision: 1
approval_ref: "#approval-evidence"
---

# Enforce Python settings conformance through the GZ Lite CLI — edition 1

## Scope and context

The publisher and every adopter must use a real `settings.json`. A missing file
fails verification. This makes `settings.json` mandatory where ADR-0020 edition 1
allowed alternate formats. ADR-0020's project ownership and Pydantic Settings
boundary, ADR-0002's deployment ownership, and ADR-0003's verifier ownership
continue to govern the delivery.

## Decision

Require one selected `settings.json` containing a versioned JSON object before
application effects. Preserve other tooling or host files under their existing
authorities. Keep an adopter's canonical, nonsecret test configuration in its
checkout, at its root by default or at a declared checkout-relative
`settings.json` path. Deploy outside installed code where the product owns
mutable configuration. A selected explicit path must exist and validate.

The publisher ships its own nonsecret `settings.json` as a wheel resource so
the installed CLI can run from a clean workspace. Use the publisher checkout
file in a source checkout and the shipped resource in an installed distribution.
An explicitly selected `GZLITE_CONFIG` file replaces the packaged defaults.
Existing API and environment overrides take precedence over the chosen file.
Errors in any selected file block the affected operation before it writes state.

The CLI owns the conformance gate. Before bootstrap can pass, it checks the
required JSON file itself, including its identity, schema version and format.
At implementation acceptance it also requires a direct, locked
`pydantic-settings` dependency in the configuring package and an explicitly
declared project-owned check in the existing `tool.gzlite.verify` table. The
check receives the selected file path and calls the same loader as the product.
It returns the validated `BaseSettings` instance to a small verifier worker for
type and identity checks. Execute this only for implemented projects in the
trusted locked adopter test environment. The verifier does not discover or
guess executable checks. A missing declaration, import error, validation error,
wrong return type, or failed check blocks acceptance. Report the project and
outcome without printing settings values. Continue to require ordinary product
tests that prove the real entry point uses the boundary.

Wire this gate into `gzl verify` and expose the same check independently as
`gzl runtime-settings verify --project ROOT` for projects retaining their own
test runner or hook flow. For a consumer configured in an embedded host, keep
the actual host path as required deployment evidence. A standalone test cannot
fulfill embedded-runtime acceptance.

## Alternatives and consequences

A file-presence rule alone catches missing artifacts, but a dummy file and an
unused dependency can satisfy it. Scanning source would confuse a declaration
with proof that a boundary was reached. The explicit callable lets the project's
own loader apply its contract in the already trusted test environment. It also
adds a small interface that adopter owners must declare and test.

## Confirmation

Exercise bootstrap with valid, missing and malformed files. Exercise an
implemented project whose file is valid and whose real loader is reached, and
one that fails for a missing declaration, unbound model, or invalid application
value. Verify the independent and combined gates agree. Install the publisher
wheel outside the checkout and prove that the packaged file is used and that a
missing or invalid explicit selection is rejected.

## Approval evidence

On December 20, 2026, the maintainer selected **Approve ADR-0021 edition 1** in
response to the request identifying the exact draft. The
[reviewed bytes](approvals/ADR-0021-001-reviewed.md) have SHA-256
`1bd04436b499b1c76775dd32d384876b30392afb5dfcc5f4ba4c82692ec91b33`.
Administrative capture moved the approved record into the decisions directory
and recorded its approval.
