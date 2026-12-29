#!/usr/bin/env bash
# The operator runs this from the checkout, never from a pull request runner.
set -euo pipefail

fail() { printf '%s\n' "$*" >&2; exit 1; }
load_target() {
    local line key value seen=' ' file_host='' file_port='' file_domain=''
    if [[ -e .env.deploy || -L .env.deploy ]]; then
        [[ -f .env.deploy && ! -L .env.deploy && -r .env.deploy ]] || fail 'Expected a readable regular .env.deploy'
        while IFS= read -r line || [[ -n $line ]]; do
            line=${line%$'\r'}
            [[ -z $line || $line == '#'* ]] && continue
            [[ $line == *=* ]] || fail 'Expected KEY=value in .env.deploy'
            key=${line%%=*}
            value=${line#*=}
            [[ $seen != *" $key "* ]] || fail 'Duplicate key in .env.deploy'
            case $key in
                DEPLOY_HOST) file_host=$value ;;
                DEPLOY_PORT) file_port=$value ;;
                DEPLOY_DOMAIN) file_domain=$value ;;
                *) fail 'Unknown key in .env.deploy' ;;
            esac
            seen+="$key "
        done <.env.deploy
    fi
    host=${DEPLOY_HOST-$file_host}
    port=${DEPLOY_PORT-$file_port}
    domain=${DEPLOY_DOMAIN-$file_domain}
    [[ $host =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]*$ ]] || fail 'Set DEPLOY_HOST to a single SSH alias'
    [[ $port =~ ^[1-9][0-9]{3,4}$ && $port -ge 1024 && $port -le 65535 ]] ||
        fail 'Set DEPLOY_PORT to a port from 1024 to 65535'
    local label='[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?'
    [[ -z $domain || ( ${#domain} -le 253 && $domain =~ ^$label(\.$label)+$ ) ]] ||
        fail 'Set DEPLOY_DOMAIN to a DNS name or leave it empty'
}
remote() {
    ssh -o BatchMode=yes "$host" bash -s -- "$port" "$@" <scripts/release-host.sh
}

check_main() {
    [[ $(git branch --show-current) == main && $(git rev-parse HEAD) == "$sha" ]] || fail 'Deploy from main only'
    local latest changes
    changes=$(git status --porcelain)
    [[ -z $changes ]] || fail 'Clean the checkout before deployment'
    latest=$(gh api 'repos/haspadar/matilda-geo/actions/workflows/checks.yml/runs?branch=main&event=push&per_page=1' \
        --jq '.workflow_runs[0] | select(.status=="completed" and .conclusion=="success") | .head_sha')
    [[ $latest == "$sha" && $(gh api repos/haspadar/matilda-geo/git/ref/heads/main --jq .object.sha) == "$sha" ]] ||
        fail 'Expected successful push checks for the current upstream main revision'
}

case ${1:-} in
    status|history|rollback)
        load_target
        remote "$1"
        if [[ $1 == status && -n $domain ]]; then printf 'Configured endpoint: https://%s\n' "$domain"; fi
        exit 0 ;;
    deploy) load_target ;;
    image) ;;
    *) fail 'Expected image, deploy, status, history or rollback' ;;
esac
sha=$(git rev-parse HEAD)
if [[ $1 == deploy ]]; then check_main; fi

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
    checkov --framework dockerfile --file deploy/Dockerfile --compact --quiet
    docker buildx build --platform linux/amd64 --provenance=false --load \
        --build-arg "SOURCE_DATE_EPOCH=$(git show -s --format=%ct HEAD)" \
        --label "org.opencontainers.image.revision=$sha" --iidfile "$tmp/id" \
        -f deploy/Dockerfile "$tmp/context"
)
id=$(docker image inspect --format '{{.Id}}' "$(cat "$tmp/id")")
[[ $id =~ ^sha256:[a-f0-9]{64}$ ]] || fail 'Missing image ID'
docker image save -o "$tmp/release.tar" "$id"
docker run --rm -v matilda-geo-trivy:/root/.cache/trivy -v "$tmp/release.tar:/release.tar:ro" \
    aquasec/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36 \
    image --scanners vuln,secret --image-config-scanners secret --format json \
    --severity HIGH,CRITICAL --input /release.tar >"$tmp/scan.json"
jq -e 'any(.Results[]; .Type == "gobinary") and
    all(.Results[]; (.Vulnerabilities | length) == 0 and (.Secrets | length) == 0)' \
    "$tmp/scan.json" >/dev/null || {
    jq -r '.Results[] | .Vulnerabilities[]?.VulnerabilityID, .Secrets[]?.RuleID' "$tmp/scan.json" >&2
    fail 'Image scan failed or did not cover the Go binary'
}
echo 'Trivy checked the Go binary and found no high or critical issues'
# Test the scanned image on its private loopback before sending it to the host.
(
    MATILDA_GEO_TOKEN=$(openssl rand -hex 32)
    export MATILDA_GEO_TOKEN
    probe=$(docker run --platform linux/amd64 --network none --read-only --cap-drop ALL \
        --security-opt no-new-privileges -e MATILDA_GEO_TOKEN -d "$id")
    trap 'docker rm -f "$probe" >/dev/null' EXIT
    for _ in {1..10}; do
        if docker exec "$probe" /matilda-geo -check; then exit 0; fi
        sleep 1
    done
    fail 'The packaged catalogue failed its readiness check'
)
printf 'Revision %s image %s\n' "$sha" "$id"
if [[ $1 == deploy ]]; then
    check_main
    ssh -o BatchMode=yes "$host" docker image load <"$tmp/release.tar"
    check_main
    remote deploy "$id" "$sha"
fi
