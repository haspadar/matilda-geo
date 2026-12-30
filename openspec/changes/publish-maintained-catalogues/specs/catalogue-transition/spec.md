## ADDED Requirements

### Requirement: Establish a consumer baseline

Before migration, the assessment SHALL measure country, type, language,
coordinate and source coverage from a consistent dated snapshot. It SHALL
record dependencies and ambiguous identities separately from missing data.
Consumer-specific records and mappings SHALL remain outside public artefacts.

#### Scenario: An existing place has no source link

- **WHEN** a consumer has a place without a recorded source link
- **THEN** the inventory counts the place and reports the missing link without treating the place as invalid

### Requirement: Publish recoverable releases

The service SHALL expose only validated releases with reproducible inputs.
An incomplete import SHALL leave the active release available. A previous
release SHALL be recoverable without renumbering places.

#### Scenario: A refresh fails

- **WHEN** a source import stops before validation completes
- **THEN** clients can still read the previous complete catalogue

#### Scenario: Recover the pilot after switching releases

- **WHEN** the operator reselects and reloads the earlier release
- **THEN** v1 returns its original current IDs, types and direct parents
- **AND** restoring the pre-rollback selector and manifests into an empty store reproduces the later release without reimport
- **AND** the restored store still supports rollback to the earlier release

### Requirement: Keep a private, versioned reference map

For every saved reference in the pilot country, the consumer SHALL record
one decision per catalogue release against a consistent source snapshot.
Each decision SHALL retain the original reference, navigation role and
parent, candidate IDs and roles, evidence and a review state. Only a
verified match may select a target. Reviewed exceptions and unresolved
references SHALL keep the existing reference without selecting a target.
A pilot assignment SHALL NOT authorize production reads.

#### Scenario: An existing place has no candidate in a release

- **WHEN** a saved reference has no corresponding place in the pilot selection
- **THEN** the map records an unresolved decision with the reason for the gap
- **AND** a later candidate cannot change the earlier decision

#### Scenario: A label matches multiple geographic roles

- **WHEN** a navigation label identifies both a settlement and a municipality
- **THEN** both roles remain visible for review until independent evidence establishes the intended role

#### Scenario: A decision points outside its release

- **WHEN** a candidate ID or role is absent from the specified release
- **THEN** validation rejects the map before it replaces an earlier snapshot

### Requirement: Preserve consumer references during adoption

A country SHALL switch only after comparison of existing and proposed
consumer reads and verification of a fallback. The comparison SHALL account
for saved IDs, public addresses, localized labels, hierarchy, coordinates
and pagination. Unresolved references SHALL remain visible for review.

#### Scenario: Two places share a name

- **WHEN** a stored reference has multiple plausible matches
- **THEN** the consumer retains the existing reference until evidence resolves the match

#### Scenario: A known place has no consumer records

- **WHEN** a known place has no associated content
- **THEN** it remains distinguishable from an unknown place after migration
