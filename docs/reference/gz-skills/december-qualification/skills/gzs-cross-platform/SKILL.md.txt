---
name: gzs-cross-platform
description: Use when code handles paths, text encodings, line endings, subprocesses, temporary resources, or platform branches, or when a failure appears on only one operating system.
compatibility: Requires the target repository's supported platform and runtime policy.
metadata:
  govzero-version: "0.4.1"
  govzero-portability: "portable"
  govzero-origin: "gz-skills"
---

# GovZero Cross-Platform Portability

Review or change code at operating-system boundaries. Use the project's supported
platforms, runtime versions, and verification policy to set the scope.

A review-only request authorizes inspection, focused probes that preserve the
checkout, and a report. Make source changes or add persistent regression checks
when repair is authorized by the request or the owning workflow.

## Discovery and fallback

Identify the project's language. Load its `references/<language>.md` when
available. Only the [Python reference](references/python.md) ships today.
Go guidance arrives with `references/go.md`. Until then, use the shared checklist
and project-owned Go guidance. Do not apply the Python reference to Go code.

Prefer the project-owned portability gate or a documented verification command
that covers the relevant boundary. For remaining scope, use a tier command
when the project selects it and its checks cover the language, runtime, files,
and boundary in scope. Consult the selected tool's help for supported checks
and scope controls. Record which evidence comes from the tool's policy checks
and which comes from behavior observed at the affected path. Keep the
project's required gate self-contained so it can run without an installed skill.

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

1. Identify the boundary and check the relevant assumptions against the
   checklist and language reference. Record the scope and platforms already
   observed. Reuse applicable observations under the owner's evidence policy
   or reproduce the behavior with a focused test or disposable script.
2. For a review, report the assumption, observed behavior, affected paths,
   and the regression check that would catch the defect.
3. For an authorized repair, change only the affected assumption. Add a
   regression check that can catch the defect, using a static assertion when
   it detects a failure that is hard to reproduce on the available host.
   Exercise alternate behavior on a supported host or CI job when available.
4. Apply the active workflow's verification policy for the requested review or
   repair, including any required quality gate and platform jobs.

Report the assumption, affected platforms, checks and paths exercised,
regression evidence, and any platforms that remain unobserved.
