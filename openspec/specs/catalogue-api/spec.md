# catalogue-api Specification

## Purpose

Define how applications read stable place references and search recorded names.

## Requirements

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
