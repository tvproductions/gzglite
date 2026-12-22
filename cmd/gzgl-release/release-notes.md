# GZ Go Lite {{VERSION}}

Use the installed verifier locally and in adopter CI with the pinned recipe.
Once authored Go source is staged or tracked, verification requires a passing
test in a project-owned package. Any test failure fails the gate.

Reviewed adoption, migration and freshening deliver `AGENTS-gzglite.MD` and
link it from `AGENTS.md`. Freshen from v0.1.0 to add the instructions and
review the new verification requirement. A locally edited managed fragment
blocks the change until the adopter resolves it.

See the included README for installation on Windows AMD64, macOS ARM64 and
Linux AMD64. See the release record for candidate qualification and any
native discovery gaps.
