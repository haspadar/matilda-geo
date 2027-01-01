#!/usr/bin/env bash
# Verify Task argument handling at the shell boundary, including inherited variables.
set -Eeuo pipefail
trap 'echo "Catalogue import check failed on line $LINENO" >&2' ERR
# Nested Task invocations emit Actions annotations on stdout for expected failures.
# Keep the outer CI runner's annotations separate from the importer's JSON stream.
unset GITHUB_ACTIONS
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT

reject() {
    local expected=$1
    shift
    if task catalogue:import "$@" OUT="$dir/new file.json" >"$dir/report" 2>"$dir/error"; then
        echo 'Unexpectedly built a catalogue' >&2
        exit 1
    fi
    grep -Fq "$expected" "$dir/error"
    test ! -s "$dir/report"
    test ! -e "$dir/new file.json"
}
mkdir "$dir/input files"
reject 'expected -csc' CSC_DIR=
reject 'countries.json' CSC_DIR="$dir/input files"
reject 'empty additions path' CSC_DIR="$dir/input files" ADDITIONS=
reject 'missing file.json' CSC_DIR="$dir/input files" ADDITIONS="$dir/missing file.json"
for legacy in COUNTRY=DE DISTRIBUTION=false SNAPSHOT_DIR= CONFIG=x; do
    reject 'Use CSC_DIR' CSC_DIR="$dir/input files" "$legacy"
done

deps=$(go list -deps ./cmd/matilda-geo)
if grep -Fq '/internal/csc' <<<"$deps"; then
    echo 'Server depends on the offline importer' >&2
    exit 1
fi

if [[ -n ${CSC_INPUT_DIR:-} ]]; then
    task catalogue:import CSC_DIR="$CSC_INPUT_DIR" OUT="$dir/current.json" >"$dir/report"
    echo "fa9305fc2c46e53eb1ded5019616927015339d54ce7cc63ef62454f949751cd7  $dir/current.json" | shasum -a 256 -c -
    jq -e '.locations == 184039 and (.coverage |
        .target_codes == 224 and .target_countries == 224 and .target_city_rows == 178543 and
        .target_positive_population == 164442 and .out_of_scope_city_rows == 3 and
        .target_missing_population == 14086 and .target_zero_population == 15 and
        .out_of_scope_unresolved_states == 3 and .missing_codes == [] and .codes_without_cities == ["MO"])' "$dir/report" >/dev/null
fi
