# Choosing a display name

Run the offline name trial to select a label in a requested language and
inspect the source spellings retained for future search. Set up Go as
described in [Contributing](../CONTRIBUTING.md), then run from the repository root.

```sh
go run ./research/names -lang ru
```

`-lang` accepts exactly two ASCII letters, without regard to case. Regional
tags such as `de-DE` are rejected. The command uses the bundled
[name projection](../internal/sample/namesdata/sample.json). It does not download data or
write to a database.

## Display labels and fallback

The requested language's label supplies the display name. If that label is
missing, the command uses the German label and reports fallback. German is
the designated canonical language for this trial's German data, not a
worldwide language policy. An alias never replaces a missing label.

| Request and item | Display language | Display text | Fallback |
| --- | --- | --- | --- |
| `ru`, Munich Q1726 | `ru` | Мюнхен | `false` |
| `en`, Linda Q1825828 | `de` | Linda (Mechelroda) | `true` |
| `fr`, Linda Q1825828 | `fr` | Linda | `false` |

These examples apply at both bundled cutoffs. The projection has no English
label for Linda. Its German qualifier stays intact even though the
[settlement check](SETTLEMENTS.md) documents a later change in municipal
membership. Display selection neither edits source names nor infers a name
change from administrative evidence.

## Read the report

The output is a JSON array with one result per item and cutoff. For example,
this excerpt shows Linda at the earlier cutoff for a Russian request.

```json
[
  {
    "date": "2025-03-23",
    "item": "Q1825828",
    "revision": "1930688867",
    "requested": "ru",
    "display": {"language": "de", "text": "Linda (Mechelroda)"},
    "fallback": true,
    "spellings": [
      {"text": "Linda", "uses": [{"language": "fr", "role": "label"}]},
      {"text": "Linda (Mechelroda)", "uses": [{"language": "de", "role": "label"}]}
    ]
  }
]
```

`date` is the observation cutoff, and `revision` identifies the Wikidata
revision. `requested` is the normalized language request. `display.language`
is the language actually used. `fallback` records whether selection used the
canonical label instead of the requested language's label.

`spellings` groups identical text once per observation. Each entry retains
all distinct source language and role associations in `uses`. The `role` is
`label` or `alias`. Case, accents and qualifiers remain unchanged. Changing
the requested language does not change these spellings or place identity.
For example, Köttendorf has one spelling with both German and English label
associations. Munich's `Muenchen` is an English alias in both revisions,
not an automatically generated transliteration.

The attribution also stays specific to each revision. Munich's `Minga` is
an alias in `de`, `en` and `fr` at the March 2025 cutoff, and an alias in
`mul` at the December 2026 cutoff. `mul` means multilingual source
attribution. It is retained in `uses` even though the CLI accepts only
two-letter requests. Earlier associations are not carried into later results.

The report is deterministic under input reordering and exact retries.
Invalid language requests, missing German labels, blank names, conflicting
labels for one language or conflicting observations for the same item and
cutoff fail without a successful report.

## Source coverage and limits

The bundled input selects labels and aliases in `de`, `en`, `ru`, `fr`,
`be` and `mul` from the twelve pinned Wikidata revisions linked in the
[settlement revision table](SETTLEMENTS.md#wikidata-at-the-two-geonames-observation-dates).
It covers the same six items at the 23 March 2025 and 3 December 2026
cutoffs. Selected text and language attribution are unchanged. Wikidata
structured data is available under CC0.

This is a bounded projection, not a complete list of names or languages in
Wikidata. Absence from the projection does not establish absence from the
source. The command does not query Wikidata or compare intervening revisions.

The offline trial does not search, transfer names to GeoNames records or
change settlement matching decisions. The [HTTP API](../INTEGRATION.md#names-and-sample-evidence)
uses the December projection for prefix search and display; it does not
expose the offline report or search historical names by date. The settlement
trial's manually shortened `Linda` matching input remains separate from this
projection's original German label.
