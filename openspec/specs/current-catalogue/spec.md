# current-catalogue Specification

## Purpose

Build one current geographic snapshot from pinned CSC inputs and reviewed local changes.

## Requirements

### Requirement: One current snapshot
The international build SHALL require only pinned CSC assets and the target codes.
It SHALL retain source identities, names, distinct translations, flags and available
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

### Requirement: Maintain local changes separately
A build SHALL merge the original CSC snapshot and a separate additions.json
without writing to either. Local IDs SHALL be explicit and independent of
upstream numbers. The same inputs SHALL produce byte-identical output.
The build SHALL validate all references and reject conflicting changes
before creating the output.

#### Scenario: Preserve Amsterdam districts
- **WHEN** CSC supplies only Zuidoost under Amsterdam and the file adds seven districts
- **THEN** the merged catalogue has eight distinct direct children with stable IDs

#### Scenario: A supplier adds a local district
- **WHEN** the upstream parent gains a matching name or alias
- **THEN** the import fails with both identities for review instead of silently duplicating or replacing the district

#### Scenario: Amend or exclude an existing place
- **WHEN** a local override changes a name, coordinates, translation or aliases
- **THEN** unspecified values and translations survive
- **AND** an exclusion removes only its target and cannot leave dangling children

### Requirement: Operate a private current catalogue
The service SHALL accept current location manifests only. The full database
SHALL stay outside Git and public demo images. A switch from a legacy release
SHALL select the validated current data on a compatible image before
installing an image that only reads current data.

#### Scenario: Recover across the format boundary
- **WHEN** an operator must restore the legacy selection
- **THEN** the compatible image is restored before the legacy data
- **AND** an incompatible selection fails without replacing the active serving release

#### Scenario: Public demo
- **WHEN** a caller starts the public demo
- **THEN** the embedded example serves the current v1 model without private data
