# place-identity Specification

## Purpose

Preserve geographic identities and trace administrative history to dated evidence.

## Requirements

### Requirement: Preserve geographic identity across administrative changes

The catalogue SHALL distinguish a settlement from an administrative unit
even when a source describes both in one record. It SHALL preserve a
settlement's identity across changes of name or membership. A changed
code, a missing source record or a shared external identifier alone
SHALL NOT establish creation, dissolution or continuity of an object.

#### Scenario: A municipality dissolves

- **WHEN** a municipality joins another and its namesake settlement remains
- **THEN** the former municipality retains its history and the settlement keeps its own identity

#### Scenario: A source describes two roles

- **WHEN** one item lists both settlement and municipal identifiers for Munich
- **THEN** the catalogue keeps the two identities distinct regardless of identifier rank

### Requirement: Keep evidence for each claim

For each external match or administrative claim the catalogue SHALL retain
the subject, relationship, target, applicable administrative level, source
reference, observation date and basis for the claim. The reference SHALL identify the
specific revision or snapshot used. The catalogue SHALL distinguish
candidate matches from confirmed matches and direct evidence from inference.
It SHALL retain conflicting claims and leave the disputed conclusion
unresolved until evidence resolves the conflict.

#### Scenario: A publisher replaces a file at the same URL

- **WHEN** two claims come from different releases at one address
- **THEN** each claim identifies its own release even after the file changes

#### Scenario: Membership is known but the external match is uncertain

- **WHEN** a directory confirms Linda's municipality and a nearby source record matches by name
- **THEN** membership is confirmed independently and the external match remains a candidate

#### Scenario: A merger is the only evidence

- **WHEN** a merger identifies predecessor and successor municipalities without naming a settlement
- **THEN** the catalogue records succession separately and treats any resulting settlement membership as inferred

#### Scenario: Two claims disagree

- **WHEN** incompatible claims concern the same subject, relationship, level and date
- **THEN** both remain traceable and observation order alone cannot settle the dispute

### Requirement: Date membership from effective evidence

The catalogue SHALL distinguish a source parent from membership at a
specified administrative level. It SHALL keep known effective boundaries
separate from observation and edit dates. A documented transfer takes
effect on its stated date, ending the old membership immediately before
that date. Unknown boundaries SHALL remain unknown. Snapshots alone SHALL
NOT establish continuous membership between observations or beyond them.

#### Scenario: The source parent stays the same

- **WHEN** Linda transfers from Mechelroda to Mellingen effective 1 January 2026 while its source parent remains Mechelroda
- **THEN** the old municipal membership excludes 1 January and the new one includes it

#### Scenario: Only snapshots are available

- **WHEN** two directories list Köttendorf in Mellingen without dating its admission
- **THEN** the observations support membership on those dates and leave the start and intervening history undetermined
