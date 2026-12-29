## MODIFIED Requirements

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
