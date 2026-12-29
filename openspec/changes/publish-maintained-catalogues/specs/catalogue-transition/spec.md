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
