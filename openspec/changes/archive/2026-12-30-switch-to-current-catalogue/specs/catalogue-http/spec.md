## MODIFIED Requirements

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
- **THEN** the city csc-27540 uses München

#### Scenario: Pin a release
- **WHEN** a client requests a version other than the active one
- **THEN** the service returns 410 version_unavailable without records

### Requirement: Verify the HTTP contract

The full project check SHALL validate the OpenAPI 3.1 document and its
references, match methods and effective paths against the handler in both
directions, and check real responses against declared schemas and media types.
It SHALL reject incompatible changes to supported versions against the
target revision or the pre-push main revision when a prior contract exists.

#### Scenario: An operation drifts from its schema

- **WHEN** a route is missing, unversioned or returns an incompatible body
- **THEN** the full check fails

#### Scenario: The baseline cannot be read

- **WHEN** a required base revision is unavailable
- **THEN** the compatibility check fails rather than treating the change as the first contract
