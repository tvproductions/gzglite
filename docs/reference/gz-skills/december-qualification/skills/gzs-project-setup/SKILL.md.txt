---
name: gzs-project-setup
description: Use on first GovZero skill use in a project, when inspecting or choosing a GovZero skills profile, or when promoting a lite project to heavy.
metadata:
  govzero-version: "0.5.1"
  govzero-portability: "portable"
  govzero-origin: "gz-skills"
---

# GovZero Project Setup

Keep the project's profile in `.gz-skills/settings.json` with exactly two
fields, `schema_version` and `profile`. A `null` profile means the user has
yet to choose a mode.

`lite` and `heavy` are Superpowers Backplane (SP-BP) modes. In `lite`, the
project uses portable `gzs-*` skills and retains its own work progression.
In `heavy`, SP-BP drives progression for work, design and feature tasks with
Superpowers. The user chooses the mode explicitly. The project tier only
determines which command to use.

## Discovery and fallback

Identify the active project root from repository or harness context. If the
target is unclear, ask before writing. Before invoking any tier command or
inspecting settings, check whether the project root contains an entry named
`.gzkit` without following links. A file, directory, or symlink counts, even if
the target is missing. If present, stop and advise the user to use the gzkit
workflow. If you cannot determine whether the entry exists, report that block.
In either case leave the project untouched. For Python projects, consult the
[Python project setup reference](references/python.md) when resolving runtime
and engineering policy.

Use the project's tier command if it supplies `project-settings`. For Python,
run the applicable `gzlite` command with the explicit project root.

- `gzlite project-settings inspect --project <root>`
- `gzlite project-settings initialize --project <root>`
- `gzlite project-settings select --project <root> --profile <lite-or-heavy>`

For Go, use `gzglite project-settings inspect --project <root>` and the same
`initialize` and `select` forms when `gzglite` is available and its help
lists `project-settings`. Until then,
use the prose fallback below. Use the same fallback in a Python project
without the command. If an available command refuses an operation, report the
block and stop that operation.

Without the project's command, apply these rules directly to the settings file.

1. Stop if the settings directory or file is a link, or if `.gz-skills` is
   occupied by a non-directory.
2. Read existing settings as UTF-8 JSON. The object must contain exactly
   `schema_version` set to integer `1` and `profile` set to `null`,
   `"lite"` or `"heavy"`. Leave unreadable, malformed or unsupported
   settings in place and report what needs reconciliation.
3. For an authorized initialization with absent settings, exclusively create
   `.gz-skills/settings.json` as UTF-8 without a byte order mark (BOM), with
   exactly `{"schema_version": 1, "profile": null}`. If a file has appeared,
   stop and reread it. Preserve the file.
4. After the user explicitly selects a mode, reread and validate the settings
   immediately before changing only `profile`. Compare with the last validated
   state. If this workflow just created the pending file, use that file as the
   baseline. Stop and report any unexpected change. Keep a matching selection
   as-is. Allow an explicit promotion from `"lite"` to `"heavy"`. Refuse
   reversal from `"heavy"` to `"lite"`. Use UTF-8 without a BOM and, where
   supported, replace the file atomically from the same directory. If a safe
   write is unavailable, stop and report the block.

## First use and promotion

1. Inspect the settings first. An inspection request ends with a report.
   For an authorized setup with absent settings, initialize the pending file.
2. If the profile is pending and the user's choice is unknown, ask one
   question. Do they want lite or heavy? Record the explicit choice with
   `select` or the prose fallback. To promote an existing lite project,
   use `select` with `heavy` after the user requests promotion.
3. For heavy, inspect each harness's installed Superpowers and SP-BP through
   native facilities before reporting readiness. Use each harness's
   project-scope plugin instructions for any separately authorized installs.
   The attributed Matt Pocock adaptations belong to the gz-skills catalog.

## Project customization

Read the adopter's instructions, governing documents, and any starter's adopted
policy before applying defaults. Keep application dependencies, optional features,
development groups, settings, and project-owned skills or adapters. Extend the
existing declarations for the requested work rather than replacing them with a
closed baseline. Project-specific additions and reviewed exceptions belong in
the project's guidance and manifests; an approved project policy takes precedence
over this skill's environment recommendations.

Keep application settings in the project's existing configuration namespace or
separate settings file. Its loader owns defaults, override precedence, collection
merging, and validation. `.gz-skills/settings.json` accepts only `schema_version`
and `profile`; do not put application settings or customization keys there.
Changing that contract requires a separately designed and tested schema migration.

Customize workflows through project instructions, documented commands, or a
separate project-prefixed skill that may compose a `gzs-*` primitive. Preserve
upstream identifiers and managed plugin caches. A vendored skill with local edits
requires reconciliation before its locked snapshot can be updated. Record which
project policy supplies each departure so later maintenance preserves it.

## Output

State the project root, current profile, and whether settings were created,
already present, updated or blocked. Report installed plugin evidence and
project readiness separately from the stored profile.
