---
name: gzs-cross-platform
description: Use when code handles paths, text encodings, line endings, subprocesses, temporary resources, or platform branches, or when a failure appears on only one operating system.
compatibility: Requires the target repository's supported platform and runtime policy.
metadata:
  govzero-version: "0.4.0"
  govzero-portability: "portable"
  govzero-origin: "gz-skills"
---

# GovZero Cross-Platform Portability

Review or change code at operating-system boundaries. Use the project's supported
platforms, runtime versions, and verification policy to set the scope.

## Discovery and fallback

Identify the project's language. Load its `references/<language>.md` when
available. Only the [Python reference](references/python.md) ships today.
Go guidance arrives with `references/go.md`. Until then, use the shared checklist
and project-owned Go guidance. Do not apply the Python reference to Go code.

Prefer the project-owned portability gate or a documented verification command
that covers the relevant boundary. Run the tier package's `portability` command
for any remaining scope when the project provides it. For Python, run
`gzlite portability --root .` from the project root. For Go, consult the project's
tier documentation and command help for `portability` availability and usage.
Record the checks, paths, and results. Keep the project's required gate
self-contained so it can run without an installed skill.

Without a covering gate or tier command, use the prose checklist below. Use it
alongside automated checks for behaviors the commands cannot assess.

## Review checklist

- Join filesystem paths with the language's path API. Treat serialized and
  protocol paths according to their own format.
- Choose text encodings explicitly. Verify line endings where file formats,
  exact-byte assertions, or repository rules require them. Check committed
  text against normalization policy and write byte assertions from byte fixtures.
- Scope temporary resources to their use. Close handles before cleanup and surface
  cleanup failures. Test paths containing spaces or non-ASCII characters when
  input can contain them.
- Pass subprocess arguments structurally. Use a shell only when shell behavior
  is required and handle quoting for the target platform. Decide whether child
  output stays as bytes or is decoded, and exercise undecodable output when
  text capture is required.
- Inspect locale, timezone, path separators, executable suffixes, case,
  signals, and permissions. Give unavoidable differences a named adapter and
  exercise both branches. Compare filesystem paths as paths and normalize
  protocol text at the protocol boundary.

## Workflow

1. Identify the boundary and reproduce the behavior with a focused test or
   script. Record the verification scope and any platforms already observed.
2. Inspect the relevant assumptions using the checklist and applicable language
   reference. Change only assumptions evidenced by the affected code path.
3. Add a regression check that can catch the defect. Use a static assertion
   when only a rarely available platform reproduces the failure and a static
   check can detect it. Exercise alternate behavior on a supported host or CI
   job when available.
4. Run the project's required quality gate and available platform jobs under
   the active workflow's verification policy.

Report the assumption, affected platforms, checks and paths exercised,
regression evidence, and any platforms that remain unobserved.
