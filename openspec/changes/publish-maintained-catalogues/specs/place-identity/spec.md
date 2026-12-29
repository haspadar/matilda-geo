## ADDED Requirements

### Requirement: Resolve membership within a named administrative system

A place SHALL have a stable ID and a geographic role independent of its
depth in a tree. Membership SHALL be scoped by subject, administrative
system and level. A read SHALL specify an effective date and a separate
catalogue cutoff. Only direct evidence available by the cutoff can confirm
a parent. Source parents, succession and inferred relationships SHALL NOT
supply confirmed membership.

#### Scenario: An area contains another area of the same role

- **WHEN** a settlement belongs to two nested regions at different levels of one system
- **THEN** a read at either level resolves its own region without reporting a conflict

#### Scenario: Different systems cover the same place

- **WHEN** two systems assign different parents at a level with the same name
- **THEN** each result uses evidence for the requested system alone

#### Scenario: A correction arrives after the release

- **WHEN** an observation describes an earlier transfer but postdates the cutoff
- **THEN** the earlier release cannot use it, even for dates after the transfer

#### Scenario: Evidence disagrees within a level

- **WHEN** two applicable direct claims identify different parents in the same scope
- **THEN** the result reports a conflict with both alternatives and their evidence regardless of input order

### Requirement: Preserve the meaning and precision of geographic facts

Each name, external identifier, point and relationship SHALL retain its
subject, source, revision or snapshot, record locator, observation date,
basis and temporal support. A snapshot supports only its observation day.
A documented interval includes its start and excludes its end. Unknown
boundaries SHALL remain unknown. Evidence SHALL NOT be extrapolated beyond
the release cutoff.

#### Scenario: The source supplies a name without a language

- **WHEN** an observation supplies a spelling but no language
- **THEN** its spelling and label or alias role survive without assigning a language from the country

#### Scenario: A publisher reuses a record across roles

- **WHEN** the same source item describes a settlement and a municipality
- **THEN** each link retains its namespace, exact external string, subject role and separate candidate or confirmed status

#### Scenario: A point is missing or incomplete

- **WHEN** the source omits both coordinates
- **THEN** no point is asserted and a partial pair is rejected

#### Scenario: A point lies on an axis

- **WHEN** a complete WGS84 pair contains zero and no stated accuracy
- **THEN** the point retains its purpose and unknown accuracy without estimating it from decimal places

#### Scenario: The source gives an invalid accuracy

- **WHEN** a horizontal accuracy in metres is negative or non-finite
- **THEN** validation rejects the value instead of converting it to unknown or zero

#### Scenario: A point cannot be represented

- **WHEN** a coordinate is non-finite or outside the inclusive latitude or longitude range
- **THEN** validation rejects the observation instead of clamping the value
