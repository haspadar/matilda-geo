#!/usr/bin/env bash
# Check the scanned release image with owner-only publishing and a read-only reader.
set -euo pipefail
[[ $# == 1 && $1 =~ ^sha256:[a-f0-9]{64}$ ]] || { echo 'Expected image ID' >&2; exit 1; }
image=$1
work=$(mktemp -d)
probe=''
cleanup() {
    if [[ -n $probe ]]; then docker rm -f "$probe" >/dev/null; fi
    rm -rf "$work"
}
trap cleanup EXIT
mkdir -m 755 "$work/store"
GOENV=off GOWORK=off GOFLAGS='' go build -mod=readonly -trimpath -o "$work/publisher" ./cmd/matilda-geo
cp internal/release/testdata/first.json "$work/a.json"
# Whitespace preserves the schema and gives a distinct, content-addressed release.
{ cat "$work/a.json"; printf '\n'; } >"$work/b.json"
a=$(MATILDA_GEO_STORE="$work/store" "$work/publisher" -publish "$work/a.json")
b=$(MATILDA_GEO_STORE="$work/store" "$work/publisher" -publish "$work/b.json")
chmod 644 "$work/store/"*.json.gz
select_version() {
    local version=$1
    mkdir "$work/stage"
    cp "$work/store/$version.json.gz" "$work/stage/"
    MATILDA_GEO_STORE="$work/stage" "$work/publisher" -activate "$version"
    chmod 644 "$work/stage/active"
    mv "$work/stage/active" "$work/store/active"
    rm -rf "$work/stage"
}
select_version "$a"
MATILDA_GEO_TOKEN=$(openssl rand -hex 32)
export MATILDA_GEO_TOKEN
probe=$(docker run --platform linux/amd64 --network none --read-only --cap-drop ALL \
    --security-opt no-new-privileges --memory 768m --memory-swap 768m --pids-limit 64 \
    -e MATILDA_GEO_TOKEN -e GOMEMLIMIT=480MiB -e MATILDA_GEO_STORE=/catalogue \
    --mount "type=bind,src=$work/store,dst=/catalogue,readonly" -d "$image")
ready() {
    local attempt
    for ((attempt=0; attempt<15; attempt++)); do
        if docker exec "$probe" /matilda-geo -check; then return 0; fi
        sleep 1
    done
    docker logs "$probe" >&2
    return 1
}
ready
# A missing readonly flag must fail this check, even if the application still serves.
if docker exec "$probe" /matilda-geo -activate "$a" >"$work/write-attempt" 2>&1; then
    echo 'Service image can mutate the catalogue reader mount' >&2
    exit 1
fi
for version in "$b" "$a"; do
    select_version "$version"
    docker kill --signal HUP "$probe" >/dev/null
    ready
done
[[ $(cat "$work/store/active") == "$a" ]]
docker inspect "$probe" | jq -e '.[0] | .Config.User == "65532:65532" and .HostConfig.ReadonlyRootfs and .HostConfig.Memory == 805306368 and .State.OOMKilled == false and any(.Mounts[]; .Destination == "/catalogue" and .RW == false)' >/dev/null
printf 'PASS release image reloaded catalogue A B A through a read-only mount\n'
