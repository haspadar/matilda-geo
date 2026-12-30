# Contributing to matilda-geo

## Set up your environment

Install Git, jq and a C compiler for Go's race detector. Use the versions of Go,
Task, Gitleaks and ShellCheck listed in [mise.toml](mise.toml).

If you use mise, review the configuration before trusting it. Run these commands
from the repository root in a shell with mise activated.

```sh
mise trust
mise install
```

If you installed the tools yourself, make sure they're on your `PATH`.

## Prepare your clone

Run these commands once per clone from the repository root.

```sh
task tools
task hooks-install
```

`task tools` verifies the installed toolchain versions, installs the pinned Go
analysis and OpenAPI tools into `.tools/`, and downloads module dependencies.

The pre-commit hook checks staged changes for whitespace errors and secrets.
Git needs Gitleaks on its `PATH`, even when you commit from an editor.

## Check your changes

`task check` checks secrets, infrastructure, Go formatting and lint rules,
tests with the race detector, the build and known vulnerabilities. It also
validates [api/openapi.yaml](api/openapi.yaml) and checks compatibility with
the base revision's contract when one exists. An unavailable base revision
fails the check. Locally, the base is the merge base with `origin/main`;
the remote-tracking ref must exist.

`task contract` runs OpenAPI validation and compatibility checks separately.
The `/v1` operations use this manually maintained contract.

Run `task diagnose` for a separate report on code size and complexity.

See [Deployment](DEPLOYMENT.md) to release, verify or recover the Docker service.

## Compare source observations

The shared comparison CLI runs offline and prints JSON to stdout. From the repository root:

```sh
go run ./cmd/catalogue-compare municipalities -register 3 -geonames 4 < cmd/catalogue-import/testdata/sample.csv
go run ./cmd/catalogue-compare settlements
go run ./cmd/catalogue-compare settlements -expanded
go run ./cmd/catalogue-compare names -lang ru
```

The municipal sample has two shared codes, one register-only code and two
GeoNames-only codes. Both counts are required positive counts of distinct
observations obtained independently from the projection. See the
[CSV and report format](openspec/specs/german-import/evidence.md#german-municipal-projection) and
[fixture credits](cmd/catalogue-import/testdata/CREDITS.md).

Settlement mode compares six places at two cutoffs. `-expanded` compares 25
places per cutoff, including all sixteen state capitals. The
[evidence and projection procedure](openspec/specs/settlement-comparison/evidence.md)
record selection rules, pinned revisions and report interpretation. Name mode
accepts exactly two ASCII letters, case-insensitively. Regional tags such as
`de-DE` fail. It retains source spellings and uses the German label if the
requested label is missing. See [name evidence](openspec/specs/localized-names/spec.md#pinned-name-evidence).

## Compare an international snapshot

Download the three [pinned CSC inputs](openspec/specs/source-evaluation/evidence.md#international-source)
into a separate directory. Keep `countries.json`, `states.json` and
`json-cities.json.gz` under their original names. From the repository root:

```sh
go run ./cmd/catalogue-compare csc -input /path/to/inputs
```

The command checks the input files and [target list](openspec/specs/source-evaluation/coverage.csv)
against their pinned hashes and prints a JSON report. `missing_codes` lists
absent country records. `codes_without_cities` lists present countries with
no city rows, including `MO` in this snapshot. `target_city_rows` includes
all source types and the German comparison rows. The population counts
distinguish missing, zero and positive values. The command leaves the
catalogue store untouched. Set `CSC_INPUT_DIR` to the absolute input
directory to include this snapshot in the CLI tests.

To build the offline CSC candidate with local additions, follow
[Deployment](DEPLOYMENT.md#build-an-offline-csc-candidate).
Set `CSC_INPUT_DIR` to the absolute pinned-input directory to include the CSC
import in the CLI checks. This import needs no German national inputs.

## Prepare pinned German inputs

DuckDB is required for this projection only (checked with version 2.0.1).
Obtain the two GV100AD archives and two GeoNames Parquet files in
[input versions and credits](openspec/specs/source-evaluation/evidence.md#input-versions-and-credits).
In a separate input directory, preserve the unmodified UTF-8 archive text
members as `2024.txt` and `2026.txt`, and the Parquet files as
`23_03_2025.parquet` and `03_12_2026.parquet`. Verify the archive and Parquet
hashes against the credited inputs.

From that input directory, replace `/path/to/checkout` with the checkout path:

```sh
duckdb -bail < /path/to/checkout/internal/german/snapshot/project.sql
```

[project.sql](internal/german/snapshot/project.sql) checks the source text and
Parquet digests before writing the three snapshot inputs: `earlier.csv`, `later.csv`
and `populated.csv`. Text digests differ from their archive digests. The first
two inputs contain GV100AD municipalities and German GeoNames ADM4 records,
with codes kept as text. The third retains German populated-place IDs,
feature codes, names and coordinates. The script also writes a selected
`sample.csv`. Run the comparisons from the repository root:

```sh
go run ./cmd/catalogue-compare municipalities -register 10752 -geonames 10784 < /path/to/inputs/earlier.csv
go run ./cmd/catalogue-compare municipalities -register 10743 -geonames 10751 < /path/to/inputs/later.csv
```

The [dated results](openspec/specs/source-evaluation/evidence.md#nationwide-code-comparison)
retain unmatched codes and administrative event evidence. The comparison
validates the prepared CSV and counts. Source authenticity depends on the
checks above.

## Verify German imports

Use an absolute input directory. `TestPilotInputs` checks both municipal CSV
hashes, counts, summaries and selected source records. `TestPilotHTTP` builds
both reviewed release selections and checks the current API, pagination,
catalogue replacement and recovery in temporary stores. `TestNationalPilot`
checks all three CSV hashes, the nationwide comparison and the distribution
without regional observations, including its credits and pinned release ID. Their
[qualification evidence](openspec/specs/german-import/evidence.md) records the
reviewed records and remaining limits.

```sh
env PILOT_INPUT_DIR=/absolute/path/to/inputs go test -count=1 -run '^TestPilotInputs$' -v ./internal/german/snapshot
env PILOT_INPUT_DIR=/absolute/path/to/inputs go test -count=1 -run '^TestPilotHTTP$' -v ./internal/german/snapshot
env NATIONAL_INPUT_DIR=/absolute/path/to/inputs go test -count=1 -run '^TestNationalPilot$' -v ./internal/german/snapshot
```

Unset input variables skip their corresponding tests. Invalid or relative paths,
missing inputs and altered CSV files fail. A skipped test does not qualify
an import. To run the three tests and verify the snapshot through the Task
command as part of the full project check, set both variables:

```sh
env PILOT_INPUT_DIR=/absolute/path/to/inputs NATIONAL_INPUT_DIR=/absolute/path/to/inputs task check
```

The CLI check uses `NATIONAL_INPUT_DIR` to build through `task catalogue:import`
and compare the output digest. Server startup and reload tests use their own
fixtures and run without these variables. To retain a comparison candidate or
build the separately approved distribution with `DISTRIBUTION=true`, use the
[snapshot import command](DEPLOYMENT.md#import-a-pinned-german-snapshot).

## Specifications and evidence

[OpenSpec specifications](openspec/specs/) define agreed behavior.
[Open changes](openspec/changes/) contain proposals and tasks.
Run `openspec validate --all --strict` after editing them.
The [source assessment](openspec/specs/source-evaluation/evidence.md) records
reuse conditions and gaps. [Storage measurements](openspec/specs/catalogue-deployment/measurements.md)
retain benchmark procedures and dated capacity observations.
