# Native discovery on macOS ARM64 — December 17, 2026

The publisher checkout was `4dfdecc9fe66d4e7b940b7fc081ef3964edc2e8c`.
The published baseline is GZ Lite 0.26.0. This qualification does not select a
release target. It exercised existing checkouts, copied caches and disposable
profiles without changing project selections or the normal profile settings.
[Roadmap](../../ROADMAP.md#close-remaining-nativeplatform-proof-gaps)

## Codex CLI 0.178.0 passed

Seeded an isolated Codex home with copies of the tracked `gzlite-0-20-0`
snapshot at `f96c1af578ea826b1eb9cb60d5d136af9e44d00f` and installed plugin
caches. The existing native verifier confirmed the exact installations,
enabled skills, and project configuration layer at the root and in `src/`.
Both locations exposed 37 skills from that catalog. The outside control
exposed zero catalog skills, and the profile and project configuration hashes
matched before and after the checks.

| Plugin | Installed version | Source revision | Project enabled |
| --- | --- | --- | --- |
| gzlite | 0.20.0 | `f96c1af578ea826b1eb9cb60d5d136af9e44d00f` | yes |
| Superpowers | 7.0.2 | `22f0b463e7a5e579904dd6211a520321035526f7` | yes |
| gz-skills | 0.15.1 | `217ae5eca2817b21c7668093929c9848b5ec60d8` | yes |
| Superpowers Backplane | 0.4.0 | `0963ecd460cce3219bbb7100bab9c068025871b6` | no |

A separate authenticated `codex exec` test used an invented Git checkout with
the same tracked settings. The ephemeral runs ignored inherited user
configuration and used the read-only sandbox. The test explicitly invoked
`$gzlite:gzl-update` and told the model to use only skill text supplied by the
runtime. The project response specified the same full release SHA for the pinned
CLI and preview target, and required renewed review when a fingerprint changed.
The same prompt outside returned `SKILL NOT AVAILABLE`. Neither event stream
contained a tool call. The normal Codex configuration checksum was unchanged.

Codex Desktop control was denied before the app opened. Desktop picker,
Desktop model-visible invocation, Desktop outside scope, Windows, and
existing conversation reload remain unverified. [Historical Desktop protocol](https://github.com/tvproductions/gzlite/blob/e6d01035694eb9b374d52a6f46dd0c8012558519/docs/structure.md#codex-desktop-qualification)

## OpenCode 2.5.1 passed at the workspace root

Started a private loopback server through `gzlite run-opencode` with temporary
runtime state and a copy of the existing cache. The first inventory contained
only built-in skills. The next three observations showed both enabled project
plugins and their exact configured Git refs:

- Superpowers `522986dabe61efd8bee711a6ffe30df679cf6195`
- gz-skills `d61f9805e63b261508f5507802e07bb3b18d658b`

The skill inventory included `using-superpowers`, `GovZero Update
Dependencies`, and `gzl-update`. Backplane was absent from the plugin list.
Calls issued under `src/` also resolved the workspace root and returned those
skills. A distinct nested server location remains unverified. The separate
plain OpenCode server in an unrelated directory exposed neither project
plugin nor any of those three entry skills. The outside control used plain
startup because the scoped launcher explicitly supplies `gzl-update`.
These runs cover the tested temporary profile. Existing user-profile duplicate
sources on 2.5.1 and model invocation remain separate checks.
[Scoped launcher](../adoption.md#opencode) ·
[OpenCode server documentation](https://opencode.ai/docs/cli/web/)

## Claude Code 2.1.351 blocked by missing project installation

Read-only marketplace inventory did not contain the selected `gzlite-0-16-0`
catalog, pinned by this checkout at
`887d5363f44fbb33043138f9a5c347e6b5829705`. Plugin inventory at the root,
in `src/`, and outside reported zero enabled plugins from the selected
catalog. The inventories did include project-scoped installations from other
catalogs. They do not satisfy the publisher binding. Qualification requires
authorized project-scoped registration and installation of the selected
catalog, then fresh discovery and an outside control. [Claude Code procedure](../adoption.md#claude-code)
