#!/usr/bin/env bash
# The operator runs this from the checkout, never from a pull request runner.
set -euo pipefail

fail() { printf '%s\n' "$*" >&2; exit 1; }
host=${DEPLOY_HOST:-}
if [[ -z $host && -f .deploy-host ]]; then host=$(cat .deploy-host); fi
remote() {
    [[ $host =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]*$ ]] || fail 'Set DEPLOY_HOST to a single SSH alias'
    ssh -o BatchMode=yes "$host" bash -s -- "$@" <scripts/release-host.sh
}

check_main() {
    [[ $(git branch --show-current) == main && $(git rev-parse HEAD) == "$sha" ]] || fail 'Deploy from main only'
    [[ -z $(git status --porcelain) ]] || fail 'Clean the checkout before deployment'
    local latest
    latest=$(gh api 'repos/haspadar/matilda-geo/actions/workflows/checks.yml/runs?branch=main&event=push&per_page=1' \
        --jq '.workflow_runs[0] | select(.status=="completed" and .conclusion=="success") | .head_sha')
    [[ $latest == "$sha" && $(gh api repos/haspadar/matilda-geo/git/ref/heads/main --jq .object.sha) == "$sha" ]] ||
        fail 'Expected successful push checks for the current upstream main revision'
}

case ${1:-} in
    status|history|rollback) remote "$1"; exit ;;
    deploy|image) ;;
    *) fail 'Expected image, deploy, status, history or rollback' ;;
esac
sha=$(git rev-parse HEAD)
if [[ $1 == deploy ]]; then
    [[ $host =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]*$ ]] || fail 'Set DEPLOY_HOST to a single SSH alias'
    check_main
fi

# Isolate the exact commit from untracked sources, local workspaces and build flags.
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git clone --quiet --no-local --no-checkout . "$tmp/src"
git -C "$tmp/src" checkout --quiet --detach "$sha"
mkdir "$tmp/context"
(
    cd "$tmp/src"
    export GOENV=off GOWORK=off GOFLAGS='' GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
    test "$(go env GOVERSION)" = "$(awk '/^go / {print "go" $2}' go.mod)"
    go build -mod=readonly -trimpath -buildvcs=true -o "$tmp/context/matilda-geo" ./cmd/matilda-geo
    hadolint deploy/Dockerfile
    docker buildx build --platform linux/amd64 --provenance=false --load \
        --label "org.opencontainers.image.revision=$sha" --iidfile "$tmp/id" \
        -f deploy/Dockerfile "$tmp/context"
)
id=$(docker image inspect --format '{{.Id}}' "$(cat "$tmp/id")")
[[ $id =~ ^sha256:[a-f0-9]{64}$ ]] || fail 'Missing image ID'
docker image save -o "$tmp/release.tar" "$id"
docker run --rm -v matilda-geo-trivy:/root/.cache/trivy -v "$tmp/release.tar:/release.tar:ro" \
    aquasec/trivy@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36 \
    image --scanners vuln --exit-code 1 --severity HIGH,CRITICAL --input /release.tar
printf 'Revision %s image %s\n' "$sha" "$id"
if [[ $1 == deploy ]]; then
    check_main
    ssh -o BatchMode=yes "$host" docker image load <"$tmp/release.tar"
    check_main
    remote deploy "$id" "$sha"
fi
