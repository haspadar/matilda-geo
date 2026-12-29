# Geographic data sources

This assessment helps an importer distinguish place identity, administrative
membership and source names before constructing a maintained release.
The first pilot uses Germany, comparing GV100AD and GeoNames ADM4 observations
across two dated pairs, with Destatis change records for event evidence.
The [German comparison](GERMANY.md) records the inputs and event evidence.
The [import trial](IMPORT.md#prepare-the-nationwide-comparisons) reproduces
the input checks. Input qualification does not establish reviewed place
identities or a publishable release.

## Munich as a test case

In GeoNames, compare [Munich (2867714)](https://www.geonames.org/2867714/munich.html)
with [München, Landeshauptstadt (6559171)](https://www.geonames.org/6559171/munich.html).
The first is a populated place and administrative seat (PPLA). The second is
a fourth-order administrative division (ADM4). A name match would lose that
distinction.

The [GeoNames file layout](https://download.geonames.org/export/dump/readme.txt)
explains a trap for importers. The hierarchy file omits links from populated
places to administrative units. Country and administrative codes provide
candidate links, not proof of current membership. Alternate names carry
language and preferred-name flags in `alternateNamesV2.zip`.

## Germany across releases

[The German comparison](GERMANY.md) matches official municipal codes against
GeoNames ADM4 records nationwide. In the later pair, two register codes were
missing from GeoNames and ten GeoNames codes had left the register. The input
dates differ by three days, and the earlier pair by 82 days. These observations
do not measure publication lag or exact correction times.

[The child-record check](GERMANY.md#municipal-codes-on-child-records) extends
this beyond ADM4. In the December 2026 German snapshot, 269 of 82,555 populated
place records have no municipal code and 57 retain codes removed from the
November register. ADM5 records also include a missing municipal code.
A link that resolves inside GeoNames can still point to a former municipality.
These are dated observations, not current coverage totals.

[The settlement history check](SETTLEMENTS.md) compares Wikidata revisions
for six places with regional sources. Linda's direct administrative parent
(P131) stayed Mechelroda. When Mechelroda became part of Mellingen, the
municipality was two links away. Local records date Linda's transfer to
1 January 2026. A parent statement or catalogue edit alone does not establish
the effective date. The expanded 25-place comparison found 11 direct settlement
links and 14 candidates at the later cutoff. This selected sample cannot
establish nationwide matching accuracy.

[The name trial](NAMES.md#source-coverage-and-limits) covers six items in twelve
Wikidata revisions with selected languages. Linda has no English label in that
projection, while German labels retain qualifiers. This does not measure
worldwide language coverage or justify stripping qualifiers for matching.

## What each source can establish

| Source | Coverage, names and identifiers | Published updates and deletions |
| --- | --- | --- |
| [GeoNames](https://www.geonames.org/export/) | Worldwide place IDs, administrative codes and alternate names. German code gaps are measured above. Retirement does not establish a successor. | [Daily dumps and separate changes and deletions](https://download.geonames.org/export/dump/readme.txt) for places and alternate names. |
| [Wikidata](https://www.wikidata.org/wiki/Wikidata:Data_access) | Worldwide QIDs, multilingual labels, aliases and catalogue links. P131 may skip a municipal level or retain an indirect path. | [Weekly JSON snapshots](https://www.wikidata.org/wiki/Wikidata:Database_download). Follow [merge redirects](https://www.wikidata.org/wiki/Help:Merge) and distinguish deletion from a missing item in a projection. |
| [OpenStreetMap](https://wiki.openstreetmap.org/wiki/Elements) | Worldwide place features, local names and boundaries. A point and boundary can represent related objects. Element type and ID identify a source object, not a permanent place. | [Minute, hour and day replication diffs](https://wiki.openstreetmap.org/wiki/Planet.osm/diffs) include deletions. [Replacement elements](https://wiki.openstreetmap.org/wiki/Persistent_Place_Identifier) need reconciliation. |
| [Germany’s municipal register (GV-ISys)](https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/_inhalt.html) | Official municipal names and AGS/ARS codes. It does not enumerate every settlement or translated name. Codes can change without a place disappearing. | Monthly GV100AD files alongside quarterly and annual releases. [Change workbooks](GERMANY.md#what-happened-to-the-exceptions) identify outgoing codes, destinations and effective dates. |
| [Regional directories and notices](SETTLEMENTS.md#regional-evidence) | Independent evidence for named localities and dated membership. They do not establish external IDs. | Inspected dated documents, with no confirmed refresh schedule or complete deletion feed. |

These are publication frequencies, not guarantees that each record reflects
the latest event. OSM coverage and cross-release identity have not been
measured here. Neither global source coverage nor a maximum acceptable
correction delay has been established.

## Reuse in API responses and exports

| Source and terms | API responses | Standalone exports |
| --- | --- | --- |
| [GeoNames dump](https://download.geonames.org/export/dump/readme.txt) under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) | Provide credit, a license link and an indication of changes through a suitable attribution method. | Preserve those notices with the distributed data, including conversion credit where applicable. |
| Wikidata structured data [CC0](https://www.wikidata.org/wiki/Wikidata:Licensing) | No attribution condition under CC0. Linked external material has separate terms. | CC0 applies to structured data, not every linked document or page text. |
| OSM [ODbL](https://www.openstreetmap.org/copyright) | Attribution and license notice apply. Obligations for a combined database and its API use remain unresolved. | Attribution, share-alike and database access obligations require assessment for the actual combined export. |
| Inspected GV100AD releases and change workbooks | Reproduction and distribution with source attribution are permitted by the [release-specific notices](GERMANY.md#input-versions-and-credits). | Preserve that attribution and verify notices for each additional input release. |
| Regional sources | Use as corroborating evidence. Redistribution conditions have not been confirmed. | Permission to redistribute the documents or extracted data remains unresolved. |

The [current HTTP contract](../api/openapi.yaml) has `sources` strings on place
cards and `source` strings on membership claims. They do not define a complete
attribution, license and modification notice. The v2 place export has no such
fields. Source URLs alone do not close this delivery gap for either API reads
or independently distributed downloads. No attribution delivery mechanism has
been agreed, and reuse clearance is incomplete.

## Before an import is adopted

Retain source IDs, input hashes, observation dates and effective dates
separately. Reconcile code changes, redirects and deletions without automatic
name-only matches. Report missing codes, stale links and uncertain matches
separately from confirmed relationships.
