## MODIFIED Requirements

### Requirement: Serve the demonstration catalogue as JSON

Authenticated GET requests under /v1 and /v2 SHALL support /countries,
/places/{id}, /places/{id}/membership, /places/{id}/descendants and
/search. With no configured store the service SHALL serve the embedded
German sample. With a configured store the service SHALL load the selected
validated release or fail startup. Every response SHALL use one immutable
release for the data, version, reference date and evidence cutoff. Lists
SHALL distinguish page completion from incomplete coverage.

#### Scenario: Test a membership gap

- **WHEN** a client asks for Köttendorf's municipality between the two directory observations in the sample
- **THEN** the successful response reports insufficient evidence

#### Scenario: Choose a display language

- **WHEN** a client searches the sample for muen with lang=ru
- **THEN** the original alias Muenchen is returned with the display name Мюнхен

#### Scenario: A client pins a release

- **WHEN** a client requests a version other than the active one on either HTTP version
- **THEN** the service returns 410 version_unavailable without records

#### Scenario: An operator reloads a release

- **WHEN** the service reloads while a request is in progress
- **THEN** the request can finish on the previous release and subsequent requests see the new one
- **AND** a valid continuation for the previous release cannot return a page from the new one
