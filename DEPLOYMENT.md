# Deploying Matilda Geo

Run the authenticated service on a Linux amd64 Docker host. It binds to IPv4
loopback and loads a separately installed catalogue. The full CSC catalogue is
approved only for private access with a token; keep inputs, generated catalogues
and backups outside Git and public image registries. The public GHCR image
contains only the [hand-written demo](README.md).

## Prepare deployment

On the workstation, install the [project tools](CONTRIBUTING.md), Bash, OpenSSH,
GitHub CLI, jq, OpenSSL, Hadolint, Checkov and Docker with Buildx on `PATH`.
Enable Docker's containerd image store and Linux amd64 execution, using emulation
on other architectures. Authenticate `gh` to read main and its Actions runs.

The host needs Docker with the containerd image store, Bash with `mapfile`, jq,
curl, flock, OpenSSL, ss and sudo. The SSH user needs Docker access and
noninteractive `sudo -n ss` permission. Reserve the container name `matilda-geo`
and a free listener port. Host provisioning is separate from deployment.

Configure a verified SSH alias with noninteractive key authentication, then copy:

```fish
cp .env.deploy.example .env.deploy
```

The ignored file accepts unquoted `KEY=value` entries, blank lines and separate
`#` comment lines, without duplicate keys or inline comments. Environment values
override the file. Keep credentials and target settings out of Git.

| Setting | Value |
| --- | --- |
| `DEPLOY_HOST` | Required SSH alias |
| `DEPLOY_PORT` | Required port from 1024 through 65535; retain the existing service port |
| `DEPLOY_DOMAIN` | Optional DNS name displayed by status; does not configure or test HTTPS |

## Import and install the catalogue

