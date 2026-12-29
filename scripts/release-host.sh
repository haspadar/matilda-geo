#!/usr/bin/env bash
# Run on the Linux Docker host via bash -s -- PORT <command>.
set -euo pipefail
set +x
umask 077

name=matilda-geo
state="$HOME/.local/share/$name"
owner=io.matilda-geo.release
fail() { printf '%s\n' "$*" >&2; exit 1; }
port=${1:-}
[[ $port =~ ^[1-9][0-9]{3,4}$ ]] || fail 'Expected PORT from 1024 to 65535 without leading zeros'
(( port >= 1024 && port <= 65535 )) || fail 'PORT must be from 1024 to 65535'
shift
url="http://127.0.0.1:$port/v1/countries"
case "${1:-}" in
    deploy) [[ $# == 3 && $2 =~ ^sha256:[a-f0-9]{64}$ && $3 =~ ^[a-f0-9]{40}$ ]] || fail 'Expected deploy IMAGE_ID GIT_SHA' ;;
    status|rollback|history) [[ $# == 1 ]] || fail 'Unexpected arguments' ;;
    *) fail 'Expected deploy, status, history or rollback' ;;
esac
for tool in docker jq curl flock openssl ss sudo; do command -v "$tool" >/dev/null || fail "Missing $tool"; done
[[ ! -L $state ]] || fail 'State directory must not be a symlink'
mkdir -p "$state"
chmod 700 "$state"
exec 9>"$state/lock"
flock -w 120 9 || fail 'Another release is running'

image_info() { docker image inspect "$1"; }
revision() { image_info "$1" | jq -er '.[0].Config.Labels["org.opencontainers.image.revision"] | select(test("^[a-f0-9]{40}$"))'; }
validate_image() {
    image_info "$1" | jq -e --arg sha "$2" --arg id "$1" --arg port "$port" '
        length == 1 and .[0].Id == $id and .[0].Os == "linux" and .[0].Architecture == "amd64" and
        .[0].Config.User == "65532:65532" and
        .[0].Config.Entrypoint == ["/matilda-geo"] and
        (.[0].Config.Healthcheck.Test == ["CMD", "/matilda-geo", "-check"] or
         .[0].Config.Healthcheck.Test == ["CMD", "/matilda-geo", "-check", "-port", $port]) and
        .[0].Config.Labels["org.opencontainers.image.revision"] == $sha' >/dev/null
}
release_tag() { printf 'matilda-geo:release-%s\n' "${1#sha256:}"; }
# Content-addressed tags may only refer to their encoded image ID.
check_tag() {
    local found
    if found=$(image_info "$(release_tag "$1")" 2>/dev/null); then
        [[ $(jq -er '.[0].Id' <<<"$found") == "$1" ]] || fail 'Release tag points to another image'
    fi
}
pin() { check_tag "$1"; docker image tag "$1" "$(release_tag "$1")"; }
unpin() { check_tag "$1"; docker image rm "$(release_tag "$1")" >/dev/null; }
releases=()
[[ ! -L $state/history ]] || fail 'History must not be a symlink'
[[ ! -e $state/history || -f $state/history ]] || fail 'History must be a regular file'
if [[ -f $state/history ]]; then
    mapfile -t releases <"$state/history"
    (( ${#releases[@]} > 0 && ${#releases[@]} <= 5 )) || fail 'Invalid history length'
    seen=' '
    for id in "${releases[@]}"; do
        [[ $id =~ ^sha256:[a-f0-9]{64}$ && $seen != *" $id "* ]] || fail 'Invalid history entry'
        seen+="$id "
        check_tag "$id"
    done
fi
print_history() {
    local id sha
    for id in "${releases[@]}"; do
        sha=$(revision "$id") || return 1
        printf '%s %s\n' "$sha" "$id"
    done
}
if [[ $1 == history ]]; then
    print_history || fail 'Cannot read release revision'
    exit 0
fi

credentials="$state/token.env"
[[ ! -L $credentials ]] || fail 'Credential file must not be a symlink'
if [[ ! -e $credentials ]]; then
    [[ $1 == deploy && ${#releases[@]} == 0 ]] || fail 'No credential exists'
    token=$(openssl rand -hex 32)
    (set -C; printf 'MATILDA_GEO_TOKEN=%s\n' "$token" >"$credentials")
fi
[[ -f $credentials && ! -L $credentials ]] || fail 'Invalid credential file'
chmod 600 "$credentials"
IFS= read -r credential <"$credentials"
[[ $credential =~ ^MATILDA_GEO_TOKEN=([a-f0-9]{64})$ && $(wc -l <"$credentials") == 1 ]] || fail 'Invalid credential format'
token=${BASH_REMATCH[1]}
unset credential
inspect() { docker container inspect "$name"; }
managed() { inspect | jq -e --arg owner "$owner" '.[0].Config.Labels[$owner] == "true"' >/dev/null; }
exists() { docker container inspect "$name" >/dev/null 2>&1; }
health() {
    local info pid listeners code body
    info=$(inspect) || return 1
    jq -e --arg owner "$owner" --arg id "$1" --arg port "$port" '.[0] | .State.Running and .Image == $id and
        .State.Health.Status == "healthy" and
        .Config.Labels[$owner] == "true" and .Config.User == "65532:65532" and
        .HostConfig.NetworkMode == "host" and .HostConfig.ReadonlyRootfs and
        .HostConfig.RestartPolicy.Name == "unless-stopped" and
        (.HostConfig.CapDrop | index("ALL") != null) and
        any(.HostConfig.SecurityOpt[]; . == "no-new-privileges" or . == "no-new-privileges:true") and
        .HostConfig.PidsLimit == 64 and .HostConfig.Memory == 268435456 and
        .Config.Entrypoint == ["/matilda-geo"] and .Config.Cmd == ["-port", $port]' <<<"$info" >/dev/null || return 1
    pid=$(jq -er '.[0].State.Pid | select(. > 0)' <<<"$info") || return 1
    listeners=$(sudo -n ss -H -ltnp "sport = :$port") || return 1
    [[ $(printf '%s\n' "$listeners" | wc -l) == 1 && $listeners == *"127.0.0.1:$port"* && $listeners == *"pid=$pid,"* ]] || return 1
    code=$(curl -q --noproxy '*' -sS --max-time 3 -o /dev/null -w '%{http_code}' "$url") || return 1
    [[ $code == 401 ]] || return 1
    # Read the header from stdin; the credential never becomes a curl argument.
    body=$(printf 'header = "Authorization: Bearer %s"\n' "$token" |
        curl -q --config - --noproxy '*' -fsS --max-time 3 "$url") || return 1
    jq -e '.items | type == "array" and any(.[]; .iso == "DE" and .id == "p001")' <<<"$body" >/dev/null
}
ready() {
    local attempt
    for ((attempt=0; attempt<15; attempt++)); do
        if health "$1"; then return 0; fi
        sleep 1
    done
    return 1
}
start() {
    docker run -d --name "$name" --label "$owner=true" --network host \
        --read-only --cap-drop ALL --security-opt no-new-privileges \
        --restart unless-stopped --pids-limit 64 --memory 256m \
        --health-start-period=20s --health-start-interval=1s \
        --env-file "$credentials" -e MATILDA_GEO_PORT="$port" "$1" -port "$port" >/dev/null
}
remove() {
    if exists; then
        managed || fail 'Refusing to remove an unmanaged container'
        docker stop -t 10 "$name" >/dev/null || return 1
        docker rm "$name" >/dev/null || return 1
    fi
}
report() {
    local sha
    sha=$(revision "$1") || return 1
    printf 'Git SHA: %s\nImage ID: %s\nAnonymous: 401\nCatalogue: DE\n' "$sha" "$1"
}
if exists; then managed || fail 'Container name belongs to an unmanaged container'; fi
if [[ $1 == status ]]; then
    (( ${#releases[@]} > 0 )) || fail 'No release history'
    health "${releases[0]}" || fail 'Service health check failed'
    report "${releases[0]}"
    exit 0
fi
if [[ $1 == deploy ]]; then
    target=$2
    validate_image "$target" "$3" || fail 'Image configuration or revision mismatch'
    next=("$target")
    for id in "${releases[@]}"; do
        if [[ $id != "$target" && ${#next[@]} -lt 5 ]]; then next+=("$id"); fi
    done
    if (( ${#releases[@]} > 0 )) && [[ $target == "${releases[0]}" ]] && health "$target"; then
        report "$target"
        exit 0
    fi
else
    (( ${#releases[@]} > 1 )) || fail 'No previous release'
    next=("${releases[@]:1}")
    target=${next[0]}
    target_sha=$(revision "$target") || fail 'Cannot read previous revision'
    validate_image "$target" "$target_sha" || fail 'Invalid previous image'
fi
# Reject port changes and unrelated listeners before stopping any service.
listeners=$(sudo -n ss -H -ltnp "sport = :$port") || fail 'Cannot inspect listener'
if exists; then
    current_info=$(inspect)
    jq -e --arg port "$port" '.[0].Config.Cmd == ["-port", $port]' <<<"$current_info" >/dev/null || fail 'Refusing to change the existing service port'
    if [[ -n $listeners ]]; then
        current_pid=$(jq -er '.[0].State.Pid | select(. > 0)' <<<"$current_info") || fail 'Port is occupied'
        [[ $(printf '%s\n' "$listeners" | wc -l) == 1 && $listeners == *"127.0.0.1:$port"* && $listeners == *"pid=$current_pid,"* ]] || fail 'Port belongs to another listener'
    fi
else
    [[ -z $listeners ]] || fail 'Port is already occupied'
fi
if (( ${#releases[@]} > 0 )); then
    restore_sha=$(revision "${releases[0]}") || fail 'Cannot read recovery revision'
    validate_image "${releases[0]}" "$restore_sha" || fail 'Recovery image is incompatible with the selected port'
fi
# Retain known-good history, including when its current container is missing or broken.
for id in "${releases[@]}"; do pin "$id"; done
pin "$target"
restore=${releases[0]:-}
history_tmp=''
switch_started=false
recover() {
    local result=$?
    trap - EXIT INT TERM HUP
    if (( result != 0 )); then
        if [[ $switch_started == true ]]; then
            if remove; then
                if [[ -n $restore ]]; then
                    if start "$restore" && ready "$restore"; then
                        printf 'Known-good release restored\n' >&2
                    else
                        printf 'Known-good release could not be restored\n' >&2
                    fi
                fi
            else
                printf 'Could not remove failed release\n' >&2
            fi
        fi
        if [[ " ${releases[*]} " != *" $target "* ]]; then unpin "$target" || true; fi
    fi
    if [[ -n $history_tmp ]]; then rm -f -- "$history_tmp" || true; fi
    exit "$result"
}
trap recover EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
history_tmp=$(mktemp "$state/history.XXXXXXXXXX")
switch_started=true
remove
start "$target"
ready "$target" || fail 'Candidate health check failed'
report "$target"
printf '%s\n' "${next[@]}" >"$history_tmp"
# Keep the atomic history commit and trap removal indivisible for handled signals.
trap '' INT TERM HUP
mv -T -- "$history_tmp" "$state/history"
trap - EXIT INT TERM HUP
# History is committed; cleanup failures must not roll back a healthy promotion.
for id in "${releases[@]}"; do
    if [[ " ${next[*]} " != *" $id "* ]]; then
        unpin "$id" || fail 'Release succeeded, but an obsolete tag could not be removed'
    fi
done
