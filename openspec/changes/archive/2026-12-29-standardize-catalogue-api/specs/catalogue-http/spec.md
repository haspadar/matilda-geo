## ADDED Requirements

### Requirement: Preserve published reads across HTTP versions

The service SHALL expose the same five authenticated GET operations under
/v1 and /v2. Both versions SHALL share catalogue data, filtering, stable
ordering, access checks, status codes and machine-readable error codes.
Version selection SHALL use the path independently of the data version.
A cursor SHALL be valid only for its original API version and query.

#### Scenario: An existing client reads v1

- **WHEN** a client uses v1
- **THEN** application errors retain the single JSON error field and completed lists retain an empty string cursor

#### Scenario: A client reads v2

- **WHEN** a v2 list ends
- **THEN** next_cursor is null, an empty result has an empty items array and coverage is independent of page completion

#### Scenario: An application error occurs on v2

- **WHEN** a v2 request fails, including authentication or method checks
- **THEN** the service returns application/problem+json with type, title, matching numeric status and stable code without private details

#### Scenario: A version is missing or unsupported

- **WHEN** an authenticated client sends GET without a version prefix or with an unsupported major version
- **THEN** the service returns 404 without a redirect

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
