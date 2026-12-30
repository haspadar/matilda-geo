## MODIFIED Requirements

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
