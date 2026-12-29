## ADDED Requirements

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
