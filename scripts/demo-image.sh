#!/usr/bin/env bash
# Build and verify the exact demo image before it can be published.
set -euo pipefail
arch=${1:?Expected amd64 or arm64}
case "$arch" in amd64|arm64) ;; *) exit 2 ;; esac
sha=$(git rev-parse HEAD)
tmp=$(mktemp -d)
probe=''
cleanup() {
    if [[ -n $probe ]]; then docker rm -f "$probe" >/dev/null 2>&1 || :; fi
    rm -rf "$tmp"
}
trap cleanup EXIT
hadolint deploy/Dockerfile.demo
checkov --framework dockerfile --file deploy/Dockerfile.demo --compact --quiet
mkdir "$tmp/context"
GOENV=off GOWORK=off GOFLAGS='' CGO_ENABLED=0 GOOS=linux GOARCH="$arch" GOAMD64=v1 \
    go build -mod=readonly -trimpath -buildvcs=true -tags democontainer \
    -o "$tmp/context/matilda-geo" ./cmd/matilda-geo
docker buildx build --platform "linux/$arch" --provenance=false --load \
    --build-arg "SOURCE_DATE_EPOCH=$(git show -s --format=%ct HEAD)" \
    --label "org.opencontainers.image.revision=$sha" \
    -t "matilda-geo-demo:$sha-$arch" -f deploy/Dockerfile.demo "$tmp/context"
id=$(docker image inspect --format '{{.Id}}' "matilda-geo-demo:$sha-$arch")
docker image save -o "$tmp/image.tar" "$id"
bash scripts/scan-image.sh "$tmp/image.tar"
probe=$(docker run -d --rm --platform "linux/$arch" --read-only --cap-drop ALL \
    --security-opt no-new-privileges --memory 256m --pids-limit 64 \
    --health-interval=1s --health-start-period=1s -p 127.0.0.1::8080 "$id")
port=$(docker port "$probe" 8080/tcp)
[[ $port =~ ^127\.0\.0\.1:[0-9]+$ ]]
ready=false
for _ in {1..30}; do
    if [[ $(docker inspect --format '{{.State.Health.Status}}' "$probe") == healthy ]] &&
        curl --max-time 3 --fail --silent --show-error "http://$port/v1/locations?q=munich&lang=de" >"$tmp/page.json" &&
        jq -e '.items | length > 0 and any(.[]; .id == "csc-27540" and .type == "city" and .name == "München")' "$tmp/page.json" >/dev/null; then
        ready=true
        break
    fi
    sleep 1
done
[[ $ready == true ]] || { echo 'Demo image failed its published-port smoke test' >&2; exit 1; }
printf 'Verified revision %s platform linux/%s image %s\n' "$sha" "$arch" "$id"
