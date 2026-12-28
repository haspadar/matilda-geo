## ADDED Requirements

### Requirement: Date settlement relationships from evidence

A historical comparison SHALL distinguish the effective date of a settlement
relationship from the date a source recorded it. It SHALL identify which
place and administrative level each source describes.

#### Scenario: An edit records an earlier event

- **WHEN** a catalogue revision postdates a documented administrative change
- **THEN** the comparison reports the two dates separately

#### Scenario: Only the municipality is documented

- **WHEN** a source confirms a merger without identifying a settlement
- **THEN** the comparison marks any settlement link derived solely from that merger as inferred
