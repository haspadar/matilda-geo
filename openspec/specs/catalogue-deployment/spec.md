# catalogue-deployment Specification

## Purpose

Ship verified catalogue images and recover previous releases on one Docker host.

## Requirements

### Requirement: Deploy checked revisions

The operator task SHALL accept only a clean main checkout matching the
remote main revision and successful push checks. It SHALL scan the Linux
image before transferring it over SSH and verify its identity on the host.

#### Scenario: An unchecked revision is selected

- **WHEN** main checks are pending, missing or unsuccessful
- **THEN** deployment stops before modifying the target

### Requirement: Keep the catalogue host-local

The service SHALL run unprivileged with a restart policy, a host-local
bearer credential and a loopback listener. Status SHALL verify the running
image and test anonymous rejection and authenticated catalogue reads.

#### Scenario: Release again

- **WHEN** an operator deploys the current healthy image again
- **THEN** the service retains its credential and previous rollback target

### Requirement: Recover failed releases

Switches SHALL be serialized. A failed replacement SHALL restore the
previous service when available and report failure. Operators SHALL be
able to restore the previous image without rebuilding it. Keep up to five
verified releases, including the current image.

#### Scenario: The replacement cannot serve requests

- **WHEN** the candidate fails its live checks after switching
- **THEN** deployment fails and the previous service is restarted and checked

### Requirement: Configure deployment targets outside version control

Release tasks SHALL accept DEPLOY_HOST, DEPLOY_PORT and optional DEPLOY_DOMAIN
from an ignored .env.deploy with explicit environment values taking precedence.
The file SHALL be parsed as data. The example SHALL contain no operator settings.
The same image SHALL support multiple loopback ports. Health checks, status,
deployment and rollback SHALL agree on the selected port. Building the image
SHALL work without any target configuration.

#### Scenario: An invalid target is selected

- **WHEN** a target setting is malformed or a required value is missing
- **THEN** the task fails before opening an SSH connection or switching releases

#### Scenario: A deployment uses a non-default port

- **WHEN** the operator deploys to an available configured port
- **THEN** the listener and authenticated probes use that port on loopback
- **AND** the bearer token stays on the host

### Requirement: Bounded catalogue reloads
The service SHALL accept regular JSON manifests up to 128 MiB before compression and preserve r1 identities over the exact source bytes. Publication, activation and loading SHALL validate the full input before exposing a new snapshot. Readiness SHALL verify the selected artifact against the live, validated version without constructing a second catalogue.

#### Scenario: An existing release is reloaded
- **WHEN** a single gzip member expands to a valid manifest within the limit and its digest matches the selected ID
- **THEN** the service can replace the snapshot without interrupting reads of the previous version

#### Scenario: The selected artifact fails integrity checks
- **WHEN** the payload exceeds the limit, is truncated, has trailing compressed data or fails its checksum or identity check
- **THEN** readiness and reload fail and the running service retains its previous snapshot

#### Scenario: An operator uploads a compressed release
- **WHEN** a gzip artifact exceeds 129 MiB or expands beyond 128 MiB
- **THEN** deployment rejects it without changing the selected release
- **AND** fitting both limits alone does not grant deployment approval

#### Scenario: An external catalogue takes longer to reload under search load
- **WHEN** readiness succeeds after the first 30 attempts but within 60 attempts
- **THEN** the host accepts the selected release without rolling it back
- **AND** sustained failure still triggers recovery after the bounded wait

### Requirement: Distribute a standalone demo

The public container image SHALL start the token-free embedded demo without
configuration. Publication SHALL use a checked main revision, scan the image
and verify sample reads before promotion. The production deployment SHALL
continue to use the protected image. The documented host port SHALL be
published on IPv4 loopback only.

#### Scenario: Start a local container

- **WHEN** a user runs the published demo with the documented port mapping
- **THEN** the first sample request succeeds without a registry login or API token

#### Scenario: Image verification fails

- **WHEN** the image fails scanning or its sample check
- **THEN** the published latest tag remains unchanged
