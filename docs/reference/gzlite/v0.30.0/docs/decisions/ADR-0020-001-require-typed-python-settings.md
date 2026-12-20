---
id: ADR-0020
title: Require Pydantic Settings at Python configuration boundaries
revision: 1
state: Current
decision_date: 2026-12-20
revision_date: 2026-12-20
approved_by: project maintainer in this conversation
approved_revision: 1
approval_ref: "#approval-evidence"
---

# Require Pydantic Settings at Python configuration boundaries — edition 1

## Scope and context

The [maintainer's settings requirement](../requirements/2026-12-20-mandatory-python-settings.md)
applies to the publisher and every Python adopter in lite or heavy. It replaces
the library-neutral clause of [ADR-0002 edition 2](ADR-0002-002-runtime-configuration-boundary.md).
Its current scope, path selection, operator ownership, and one-time boundary
validation remain applicable. The working CLI recipe proved typed precedence
with Pydantic Settings 2.16.4 on managed CPython 3.14.11. The embedded XPPython3
runtime and packaging implications still need verification.

## Decision and rationale

Require `pydantic-settings` and a project-owned `BaseSettings` model at the
application or configuring consumer boundary. Declare the dependency in that
package's appropriate group and lock it with uv. The publisher uses the same
boundary for its operator inputs, including its existing vendor cache and
mirror overrides. Libraries and host plugins receive validated configuration
through their configuring consumer or an explicit API. Put the model and
dependency in the package that performs validation.

Use the ADR-0002 deployment policy. Select one configuration file. Keep
`settings.json` as the default persistent format and honor explicit approved
project formats. Admit only the documented environment fields and explicit
CLI/API overrides, in their documented order. Validate file shape and version
at ingress, validate the resolved model before effects, and pass resolved
values into consumers. Secret values come from separately provisioned channels
and never appear in diagnostics. Treat bundle metadata, releases and tags,
dependency locks, tool policy, and native host configuration as authoritative
inputs owned by their existing systems, outside operator settings sources.

## Alternatives and consequences

The optional recipe preserves the present absence of a publisher runtime
dependency but leaves teams free to select inconsistent validation behavior.
A shared loader would centralize setup but would couple unrelated adopters
to publisher releases and have to own each host's deployment semantics.
Project-owned models make the dependency explicit and allow product-specific
compatibility decisions, with an added dependency and migration in each
configuring project. XPPython3 requires verification from the actual embedded
runtime before acceptance can include that target.

## Confirmation

Review placement of the model, the declared and locked dependency, source
selection, validation before effects, and the absence of ambient reads in
domain consumers. Apply the linked settings requirements to the publisher,
the worked adopter and a reviewed migration.

## Approval evidence

On December 20, 2026, the maintainer selected **Approve ADR-0020 edition 1**
in direct response to the approval request identifying the exact draft. The
[reviewed bytes](approvals/ADR-0020-001-reviewed.md) have SHA-256
`dd8e968e9793e493a68e6493b2933e92d4ca88517f5a6cb3dd629cdbde498`.
Administrative capture moved the approved record into the decisions directory,
updated relative links and recorded its approval. The choice is unchanged.
