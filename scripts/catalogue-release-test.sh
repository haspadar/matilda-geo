#!/usr/bin/env bash
# Exercise the host transition protocol with real publishing, loading and HTTP.
# Docker metadata/transport are local fakes; the catalogue process is the real CLI.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
cleanup() {
    if [[ -f $work/runtime/pid ]]; then kill "$(cat "$work/runtime/pid")" 2>/dev/null || true; fi
    rm -rf "$work"
}
trap cleanup EXIT
mkdir "$work/bin" "$work/runtime" "$work/local-store"
mkdir -p "$work/home/.local/share/matilda-geo"
ln -s "$work/home/.local/share/matilda-geo" "$work/state"
export CAT_WORK="$work" CAT_BINARY="$work/matilda-geo"
go build -mod=readonly -o "$CAT_BINARY" ./cmd/matilda-geo
# A caller can reserve a different port when running independent copies concurrently.
export CAT_PORT=${CATALOGUE_TEST_PORT:-21879}
CAT_IMAGE="sha256:$(printf '%064d' 1)"
CAT_SHA="$(printf '%040d' 2)"
export CAT_IMAGE CAT_SHA
cp internal/release/testdata/first.json "$work/a.json"
jq '(.Locations[] | select(.id == "csc-1").name) = "North"' "$work/a.json" >"$work/b.json"
a=$(MATILDA_GEO_STORE="$work/local-store" "$CAT_BINARY" -publish "$work/a.json")
b=$(MATILDA_GEO_STORE="$work/local-store" "$CAT_BINARY" -publish "$work/b.json")
cat >"$work/bin/docker" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
runtime="$CAT_WORK/runtime"
case "$1 $2" in
    'image inspect')
        jq -n --arg id "$CAT_IMAGE" --arg sha "$CAT_SHA" '[{Id:$id,Os:"linux",Architecture:"amd64",Config:{User:"65532:65532",Entrypoint:["/matilda-geo"],Healthcheck:{Test:["CMD","/matilda-geo","-check"]},Labels:{"org.opencontainers.image.revision":$sha}}}]'; exit ;;
    'image tag'|'image rm') exit ;;
    'container ls') if [[ -f $runtime/info ]]; then jq -r '.[0].Id' "$runtime/info"; fi; exit ;;
    'container inspect')
        if [[ -f $runtime/info && -s $runtime/pending ]]; then
            remaining=$(<"$runtime/pending")
            if (( remaining > 0 )); then
                printf '%s' "$((remaining - 1))" >"$runtime/pending"
                exit 1
            fi
            rm "$runtime/pending"
        fi
        if [[ -f $CAT_WORK/reject-inspect ]]; then
            count=$(cat "$CAT_WORK/reject-inspect")
            if (( count == 0 )); then exit 1; fi
            printf '%s' "$((count - 1))" >"$CAT_WORK/reject-inspect"
        fi
        test -f "$runtime/info"; cat "$runtime/info"; exit ;;
    'stop -t') kill "$(cat "$runtime/pid")"; exit ;;
    'rm matilda-geo') rm -f "$runtime/info" "$runtime/pid"; exit ;;
    'kill --signal')
        if [[ -f $CAT_WORK/reject-signal ]]; then rm "$CAT_WORK/reject-signal"; exit 1; fi
        if [[ -f $CAT_WORK/delay-reload ]]; then mv "$CAT_WORK/delay-reload" "$runtime/pending"; fi
        kill -HUP "$(cat "$runtime/pid")"; exit ;;
esac
if [[ $1 == exec ]]; then
    store=$(cat "$runtime/store")
    if [[ -n $store ]]; then
        MATILDA_GEO_PORT="$CAT_PORT" MATILDA_GEO_STORE="$store" MATILDA_GEO_TOKEN="$(cat "$runtime/token")" "$CAT_BINARY" -check
    else
        env -u MATILDA_GEO_STORE MATILDA_GEO_PORT="$CAT_PORT" MATILDA_GEO_TOKEN="$(cat "$runtime/token")" "$CAT_BINARY" -check
    fi
    exit
