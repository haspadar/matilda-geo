# Contributing to matilda-geo

## Set up your environment

Install Git, jq and a C compiler for Go's race detector. Use the versions of Go,
Task, Gitleaks and ShellCheck listed in [mise.toml](mise.toml).

If you use mise, review the configuration before trusting it. Run these commands
from the repository root in a shell with mise activated.

```sh
mise trust
mise install
```

If you installed the tools yourself, make sure they're on your `PATH`.

## Prepare your clone

Run these commands once per clone from the repository root.

```sh
task tools
task hooks-install
```

`task tools` verifies the installed toolchain versions, installs the pinned Go
analysis and OpenAPI tools into `.tools/`, and downloads module dependencies.

The pre-commit hook checks staged changes for whitespace errors and secrets.
Git needs Gitleaks on its `PATH`, even when you commit from an editor.

## Check your changes

`task check` checks secrets, infrastructure, Go formatting and lint rules,
tests with the race detector, the build and known vulnerabilities. It also
validates [api/openapi.yaml](api/openapi.yaml) and checks compatibility with
the base revision's contract when one exists. An unavailable base revision
fails the check. Locally, the base is the merge base with `origin/main`;
the remote-tracking ref must exist.

`task contract` runs OpenAPI validation and compatibility checks separately.
Both supported HTTP versions share this manually maintained contract.

Run `task diagnose` for a separate report on code size and complexity.

See [Deployment](DEPLOYMENT.md) to release, verify or recover the Docker service.

## Research and specifications

Start with the [source comparison](research/SOURCES.md) and
[examples of place identity](research/MODEL.md). The offline trials cover
[municipal codes](research/IMPORT.md), [settlement membership](research/SETTLEMENTS.md#repeating-the-check)
and [display names](research/NAMES.md).
[Storage measurements](research/STORAGE.md) cover JSON and gzip decoding,
catalogue reads and reload memory use. DuckDB is required only for the
offline nationwide municipal data projection.

[OpenSpec specifications](openspec/specs/) describe the agreed behavior.
[Open changes](openspec/changes/) contain proposals and their tasks.
Run `openspec validate --all --strict` after editing them.
