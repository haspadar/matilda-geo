#!/usr/bin/env bash
# Scan the same saved image format in pull request checks and releases.
set -euo pipefail
[[ $# == 1 && $1 == /* && -f $1 ]] || exit 2
report=$(mktemp)
trap 'rm -f "$report"' EXIT
docker run --rm -v matilda-geo-trivy:/root/.cache/trivy -v "$1:/release.tar:ro" \
    aquasec/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36 \
    image --scanners vuln,secret --image-config-scanners secret --format json \
    --severity HIGH,CRITICAL --input /release.tar >"$report"
jq -e 'any(.Results[]; .Type == "gobinary") and
    all(.Results[]; (.Vulnerabilities | length) == 0 and (.Secrets | length) == 0)' \
    "$report" >/dev/null || {
    jq -r '.Results[] | .Vulnerabilities[]?.VulnerabilityID, .Secrets[]?.RuleID' "$report" >&2
    echo 'Image scan failed or did not cover the Go binary' >&2
    exit 1
}
echo 'Trivy checked the Go binary and found no high or critical issues'
