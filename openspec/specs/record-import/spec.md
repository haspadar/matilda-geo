# record-import Specification

## Purpose

Keep imported evidence traceable across retries, uncertain matches and conflicting claims.

## Requirements

### Requirement: Preserve distinct source observations across retries

The importer SHALL identify each observation by source, exact revision or
snapshot, record locator within that version and observation date. Processing
time SHALL NOT replace the observation date. Replaying the same observation
SHALL NOT duplicate claims, matches or conflicts.

#### Scenario: A retry runs the next day

- **WHEN** a load repeats the same observations on a later day
- **THEN** the original observation dates and conclusions remain unchanged and no evidence is counted twice

#### Scenario: A file changes at its original address

- **WHEN** a new snapshot at the same URL repeats a record identifier
- **THEN** both versions remain traceable even if the record value did not change

### Requirement: Reassess claims after an observation collision

Differing content under the same observation identity SHALL trigger a
collision report. The importer
SHALL retain both variants and reassess dependent conclusions without
treating either disputed variant alone as established evidence.

#### Scenario: The same observation carries contradictory values

- **WHEN** different payloads claim the same observation identity
- **THEN** the report flags the collision and neither payload wins by arrival order, even if the first was previously accepted

### Requirement: Expose gaps in the input

The importer SHALL report records missing required provenance with their
available location and reason, without deriving claims from them. It SHALL
distinguish incomplete loads from complete ones. An omission or interrupted
load SHALL NOT retract prior evidence or end an object's history.

#### Scenario: An observation lacks a date

- **WHEN** a source record has no observation date
- **THEN** the report identifies the rejected input and no claim is derived from it

#### Scenario: A load stops early

- **WHEN** a previously observed record has not arrived before an interruption
- **THEN** the report marks the load incomplete and the prior record remains in history

#### Scenario: A complete snapshot omits a previous record

- **WHEN** a complete snapshot omits a record from an earlier release without evidence of dissolution
- **THEN** the earlier observation remains in history and the omission does not end the object’s existence

### Requirement: Match records by geographic role and evidence

The importer SHALL retain unmatched observations and all plausible candidates
with their reasons. A confirmed match SHALL require traceable evidence
linking the record to the specific object in the relevant role. Similarity
alone SHALL NOT confirm a match. Claims from candidates SHALL NOT become
established facts about a place through that match. Each inference SHALL
identify its supporting claims and reasoning.

#### Scenario: One item describes two objects

- **WHEN** an item describes Munich as both a settlement and a municipality
- **THEN** the importer evaluates the links separately for each role

#### Scenario: A record has two plausible matches

- **WHEN** two settlements fit the name and regional context without decisive evidence
- **THEN** both candidates and their reasons remain available and neither inherits the record's claims as facts

#### Scenario: A place has no match

- **WHEN** no catalogue object fits an observation
- **THEN** the observation remains available for later matching without an invented link

### Requirement: Report disputes independently of input order

For the same evidence, matching decisions and conflict reports SHALL be
independent of input order. For incompatible answers about the same object,
relationship and administrative level on a proven common date, the importer
SHALL report the disputed date or interval, alternatives, source observations
and grounds. The conclusion SHALL remain unresolved until evidence settles
it. Unknown overlap SHALL be reported as a gap in temporal evidence.

#### Scenario: Two memberships cannot both hold

- **WHEN** two sources give mutually exclusive municipalities for the same settlement on the same day
- **THEN** reversing the inputs leaves the same unresolved dispute with both claims and their evidence

#### Scenario: Temporal overlap is unknown

- **WHEN** two observations give different municipalities on separate dates without evidence covering the intervening period
- **THEN** the report identifies the gap without asserting a simultaneous conflict or a transfer date

#### Scenario: The relationships differ

- **WHEN** Linda's recorded source parent differs from its documented municipality
- **THEN** the importer keeps the two relationships separate without reporting a municipal conflict on that basis
