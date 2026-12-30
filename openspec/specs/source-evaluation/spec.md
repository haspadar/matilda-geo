# source-evaluation Specification

## Purpose

Make the evidence and gaps behind each geographic source recommendation explicit.

## Requirements

### Requirement: Evaluate a source before adopting it

A source assessment SHALL identify geographic coverage, administrative links,
localized names, identifier stability, update and deletion handling, and reuse
conditions for API responses and bulk exports. It SHALL distinguish observed
results from documented behavior and unresolved questions.

#### Scenario: An administrative link is missing

- **WHEN** a sample place has no verifiable parent in the source
- **THEN** the assessment records the gap without inferring a parent from a name alone

#### Scenario: Redistribution conditions remain unclear

- **WHEN** a source documents access but leaves redistribution rights unresolved
- **THEN** the assessment flags the affected use as unresolved before recommending adoption
