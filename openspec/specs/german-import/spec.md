# german-import Specification

## Purpose

Compare German municipal snapshots while preserving uncertain and conflicting records.

## Requirements

### Requirement: Check one municipal snapshot per source

The offline trial SHALL read projected German GV100AD municipalities and
GeoNames ADM4 observations with source, release digest, observation date,
original record locator, eight-digit municipal code and name. It SHALL
reject invalid records with a location and reason. Malformed input, mixed
versions for one source, read errors or missing expected observations SHALL
produce a nonzero exit without a successful comparison.

#### Scenario: An input ends at a valid row boundary

- **WHEN** a projection ends before the declared distinct observation count for either source
- **THEN** the trial reports an incomplete comparison and exits unsuccessfully

#### Scenario: A code starts with zero

- **WHEN** both sources list Munich under the code 09162000
- **THEN** the report preserves all eight digits and both original references

### Requirement: Compare codes without deciding geographic identity

The trial SHALL apply the record import retry and collision rules within
one run before grouping observations by exact code. It SHALL retain all
variants of each collision outside the comparison. The deterministic report
SHALL distinguish shared candidate codes, codes present on only one side
and ambiguous codes with multiple records on a side. These results SHALL
NOT assert identity, dissolution or a settlement membership conflict.

#### Scenario: A previously matching observation has two variants

- **WHEN** one locator in a snapshot has different values in the same run
- **THEN** both values appear in the collision report and neither contributes to a match

#### Scenario: Two records share a code on one side

- **WHEN** distinct locators in one source share a code
- **THEN** the report flags ambiguity and retains all records without selecting a winner

#### Scenario: Repeat the dated nationwide comparisons

- **WHEN** the two pairs in [the German comparison](../source-evaluation/evidence.md#input-versions-and-credits) are compared separately
- **THEN** the earlier pair yields 10,749 shared codes, 3 register-only and 35 GeoNames-only
- **AND** the later pair yields 10,741 shared codes, 2 register-only and 10 GeoNames-only
