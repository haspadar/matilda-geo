## ADDED Requirements

### Requirement: One current snapshot
The international build SHALL require only pinned CSC assets and the target codes.
It SHALL retain source identities, names, translations, flags and available
location metadata. A location SHALL have at most one direct parent. A city
row with an explicit parent SHALL reference that city row within its state.
Otherwise its state is its parent. Regions use their region parent or country.

#### Scenario: The capital has named subdivisions
- **WHEN** a caller looks up Berlin in Germany and requests its immediate children
- **THEN** the result lists twelve boroughs, with neighbourhoods one level below
- **AND** equal names at different levels retain distinct IDs

#### Scenario: Invalid hierarchy
- **WHEN** references are missing, cyclic or inconsistent with a country or state
- **THEN** publication fails before activation

### Requirement: One current HTTP version
The pre-launch API SHALL expose only GET /v1/countries, /v1/locations and
/v1/locations/{id}. It SHALL support name prefixes, type, country, region
and direct parent filters without historical parameters. It SHALL retain
authentication, bounded version-bound pages, attribution and rollback.

#### Scenario: A client switches to current geography
- **WHEN** a client requests a list without a date
- **THEN** results come from one active release, ordered by unique ID
- **AND** an explicit date is rejected and retired paths return 404

#### Scenario: A service reloads
- **WHEN** a release changes between pages
- **THEN** the previous cursor cannot continue on the new data
