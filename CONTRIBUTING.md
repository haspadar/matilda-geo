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

The pre-commit hook checks staged changes for whitespace errors and secrets.
Git needs Gitleaks on its `PATH`, even when you commit from an editor.

## Check your changes

Run `task check` before opening a pull request. It checks secrets,
infrastructure, Go formatting and lint rules, tests with the race detector,
the build and known vulnerabilities.

Run `task diagnose` for a separate report on code size and complexity.

See [Deployment](DEPLOYMENT.md) to release, verify or recover the Docker service.

See [the trial import guide](IMPORT.md) to run the German municipal sample
or prepare the nationwide comparisons. DuckDB is needed only to project the
original source files, not to run the Go command on prepared CSV input.
