# catalogue-http Specification

## Purpose

Serve authenticated local catalogue reads from a bounded German sample.

## Requirements

### Requirement: Restrict local reads

The command SHALL bind only to IPv4 loopback, require a configured bearer
token and authenticate before serving catalogue reads. It SHALL refuse to
start with a missing or malformed secret. Errors SHALL NOT echo credentials.

#### Scenario: An application omits its token

- **WHEN** a client sends an unauthenticated request
- **THEN** it receives HTTP 401 without catalogue data

### Requirement: Serve the demonstration catalogue as JSON

Authenticated GET requests under /v1 SHALL support /countries, /places/{id},
/places/{id}/membership, /places/{id}/descendants and /search. Reads SHALL
use one immutable German sample version, with explicit reference date,
separate stable sample IDs and evidence dates. Lists SHALL distinguish page
completion from incomplete coverage.

#### Scenario: Test a membership gap

- **WHEN** a client asks for Köttendorf's municipality between the two directory observations
- **THEN** the successful response reports insufficient evidence

#### Scenario: Choose a display language

- **WHEN** a client searches for muen with lang=ru
- **THEN** the original alias Muenchen is returned with the display name Мюнхен

### Requirement: Validate requests and continuations

The service SHALL reject malformed or unsupported parameters, bound request
and page sizes, and authenticate expiring cursors bound to the operation,
parameters and catalogue version. Errors SHALL have a JSON code. Unknown
IDs, unavailable versions, expired cursors and temporary failures SHALL
remain distinguishable from invalid requests and successful empty lists.

#### Scenario: Prevent continuation reuse with altered parameters

- **WHEN** a client changes the page size or query while keeping the cursor
- **THEN** the response rejects the cursor without returning records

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
