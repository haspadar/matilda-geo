# Catalogue inputs

## International source

[Countries States Cities Database](https://github.com/dr5hn/countries-states-cities-database/releases/tag/v6.6.0-export.2)
provides the 28 December 2026 snapshot. The importer verifies each file
before reading it. Keep the three original files together.

| Input | SHA-256 |
| --- | --- |
| [Countries](https://raw.githubusercontent.com/dr5hn/countries-states-cities-database/v6.6.0-export.2/json/countries.json) | `0a8337ab54e640d30ad0c63eff9badaf0ee7277baaf5fcadf5debadfba7cdbd7` |
| [States](https://raw.githubusercontent.com/dr5hn/countries-states-cities-database/v6.6.0-export.2/json/states.json) | `7c07631c7b3cc43122ebc3945a6197f24868239821ca52be927e3888a257d273` |
| [Cities, compressed](https://github.com/dr5hn/countries-states-cities-database/releases/download/v6.6.0-export.2/json-cities.json.gz) | `b6edce759687feadc5c510d22adaa8d2812a34270434288045afac9f8c9f0259` |

## Selection

The [scope](coverage.csv) includes 224 of 250 countries and territories.
The importer selects the in-scope regions and places without a population
threshold. Historical, abandoned and destroyed places are excluded.
Macao has a country record but no city rows in this release.
[Bundled local changes](#bundled-local-changes) supplement this snapshot.

The scope CSV selects codes and source columns from the [3 December 2026
GeoNames snapshot][geo26] converted to Parquet by [do-me][mirror].
The extract retains [GeoNames](https://www.geonames.org/) attribution
under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
`XK` is a catalogue code, without an assertion of ISO assignment.
GeoNames identifiers in the selection file are not served as place IDs.

## Bundled local changes

The [local changes](../../../cmd/catalogue-import/additions.json) add Amsterdam
districts and a short name for Amsterdam-Zuidoost, plus these reviewed places:

- `local-copenhagen-valby`: Valby, a `section` (`bydel`) under Copenhagen.
  The municipal [Valby district plan](https://valbylokaludvalg.kk.dk/dit-lokaludvalg/publikationer/valbys-bydelsplan-2023)
  identifies Valby as a district
- `local-doubs-abbans-dessus`: Abbans-Dessus, a `municipality` (`commune`)
  under Doubs. [INSEE](https://www.insee.fr/fr/metadonnees/geographie/commune/25002-abbans-dessus)
  identifies commune 25002 in Doubs. `Abbans Dessus` is a local search alias
  for the official hyphenated name

- The Brussels-Capital Region lists its municipalities in
  [French names](https://be.brussels/en/about-region/structure-and-organisations/local-authorities-and-municipalities/municipalities)
  and [Dutch](https://be.brussels/nl/node/611). The pinned source already includes
  Brussels and Anderlecht. The other municipalities use `local-brussels-` IDs
  under `csc-state-1376` with both language forms for lookup and display.

## Use and updates

The full CSC release is for private operation. Successful catalogue reads
carry the source, version, changes and [ODbL 1.0](https://opendatacommons.org/licenses/odbl/1-0/)
in `Catalogue-Attribution`. The public image contains a hand-written example.
Approval of a private release does not authorize redistribution. Review the
[source register](https://github.com/dr5hn/countries-states-cities-database/blob/v6.6.0-export.2/.github/licenses/SOURCES.txt),
release notices, attribution and database access obligations before any public use.

Review upstream ID changes, deletions, translations, parent links and local
conflicts before updating the pins. Name similarity alone cannot establish
that an ID in a different source refers to the same place.

[mirror]: https://huggingface.co/datasets/do-me/Geonames/tree/e0ed0c9ac81c337b5a2f1dc2a5321bd31c03c07a
[geo26]: https://huggingface.co/datasets/do-me/Geonames/resolve/e0ed0c9ac81c337b5a2f1dc2a5321bd31c03c07a/geonames_03_12_2026.parquet
