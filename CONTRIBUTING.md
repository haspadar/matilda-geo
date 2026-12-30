# Contributing to Matilda Geo

Install Git, jq and a C compiler for Go's race detector. Tool versions are pinned
in [mise.toml](mise.toml). With mise activated, run from the repository root:

```fish
mise trust
mise install
task tools
task hooks-install
```

`task tools` verifies the toolchain, downloads dependencies and installs pinned
analysis and OpenAPI tools into `.tools/`. The pre-commit hook checks staged
whitespace and secrets; Git needs Gitleaks on `PATH`.

```fish
task check
task diagnose
```

`task check` covers secrets, infrastructure, Go formatting and linting, race tests,
build, vulnerabilities, OpenAPI validation and compatibility. Locally, compatibility
uses the merge base with `origin/main`; that ref must exist. `task contract` runs
the contract checks separately. `task diagnose` reports size and complexity.

## Run locally

```fish
mkdir -p .reports
go build -o .reports/matilda-geo ./cmd/matilda-geo
.reports/matilda-geo -demo
```

The demo listens on `127.0.0.1:8080`; use the [README request](README.md).
Demo mode rejects `MATILDA_GEO_TOKEN` and `MATILDA_GEO_STORE`, even when empty.
The standard server requires a token of 32–128 ASCII letters or digits.
`MATILDA_GEO_PORT` sets the port; `-port` overrides it.
Without `MATILDA_GEO_STORE`, it serves the same sample with authentication.

## Check the full import

Keep the [pinned CSC inputs](openspec/specs/source-evaluation/evidence.md#international-source)
outside Git. Set `CSC_INPUT_DIR` to their absolute directory to include the full
import in the CLI checks:

```fish
env CSC_INPUT_DIR=/absolute/path/to/csc task check
```

Without this variable, the full-input check is skipped; fixture checks still run.
[Deployment](DEPLOYMENT.md) describes import, private installation and recovery.
[OpenSpec](openspec/specs/) holds requirements; [changes](openspec/changes/) hold
proposals and tasks. Validate edits with `openspec validate --all --strict`.
