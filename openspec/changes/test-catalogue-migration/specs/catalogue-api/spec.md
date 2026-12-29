## ADDED Requirements

### Requirement: Verify saved references across catalogue releases

A migration trial SHALL use a consumer that stores place IDs from an earlier
catalogue and reads them again after switching to a later catalogue.
The trial SHALL compare the observed results with the expected history
of each place.

#### Scenario: A saved settlement changes municipality

- **WHEN** the consumer reads the saved settlement ID after the transfer
- **THEN** it resolves to the same settlement and dated reads distinguish the old and new memberships

#### Scenario: A saved municipality retires

- **WHEN** the consumer reads the former municipality ID in the later catalogue
- **THEN** it receives the retired record and can distinguish it from an unknown ID

#### Scenario: A pinned release becomes unavailable

- **WHEN** the consumer continues a list from a release that is no longer available
- **THEN** it explicitly restarts the list without mixing results from different releases
