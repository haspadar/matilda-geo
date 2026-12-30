# Geographic source evidence

This assessment helps an importer distinguish place identity, administrative
membership and source names before constructing a maintained release.
The first pilot uses Germany, comparing GV100AD and GeoNames ADM4 observations
across two dated pairs, with Destatis change records for event evidence.
The dated comparisons below record the inputs and event evidence.
The [input preparation](../../../CONTRIBUTING.md#prepare-pinned-german-inputs) reproduces
the input checks. Input qualification does not establish reviewed place
identities or a publishable release.

## International source

[Countries States Cities (CSC)](https://github.com/dr5hn/countries-states-cities-database/releases/tag/v6.6.0-export.2)
is the primary international input. The [offline comparison](../../../CONTRIBUTING.md#compare-an-international-snapshot)
uses the 28 December 2026 release. The complete city asset includes native
names, translations, coordinates, population, timezone and Wikidata IDs where
available. The nested country export omits fields needed for selection.
Keep the original files together, including records outside the target list.

| Input | SHA-256 |
| --- | --- |
| [Countries](https://raw.githubusercontent.com/dr5hn/countries-states-cities-database/v6.6.0-export.2/json/countries.json) | `0a8337ab54e640d30ad0c63eff9badaf0ee7277baaf5fcadf5debadfba7cdbd7` |
| [States](https://raw.githubusercontent.com/dr5hn/countries-states-cities-database/v6.6.0-export.2/json/states.json) | `7c07631c7b3cc43122ebc3945a6197f24868239821ca52be927e3888a257d273` |
| [Cities, compressed](https://github.com/dr5hn/countries-states-cities-database/releases/download/v6.6.0-export.2/json-cities.json.gz) | `b6edce759687feadc5c510d22adaa8d2812a34270434288045afac9f8c9f0259` |

The snapshot covers all 224 [target codes](coverage.csv). Of 250 country
and 5,327 state records, 224 and 5,270 are in scope. Macao has a country
record only. The 178,543 in-scope city rows include 7,601 German rows
for comparison with the national profile. Three more rows belong to EH
and lack state IDs. Of the in-scope rows, 164,442 report positive population,
15 report zero and 14,086 omit it. No population cutoff applies at intake.

CSC [types](https://github.com/dr5hn/countries-states-cities-database/blob/v6.6.0-export.2/TYPE_FIELD.md)
vary by country. For example, Toktogul and Toktogul District have separate
IDs and populations. An administrative centre and its district must remain
distinct. Check release migrations and compare IDs within each entity type
before updating the pins. Review deletions, splits and merges against the
previous snapshot before retiring a public ID. The release date alone
does not establish the date of a boundary change.

### Combined candidate

The offline combined importer retains the verified German distribution and
its IDs, excluding German CSC city rows. For other target codes it maps
`city`, `town`, `village`, `capital`, `settlement` and `locality` to candidate
settlements, `municipality` to municipalities, and `district`, `borough`
and `section` to districts. Other types, including untyped rows and ambiguous
administrative levels, are excluded and counted by type. State records
validate source references; they are not imported as places. No population
threshold applies. These source types require review before publication.

The [supplement selection](../../../internal/international/combined.go) adds
thirteen GeoNames PPLC observations from the pinned 3 December 2026 snapshot:
the separate Hong Kong and Macau cities, plus Gustavia, Cayenne, Basse-Terre,
Douglas, Monaco, Marigot, Fort-de-France, Saint-Pierre, Ngerulmud,
Saint-Denis and Port-aux-Français. The latter eleven supply settlement
candidates where the CSC selection has none. Population zero in this extract
is retained as unknown, not as evidence of an uninhabited place.

The 30 December 2026 offline trial produced 247,516 places after selecting
159,121 non-German CSC city rows and adding the thirteen supplements. Every
target code had a country and at least one settlement candidate; this is a
selection check, not proof of complete settlement coverage or dated membership.
The serialized JSON was 111,519,112 bytes (about 106.4 MiB), SHA-256
`a7a5adeebbab8fdd007297b502c990a49982c2a57db0d85dd4daaeec613d0c8d`.
The candidate fits the server's [128 MiB uncompressed release limit](../../../DEPLOYMENT.md#operate-a-local-catalogue-store).
It remains for internal evaluation and is not approved by the current
deployment allowlist. The capacity increase does not authorize its installation
or distribution. Local `-publish` does not enforce that allowlist.
[Build instructions](../../../DEPLOYMENT.md#build-a-combined-international-candidate)
provide the offline command.

Its reference date is 28 December 2026. German evidence keeps its original
dates; the later cutoff does not extend a 3 December snapshot relationship.
In particular, Berlin's twelve district links do not establish descendants
at the new reference date, so those districts would be absent from Berlin's
reference-date subtree export. A `country_id` is contextual metadata, not
proof of membership. Before publication, review selected identities and roles,
qualify dated relationships and country filters, and test actual reads,
exports, installation, reload and rollback within supported resource limits.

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

## What each source can establish

| Source | Coverage, names and identifiers | Published updates and deletions |
| --- | --- | --- |
| [GeoNames](https://www.geonames.org/export/) | Worldwide place IDs, administrative codes and alternate names. German code gaps are measured below. Retirement does not establish a successor. | [Daily dumps and separate changes and deletions](https://download.geonames.org/export/dump/readme.txt) for places and alternate names. |
| [Wikidata](https://www.wikidata.org/wiki/Wikidata:Data_access) | Worldwide QIDs, multilingual labels, aliases and catalogue links. P131 may skip a municipal level or retain an indirect path. | [Weekly JSON snapshots](https://www.wikidata.org/wiki/Wikidata:Database_download). Follow [merge redirects](https://www.wikidata.org/wiki/Help:Merge) and distinguish deletion from a missing item in a projection. |
| [OpenStreetMap](https://wiki.openstreetmap.org/wiki/Elements) | Worldwide place features, local names and boundaries. A point and boundary can represent related objects. Element type and ID identify a source object, not a permanent place. | [Minute, hour and day replication diffs](https://wiki.openstreetmap.org/wiki/Planet.osm/diffs) include deletions. [Replacement elements](https://wiki.openstreetmap.org/wiki/Persistent_Place_Identifier) need reconciliation. |
| [Germany’s municipal register (GV-ISys)](https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/_inhalt.html) | Official municipal names and AGS/ARS codes. It does not enumerate every settlement or translated name. Codes can change without a place disappearing. | Monthly GV100AD files alongside quarterly and annual releases. [Change workbooks](evidence.md#what-happened-to-the-exceptions) identify outgoing codes, destinations and effective dates. |
| [Regional directories and notices](../settlement-comparison/evidence.md#regional-evidence) | Independent evidence for named localities and dated membership. They do not establish external IDs. | Inspected dated documents, with no confirmed refresh schedule or complete deletion feed. |

These are publication frequencies, not guarantees that each record reflects
the latest event. OSM coverage and cross-release identity have not been
measured here. Neither global source coverage nor a maximum acceptable
correction delay has been established.

## Reuse in API responses and exports

| Source and terms | API responses | Standalone exports |
| --- | --- | --- |
| [CSC terms and notices](https://github.com/dr5hn/countries-states-cities-database/tree/v6.6.0-export.2#license-and-attribution) | Internal evaluation only. The combined candidate is not cleared for public use; see the publication conditions below. | Preserve applicable source notices and complete the derived-database review below before redistribution. |
| [GeoNames dump](https://download.geonames.org/export/dump/readme.txt) under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) | Provide credit, a license link and an indication of changes through a suitable attribution method. | Preserve those notices with the distributed data, including conversion credit where applicable. |
| Wikidata structured data [CC0](https://www.wikidata.org/wiki/Wikidata:Licensing) | No attribution condition under CC0. Linked external material has separate terms. | CC0 applies to structured data, not every linked document or page text. |
| OSM [ODbL](https://www.openstreetmap.org/copyright) | Attribution and license notice apply. Obligations for a combined database and its API use remain unresolved. | Attribution, share-alike and database access obligations require assessment for the actual combined export. |
| Inspected GV100AD releases and change workbooks | Reproduction and distribution with source attribution are permitted by the [release-specific notices](evidence.md#input-versions-and-credits). | Preserve that attribution and verify notices for each additional input release. |
| Regional sources | Use as corroborating evidence. Redistribution conditions have not been confirmed. | Permission to redistribute the documents or extracted data remains unresolved. |

For publication planning, treat the combined CSC-derived catalogue as a
Derivative Database under [ODbL §§4.2–4.7](https://opendatacommons.org/licenses/odbl/1-0/).
Public use, including a Produced Work from it, requires appropriate attribution
and licensing the derivative database under ODbL or permitted compatible terms.
Offer recipients a machine-readable copy of the entire derivative database,
or all alterations or their method, including added contents. Online access
to that material must be free. A subtree export alone does not fulfil that
access obligation. Bearer authentication does not by itself make use internal
or permit restrictions on recipients' licensed rights.

The pinned [CSC source register](https://github.com/dr5hn/countries-states-cities-database/blob/v6.6.0-export.2/.github/licenses/SOURCES.txt)
states that the redistribution basis for 233 further sources remains under
review. This is not clearance of the selected records. Check the provenance
and reuse terms of the fields actually imported, retain applicable notices
and modification credits. The [release assets](https://github.com/dr5hn/countries-states-cities-database/releases/tag/v6.6.0-export.2)
include five `NOTICE-` files covering the source register, Colombia's open
licence, postcode rebuild notices, Posti terms and Unicode terms; review
their applicability before publication. The candidate's attribution text alone does not
complete these obligations. Public serving and redistribution remain blocked
pending that review and a supported installation path.

The [HTTP contract](../../../api/openapi.yaml) delivers release credits in the
`Catalogue-Attribution` header on successful v1 and v2 reads and in the
`attribution` field of v2 exports. The reviewed German distribution includes
GeoNames and conversion credits, the CC BY 4.0 link, Destatis credits, Wikidata's
CC0 link and an indication that Matilda Geo filtered, linked and adapted the data.
Place-card `sources` and membership-claim `source` fields identify evidence;
they do not replace these notices.

The distribution excludes regional observations whose reuse conditions remain
unconfirmed. The full comparison candidate retains them for isolated evaluation
and is not approved for deployment. Input hashes and the separately pinned
distribution ID are checked by the [snapshot importer](../../../internal/german/snapshot/build.go);
[deployment approvals](../../../deploy/catalogue-releases.txt) identify permitted
releases. OSM is not part of this distribution; its unresolved combined-database
obligations remain relevant before adding it.

## Country and territory coverage

The [target list](coverage.csv) contains 224 country and territory codes with
GeoNames IDs, feature codes and source labels. Its source fields were filtered
from the pinned [3 December 2026 snapshot][geo26], stored locally as
`03_12_2026.parquet`. The snapshot has 192 `PCLI`, 17 `PCLD`, five `PCLIX`,
three `PCLF`, three `PCL` and three `PCLS` target records. American Samoa
is the only `TERR` exception, identified by code `AS` and GeoNames ID
`5880801`. Historical `PCLH` records are excluded.
`XK` is a catalogue code, without an assertion of ISO assignment. These source
identities establish neither complete settlement coverage nor availability
in the active release.

Hong Kong territory is GeoNames `1819730`; Hong Kong city is the separate
record `1819729`. The city, Sha Tin `1818920` and Tuen Mun `1818446` are
settlement candidates requiring review. A territory record does not count as
city coverage, and a source country code alone does not establish dated
administrative membership.

The CSV is a filtered extract of [GeoNames](https://www.geonames.org/) data
under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), converted to
Parquet by [do-me][mirror]. Matilda Geo selected the target records and columns;
this assessment does not audit conversion fidelity. Preserve the source and
conversion credits, license link and modification notice when redistributing
the extract.

Run the following in a fresh DuckDB session with `coverage.csv` and
`03_12_2026.parquet` in the working directory. The first digest covers
the sorted codes with one LF per code. The final comparison includes the
three Hong Kong candidates only for source verification.

```sql
CREATE TEMP TABLE target AS
    FROM read_csv('coverage.csv', header = true,
        columns = {'code':'VARCHAR', 'geonames_id':'BIGINT', 'feature':'VARCHAR', 'label':'VARCHAR'});

SELECT CASE WHEN count(*) = 224 AND count(DISTINCT geonames_id) = 224
    AND sha256(string_agg(code || chr(10), '' ORDER BY code)) =
        'cb6b1c7a72a179746e0830b98824c41a7f48247a34ed601ac663b76a96e769fe'
    THEN 'Target set verified' ELSE error('Unexpected target set') END
FROM target;

SELECT CASE WHEN sha256(content) =
    '105818394c11d299b30affbb115e20c9cc6981ee4d10d832a5cdb2e1f07cde70'
    THEN 'Snapshot verified' ELSE error('Unexpected snapshot') END
FROM read_blob('03_12_2026.parquet');

CREATE TEMP TABLE observed AS
    SELECT "8" AS code, "0" AS geonames_id, "7" AS feature, "1" AS label
    FROM read_parquet('03_12_2026.parquet')
    WHERE "8" IN (SELECT code FROM target)
      AND ("7" IN ('PCLI', 'PCLS', 'PCLD', 'PCLIX', 'PCLF', 'PCL')
           OR ("8" = 'AS' AND "0" = 5880801 AND "7" = 'TERR')
           OR ("8" = 'HK' AND "0" IN (1819729, 1818920, 1818446)));

INSERT INTO target VALUES
    ('HK', 1819729, 'PPLC', 'Hong Kong'),
    ('HK', 1818920, 'PPLA', 'Sha Tin'),
    ('HK', 1818446, 'PPLA', 'Tuen Mun');

SELECT CASE WHEN count(*) = 0 THEN 'Source identities verified'
    ELSE error('Missing, duplicate or changed source record') END
FROM ((FROM target EXCEPT ALL FROM observed)
      UNION ALL (FROM observed EXCEPT ALL FROM target));
```

## Before an import is adopted

Retain source IDs, input hashes, observation dates and effective dates
separately. Reconcile code changes, redirects and deletions without automatic
name-only matches. Report missing codes, stale links and uncertain matches
separately from confirmed relationships.

## Nationwide code comparison

| Register date | GeoNames snapshot | Municipalities | ADM4 records | Shared codes | Register only | GeoNames only |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 2024-12-31 | 2025-03-23 | 10,752 | 10,784 | 10,749 | 3 | 35 |
| 2026-11-30 | 2026-12-03 | 10,743 | 10,751 | 10,741 | 2 | 10 |

Each code occurred at most once per input after filtering. A shared code is
a candidate match. This comparison does not verify boundaries or all settlement
links. The observations are 82 and 3 days apart respectively. They cannot
establish an exact update delay, and changes can occur between paired dates.

## What happened to the exceptions?

In the earlier pair, only the register contained Jahnatal `14522275`, Uder
`16061119` and Berga-Wünschendorf `16076094`. All three appear in the later
GeoNames snapshot. The following 35 codes appeared only in GeoNames
in the first comparison. None remained as ADM4 codes in the later snapshot.
Their individual successors remain unverified.

```text
01059101 01059141 06635005 13071017 13071114 14522450 14522620
16061007 16061028 16061039 16061049 16061065 16061067 16061068
16061077 16061084 16061091 16061096 16061097 16061111 16063028
16063037 16064014 16064055 16064058 16064072 16064073 16066073
16067036 16068043 16071077 16076004 16076026 16076038 16076084
```

All ten GeoNames-only codes in the later pair appear on the outgoing side
of the [2026 Destatis change register][changes26]. Two destination codes were
missing from GeoNames. The other destinations already existed in both sources.

| Effective date | GeoNames still listed | Register destination | Destatis event |
| --- | --- | --- | --- |
| 2026-01-01 | `06435014` | Hanau `06415000` (new code) | 06/2026/0013-R |
| 2026-01-01 | `16071038`, `16071055` | Mellingen `16071056` | 16/2026/0001-R |
| 2026-01-01 | `16071042` | Großschwabhausen `16071025` | 16/2026/0001-R |
| 2026-01-01 | `16077003` | Schmölln `16077043` | 16/2026/0001-R |
| 2026-11-01 | `03359004`, `03359018`, `03359030`, `03359035`, `03359040` | Nordkehdingen `03359041` (new code) | 03/2026/0021-R |

## Municipal codes on child records

On 3 December 2026, 57 German GeoNames populated-place records still
pointed to the ten outgoing codes above. A join against GeoNames ADM4
alone would have found a parent for all 57, including Linda. Another
269 populated-place records and one ADM5 record had no admin4 code.

| GeoNames group | Rows | Code in both inputs | GeoNames ADM4 only | GV100AD only | Blank code | Other unmatched code |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Feature class P | 82,555 | 82,229 | 57 | 0 | 269 | 0 |
| Feature code ADM5 | 237 | 236 | 0 | 0 | 1 | 0 |

The denominator includes historical features. These counts measure code
availability in the extract, not coverage of all German settlements or
districts. A matching code cannot establish membership on a particular
date. Keep missing codes separate from conflicts with the register and
check transfers against [dated local evidence](../settlement-comparison/evidence.md#regional-evidence).

Run this query in the same DuckDB session as the
[municipal projection](../../../CONTRIBUTING.md#prepare-pinned-german-inputs).
Its temporary table `later` contains one row per source and code for
the November register and December GeoNames extract.

```sql
WITH children AS (
    SELECT IF("7" = 'ADM5', 'ADM5', 'P') AS kind, "13" AS code
    FROM read_parquet('03_12_2026.parquet')
    WHERE "8" = 'DE' AND ("6" = 'P' OR "7" = 'ADM5')
)
SELECT kind, count(*) AS total,
    count(*) FILTER (WHERE g.code IS NOT NULL AND r.code IS NOT NULL) AS in_both,
    count(*) FILTER (WHERE g.code IS NOT NULL AND r.code IS NULL) AS geonames_only,
    count(*) FILTER (WHERE g.code IS NULL AND r.code IS NOT NULL) AS register_only,
    count(*) FILTER (WHERE coalesce(c.code, '') = '') AS blank,
    count(*) FILTER (WHERE c.code <> '' AND g.code IS NULL AND r.code IS NULL) AS unmatched
FROM children c
LEFT JOIN later g ON c.code = g.code AND g.source = 'geonames'
LEFT JOIN later r ON c.code = r.code AND r.source = 'gv100ad'
GROUP BY kind ORDER BY kind;
```

## Places and administrative units

These GeoNames IDs and parent codes were identical in both snapshots.
The settlement column lists selected examples, not every place in each unit.

| Municipality | ADM4 ID | Code on settlement records | Settlement and GeoNames ID |
| --- | ---: | --- | --- |
| Munich | 6559171 | `09162000` | Munich 2867714 |
| Mellingen | 6550263 | `16071056` | Mellingen 2872057, Köttendorf 2885175 |
| Kiliansroda | 6550251 | `16071038` | Kiliansroda 2890919 |
| Mechelroda | 6550262 | `16071055` | Mechelroda 2872617, Linda 2877607 |

[Thuringia’s statistical office](https://statistik.thueringen.de/DatenBank/gebiet3.asp?nr=71056)
confirms that Kiliansroda and Mechelroda joined Mellingen on 1 January 2026.
The two former codes still resolve inside GeoNames, so an internal consistency
check alone would miss the change. The register describes municipalities.
It cannot independently verify every settlement, including Linda.

Obergeckler shows why code history matters. GeoNames ID `6554480` changed
from `07232096` to `07232503` between snapshots. [Destatis event
07/2025/0004-R][changes25] records the new code and the incorporation of
Niedergeckler `07232089` on 1 January 2025. That date falls between the
first two observations. Their agreement on the old code hides the change.

Seven other continuing ADM4 IDs changed names while keeping their codes.
For example, `6559172` changed from Burgkirchen a.d.Alz to Burgkirchen an der Alz.
The reason for the spelling edits is unverified. No continuing ADM4 ID
changed its admin3 code. Absence from the ADM4 subset alone does not prove
that a GeoNames ID was deleted.


## Reproduce the comparison

1. Read the UTF-8 GV100AD text from each ZIP. Use one-based character
   positions from the enclosed layout. Keep record type `60` (1–2).
   Exclude unincorporated areas with types `65` or `66` (123–124).
   This removes 207 and 196 records respectively. Keep the eight characters
   at 11–18 as text, including leading zeros.
2. In each [GeoNames Parquet conversion][mirror], filter column `8` to `DE`
   and `7` to `ADM4`. Check for missing and duplicate keys before a full
   outer join on column `13` (admin4) and the register code. Count each side
   separately. Do not fill gaps by matching names.
3. Compare ADM4 rows across dates by ID (`0`), checking name (`1`),
   admin3 (`12`) and admin4 (`13`). For settlements select class `P`
   in column `6` instead of filtering to ADM4. Look up the sample IDs
   and compare their admin4 codes with the municipal records.
4. Check outgoing and receiving municipality codes and effective dates
   in the change workbooks. Preserve unmatched rows and distinguish a
   successor relationship from an exact code match.

### Input versions and credits

The dates above refer to territorial status and snapshot labels, not publication
dates. The GeoNames files are third-party conversions of the worldwide dump.
The comparison did not audit conversion fidelity. The November download URL
can be reused for a later year. Check file hashes before repeating the analysis.

| Input | SHA-256 |
| --- | --- |
| [GV100AD 2024-12-31][gv24] | `622416035ecb6b2173682d650cbf7f5cfc7af82db4299bf6b9679fde39dfff80` |
| [GV100AD 2026-11-30][gv26] | `7d2dd41d9d428ba632fa333cc334ad177707cfd1c9b5d408ff9d65db6baa81db` |
| [Changes 2025][changes25] | `e4535c97cd8576b96f80575705c1401d7a0b4b27094fdcc2df9ef123fc43046f` |
| [Changes through November 2026][changes26] | `813004376b3c47808f21239b97504ce2b69f3d949a3cda464578277a1ed27863` |
| [GeoNames 2025-03-23][geo25] | `753d3af7b796837e3c0d3fdb5988ff85cabdf639b6ab63bea035c0dda8bcdfb0` |
| [GeoNames 2026-12-03][geo26] | `105818394c11d299b30affbb115e20c9cc6981ee4d10d832a5cdb2e1f07cde70` |

Filtered and compared data from [GeoNames](https://www.geonames.org/)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), converted by
do-me) and Statistisches Bundesamt (Destatis), 2025 and 2026, on behalf of
the German federal and state statistical offices. Each GV100AD archive
includes a `Hinweise.txt` notice permitting reproduction and distribution
with attribution. The change workbooks state the same on their cover sheets.

[mirror]: https://huggingface.co/datasets/do-me/Geonames/tree/e0ed0c9ac81c337b5a2f1dc2a5321bd31c03c07a
[geo25]: https://huggingface.co/datasets/do-me/Geonames/resolve/e0ed0c9ac81c337b5a2f1dc2a5321bd31c03c07a/geonames_23_03_2025.parquet
[geo26]: https://huggingface.co/datasets/do-me/Geonames/resolve/e0ed0c9ac81c337b5a2f1dc2a5321bd31c03c07a/geonames_03_12_2026.parquet
[gv24]: https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/Administrativ/Archiv/GV100ADJ/GV100AD31122024.zip?__blob=publicationFile&v=2
[gv26]: https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/Administrativ/Archiv/GV100ADQ/GV100AD3011.zip?__blob=publicationFile&v=17
[changes25]: https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/Namens-Grenz-Aenderung/2025.xlsx?__blob=publicationFile&v=11
[changes26]: https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/Namens-Grenz-Aenderung/2026-11.xlsx?__blob=publicationFile&v=15
