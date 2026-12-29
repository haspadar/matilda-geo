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

## Pinned name evidence

The [name comparison](../../../CONTRIBUTING.md#compare-source-observations) reads
[sample.json](../../../internal/sample/namesdata/sample.json). Its JSON array
has one result per item and cutoff: `date`, `item`, `revision`, `requested`,
`display.language`, `display.text`, `fallback` and `spellings` with `uses`
(`language` and `role`, either `label` or `alias`).

At both cutoffs, French selects `Linda` for Q1825828. English and Russian
fall back to `Linda (Mechelroda)`. Munich's `Muenchen` is an English source
alias. `Minga` has `de`, `en` and `fr` alias associations in March 2025 and
`mul` in December 2026. `mul` retains multilingual source attribution although
the CLI accepts only two-letter requests.

### Source coverage and limits

The bundled input selects labels and aliases in `de`, `en`, `ru`, `fr`,
`be` and `mul` from the twelve pinned Wikidata revisions linked in the
[settlement revision table](../settlement-comparison/evidence.md#wikidata-at-the-two-geonames-observation-dates).
It covers the same six items at the 23 March 2025 and 3 December 2026
cutoffs. Selected text and language attribution are unchanged. Wikidata
structured data is available under CC0.

This is a bounded projection, not a complete list of names or languages in
Wikidata. Absence from the projection does not establish absence from the
source. The command does not query Wikidata or compare intervening revisions.

The [HTTP API](../../../INTEGRATION.md#names-and-sample-evidence)
uses the December projection for prefix search and display; it does not
expose the offline report or search historical names by date. The settlement
trial's manually shortened `Linda` matching input remains separate from this
projection's original German label.
