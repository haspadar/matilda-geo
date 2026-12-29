# German import qualification evidence

The executable [input and pilot checks](../../../CONTRIBUTING.md#verify-german-imports)
exercise isolated stores with pinned inputs. [Candidate creation](../../../DEPLOYMENT.md#import-a-pinned-german-snapshot)
uses the same shared importer.

In the two-release HTTP pilot, only the reviewed acceptance sample enters
the releases. All other nationwide observations remain `missing` in reconciliation. The assignments and their reasons are in
[reviewedRows and importSelection](../../../internal/german/snapshot/selection.go).
Register rows identify Berlin, Munich, Mellingen, the four Bergen namesakes,
Hanau, Jahnatal, Obergeckler and the former municipalities. Burgkirchen uses
GeoNames ADM4 `6559172` to exercise its changed spelling. The
[Destatis events](../source-evaluation/evidence.md#what-happened-to-the-exceptions) support code
changes, retirements and successors. The later release retains earlier municipal observations.
The IDs are local to the trial.

The trial supplements the municipal CSV with [dated evidence](../../../internal/german/snapshot/evidence.go).

- Germany is GeoNames PCLI `2921044`, named `Federal Republic of Germany`,
  in both pinned Parquet files. Its evidence retains each file's digest and
  snapshot date
- Settlement labels come from the [pinned Wikidata name projection](../localized-names/spec.md#source-coverage-and-limits).
  Munich's settlement and municipality keep separate IDs. Linda and
  Köttendorf's membership uses the [regional directories and dated transfer evidence](../settlement-comparison/evidence.md#regional-evidence),
  available only in the later release. This does not confirm their candidate
  GeoNames settlement links
- The later Berlin selection contains the twelve German ADM5 records with
  admin4 `11000000` in the December Parquet file. Each record was manually
  compared with the [official district directory](https://service.berlin.de/bezirksaemter/)
  on 29 December 2026, removing `Bezirk`/`Bezirksamt` and normalizing spaces
  around hyphens for comparison only. The stored labels remain unchanged.
  That directory confirms interpretation of the records, not a historical
  effective date. Dated observations retain the GeoNames digest and
  3 December 2026 snapshot date

For reviewed GV100AD rows in each release, inclusion in the national register
supports country membership on that register's territorial date. The later
release also retains the thirteen reviewed register observations from
31 December 2024. `CountryID` alone supplies no such relationship. The test
does not infer continuous intervals from these dated register observations.

After verifying the Parquet hashes in
[Input versions and credits](../source-evaluation/evidence.md#input-versions-and-credits), this DuckDB
query from the input directory reproduces the country and district selection.

```sql
SELECT filename, "0" AS id, "1" AS name, "7" AS feature, "13" AS admin4
FROM read_parquet(['23_03_2025.parquet', '03_12_2026.parquet'], filename = true)
WHERE "8" = 'DE' AND (
    ("7" = 'PCLI' AND CAST("0" AS VARCHAR) = '2921044') OR
    (filename = '03_12_2026.parquet' AND "7" = 'ADM5' AND "13" = '11000000')
)
ORDER BY filename, id;
```

Expect one country record per file and twelve December district records.
The test embeds these manually checked records. It does not read Parquet or
fetch the district directory at runtime. Preserve the
[GeoNames and Destatis credits](../source-evaluation/evidence.md#input-versions-and-credits),
[Wikidata attribution](../localized-names/spec.md#source-coverage-and-limits) and
[regional source credits](../settlement-comparison/evidence.md#source-credits) with derived inputs.

The two-release HTTP pilot checks both HTTP versions at limits 1 and 100:
reviewed IDs, roles, names, retirement, dated membership, ordered Bergen
searches, empty search and descendants, coverage flags and terminal cursors.
The earlier Berlin export has only its root, the later export adds twelve
districts. Missing earlier districts do not prove historical absence.

For Kiliansroda, a saved `limit=1` cursor with an explicit or omitted version
continues the old catalogue after disk activation. After reload it returns
`410 version_unavailable`. A fresh search returns the settlement alone.
The pilot restores saved manifests and the later selector into an empty
store, then rolls back both stores, verifying the artifact and both HTTP
versions at each step. [Integration](../../../INTEGRATION.md#pagination-and-failures)
and [store operations](../../../DEPLOYMENT.md#operate-a-local-catalogue-store)
define the corresponding user procedures.

These tests use in-process handlers and temporary stores. `task check` with
both input variables also exercises the national import through Task and
checks its output digest. Server startup and reload tests use independent
fixtures. Public reuse and complete coverage remain unqualified.

## Nationwide pilot measurement

The 29 December 2026 run at code revision `a145572` passed with 88,159 places,
88,180 observations and a 38,052,834-byte candidate input. Its release version was
`r1-5a400609e27480cefa4d09df49a42357223f75d7f36427639cf583c49825bc44`.
The active selection contained 10,743 municipalities, 77,400 settlements,
twelve Berlin districts and Germany. Three retired municipalities were retained.
These measurements describe the pinned trial run.

The [shared snapshot importer](../../../internal/german/snapshot) selects GeoNames
feature codes `PPL`, `PPLA`, `PPLA2`, `PPLA3`, `PPLA4`, `PPLA5`, `PPLC`, `PPLF`
and `PPLL` from all 82,555 German populated-place rows. It reuses the reviewed
Munich settlement. Four possible overlaps with reviewed settlements remain
unresolved: Köttendorf `2885175`, Linda `2877607`, Mechelroda `2872617` and
Kiliansroda `2890919`. Their GeoNames rows are withheld rather than assigned
another identity. Other added IDs identify records within the pinned snapshots.
Cross-release continuity and identity between sources require separate evidence.

The nationwide test publishes, activates and loads the candidate in a temporary store,
checks the input against the release size limit and checks both HTTP versions
for reviewed cards and successors. It verifies Burgkirchen's country membership
on the register date and the later evidence gap, a separate Berlin settlement
without confirmed parents, and an empty Berlin descendant list. V2 additionally checks the
Berlin subtree and its twelve districts. Register inclusion supports country
membership on 30 November only. `CountryID` and GeoNames administrative codes
do not establish additional membership links.

Full settlement membership, district coverage and public adoption remain
unqualified. The test starts no network listener.
The [reuse and attribution requirements](../source-evaluation/evidence.md#reuse-in-api-responses-and-exports)
still apply before serving these combined inputs beyond the trial.

## German municipal projection

The CSV consumed by the shared importer and municipal comparison has this exact header:

```csv
source,revision,observed,locator,code,name
```

`source` is `gv100ad` or `geonames`. `revision` is a lowercase SHA-256 digest,
`observed` is an ISO date, `locator` is a positive decimal without leading
zeros, `code` has eight digits and `name` is nonblank UTF-8. Each source has
one revision and observation date per run. Locators are original GV100AD
line numbers or GeoNames IDs. Revision fields identify source snapshots,
not the projected CSV bytes.

An observation's identity is its source, revision, date and locator. Exact
retries count once. Different codes or names for one identity form a collision.
All variants remain outside code groups, while the identity counts once toward
the declared count. Malformed input, mixed snapshots, read failures and a count
mismatch fail without a successful comparison report. Counts alone cannot
prove that the intended records were supplied.

The municipal comparison writes JSON to stdout with `summary`, `groups` and
`collisions`. It groups usable observations by exact code:

| Status | Meaning |
| --- | --- |
| `shared` | One observation on each side |
| `register_only` | One GV100AD observation and no GeoNames observation |
| `geonames_only` | One GeoNames observation and no GV100AD observation |
| `ambiguous` | Multiple observations on either side |

Each group retains `code`, `status`, `gv100ad` and `geonames`, with revision,
date, locator and name per record. Each collision retains its identity and
all `code`/`name` variants. Reordering and exact retries preserve the report.
A shared code supplies a candidate match. Dissolution and settlement membership
require separate [dated evidence](../source-evaluation/evidence.md).
