# Deploying matilda-geo

This guide is for the operator running the authenticated service on
a Linux amd64 Docker host. The service listens only on `127.0.0.1` at the configured port and
requires a Bearer token. See [Integration](INTEGRATION.md) for the catalogue's
coverage and API behavior; use the deployment port for deployed requests.
A first image deployment serves the embedded sample. Install the
[reviewed German distribution](#deploy-a-reviewed-catalogue) separately; later
image upgrades preserve the selected catalogue. The public demo image always
serves its embedded sample.

## Public demo image

[Publish demo](.github/workflows/demo.yml) runs after successful push checks
on main. It builds the separate [demo image](deploy/Dockerfile.demo) for Linux
AMD64 and ARM64, scans each image and tests anonymous access through a published
port. Only after both platforms pass does it promote the multi-platform tags
`ghcr.io/haspadar/matilda-geo:sha-<commit>` and `latest`. To retry publication,
run Publish demo on the checked main revision.

The [quick start](README.md) uses this image. In demo mode the server accepts only the
embedded sample and rejects both `MATILDA_GEO_STORE` and `MATILDA_GEO_TOKEN`,
even when empty. The deployment tasks below build the authenticated
[server image](deploy/Dockerfile) separately.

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
file values. Image and catalogue tasks all require the host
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
The same scanned image also runs the [catalogue image check](scripts/catalogue-image-test.sh)
with a read-only store and the external-store memory profile. Using two fixture
releases, it verifies denied writes, readiness and SIGHUP reloads A → B → A.
This check does not qualify the nationwide input data.
It transfers the same image over SSH without a registry and validates its ID,
revision label and runtime configuration on the target.

To build, scan and run both sample and read-only-store image checks without
contacting the target, run `task image`. This task does not require main or successful CI and does not
replace the deployment gates.

## Verify and retain releases

```sh
task status
task history
```

Status checks Docker health, the running image against release history, security settings
and the process owning the loopback listener. It verifies anonymous HTTP 401
and an authenticated country response containing Germany. Success reports the
Git SHA, image ID and selected catalogue ID without displaying the token.
In store mode it also checks the read-only mount, resource profile and HTTP
version against the selected on-disk release. History lists retained Git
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
capabilities, no-new-privileges and a 64-process limit. The embedded-sample
profile has a 256 MiB memory limit and `GOMEMLIMIT=180MiB`. The external-store
profile uses a 768 MiB memory limit, a matching memory-plus-swap limit
(no additional swap allowance) and `GOMEMLIMIT=480MiB`. These settings do not
apply when running the binary directly.
Docker restarts it unless explicitly stopped. Release history retains up to
five distinct successful images using content-addressed tags. Promotion drops
obsolete release tags, not unrelated images. Do not remove retained images or
the credential file during Docker cleanup.

## Recover a failed release

```sh
task rollback
task status
```

Image rollback requires a preceding retained release. It first validates the
selected catalogue with the target image and refuses incompatible combinations
before replacing the running container. It restores that image without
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

Catalogue files and their selection are persistent host state outside the image.
Preserve them, the credential and both release histories separately from
application images; image rollback preserves the selected catalogue and does
not restore lost host state. See [Catalogue backup and recovery](#catalogue-backup-and-recovery). Restarting invalidates
pagination cursors as described in [Integration](INTEGRATION.md#pagination-and-failures).

## Import a catalogue candidate

The offline example requires [Go and Task](CONTRIBUTING.md). Run it from the repository root.

```sh
task catalogue:import COUNTRY=DE
```

The single-country modes support Germany (`DE`). Without `CSC_DIR`, `CONFIG`,
`SNAPSHOT_DIR` and `OUT`, the task runs
the bundled offline sample. Each run creates a unique directory under `.reports/`
containing `candidate.json` and prints the file path to standard error. The sample
combines credited [municipal observations](cmd/catalogue-import/testdata/CREDITS.md)
with [fictional review decisions and country reference](cmd/catalogue-import/testdata/review.json).
It demonstrates reconciliation without fetching live data or preparing a
maintained catalogue for serving.

### Import a pinned German snapshot

Prepare the [three pinned CSV inputs](CONTRIBUTING.md#prepare-pinned-german-inputs)
and select their directory:

```sh
task catalogue:import COUNTRY=DE SNAPSHOT_DIR=/path/to/inputs OUT=/path/to/new.json
```

The equivalent Go command is:

```sh
go run ./cmd/catalogue-import -country DE -snapshot /path/to/inputs -out /path/to/new.json
```

Snapshot mode requires `earlier.csv`, `later.csv` and `populated.csv` and
verifies their pinned hashes. The command above constructs the full comparison
candidate, retaining reviewed historical records, municipalities, selected
settlements, the twelve Berlin districts and regional membership observations.
It is for isolated evaluation and is not approved for deployment.
The [qualification evidence](openspec/specs/german-import/evidence.md) describes
selection, historical measurements and unresolved identity and membership.

Build the approved distribution from the same inputs with:

```sh
task catalogue:import COUNTRY=DE SNAPSHOT_DIR=/path/to/inputs DISTRIBUTION=true OUT=/path/to/distribution.json
```

This mode omits regional observations with unconfirmed reuse conditions and
embeds source credits. It preserves national identities and names in the stored
input. It validates the projection and requires the separately pinned
distribution digest. The current API projects these inputs to current locations
and direct parent links; it does not expose their historical observations.

Supply an unused output path whose parent directory exists. Relative snapshot
and output paths resolve from the working directory. A successful command
creates the candidate with mode `0600`, prints its path to stderr and leaves
stdout empty. Existing files are preserved. `SNAPSHOT_DIR` and `CONFIG` select
separate input modes and cannot be combined. Both require `OUT`.
`DISTRIBUTION=true` requires `SNAPSHOT_DIR`; only `true` and `false` are valid
Task values. No import mode publishes or activates a release.
The [source reuse assessment](openspec/specs/source-evaluation/evidence.md#reuse-in-api-responses-and-exports)
records credits and the exclusions that distinguish distribution from comparison.

### Build an offline CSC candidate

Prepare the [pinned CSC files](CONTRIBUTING.md#compare-an-international-snapshot).
From the repository root, with Go and Task installed:

```sh
task catalogue:import CSC_DIR=/path/to/csc OUT=/path/to/current.json
```

This mode reads only CSC for all 224 target countries and territories, including
Germany. It needs no German national inputs. Historical, abandoned and destroyed
places are excluded; other source types and available location fields are retained.
The [bundled changes](cmd/catalogue-import/additions.json) add Amsterdam sections
and the `Zuidoost` alias. To replace that entire change file:

```sh
task catalogue:import CSC_DIR=/path/to/csc ADDITIONS=/path/to/additions.json OUT=/path/to/current.json
```

`ADDITIONS` is optional and replaces the bundled file; it does not extend it.
The JSON object supports `add`, `override` and `exclude` arrays. For example:

```json
{
  "add": [{"id":"local-amsterdam-centrum","name":"Centrum","type":"section","type_local":"stadsdeel","parent_id":77340,"country_code":"NL"}],
  "override": [{"id":"csc-77341","aliases":["Zuidoost"]}],
  "exclude": []
}
```

Additions require a unique `local-` ID, name, type, uppercase country code and
an existing parent. A numeric parent is a CSC place ID; a string is a full
catalogue ID, including another local addition. State context is inherited.
Overrides target existing source IDs and can replace a name or paired
coordinates and merge aliases or translations. For countries, only aliases
and translations can change. `exclude` contains existing non-country source
IDs; exclude their dependants too if they would otherwise lose a parent.
Unknown fields, null values, repeated targets, broken links, cycles and
conflicting local siblings fail validation. Translations equal to `name`
are omitted after merging all changes.

Use an unused output path in an existing directory. CSC mode accepts only
`CSC_DIR`, `OUT` and optional `ADDITIONS`; omit `COUNTRY`, `CONFIG`,
`SNAPSHOT_DIR` and `DISTRIBUTION`. It runs offline, verifies pinned inputs,
writes a JSON report to stdout and an installation warning to stderr.
The result is a private evaluation candidate, not approved for installation.
It neither publishes nor activates a release. The maintained German distribution
and public demo remain separate.

## Deploy a reviewed catalogue

First deploy a compatible service image with `task deploy`. From a clean
checkout of the checked upstream `main`, build the distribution above, keeping
its output outside the checkout, then run:

```sh
task catalogue:deploy FILE=/absolute/path/to/distribution.json
task catalogue:status
task catalogue:history
```

Catalogue deployment requires successful Checks for the exact main push,
just like image deployment. It validates and compresses the input locally and
accepts only exact release IDs listed in
[deploy/catalogue-releases.txt](deploy/catalogue-releases.txt). The full comparison
candidate is not approved. Adding another data release requires a reviewed
approval change; source inputs alone do not authorize deployment.

The task transfers the validated artifact over SSH and validates it using the
running service image in an isolated staging directory before changing the
selection. On first installation it restarts the container with the read-only
store mount. Subsequent data changes activate the release and send SIGHUP,
without rebuilding or replacing the image. Health checks verify the HTTP
version against the selection before committing catalogue history. Image and
data switches share the same target lock. Later image upgrades retain the
store and first validate compatibility with the selected release.

The target stores immutable compressed artifacts and `active` under
`$HOME/.local/share/matilda-geo/catalogue/`, mounted read-only at `/catalogue`.
The enclosing state directory is `0700`; the store is `0755`, and its artifacts
and selector are `0644` so the unprivileged container can read them.
`catalogue-history` beside the store is `0600` and retains up to five distinct
successful selections, newest first. Artifacts are not automatically deleted
when they leave history. Do not edit the selector or history manually.

`task catalogue:status` performs the same live checks as `task status`.
`task catalogue:history` lists retained catalogue IDs and does not check live health.
After switching, also verify the required place reads using the authenticated
[real-catalogue example](INTEGRATION.md#reviewed-german-catalogue).

```sh
task catalogue:rollback
task catalogue:status
```

Catalogue rollback requires a preceding retained data release and a clean
checkout of upstream `main` with successful Checks for its exact push revision.
It restores that selection without changing the image, checks HTTP readiness
and removes the former current ID from catalogue history. Repeated rollbacks move back
through history. Both deployment and data rollback reject a release that the
running image cannot validate.

The host makes up to 30 readiness attempts for an external catalogue and
15 for the embedded sample, with a one-second pause after each failure.
The [amd64 trial](openspec/specs/catalogue-deployment/measurements.md#native-amd64-release-capacity)
includes reloads under concurrent search load.

If a data switch fails after activation, the task attempts to restore and
verify the previous selection and leaves committed history unchanged. A failed
first installation attempts to restore the previous sample service. A failed
restoration requires repair; check status and both histories before proceeding.
A cleanup error after committed promotion may also return failure, so establish
the actual selected version before retrying. Reloads make old continuations
return `410 version_unavailable`; restarts also invalidate cursors.

## Catalogue backup and recovery

There is no backup or restore Task command. Pause image deployments, catalogue
deployments, activation and cleanup, and hold the target's shared
`$HOME/.local/share/matilda-geo/lock` while taking a consistent copy. Preserve the
complete `catalogue/` directory, `catalogue-history`, `history` and `token.env`
with their permissions. Record selected and rollback catalogue IDs and required
image IDs separately. Keep retained Docker images available; their IDs in
`history` are not an image backup. Protect backup credentials as secrets.

Rehearse catalogue recovery into an isolated directory without changing the
live selection. Restore the complete store and compare `active` with the
recorded selected ID. Start a compatible binary or container on an unused
loopback port, using the restored store and a separately protected token, then
run `-check` with the same store, port and token. Compare the HTTP version and
required place reads with the recorded expectations. In that isolated copy,
activate the retained rollback ID, reload and repeat the checks. The
[local-store procedure](#operate-a-local-catalogue-store) gives the binary
commands. Reimporting inputs is not a substitute for restoring exact artifacts.

For live recovery, keep all writers paused under the same lock, stop the
container, restore the store, selector and catalogue history together, and
preserve the credential and compatible image history. Restore permissions,
restart the retained compatible container, then release the lock while keeping
all writers paused. Run `task status` and the target place reads before reopening
deployment access; status acquires the same lock itself. Image rollback alone
cannot repair a lost store.

## Import custom reviewed observations

For prepared files, supply both a configuration and an unused output path.

```sh
task catalogue:import COUNTRY=DE CONFIG=/path/to/config.json OUT=/path/to/new.json
```

The same import runs directly with Go.

```sh
go run ./cmd/catalogue-import -country DE -config /path/to/config.json -out /path/to/new.json
```

The configuration file lists the snapshot files and expected counts for each source.

```json
{
  "country": "DE",
  "input": "observations.csv",
  "review": "review.json",
  "counts": {"gv100ad": 3, "geonames": 4}
}
```

`input` is the prepared CSV and `review` is the decision file described below.
Relative input and review paths resolve from the configuration file's directory.
Relative output paths resolve from the working directory. Unknown configuration
fields are rejected. The selected country must match the configuration and
review. Invalid custom input does not fall back to the sample. The bundled configuration is
[`cmd/catalogue-import/testdata/DE.json`](cmd/catalogue-import/testdata/DE.json).

Sample and custom modes write a reconciliation JSON report to stdout with
`confirmed`, `candidate`, `ambiguous`, `missing`, `collisions` and
`ambiguous_codes`. The candidate goes to the selected file and its path to
stderr. The sample has two confirmed observations for `p002`, one candidate,
one ambiguous decision, three missing decisions and no collisions. Only
confirmed observations enter this custom-mode candidate. Counts describe
source observations. Check the exit status even if a report is printed,
because validation or writing can still fail.

For custom CSV input, follow the [projection format](openspec/specs/german-import/evidence.md#german-municipal-projection).
Supply independently obtained counts of distinct source locators in
`counts.gv100ad` and `counts.geonames`. Count mismatches, malformed input, mixed
revisions, conflicting locators and invalid decisions fail the build.
Verify the CSV against a trusted checksum before use. Counts cannot detect
every change, such as a shortened but valid name on an unreviewed row.
The revision fields identify the source snapshots, not the CSV bytes.

For custom input, the output directory must exist. Existing files are never replaced.
A nonzero exit indicates failed validation or writing.

The review has `date` (cutoff), `system`, `country` and `decisions`.
Country evidence supplies `id`, `iso` (`DE`), `name`, `language`, `source`,
`revision`, `observed` and `locator`. It must independently support the country
label, rather than reuse a municipal record's evidence key. Each decision's
`record` matches all six CSV values exactly: `source`, `revision`, `observed`,
`locator`, `code` and `name`. It supplies `status` and `candidates`, each with
an `id` and nonblank `reason`. `confirmed` and `candidate` require one match,
while `ambiguous` requires at least two distinct IDs. Unreviewed observations
are `missing`. Name or code agreement alone does not establish identity.
Changed record evidence needs a new review decision.

A custom-mode candidate contains Germany and confirmed municipalities with
names and AGS identifiers. Municipal name language remains unknown. Custom
mode does not add settlements, districts, coordinates, administrative memberships
or retirement history. Country context does not establish membership. Preserve the
[source credits](cmd/catalogue-import/testdata/CREDITS.md) with derived material.

The command leaves the active store untouched. Identical CSV and review
inputs produce identical candidate bytes at another unused output path.
Publication, activation and reload are separate actions described below.
Resolve outstanding cases before replacing an existing catalogue.

## Operate a local catalogue store

This mode runs the binary directly on a trusted local filesystem. For managed
Docker operation, use [Deploy a reviewed catalogue](#deploy-a-reviewed-catalogue). Use the binary built in [Start locally](INTEGRATION.md#start-locally),
with `MATILDA_GEO_TOKEN` configured for serving and checking. Publication and
selection do not require a token or start an HTTP listener.

The store directory must already exist. Its operator owns write access and the
server needs read access. Published files use mode 0600, so running both as the
same user works. Keep the directory, its parents and source inputs protected
from untrusted writers. The filesystem must support hard links, atomic rename
and file and directory sync. Network and object stores are not supported.

The input is one regular JSON file, at most 128 MiB before compression.
A stored gzip artifact must be at most 129 MiB and contain a single gzip member
expanding to at most 128 MiB. Start with the fictional [release fixture](internal/release/testdata/first.json).
Its structure follows [projection.Input and Correction](internal/projection/input.go),
[Observation and its value types](internal/geography/model.go),
[Evidence](internal/geography/evidence.go) and
[Relationship](internal/geography/membership.go). JSON member names follow Go
field names unless a JSON tag specifies another name; `Locations` entries use
[Location's JSON tags](internal/catalogue/location.go), such as `country_id`.
Unknown members are rejected. Each input is a complete release
with IDs, current locations or legacy observations and corrections. The publisher
must compare IDs across releases and prevent ID reuse. The loader
validates each release independently.

Record counts, names and relationships determine how much RAM a release
needs within the byte limit. Before using a
large release, measure peak memory under the intended process or container
limit while reloading with the previous catalogue still serving requests and
concurrent `-check` calls. A successful cold start alone does not qualify a
reload. See [Storage experiments](openspec/specs/catalogue-deployment/measurements.md) for measurement methods.

The current API reads `Locations` directly when provided. Its fields follow
[Location](internal/catalogue/location.go). The loader also accepts the existing
German evidence format and converts it to current locations at the release cutoff.
Retired German records are omitted; supported parent links become direct
`parent_id` values. Historical observations remain stored input, not API operations.

Publication rejects unavailable parents and cyclic parent chains. It also checks
the default country page: the JSON array of its first 20 items in ID order must
fit within 1 MiB minus 1 KiB, reserving 1 KiB for the response wrapper so the
health probe can read the complete response.

These POSIX shell commands publish and select the fixture from the repository root

```sh
export MATILDA_GEO_STORE="$PWD/.reports/catalogue-store"
mkdir -p -m 700 "$MATILDA_GEO_STORE"
version=$(.reports/matilda-geo -publish internal/release/testdata/first.json)
.reports/matilda-geo -activate "$version"
.reports/matilda-geo &
pid=$!
```

After the server reports `Listening on http://127.0.0.1:8080`, check it

```sh
.reports/matilda-geo -check
```

`-publish` validates the input, writes an immutable compressed manifest named
`<version>.json.gz` and prints its ID. The ID is `r1-` followed by the SHA-256
of the exact source bytes. Whitespace changes produce another ID. Publishing
the same bytes again returns the same ID without replacing the existing file.
It does not select the release. Local `-publish` and `-activate` do not check
the deployment allowlist. Successful validation does not authorize distribution.
`-activate <version>` validates that stored
release and atomically replaces the `active` selector. It does not notify a
running server. Do not edit manifests or the selector manually. If activation
reports a directory sync error, the selector may already have changed. Read
`$MATILDA_GEO_STORE/active` to establish the selection before retrying, then
reload and check the intended release.

For a subsequent update, retain the previous ID, publish a new complete input
and activate its returned ID, then run

```sh
kill -HUP "$pid"
.reports/matilda-geo -check
```

The server loads the selected release at startup and on SIGHUP. Each request
uses one release throughout. Failed reloads log `Keeping the current catalogue`
and preserve the current in-memory release. Startup with an empty, missing or
invalid configured store fails without falling back to the sample.
`-check` streams the complete selected artifact to verify its size limits,
gzip checksum, absence of trailing compressed data and SHA-256 release ID.
It then checks that the running loopback service returns the same version
from its already validated catalogue and a nonempty country page, without
building another catalogue. Use the same store, token and port as the server.
The check can fail between activation and reload. Inspect the server log and rerun it.
`-publish`, `-activate` and `-check` are separate modes and cannot be combined.

For catalogue rollback, run `-activate <previous-version>`, send SIGHUP and
run `-check` in the same way. Restart also loads the on-disk selection, but
invalidates existing cursors. A live switch makes continuations from the old
release return `410 version_unavailable`. Clients follow
[the pagination recovery procedure](INTEGRATION.md#pagination-and-failures).

The store has no automatic retention or source refresh. Keep required release
IDs and back up the complete store before cleanup. Pause publication, activation
and cleanup while copying so the manifests and `active` selector form a consistent
copy. Record the expected selected ID and the retained rollback ID separately
from that copy. Container image rollback does not restore this separately
managed store.

Rehearse recovery into an empty isolated directory with the filesystem and
access requirements above. Keep the original store and backup unchanged.
Restore the manifests and selector together without reimporting. Compare the
restored `active` value with the recorded selected ID. Start a separate server
with `MATILDA_GEO_STORE` pointing to the restored directory and an unused
loopback `MATILDA_GEO_PORT`, then run `-check` with that server's store, token
and port. Verify the HTTP response version against the recorded ID and check
the required place IDs, names and parent links.

A successful `-check` can still leave you without a usable rollback release.
It checks only the selected artifact and the running service.
In the restored copy, activate the recorded rollback ID, reload and run `-check`
as above. Compare its HTTP version and required reads with the earlier release's
expected results. The
[pilot test](openspec/specs/german-import/evidence.md) checks the
restored data through the current HTTP API in process.

Before rolling back the binary, use the current binary to activate a
compatible release. Versions predating the 128 MiB limit require at most
48 MiB of uncompressed JSON. Versions predating streaming require at most 16 MiB
of uncompressed JSON. Versions predating district support also require a
release without districts. Keep a compatible release for each rollback
target or the older binary may fail at startup.
