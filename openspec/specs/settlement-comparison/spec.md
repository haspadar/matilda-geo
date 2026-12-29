# settlement-comparison Specification

## Purpose

Distinguish direct settlement links from candidates and compare dated municipal evidence.

## Requirements

### Requirement: Compare settlement records by role and date

The offline comparison SHALL evaluate each Wikidata item against German
GeoNames records from the same cutoff. Only a non-deprecated P1566 link
to a populated place can supply direct settlement evidence. It SHALL keep
administrative and deprecated links visible separately. It SHALL retain
source identifiers, versions, dates, selection reasons and distance for each
match. Retries and reordering SHALL preserve results. Contradictory inputs
for one record SHALL prevent a successful report.

#### Scenario: Munich has identifiers for several roles

- **WHEN** the two Munich revisions are compared
- **THEN** only the later revision supplies direct evidence for settlement 2867714
- **AND** municipal 6559171 and deprecated 3220837 never confirm the settlement

### Requirement: Retain plausible candidates without forcing a match

The trial SHALL retain all populated places with a matching projected name
within one kilometre using unrounded great-circle distance and a 6,371 km
Earth radius. This experimental filter SHALL NOT confirm identity. Direct
links SHALL remain visible independently of this filter. An item without a
match SHALL remain in the report.

#### Scenario: Two nearby namesakes qualify

- **WHEN** two populated places satisfy the filter without a direct link
- **THEN** both appear as candidates and the nearer one is not promoted

#### Scenario: A distant namesake is the only result

- **WHEN** only a namesake more than one kilometre away exists and there is no direct link
- **THEN** the item has no matches

### Requirement: Compare municipal evidence independently of identity

The report SHALL keep Wikidata P131, GeoNames municipal codes and dated
regional references distinct. It SHALL show code differences as conditional
when the settlement match is a candidate. It SHALL distinguish documented
effective dates from directory observations, preserve missing evidence and
avoid claiming a simultaneous dispute across different observation dates.

#### Scenario: Linda changes municipality while its source parent stays the same

- **WHEN** the two cutoffs are compared
- **THEN** Linda retains source parent Mechelroda and GeoNames code 16071055
- **AND** the later comparison flags the difference from Mellingen 16071056 with the documented transfer date of 1 January 2026

#### Scenario: Only directory observations are available

- **WHEN** Köttendorf appears in both directories under Mellingen
- **THEN** each observation keeps its own date and the start of membership remains unknown

#### Scenario: No dated regional comparison is available

- **WHEN** Munich has no matching dated district directory entry in the trial
- **THEN** the report leaves the regional comparison unavailable

### Requirement: Compare a wider set of settlements with dated evidence

The expanded mode SHALL use the original matching rules at each cutoff for
the 16 German capital seats and nine populated places in the selected
Weimarer Land municipalities. It SHALL preserve the original no-argument
report. Additional observations SHALL join only the matching date and
GeoNames digest. Missing or conflicting snapshot pairs SHALL fail without
a successful report.

#### Scenario: An expanded snapshot is out of sync

- **WHEN** a supplemental snapshot has a different digest or no matching date
- **THEN** the comparison fails before emitting results

#### Scenario: Compare a second transfer

- **WHEN** the district directory lists Kleinschwabhausen under Großschwabhausen in January 2026
- **THEN** the expanded report retains the separate effective date evidence and the old GeoNames code if a match qualifies

### Requirement: Keep register evidence distinct from directory membership

The expanded report SHALL identify comparisons based solely on a named
municipality in GV100AD. It SHALL retain the register release, source,
date and code without inferring a settlement link or a transfer date from
the register. The original trial SHALL retain its unavailable comparison
for Munich.

#### Scenario: A municipality has a code but no district directory entry

- **WHEN** Munich is compared in expanded mode
- **THEN** the register code is available with explicit code-only scope
- **AND** no dated district membership or effective transfer is asserted
