# Geographic data sources

The first question is whether a client can identify the same place across
languages and updates. A city and its municipality can share a name and still
need separate records. No source has been selected.

## Munich as a test case

In GeoNames, compare [Munich (2867714)](https://www.geonames.org/2867714/munich.html)
with [München, Landeshauptstadt (6559171)](https://www.geonames.org/6559171/munich.html).
The first is a populated place and administrative seat (PPLA). The second is
a fourth-order administrative division (ADM4). A name match would lose that
distinction.

On the city's **Hierarchy** tab, follow the path to
[Bavaria](https://www.geonames.org/2951839/bavaria.html) and
[Germany](https://www.geonames.org/2921044/germany.html). Under **Alternate names**,
compare München and Muenchen in German with Мюнхен in Russian. A language
code alone does not select a single spelling.

The [GeoNames file layout](https://download.geonames.org/export/dump/readme.txt)
explains a trap for importers. The hierarchy file omits links from populated
places to administrative units. Reconstruct those links from the country
and administrative codes on each record. Check language and preferred-name
flags in `alternateNamesV2.zip`.

This check used the web records. It did not test a bulk import, measure
coverage or establish identifier stability across releases.

## Germany across releases

[The German comparison](GERMANY.md) matches official municipal codes against
GeoNames ADM4 records nationwide. In the sample around Mellingen, settlement
records still pointed to former municipalities after a merger.

[The settlement history check](SETTLEMENTS.md) compares Wikidata revisions
for six places with regional sources. Linda's direct administrative parent
(P131) stayed Mechelroda. When Mechelroda became part of Mellingen, the
municipality was two links away. Local records date Linda's transfer to
1 January 2026.

## What each source can establish

| Source | Coverage and names | Identifiers and updates |
| --- | --- | --- |
| [GeoNames](https://www.geonames.org/export/) | Worldwide place records, administrative codes and alternate names. A candidate for the first import experiment. | Daily extracts and separate edits and deletions for places and names. Check whether a retired ID has a known successor. |
| [Wikidata](https://www.wikidata.org/wiki/Wikidata:Data_access) | Worldwide items with multilingual labels, aliases and links to other catalogues. Check administrative statements for missing or competing parents. | [Weekly snapshots](https://www.wikidata.org/wiki/Wikidata:Database_download) support comparisons. Follow [merge redirects](https://www.wikidata.org/wiki/Help:Merge) and investigate missing IDs separately. |
| [OpenStreetMap](https://wiki.openstreetmap.org/wiki/Elements) | Worldwide place features, local names and administrative boundaries. A point and a boundary may describe related objects. | Track element type and ID in [replication changes](https://wiki.openstreetmap.org/wiki/Planet.osm/diffs), including deletions. [Editing can replace an element](https://wiki.openstreetmap.org/wiki/Persistent_Place_Identifier), so its ID alone cannot guarantee continuity. |
| [Germany’s municipal register (GV-ISys)](https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/_inhalt.html) | Official municipality names, administrative units and codes. It cannot establish completeness for individual settlements or translated names. | Compare AGS and ARS codes across quarterly or annual releases. Investigate territorial changes before interpreting a missing code as a deletion. |

## Reuse in API responses and exports

- [GeoNames](https://download.geonames.org/export/dump/readme.txt) publishes
  the dump under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
  Retain credit, the license link and an indication of changes in both channels.
- [Wikidata structured data](https://www.wikidata.org/wiki/Wikidata:Data_access)
  is available under CC0. Check linked external material separately.
- [OpenStreetMap](https://www.openstreetmap.org/copyright) uses the ODbL.
  Plan for attribution. Before combining datasets, assess share-alike and
  database access obligations for the specific API output and bulk export.
- Both inspected GV100AD `Hinweise.txt` notices permit reproduction and
  distribution with source attribution. See [the release-specific evidence](GERMANY.md).
  Verify the notice separately for any other release.

The [roadmap](ROADMAP.md) records completed comparisons and proposed next steps.
