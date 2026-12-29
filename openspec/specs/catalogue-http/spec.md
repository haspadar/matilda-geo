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
