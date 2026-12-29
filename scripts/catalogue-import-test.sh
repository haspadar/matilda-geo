#!/usr/bin/env bash
# Verify Task argument handling at the shell boundary, including inherited variables.
set -euo pipefail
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
test -s "$out" && test ! -e "$IMPORT_OUT"