Download the three [pinned CSC inputs](openspec/specs/source-evaluation/evidence.md#international-source)
into a private directory as `countries.json`, `states.json` and `json-cities.json.gz`.
From the repository root:

```fish
task catalogue:import CSC_DIR=/absolute/path/to/csc OUT=/absolute/path/to/current.json
```

The import verifies pinned hashes, selects the target countries including Germany,
excludes historical, abandoned and destroyed places, and applies the
[bundled local changes](cmd/catalogue-import/additions.json).
It writes a complete current catalogue with mode `0600` and a JSON report on stdout.
The output directory must exist and the output path must be unused.
Import neither publishes nor activates data.

Optional `ADDITIONS=/absolute/path/to/changes.json` replaces the bundled changes.
The JSON object supports `add`, `override` and `exclude` arrays. Additions use unique
`local-` IDs and existing parents; numeric parents identify CSC places, while string
parents are full catalogue IDs. Overrides target source IDs; country overrides
change only aliases or translations. Excluded parents must not leave dependants.
Invalid links, cycles, unknown fields and conflicting changes fail validation.
Translations identical to the canonical name are omitted.

A release must be explicitly approved in
[deploy/catalogue-releases.txt](deploy/catalogue-releases.txt).
From a clean checkout of upstream `main` whose exact push has successful Checks:

```fish
task catalogue:deploy FILE=/absolute/path/to/current.json
task catalogue:status
task catalogue:history
```

The task validates and transfers the approved artifact over SSH, checks it with
the running image, activates it and verifies the HTTP version. First installation
restarts the container with a read-only store mount; later updates send SIGHUP.
Failed switches attempt to restore the previous selection and preserve history.
If restoration fails, stop further releases and inspect status before repairing.

## Change the service image

From clean, checked upstream `main`:

```fish
task deploy
task status
task history
```

`task deploy` requires successful Checks for the exact main push. It builds and
scans an isolated Linux amd64 image, runs authenticated and read-only-store checks,
and transfers that same image over SSH without a registry. It validates catalogue
compatibility before replacing the container. `task image` runs the local image
checks without deployment. A new host initially serves the authenticated sample;
install the catalogue separately. Later image upgrades preserve the selected data.

`task status` verifies SHA, image ID, Docker health, listener, authentication,
resource settings and the selected HTTP catalogue version. It does not test the
optional public HTTPS address. Also check the authenticated
[Munich request](INTEGRATION.md#connect-and-query) after a switch.
Image switches briefly stop the service; failed switches attempt restoration.
Status and history establish the actual result if cleanup fails after promotion.

## Migrate from the legacy catalogue

The new image accepts only current `Locations` manifests and cannot read the
legacy German observation format. Keep the transitional image at commit
`d7884ca` available: it reads both formats.

Before deploying the new image, back up host state and install the approved CSC
catalogue while `d7884ca` is still running. Verify status and Munich, then deploy
the new image. Reversing this order fails compatibility checks.

To restore the legacy catalogue, first roll the image back to `d7884ca`, verify it,
and only then roll the data back. The new image must never be paired with legacy
data. Retain the transitional image and exact legacy artifacts until this recovery
path is no longer needed.

## State, rollback and recovery

The SSH user's `$HOME/.local/share/matilda-geo/` contains the service state:

| Path | Permissions and purpose |
| --- | --- |
| State directory | `0700` |
| `token.env` | `0600`; generated on first deployment and reused |
| `history` | Retained image IDs |
| `catalogue/` | `0755`; immutable artifacts and `active` selector, each `0644` |
| `catalogue-history` | `0600`; retained catalogue IDs |

The catalogue is mounted read-only at `/catalogue` for the unprivileged container.
Restrict Docker access; it can expose credentials. Share the token through a
protected channel. Do not print container environments or `token.env`.
External catalogues use 768 MiB memory, no additional swap and `GOMEMLIMIT=480MiB`;
the sample uses 256 MiB and `GOMEMLIMIT=180MiB`.

Both histories retain up to five distinct successful releases. Catalogue artifacts
are not automatically deleted. Preserve retained images and artifacts before cleanup.

```fish
task rollback
task status
```

Image rollback restores the preceding retained image after validating compatibility
with the selected data. It requires no build or CI. For a compatible preceding
data release, from clean, checked upstream `main`:

```fish
task catalogue:rollback
task catalogue:status
```

Data rollback changes only the catalogue. Both rollbacks remove the former current
entry from history; repeated calls move further back. Follow the migration order
above when restoring legacy data. Reloads invalidate old-version continuations;
restarts also invalidate cursors. Clients follow [pagination recovery](INTEGRATION.md#pagination-and-failures).

There is no backup or restore task. Pause all deployment and catalogue writers,
and hold the shared state `lock` while copying `catalogue/`, `catalogue-history`,
`history` and `token.env` together with their permissions. Record selected and
rollback data IDs and compatible image IDs; history is not a Docker image backup.
Protect backup credentials and keep the required images separately.

Rehearse restoration in an isolated directory and unused loopback port with a
compatible binary or image and a separate token. Check the recorded version and
Munich, then activate the retained rollback artifact and repeat the checks.
For live restoration, keep writers paused under the lock, stop the container,
restore consistent state and permissions, and restart the compatible image.
Release the lock before `task status`, which acquires it itself; verify the data
before allowing writers again. Reimporting sources does not restore exact artifacts.

## Operate a local store

Build the [local binary](CONTRIBUTING.md#run-locally). On a trusted local filesystem
supporting hard links, atomic rename and file/directory sync:

```fish
set -gx MATILDA_GEO_STORE /absolute/path/to/store
mkdir -p -m 700 "$MATILDA_GEO_STORE"
set version (.reports/matilda-geo -publish /absolute/path/to/current.json)
.reports/matilda-geo -activate "$version"
```

Publication and activation do not require a token, start HTTP or enforce the
deployment allowlist. Publication validates the complete input, limited to 128 MiB,
and stores `<version>.json.gz`; `version` is `r1-` plus SHA-256 of exact input bytes.
The operator owns writes; the server needs read access. Local published files use
`0600`. Protect parent directories and never edit artifacts or `active` manually.

Set `MATILDA_GEO_TOKEN` through a protected environment, then start
`.reports/matilda-geo`. To load a later activated release, send SIGHUP to the server
and run `.reports/matilda-geo -check` with the same store, token and port.
Failed reloads preserve the in-memory catalogue; invalid configured stores fail
startup without falling back to the sample. Activation alone does not reload.
For rollback, activate the previous ID, send SIGHUP and check again.
[Capacity measurements](openspec/specs/catalogue-deployment/measurements.md)
describe memory qualification under reload load.
