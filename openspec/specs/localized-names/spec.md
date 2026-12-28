# localized-names Specification

## Purpose

Select display labels while preserving each spelling and its language associations.

## Requirements

### Requirement: Select an available display label

For each item and cutoff the selector SHALL use the requested language's
label when present and otherwise the designated canonical label. It SHALL
report the requested and actual languages and whether fallback occurred.
Aliases SHALL NOT substitute for labels. The German trial SHALL designate
the German label as canonical and accept a two-letter ASCII language
request without regard to case.

#### Scenario: An exact translation exists

- **WHEN** Russian is requested for Q1726
- **THEN** the report selects Мюнхен in Russian without fallback

#### Scenario: A translation is unavailable

- **WHEN** English is requested for Q1825828
- **THEN** the report retains Linda (Mechelroda) and indicates German fallback

#### Scenario: A language only has an alias

- **WHEN** a requested language has aliases but no label
- **THEN** the selector returns the canonical label and keeps the aliases for search

### Requirement: Preserve distinct spellings with their evidence

The report SHALL retain the Wikidata item, revision and cutoff. Within each
observation it SHALL group identical label and alias text into one search
spelling with all distinct language and role associations. It SHALL preserve
the supplied spelling, including case, accents and qualifiers. Changing the
requested language SHALL NOT change the search spellings or place identity.

#### Scenario: The same spelling appears in two languages

- **WHEN** Köttendorf is a German and English label
- **THEN** one spelling retains both language associations

#### Scenario: An alias changes language between revisions

- **WHEN** Minga appears as an English alias in the earlier revision and a multilingual alias in the later revision
- **THEN** the two reports preserve their respective language associations without carrying aliases between dates

### Requirement: Reject ambiguous or incomplete name data

The trial SHALL produce deterministic output for reordered input and exact
retries. Missing canonical labels, blank names, conflicting labels for one
language, conflicting observations of the same item at one cutoff or
invalid language requests SHALL fail without emitting a successful report.

#### Scenario: Two different labels claim the same language

- **WHEN** one observation contains distinct labels for the same language
- **THEN** the trial returns an error regardless of input order

#### Scenario: A canonical label is missing

- **WHEN** a requested translation exists but the designated canonical label is absent
- **THEN** the trial rejects the incomplete observation
