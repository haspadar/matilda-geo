# German municipalities across two releases

GeoNames identified most German municipalities by their official code in both
comparisons. It also kept former municipalities after a merger. Use the register
to check administrative changes before assigning a settlement to a municipality.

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
check transfers against [dated local evidence](SETTLEMENTS.md#regional-evidence).

Run this query in the same DuckDB session as the
[municipal projection](IMPORT.md#prepare-the-nationwide-comparisons).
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
Niedergeckler `07232089` on 1 January 2025. That date falls **between** the
first two observations. Their agreement on the old code hides the change.

Seven other continuing ADM4 IDs changed names while keeping their codes.
For example, `6559172` changed from Burgkirchen a.d.Alz to Burgkirchen an der Alz.
The reason for the spelling edits is unverified. No continuing ADM4 ID
changed its admin3 code. Absence from the ADM4 subset alone does not prove
that a GeoNames ID was deleted.

## Isolated nationwide release pilot

The nationwide pilot extends the [isolated HTTP trial](IMPORT.md#compare-two-isolated-http-releases)
with all municipalities in the November 2026 register and selected December
GeoNames populated places. It validates a temporary catalogue through the
authenticated in-process HTTP handler. The embedded demo, product import
command and deployed catalogue remain unchanged.

Prepare the pinned inputs with [project.sql](municipalities/project.sql) as
described in [the projection instructions](IMPORT.md#prepare-the-nationwide-comparisons).
Set `NATIONAL_INPUT_DIR` to the absolute directory containing `earlier.csv`,
`later.csv` and `populated.csv`. From the repository root with the
[project Go toolchain](../CONTRIBUTING.md#set-up-your-environment), run

```sh
env NATIONAL_INPUT_DIR=/absolute/path/to/inputs go test -count=1 -v -run '^TestNationalPilot$' ./research/municipalities
```

The test checks all three CSV digests. Without `NATIONAL_INPUT_DIR` it skips.
A successful run requires all three inputs. To retain the candidate input JSON, add
`NATIONAL_OUTPUT=/absolute/path/to/new-candidate.json` to the `env` command.
Its parent directory must exist. The output path must be absolute and new.
the test refuses to overwrite an existing file and creates it with mode `0600`
only after the HTTP checks succeed. The temporary published store is separate
from this optional output and from any deployed store.

The 29 December 2026 run at code revision `a145572` passed with 88,159 places,
88,180 observations and a 38,052,834-byte candidate input. Its release version was
`r1-5a400609e27480cefa4d09df49a42357223f75d7f36427639cf583c49825bc44`.
The active selection contained 10,743 municipalities, 77,400 settlements,
twelve Berlin districts and Germany. Three retired municipalities were retained.
These measurements describe the pinned trial run.

The [test implementation](municipalities/national_test.go) selects GeoNames
feature codes `PPL`, `PPLA`, `PPLA2`, `PPLA3`, `PPLA4`, `PPLA5`, `PPLC`, `PPLF`
and `PPLL` from all 82,555 German populated-place rows. It reuses the reviewed
Munich settlement. Four possible overlaps with reviewed settlements remain
unresolved: Köttendorf `2885175`, Linda `2877607`, Mechelroda `2872617` and
Kiliansroda `2890919`. Their GeoNames rows are withheld rather than assigned
another identity. Other added IDs identify records within the pinned snapshots.
Cross-release continuity and identity between sources require separate evidence.

The test publishes, activates and loads the candidate in a temporary store,
checks the input against the release size limit and checks both HTTP versions
for reviewed cards and successors. It verifies Burgkirchen's country membership
on the register date and the later evidence gap, a separate Berlin settlement
without confirmed parents, and an empty Berlin descendant list. V2 additionally checks the
Berlin subtree and its twelve districts. Register inclusion supports country
membership on 30 November only. `CountryID` and GeoNames administrative codes
do not establish additional membership links.

Full settlement membership, district coverage and public adoption remain
unqualified. The test starts no network listener.
The [reuse and attribution requirements](SOURCES.md#reuse-in-api-responses-and-exports)
still apply before serving these combined inputs beyond the trial.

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
