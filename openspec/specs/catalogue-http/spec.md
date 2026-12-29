# catalogue-http Specification

## Purpose

Serve authenticated local catalogue reads from a bounded German sample.

## Requirements

### Requirement: Restrict local reads

The default server SHALL bind to IPv4 loopback, reject missing or malformed
tokens and require Bearer authentication. Errors SHALL NOT echo credentials.
Only explicit demo mode SHALL allow anonymous v1 and v2 reads, export and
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

### Requirement: Export a filtered place snapshot

GET /v2/places/{id}/export SHALL return one authenticated JSON document
with version, reference_date, root_id, coverage_incomplete and items.
The operation SHALL read the active release at its reference date, apply
the existing version pin and language fallback, and reject date, depth,
limit and cursor. It SHALL NOT change the five shared operations or their
role and level sets. Districts SHALL be available only in the export.

#### Scenario: Select a city

- **WHEN** a client omits scope or selects node
- **THEN** only the requested place is selected before role filtering

#### Scenario: Export a branch

- **WHEN** scope is subtree or descendants
- **THEN** confirmed descendants appear once in ID order with their confirmed parent links and the root is selected only for subtree
- **AND** unresolved child links flag incomplete coverage and a reachable cycle fails the traversal

#### Scenario: Select a role

- **WHEN** a client requests country, municipality, settlement or district as a role
- **THEN** the role restricts matches after traversal without removing parent references or skipping intermediate nodes
- **AND** subtree always retains its root, while node and descendants return an empty array for no match and an unknown root returns 404

#### Scenario: Download a large selection

- **WHEN** a selection contains more than 100 places
- **THEN** the document contains the whole selection without a cursor or page truncation
