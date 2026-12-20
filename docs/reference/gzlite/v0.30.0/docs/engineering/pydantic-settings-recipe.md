# Typed settings for a Python application

Use the [required configuration boundary](../project-configuration.md#required-typed-settings-boundary)
for the publisher and both adopter lanes. Declare and lock `pydantic-settings`
in the package that configures the application. Use the official documentation
for `BaseSettings`, validation, environment fields, and explicitly selected
settings sources. [Pydantic Settings](https://docs.pydantic.dev/latest/concepts/pydantic_settings/)

The [installed example](../../examples/application_foundations/README.md)
uses `ApplicationSettings` to declare defaults, types, constraints and allowed
keys. Its adapter resolves an explicit path or documented environment selection
before the default path. It loads one JSON file, applies only documented
environment inputs and supplied CLI values, and validates each supplied layer.
The worked example includes a required `settings.json` and declares
`example_foundations.configuration:check_settings` for the GZ Lite conformance
gate. The check uses the same loader as the example CLI. Run the publisher or
adopter check with `uv run --locked gzl runtime-settings verify --project .`
from its locked project checkout.
Only the adapter's merged inputs enter the model. Credentials stay outside the
settings file. The application receives validated settings values through its
entry point. [Example settings code](../../examples/application_foundations/src/example_foundations/configuration.py)

The existing adopter migration preserves working operator files, environment
names, command-line flags and expected output. Test precedence, an absent flag,
invalid values, file schema version, secret-free output and installed execution.
For a library or embedded plugin, exercise the configuring consumer or host that
passes values to the product. Record the scope and remaining host evidence in the
project's adoption/release record.
