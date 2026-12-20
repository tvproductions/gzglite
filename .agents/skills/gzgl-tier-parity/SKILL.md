---
name: gzgl-tier-parity
description: Review parity with Python GZ Lite when planning, changing, or releasing a shared Go-tier command, adoption workflow, managed state, or release contract. Use for an explicit parity review or a change that affects one of those contracts.
---

# Review tier parity

Read the [parity guide](../../../docs/feature-parity.md) and identify the affected
public behavior. The historical first-release comparison is GZ Lite v0.14.1.
For later changes, locate the last reviewed GZ Lite revision and the actual
counterpart source or release relevant to the change. GZ Lite is
[the Python counterpart](https://github.com/tvproductions/gzlite).

Compare inputs, outputs, preserved state, side effects, failure cases, and
completion evidence. Use idiomatic Go conventions for the adopter experience
and preserve shared formats where compatibility requires them. Record whether
the behavior should match, use a Go-specific implementation with equivalent
behavior, stay language-specific, or be deferred.
Identify the reviewed versions or commits and the reason for any difference.
Treat proposed behavior and verified released behavior as distinct evidence.

Record the decision in the owning Go design, issue, or release record. Cite the
published GZ Lite evidence and document Go-side behavior in the same record.
For an authorized local change, verify the affected behavior with Go-owned
commands and carry the result into the owning workflow. Keep releases, engineering
policy, and decisions with their owners. A parity review gives no authority to
edit the counterpart repository, change component pins, or publish.
