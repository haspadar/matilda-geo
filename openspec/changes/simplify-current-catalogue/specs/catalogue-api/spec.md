## MODIFIED Requirements

### Requirement: Read countries and places by stable identity
The service SHALL expose current IDs, types, names and available metadata.
It SHALL distinguish missing IDs from empty lists. Search SHALL match
normalized prefixes of names, native names, translations and aliases
independently of the requested display language. It SHALL return a location
once in ID order, even when several spellings match.

#### Scenario: An application refreshes a saved place
- **WHEN** a caller requests a current ID
- **THEN** the service returns the place from the selected version

#### Scenario: A reference is unknown
- **WHEN** a caller requests an absent ID
- **THEN** the service returns 404 without a substitute

#### Scenario: Retrieve a localized match
- **WHEN** a caller searches the sample for Munich with type=settlement and lang=ru
- **THEN** the result contains p003 with the name Мюнхен

#### Scenario: No translation is available
- **WHEN** the requested language has no distinct spelling
- **THEN** the response uses the original name

## REMOVED Requirements

### Requirement: Resolve administrative membership on a date
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Traverse confirmed descendants
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Select display names independently of matching
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Match recorded spellings
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Return distinct and ordered search candidates
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Restrict search by geographic context
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Keep reads consistent across pages
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Distinguish invalid requests from missing results
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.

### Requirement: Verify saved references across catalogue releases
**Reason**: The pre-launch API now reads only current locations.
**Migration**: Use /v1/locations with current filters or retrieve a location by ID.
