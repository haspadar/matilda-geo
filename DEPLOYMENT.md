# Deploying matilda-geo

This guide is for the operator running the embedded demonstration catalogue on
a Linux amd64 Docker host. The service listens only on `127.0.0.1` at the configured port and
requires a Bearer token. See [Integration](INTEGRATION.md) for the catalogue's
coverage and API behavior; use the deployment port for deployed requests.

## Prepare the workstation and host

On the workstation, follow [Contributing](CONTRIBUTING.md) to install the pinned
project tools and run `task tools`. Also install Bash, OpenSSH, GitHub CLI
(`gh`), jq, OpenSSL, Hadolint, Checkov and Docker with Buildx. Enable Docker's containerd
image store on both the workstation and target. The workstation must be able
to build, load and run Linux amd64 images, including through emulation
when its own architecture differs.

Prepare the target separately: Linux amd64, Docker, Bash with `mapfile`, `jq`,
`curl`, `flock`, OpenSSL, `ss` and `sudo`. The SSH user needs access to Docker
and noninteractive permission to run `sudo -n ss` with process information.
Keep the selected port free and reserve the container name `matilda-geo` for this
service. Host provisioning is not performed by the release tasks.

Configure and verify a single SSH alias, for example `catalogue-host`, with
noninteractive key authentication and a verified host key. Authenticate `gh`
for read access to this repository's Actions runs and main branch.

Copy the settings template in the repository root:

```sh
cp .env.deploy.example .env.deploy
```

Edit the ignored `.env.deploy` before running release tasks:

| Setting | Value |
| --- | --- |
| `DEPLOY_HOST` | Required SSH alias |
| `DEPLOY_PORT` | Required integer from 1024 through 65535 |
| `DEPLOY_DOMAIN` | Optional DNS name for the HTTPS URL displayed by `task status` |

Use only unquoted `KEY=value` entries, blank lines and separate comment lines
starting with `#`. Do not repeat keys, add inline comments or use shell syntax;
the file is parsed as data. Explicit environment values take precedence over
file values. `deploy`, `status`, `history` and `rollback` all require the host
and port; invalid or missing settings stop the task before SSH. Never commit
target configuration or credentials.

For an existing deployment, copy the SSH alias from `.deploy-host` into
`DEPLOY_HOST` and set `DEPLOY_PORT` to its existing listener port before the
next release. `.deploy-host` is no longer read. Changing the port while the
container exists is rejected; keep the existing port for normal releases
and rollbacks.

## Release a checked revision

Run these commands from a clean checkout of the current upstream `main` on the
workstation, after its push workflow has succeeded:

```sh
task deploy
```

The [Checks workflow](.github/workflows/checks.yml) runs `task tools`,
`task check` and diagnostics for pull requests, merge groups, main pushes and
`v*` tags. `task check` blocks on secrets, infrastructure validation, Go checks,
race tests, build and known vulnerabilities. Diagnostics report size and
complexity findings as warnings; execution failures still fail the workflow.

`task deploy` requires the checkout SHA to match upstream main and its latest
successful main push run. It checks these conditions again before image
transfer and promotion. A successful tag or pull request run is insufficient.
GitHub Actions does not deploy: the operator invokes the task on the
workstation after main is green.

The task builds the exact committed sources in an isolated checkout with the
Go version required by `go.mod`, then checks `deploy/Dockerfile` with Hadolint
and Checkov.
It builds a Linux amd64 image and scans the saved image with digest-pinned
Trivy. Scanner failures, missing Go binary coverage and HIGH or CRITICAL
findings stop deployment. The task runs the image on an isolated network
and checks authenticated readiness before transfer.
It transfers the same image over SSH without a registry and validates its ID,
revision label and runtime configuration on the target.

To build and scan the committed image without contacting the target, run
`task image`. This task does not require main or successful CI and does not
replace the deployment gates.

## Verify and retain releases

```sh
task status
task history
```

Status checks Docker health, the running image against release history, security settings
and the process owning the loopback listener. It verifies anonymous HTTP 401
and an authenticated country response containing Germany. Success reports the
Git SHA and image ID without displaying the token. History lists retained Git
SHAs and image IDs, newest first; it does not perform live health checks.
When `DEPLOY_DOMAIN` is set, status also displays `https://<domain>` without
contacting that address. This setting does not configure DNS, TLS or a reverse
proxy; status still checks the service over loopback on `DEPLOY_PORT`.

On the target, state is stored in `$HOME/.local/share/matilda-geo/` for the
SSH user. The first deployment generates `token.env` with mode 0600 inside a
0700 state directory. Subsequent deployments and rollbacks reuse it. Supply
the credential to authorized local clients through a protected secret channel;
do not print it, put it in command arguments or include it in logs. Docker
access can expose container credentials and must remain restricted.

The container uses an unprivileged user, a read-only filesystem, dropped
capabilities, no-new-privileges, a 256 MiB memory limit and a 64-process limit.
Docker restarts it unless explicitly stopped. Release history retains up to
five distinct successful images using content-addressed tags. Promotion drops
obsolete release tags, not unrelated images. Do not remove retained images or
the credential file during Docker cleanup.

## Recover a failed release

```sh
task rollback
task status
```

Rollback requires a preceding retained release. It restores that image without
rebuilding or consulting CI, checks it, then removes the former current image
from history. Repeated rollbacks move further back; they do not toggle between
two releases. Deploying the current healthy image again preserves history and
the rollback target.

Switches are serialized on the target. Each switch stops the old container
before starting its replacement, so allow a brief interruption. If a candidate
fails its checks, the task attempts to restore and verify the previously
current image, preserves history and returns failure. A first deployment has
no earlier service to restore. A failed restoration requires operator repair;
confirm the actual state with `task status` before proceeding. Inspect local
Docker service state and container logs without dumping container environment
variables or the credential file. A cleanup error after successful promotion
can also return failure; use status and history to establish which image won.

There is no persistent catalogue database in this deployment. Preserve the
credential and release history separately from application images; rollback
restores the application image, not lost host state. Restarting invalidates
pagination cursors as described in [Integration](INTEGRATION.md#pagination-and-failures).
