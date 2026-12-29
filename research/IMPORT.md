# Trial import of German municipal records

The offline Go trial compares municipal codes from one GV100AD release and
one GeoNames snapshot. It reads a prepared CSV projection from standard input
and writes a JSON report to standard output. It does not write to a database
or expose an API.

For the separate bundled Wikidata–GeoNames settlement comparison, run
`go run ./research/settlements` for the original six places or
`go run ./research/settlements -expanded` for the 25-place comparison.
Its inputs, preparation
and JSON report are described in [the settlement check](SETTLEMENTS.md#repeating-the-check).
The municipal comparison below instead requires source counts and a CSV input.

A shared code is a candidate match, not confirmed geographic identity.
Missing codes do not establish dissolution. This trial does not match
settlements or decide municipal membership conflicts. The broader
[import requirements](../openspec/specs/record-import/spec.md) and
[place identity model](MODEL.md) remain the basis for future import work.

## Run the sample

Set up Go as described in [Contributing](../CONTRIBUTING.md), then run from the
repository root

```sh
go run ./research/municipalities -register 3 -geonames 4 < research/municipalities/testdata/sample.csv
```

The sample contains selected real municipal observations with
[source credits](municipalities/testdata/CREDITS.md). Both flags are required
positive counts of distinct observations expected from each source.
Use independent counts so the command can detect a file cut short at a row
boundary. The sample yields two shared codes, one register-only code and
two GeoNames-only codes.

## Prepare the nationwide comparisons

Use the two GV100AD archives and two GeoNames Parquet files linked in
[the German comparison](GERMANY.md#input-versions-and-credits). In a separate
directory, place the unmodified UTF-8 text members from the archives as
`2024.txt` and `2026.txt`, and the Parquet files as `23_03_2025.parquet` and
`03_12_2026.parquet`.

Run the [projection script](municipalities/project.sql) from that directory
with DuckDB (checked with version 2.0.1). Replace the example path with your
checkout path:

```sh
duckdb -bail < /path/to/research/municipalities/project.sql
```

The script checks SHA-256 digests of the original text and Parquet files
before projecting them. The text digests differ from the archive digests
listed in [the input credits](GERMANY.md#input-versions-and-credits).
It filters GV100AD municipality records and German GeoNames ADM4 records,
preserving codes as text. It writes `earlier.csv`,
`later.csv` and a selected `sample.csv` in the input directory.

From the repository root, compare the two pairs separately, replacing
`/path/to/inputs` with that directory:

```sh
go run ./research/municipalities -register 10752 -geonames 10784 < /path/to/inputs/earlier.csv
go run ./research/municipalities -register 10743 -geonames 10751 < /path/to/inputs/later.csv
```

Qualify both projected inputs from the repository root with the same input
directory containing `earlier.csv` and `later.csv` from `project.sql`:

```sh
PILOT_INPUT_DIR=/absolute/path/to/inputs go test -count=1 -run '^TestPilotInputs$' -v ./research/municipalities
```

The test checks CSV SHA-256 digests, observation counts, report summaries and
selected source records by their original codes and names. With
`PILOT_INPUT_DIR` unset it skips. An invalid input path fails. Passing qualifies
these inputs for the [German comparison](GERMANY.md), not a catalogue release
or consumer migration.

The Go command trusts the prepared projection. It validates its format and
expected observation counts. It does not authenticate the source files.

Both runs reproduced the [nationwide counts](GERMANY.md#nationwide-code-comparison)
and the [unmatched codes](GERMANY.md#what-happened-to-the-exceptions).
Neither pair contained ambiguous codes or observation collisions. For example,
the later GeoNames snapshot still lists Mechelroda under `16071055`. The
register no longer lists that code. Establishing what happened requires
separate evidence from the change register.

## Input and validation

The CSV header must be exactly:

```csv
source,revision,observed,locator,code,name
```

Use `gv100ad` or `geonames` as the source, a lowercase SHA-256 digest as the
revision, an ISO date (`YYYY-MM-DD`) as the observation date, a positive
decimal locator without leading zeros, an eight-digit municipal code and
a nonblank UTF-8 name. The locator is the original GV100AD line number or
GeoNames ID. Each source must have one revision and observation date per run.

An observation is identified by its source, revision, date and locator.
Identical retries count once. Different code or name values for that identity
form a collision. All variants appear outside the code groups.
The colliding identity still counts once toward the expected source count.
Malformed records, mixed snapshots, read failures and a count mismatch
produce a nonzero exit with a diagnostic on standard error and no successful
comparison report. A count match alone does not prove that the correct
observations were supplied.

## Read the report

The JSON contains `summary`, `groups` and `collisions`. The summary counts
code groups in each status, plus the number of colliding observation identities:

| Status | Meaning |
| --- | --- |
| `shared` | Exactly one usable observation on each side has the code |
| `register_only` | One usable GV100AD observation and no usable GeoNames observation |
| `geonames_only` | One usable GeoNames observation and no usable GV100AD observation |
| `ambiguous` | More than one usable observation on either side has the code |

Each group has `code`, `status`, `gv100ad` and `geonames`. Each source array
retains `revision`, `observed`, `locator` and `name` for every usable record.
Each collision retains `source`, `revision`, `observed`, `locator` and
`variants`, whose entries contain `code` and `name`.

The report is deterministic when input rows are reordered or identical rows
are retried. Collision variants are preserved without selecting a winner.
Observation dates describe the source records, not when a geographic change
took effect. Paired snapshots may cover different dates.

## Beyond the municipal trial

For each valid observation, consider the object's role before attaching it
to a place. Keep unmatched observations and all plausible candidates with
their reasons. Name, context and coordinates alone do not confirm a match.
Confirmation needs traceable evidence linking that record to that specific
object in the relevant role. Candidate claims do not become established
facts about the candidate place. Record each inference with its supporting
claims and reasoning.

In Munich, the settlement and municipality require separate matching decisions,
even when one source item describes both. In the [settlement check](SETTLEMENTS.md#linking-the-catalogues),
Linda's and Köttendorf's GeoNames links remain candidates. Direct evidence
of membership by name does not confirm those external links.

### Decide whether claims conflict

Compare the subject, relationship, administrative level and applicable
date before reporting a conflict. Preserve each claim's evidence and keep
direct evidence separate from inference. Reversing the input order must
leave the same matching decisions and conflict report.

Linda's recorded parent Mechelroda and documented municipal membership in
Mellingen describe different relationships. Keep both. Their difference
alone is not a municipal conflict. The documented effective date of
1 January 2026 comes from regional evidence, not an edit or import date.

Köttendorf's membership observations on 1 June 2025 and 1 January 2026 do
not establish an admission date or continuous membership between them.
If two observations instead named different municipalities on separate
dates, without evidence covering the intervening period, report a gap in
temporal evidence. Do not invent a transfer date or simultaneous conflict.

### Example of a membership dispute

Everything in the following example is fictional. It illustrates report
content, not a file format or API contract. Assume the evidence confirms
that both records describe the same settlement and give mutually exclusive
municipal memberships on the stated day.

| Report detail | Fictional example |
| --- | --- |
| Subject and role | Example Hamlet, settlement. Both source matches confirmed with evidence in their respective records |
| Relationship and level | Membership at municipal level |
| Proven common date | 1 June 2026. Both records explicitly state membership on this day |
| Alternative A | Example North Municipality, fictional Register A, snapshot `a-1`, record `17`, observed 2 June 2026 |
| Alternative B | Example South Municipality, fictional Directory B, revision `b-4`, record `29`, observed 3 June 2026 |
| Grounds | Each record directly identifies the settlement and its municipality for 1 June. The two memberships cannot both hold |
| Conclusion | Unresolved. Keep both alternatives and their supporting evidence |

Directory B's later observation does not settle this dispute. Swapping the
records leaves the same disputed day, alternatives and unresolved result.
