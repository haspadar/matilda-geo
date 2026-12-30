#!/usr/bin/env bash
# Verify Task argument handling at the shell boundary, including inherited variables.
set -Eeuo pipefail
trap 'echo "Catalogue import check failed on line $LINENO" >&2' ERR
# Nested Task invocations emit Actions annotations on stdout for expected failures.
# Keep the outer CI runner's annotations separate from the importer's JSON stream.
unset GITHUB_ACTIONS
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
export IMPORT_COUNTRY=DE IMPORT_CONFIG='' IMPORT_OUT=''
if task catalogue:import COUNTRY=FR >"$dir/report" 2>"$dir/error"; then
    echo 'Task replaced an unsupported country with a sample' >&2
    exit 1
fi
grep -q 'unsupported country "FR"' "$dir/error"
if task catalogue:import COUNTRY=DE CONFIG="$dir/missing" OUT="$dir/unused" >"$dir/report" 2>"$dir/error"; then
    echo 'Task replaced a missing configuration with a sample' >&2
    exit 1
fi
grep -Fq "$dir/missing" "$dir/error"
export IMPORT_OUT="$dir/different"
out="$dir/candidate with spaces.json"
task catalogue:import COUNTRY=DE CONFIG=cmd/catalogue-import/testdata/DE.json OUT="$out" >"$dir/report"
test -s "$out"
test ! -e "$IMPORT_OUT"

# A blank variable in automation must never select the sample or another mode.
reject_empty_input() {
    if task catalogue:import COUNTRY=DE "$@" >"$dir/report" 2>"$dir/error"; then
        echo 'Task accepted an empty input mode' >&2
        exit 1
    fi
    test ! -s "$dir/report"
    test ! -e "$dir/unexpected"
    grep -Eq 'use -snapshot DIR|both -config and -out' "$dir/error"
}
reject_empty_input SNAPSHOT_DIR= OUT=
reject_empty_input SNAPSHOT_DIR= CONFIG=cmd/catalogue-import/testdata/DE.json OUT="$dir/unexpected"
reject_empty_input CONFIG= OUT=
reject_empty_input OUT=

# Exercise the compiled snapshot path even on machines without source downloads.
mkdir "$dir/input files"
printf 'altered\n' >"$dir/input files/earlier.csv"
if task catalogue:import COUNTRY=DE SNAPSHOT_DIR="$dir/input files" OUT="$dir/rejected" >"$dir/report" 2>"$dir/error"; then
    echo 'Task accepted altered input' >&2
    exit 1
fi
grep -Fq 'earlier.csv' "$dir/error"
test ! -e "$dir/rejected"
test ! -s "$dir/report"

# The server must never pull in the offline import adapters.
deps=$(go list -deps ./cmd/matilda-geo)
if grep -Eq '/internal/(german|importer|csc|international)(/|$)' <<<"$deps"; then
    echo 'Server depends on the offline importer' >&2
    exit 1
fi

# A combined offline candidate cannot be mistaken for an approved distribution.
for distribution in true false; do
    if task catalogue:import CSC_DIR="$dir" SNAPSHOT_DIR="$dir" OUT="$dir/mixed" DISTRIBUTION="$distribution" >"$dir/report" 2>"$dir/error"; then
        exit 1
    fi
    grep -Fq 'combined offline import' "$dir/error"
    test ! -e "$dir/mixed"
done

adapters=$(go list -deps ./internal/importer)
if grep -Eq '/internal/(german|csc|international)(/|$)' <<<"$adapters"; then
    echo 'Shared importer depends on a source adapter' >&2
    exit 1
fi

if [[ -n ${NATIONAL_INPUT_DIR:-} ]]; then
    task catalogue:import COUNTRY=DE SNAPSHOT_DIR="$NATIONAL_INPUT_DIR" OUT="$dir/national.json" >"$dir/report"
    test ! -s "$dir/report"
    echo "5a400609e27480cefa4d09df49a42357223f75d7f36427639cf583c49825bc44  $dir/national.json" | shasum -a 256 -c -
fi

if [[ -n ${NATIONAL_INPUT_DIR:-} && -n ${CSC_INPUT_DIR:-} ]]; then
    task catalogue:import CSC_DIR="$CSC_INPUT_DIR" SNAPSHOT_DIR="$NATIONAL_INPUT_DIR" OUT="$dir/combined.json" >"$dir/report" 2>"$dir/status"
    echo "a7a5adeebbab8fdd007297b502c990a49982c2a57db0d85dd4daaeec613d0c8d  $dir/combined.json" | shasum -a 256 -c -
    grep -Fq 'Offline only: 111519112 bytes (release limit 134217728). Not approved for installation.' "$dir/status"
    jq -e '.countries_without_settlements == [] and (.csc |
        .included + (.excluded | add) + .coverage.german_city_rows == .coverage.target_city_rows)' "$dir/report" >/dev/null
fi
