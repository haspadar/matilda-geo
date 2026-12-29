## ADDED Requirements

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