fi
[[ $1 == run ]] || exit 99
shift
store='' credential='' memory=268435456 limit=180MiB admin=false
while (( $# )); do
    case $1 in
        --rm) admin=true; shift ;;
        --mount)
            spec=$2; store=${spec#type=bind,src=}; store=${store%%,dst=*}; shift 2 ;;
        --memory) [[ $2 != 768m ]] || memory=805306368; shift 2 ;;
        --env-file) credential=$2; shift 2 ;;
        -e) [[ $2 != GOMEMLIMIT=* ]] || limit=${2#GOMEMLIMIT=}; shift 2 ;;
        --name|--label|--network|--security-opt|--restart|--pids-limit|--cap-drop|--memory-swap|--user) shift 2 ;;
        -d|--read-only|--health-start-period=*|--health-start-interval=*) shift ;;
        sha256:*) shift; break ;;
        *) exit 98 ;;
    esac
done
if [[ $admin == true ]]; then
    MATILDA_GEO_STORE="$store" "$CAT_BINARY" "$@"
    exit
fi
if [[ -n $store && -f $CAT_WORK/reject-start ]]; then rm "$CAT_WORK/reject-start"; exit 1; fi
token=$(cut -d= -f2 <"$credential")
printf '%s' "$token" >"$runtime/token"
printf '%s' "$store" >"$runtime/store"
if [[ -n $store ]]; then
    MATILDA_GEO_STORE="$store" MATILDA_GEO_TOKEN="$token" "$CAT_BINARY" -port "$CAT_PORT" >"$runtime/server.log" 2>&1 &
else
    env -u MATILDA_GEO_STORE MATILDA_GEO_TOKEN="$token" "$CAT_BINARY" -port "$CAT_PORT" >"$runtime/server.log" 2>&1 &
fi
pid=$!
printf '%s' "$pid" >"$runtime/pid"
jq -n --arg id "$CAT_IMAGE" --arg port "$CAT_PORT" --arg store "$store" --arg limit "$limit" --argjson memory "$memory" --argjson pid "$pid" \
    '[{Id:"test-container",Image:$id,State:{Running:true,Health:{Status:"healthy"},Pid:$pid},Config:{User:"65532:65532",Entrypoint:["/matilda-geo"],Cmd:["-port",$port],Labels:{"io.matilda-geo.release":"true"},Env:(if $store != "" then ["MATILDA_GEO_STORE=/catalogue","GOMEMLIMIT="+$limit] else [] end)},HostConfig:{NetworkMode:"host",ReadonlyRootfs:true,RestartPolicy:{Name:"unless-stopped"},CapDrop:["ALL"],SecurityOpt:["no-new-privileges"],PidsLimit:64,Memory:$memory,MemorySwap:$memory},Mounts:(if $store != "" then [{Type:"bind",Source:$store,Destination:"/catalogue",RW:false}] else [] end)}]' >"$runtime/info"
FAKE
cat >"$work/bin/sudo" <<'FAKE'
#!/usr/bin/env bash
[[ -f $CAT_WORK/runtime/pid ]] || exit 0
printf 'LISTEN 0 4096 127.0.0.1:%s 0.0.0.0:* users:(("matilda-geo",pid=%s,fd=3))\n' "$CAT_PORT" "$(cat "$CAT_WORK/runtime/pid")"
FAKE
# The host uses GNU utilities. Portable wrappers retain their relevant semantics.
cat >"$work/bin/stat" <<'FAKE'
#!/usr/bin/env bash
if [[ $(uname) == Darwin ]]; then
    case $2 in %a) /usr/bin/stat -f %Lp "$3" ;; %s) /usr/bin/stat -f %z "$3" ;; *) exit 99 ;; esac
else
    /usr/bin/stat "$@"
