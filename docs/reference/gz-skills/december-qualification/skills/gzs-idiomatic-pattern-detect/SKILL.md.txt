---
name: gzs-idiomatic-pattern-detect
description: Use when reviewing a bounded code surface for concrete design patterns imported from another language's idioms, including class scaffolding or indirection that the project's language may simplify.
compatibility: Requires inspectable source and the project's supported runtime policy.
metadata:
  govzero-version: "0.3.0"
  govzero-portability: "portable"
  govzero-origin: "gz-skills"
---

# GovZero Idiomatic Pattern Detection

Review how a pattern serves its actual callers and whether an idiom of the
project's language would simplify it. Keep the review read-only. Report
candidates and evidence without changing code or creating work items.

## Discovery and fallback

Identify the project's language. Load its `references/<language>.md` when
available. Only the [Python reference](references/python.md) ships today.
Go guidance arrives with `references/go.md`. Until then, use the shared review
and evidence from the Go project and its supported language documentation.
Do not apply the Python reference to Go code.

Prefer the active project's review workflow and configured scanner. Without a
scanner, inspect source and callers directly and use repository-owned checks
where useful. Treat scanner hits, class names, and metrics as leads to review.

## Review

1. Read project guidance and define the requested scope. Include generated
   files, tests, or adjacent modules only when needed to establish behavior
   or ownership.
2. Establish the pattern's actual roles through construction, calls, state,
   variation, and effects. Identify the responsibilities a simpler form would
   still need to fulfill.
3. Compare each plausible candidate with a specific idiom supported by the
   project language and runtime. Check extension points, public API and
   serialization contracts, dependency direction, domain terms, and plugin
   behavior. Preserve abstractions that isolate meaningful domain or
   architectural boundaries.
4. Record a **refactor candidate** with a proposed target, **defer** with the
   missing evidence or constraint, or **retain** with the responsibility that
   earns the existing cost. Explain the expected simplification and behavior
   any later change must preserve. Record false positives.
5. Give file and line evidence, observed roles, proposed form, disposition,
   risks, and the smallest useful verification seam. When no candidates
   survive review, report the inspected scope and its limits.

When the user authorizes a concrete refactor, route that candidate to the
active implementation workflow or `gzs-idiomatic-pattern-apply`.
