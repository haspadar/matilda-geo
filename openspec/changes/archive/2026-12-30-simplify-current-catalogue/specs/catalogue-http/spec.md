## MODIFIED Requirements

### Requirement: Restrict local reads

The default server SHALL bind to IPv4 loopback, reject missing or malformed
tokens and require Bearer authentication. Errors SHALL NOT echo credentials.
Only explicit demo mode SHALL allow anonymous v1 reads and
readiness for the embedded sample. It SHALL reject store, token and admin
options. Demo SHALL use loopback except in the dedicated container build
which may listen on all IPv4 interfaces.

#### Scenario: An application omits its token

- **WHEN** a client sends an unauthenticated request to the default service
- **THEN** it receives HTTP 401 without catalogue data

#### Scenario: Try the embedded sample

- **WHEN** a user starts the demo without credentials
- **THEN** the same read routes and response formats are available without a token

#### Scenario: An operator tries to expose a store

- **WHEN** demo mode is requested with a configured catalogue store
- **THEN** startup fails before reading or publishing any release

### Requirement: Serve the demonstration catalogue as JSON

The service SHALL serve the embedded German sample without a store and
the selected validated release with a store. It SHALL fail startup if the
configured release cannot be loaded. A read SHALL capture one immutable
version. Lists SHALL use an empty array for no results and a null final
cursor. Errors SHALL use application/problem+json with a stable code.

#### Scenario: Test a membership gap
- **WHEN** a caller requests historical membership
- **THEN** the retired membership route returns 404

#### Scenario: Choose a display language
- **WHEN** the demo receives a search for munich with lang=de
- **THEN** the municipality and settlement both use München

#### Scenario: Pin a release
- **WHEN** a client requests a version other than the active one
- **THEN** the service returns 410 version_unavailable without records

### Requirement: Verify the HTTP contract

The full project check SHALL validate the OpenAPI 3.1 document and its
references, match methods and effective paths against the handler in both
directions, and check real responses against declared schemas and media types.
It SHALL reject incompatible changes to supported versions against the
target revision or the pre-push main revision when a prior contract exists.
Only the exact reviewed pre-launch replacement and its expected compatibility report are exempt.

#### Scenario: An operation drifts from its schema

- **WHEN** a route is missing, unversioned or returns an incompatible body
- **THEN** the full check fails

#### Scenario: The baseline cannot be read

- **WHEN** a required base revision is unavailable
- **THEN** the compatibility check fails rather than treating the change as the first contract

## REMOVED Requirements

### Requirement: Preserve published reads across HTTP versions
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Export a filtered place snapshot
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.