fi
FAKE
cat >"$work/bin/mv" <<'FAKE'
#!/usr/bin/env bash
[[ $1 != -T ]] || shift
/bin/mv "$@"
FAKE
cat >"$work/bin/sync" <<'FAKE'
#!/usr/bin/env bash
if [[ ${CAT_SYNC_FAIL:-} == "$2" ]]; then exit 1; fi
if [[ $(uname) == Darwin ]]; then /bin/sync; else /bin/sync "$@"; fi
FAKE
cat >"$work/bin/flock" <<'FAKE'
#!/usr/bin/env bash
# One test process owns its private state. Production still uses real flock.
exit 0
FAKE
cp "$work/bin/flock" "$work/bin/ss"
chmod +x "$work/bin/"*
# Retained images can still use the former embedded sample country ID.
export CAT_REAL_CURL
CAT_REAL_CURL=$(command -v curl)
cat >"$work/bin/curl" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
last=${!#}
if [[ " $* " == *' --config '* && $last == */v1/countries ]]; then
    if [[ -f $CAT_WORK/legacy-sample ]]; then
        "$CAT_REAL_CURL" "$@" | jq '(.items[] | select(.id == "de").id) = "p001"'
        exit
    elif [[ -f $CAT_WORK/paged-countries ]]; then
        "$CAT_REAL_CURL" "$@" | jq '.items = [{id:"aa",type:"country",name:"Earlier country",iso:"AA"}] | .next_cursor = "more"'
        exit
    fi
fi
exec "$CAT_REAL_CURL" "$@"
FAKE
chmod +x "$work/bin/curl"
export PATH="$work/bin:$PATH"
host() {
    { printf 'approved=(%q %q %q)\n' "$a" "$b" "${legacy:-$a}"; cat "$root/scripts/release-host.sh"; } | env HOME="$work/home" bash -s -- "$CAT_PORT" "$@"
}
upload() {
    local version=$1
    cp "$work/local-store/$version.json.gz" "$work/state/upload.0123456789"
    host catalogue-deploy .local/share/matilda-geo/upload.0123456789 "$version"
}
assert_selected() {
    [[ $(cat "$work/state/catalogue/active") == "$1" && $(head -n1 "$work/state/catalogue-history") == "$1" ]]
    host status | grep -Fx "Catalogue: $1"
    local expected=South token
    [[ $1 != "$b" ]] || expected=North
    token=$(cat "$work/runtime/token")
    printf 'header = "Authorization: Bearer %s"\n' "$token" | curl -q --config - --noproxy '*' -fsS \
        "http://127.0.0.1:$CAT_PORT/v1/locations/csc-1" | jq -e --arg version "$1" --arg expected "$expected" '.version == $version and .data.name == $expected' >/dev/null
}
# Skip sleeps only for the simulated readiness delays.
mkdir "$work/fast"
printf '#!/usr/bin/env bash\nexit 0\n' >"$work/fast/sleep"
chmod +x "$work/fast/sleep"
printf '15' >"$work/runtime/pending"
if PATH="$work/fast:$PATH" host deploy "$CAT_IMAGE" "$CAT_SHA" >"$work/error" 2>&1; then exit 1; fi
grep -Fq 'Candidate health check failed' "$work/error"
[[ ! -e $work/state/history && ! -e $work/runtime/info && ! -e $work/runtime/pending ]]
printf 'PASS sample deployment stopped after 15 failed checks without publishing\n'
host deploy "$CAT_IMAGE" "$CAT_SHA"
touch "$work/legacy-sample"
host status | grep -Fx 'Catalogue: embedded-sample'
rm "$work/legacy-sample"
printf 'PASS retained image sample country ID remains healthy\n'
touch "$work/reject-start"
if upload "$a" >"$work/error" 2>&1; then exit 1; fi
[[ ! -e $work/state/catalogue/active && ! -e $work/state/catalogue-history ]]
host status | grep -Fx 'Catalogue: embedded-sample'
printf 'PASS failed first enablement restored the sample service\n'
upload "$a"
touch "$work/paged-countries"
assert_selected "$a"
rm "$work/paged-countries"
printf 'PASS store health finds Germany beyond the first country page\n'
touch "$work/reject-signal"
if upload "$b" >"$work/error" 2>&1; then exit 1; fi
assert_selected "$a"
grep -Fq 'Previous catalogue restored' "$work/error"
printf 'PASS failed reload restored the previous catalogue without sample fallback\n'
image_before=$(jq -r '.[0].Image' "$work/runtime/info")
printf '60' >"$work/delay-reload"
if PATH="$work/fast:$PATH" upload "$b" >"$work/error" 2>&1; then exit 1; fi
grep -Fq 'Selected catalogue failed readiness' "$work/error"
grep -Fq 'Previous catalogue restored' "$work/error"
assert_selected "$a"
printf '59' >"$work/delay-reload"
PATH="$work/fast:$PATH" upload "$b"
[[ ! -e $work/delay-reload && ! -e $work/runtime/pending ]]
assert_selected "$b"
printf 'PASS external catalogue became ready on the last of 60 attempts\n'
host catalogue-rollback
assert_selected "$a"
[[ $(jq -r '.[0].Image' "$work/runtime/info") == "$image_before" ]]
printf 'PASS catalogue A B A preserved the service image\n'
# Use a sparse file and an approved ID to isolate the upload size check.
rm "$work/state/catalogue/$b.json.gz"
dd if=/dev/zero of="$work/state/upload.0123456789" bs=1 count=1 seek=$((129 << 20)) 2>/dev/null
if host catalogue-deploy .local/share/matilda-geo/upload.0123456789 "$b" >"$work/error" 2>&1; then exit 1; fi
grep -Fq 'Invalid uploaded catalogue artifact' "$work/error"
[[ ! -e $work/state/catalogue/$b.json.gz ]]
assert_selected "$a"
# At the limit the CLI must inspect the gzip header. A corrected upload remains retryable.
rm -f "$work/state/upload.0123456789"
dd if=/dev/zero of="$work/state/upload.0123456789" bs=1 count=1 seek=$(((129 << 20) - 1)) 2>/dev/null
if host catalogue-deploy .local/share/matilda-geo/upload.0123456789 "$b" >"$work/error" 2>&1; then exit 1; fi
grep -Fq 'gzip: invalid header' "$work/error"
[[ ! -e $work/state/catalogue/$b.json.gz ]]
assert_selected "$a"
upload "$b"
assert_selected "$b"
printf 'PASS corrupt upload was rejected and a corrected retry succeeded\n'
# A retained legacy manifest may be valid for an older image only. Refuse it
# before changing the selector, committed history or the serving snapshot.
cp internal/release/testdata/legacy.json "$work/legacy.json"
legacy="r1-$(openssl dgst -sha256 "$work/legacy.json" | awk '{print $NF}')"
gzip -c "$work/legacy.json" >"$work/state/catalogue/$legacy.json.gz"
chmod 644 "$work/state/catalogue/$legacy.json.gz"
cp "$work/state/catalogue-history" "$work/compatible-history"
printf '%s\n' "$b" "$legacy" >"$work/state/catalogue-history"
cp "$work/state/catalogue-history" "$work/before-rollback-history"
cp "$work/state/catalogue/active" "$work/before-rollback-active"
if host catalogue-rollback >"$work/error" 2>&1; then exit 1; fi
grep -Fq 'Catalogue is corrupt or incompatible with the service image' "$work/error"
grep -Fq 'unknown object member name "Places"' "$work/error" || { cat "$work/error" >&2; exit 1; }
cmp "$work/before-rollback-active" "$work/state/catalogue/active"
cmp "$work/before-rollback-history" "$work/state/catalogue-history"
assert_selected "$b"
mv "$work/compatible-history" "$work/state/catalogue-history"
printf 'PASS incompatible rollback preserved selection, history and HTTP\n'
# The post-commit sync failure must preserve agreement between history and selection.
export CAT_SYNC_FAIL="$work/home/.local/share/matilda-geo"
if host catalogue-rollback >"$work/error" 2>&1; then exit 1; fi
unset CAT_SYNC_FAIL
assert_selected "$a"
grep -Fq 'Catalogue promoted but state sync failed' "$work/error"
printf 'PASS post-commit failure preserved selection and history agreement\n'

# Lost host state must not turn a running store-backed service into a sample.
mv "$work/state/catalogue-history" "$work/saved-history"
mv "$work/state/catalogue/active" "$work/saved-active"
pid_before=$(cat "$work/runtime/pid")
printf '0' >"$work/reject-inspect"
if host deploy "$CAT_IMAGE" "$CAT_SHA" >"$work/error" 2>&1; then exit 1; fi
[[ $(cat "$work/runtime/pid") == "$pid_before" ]]
grep -Fq 'Cannot read current service metadata' "$work/error"
rm "$work/reject-inspect"
printf 'PASS metadata failure stopped promotion before touching the container\n'
if host deploy "$CAT_IMAGE" "$CAT_SHA" >"$work/error" 2>&1; then exit 1; fi
[[ $(cat "$work/runtime/pid") == "$pid_before" ]]
grep -Fq 'refusing sample fallback' "$work/error"
mv "$work/saved-history" "$work/state/catalogue-history"
mv "$work/saved-active" "$work/state/catalogue/active"
assert_selected "$a"
printf 'PASS lost catalogue state preserved the running store-backed service\n'
