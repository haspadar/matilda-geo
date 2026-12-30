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
    catalogue-deploy) [[ $# == 3 && $2 =~ ^\.local/share/matilda-geo/upload\.[a-zA-Z0-9]{10}$ && $3 =~ ^r1-[a-f0-9]{64}$ ]] || fail 'Expected catalogue-deploy UPLOAD RELEASE_ID' ;;
    status|rollback|history|catalogue-history|catalogue-rollback) [[ $# == 1 ]] || fail 'Unexpected arguments' ;;
    *) fail 'Expected deploy, status, history or rollback' ;;
esac
for tool in docker jq curl flock openssl ss sudo sync; do command -v "$tool" >/dev/null || fail "Missing $tool"; done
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

store="$state/catalogue"
data_history="$state/catalogue-history"
catalogue_version=''
data_releases=()
is_approved() { [[ $1 =~ ^r1-[a-f0-9]{64}$ && " ${approved[*]-} " == *" $1 "* ]]; }
[[ ! -L $store && ! -L $data_history ]] || fail 'Catalogue state must not be a symlink'
if [[ -e $data_history ]]; then
    [[ -f $data_history ]] || fail 'Catalogue history must be a regular file'
    mapfile -t data_releases <"$data_history"
    (( ${#data_releases[@]} > 0 && ${#data_releases[@]} <= 5 )) || fail 'Invalid catalogue history length'
    seen=' '
    for id in "${data_releases[@]}"; do
        is_approved "$id" && [[ $seen != *" $id "* ]] || fail 'Invalid or unapproved catalogue history entry'
        seen+="$id "
    done
    [[ -f $store/active && ! -L $store/active ]] || fail 'Catalogue selection is missing'
    catalogue_version=$(cat "$store/active")
    [[ $catalogue_version == "${data_releases[0]}" ]] || fail 'Catalogue selection differs from history'
    [[ $(stat -c %a "$store") == 755 && $(stat -c %a "$store/active") == 644 ]] || fail 'Invalid catalogue read permissions'
elif [[ -e $store/active || -L $store/active ]]; then
    fail 'Catalogue selection has no committed history'
fi
if [[ $1 == catalogue-history ]]; then
    if (( ${#data_releases[@]} > 0 )); then printf '%s\n' "${data_releases[@]}"; fi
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
[[ $credential =~ ^MATILDA_GEO_TOKEN=([a-f0-9]{64})$ && $(wc -l <"$credentials") -eq 1 ]] || fail 'Invalid credential format'
token=${BASH_REMATCH[1]}
unset credential
inspect() { docker container inspect "$name"; }
managed() { inspect | jq -e --arg owner "$owner" '.[0].Config.Labels[$owner] == "true"' >/dev/null; }
exists() { docker container inspect "$name" >/dev/null 2>&1; }
health() {
    local info pid listeners code body memory=268435456
    [[ -z $catalogue_version ]] || memory=805306368
    info=$(inspect) || return 1
    jq -e --arg owner "$owner" --arg id "$1" --arg port "$port" --argjson memory "$memory" --arg store "$store" --arg version "$catalogue_version" '.[0] | .State.Running and .Image == $id and
        .State.Health.Status == "healthy" and
        .Config.Labels[$owner] == "true" and .Config.User == "65532:65532" and
        .HostConfig.NetworkMode == "host" and .HostConfig.ReadonlyRootfs and
        .HostConfig.RestartPolicy.Name == "unless-stopped" and
        (.HostConfig.CapDrop | index("ALL") != null) and
        any(.HostConfig.SecurityOpt[]; . == "no-new-privileges" or . == "no-new-privileges:true") and
        .HostConfig.PidsLimit == 64 and .HostConfig.Memory == $memory and
        (if $version != "" then
            (.Config.Env | index("MATILDA_GEO_STORE=/catalogue") != null) and
            (.Config.Env | index("GOMEMLIMIT=480MiB") != null) and
            .HostConfig.MemorySwap == $memory and
            (.Mounts | length == 1) and
            any(.Mounts[]; .Type == "bind" and .Source == $store and .Destination == "/catalogue" and .RW == false)
         else (.Mounts | length == 0) end) and
        .Config.Entrypoint == ["/matilda-geo"] and .Config.Cmd == ["-port", $port]' <<<"$info" >/dev/null || return 1
    pid=$(jq -er '.[0].State.Pid | select(. > 0)' <<<"$info") || return 1
    listeners=$(sudo -n ss -H -ltnp "sport = :$port") || return 1
    [[ $(printf '%s\n' "$listeners" | wc -l) -eq 1 && $listeners == *"127.0.0.1:$port"* && $listeners == *"pid=$pid,"* ]] || return 1
    code=$(curl -q --noproxy '*' -sS --max-time 3 -o /dev/null -w '%{http_code}' "$url") || return 1
    [[ $code == 401 ]] || return 1
    # Read the header from stdin; the credential never becomes a curl argument.
    body=$(printf 'header = "Authorization: Bearer %s"\n' "$token" |
        curl -q --config - --noproxy '*' -fsS --max-time 3 "$url") || return 1
    if [[ -n $catalogue_version ]]; then
        jq -e --arg version "$catalogue_version" '.version == $version and (.items | length > 0)' <<<"$body" >/dev/null || return 1
        # The installed German release and older images list Germany on page one.
        if ! jq -e 'any(.items[]; .iso == "DE" and .id == "de")' <<<"$body" >/dev/null; then
            body=$(printf 'header = "Authorization: Bearer %s"\n' "$token" |
                curl -q --config - --noproxy '*' -fsS --max-time 3 "${url%/countries}/locations/de") || return 1
            jq -e --arg version "$catalogue_version" '.version == $version and .data.id == "de" and .data.iso == "DE"' <<<"$body" >/dev/null || return 1
        fi
    else
        jq -e '.items | type == "array" and any(.[]; .iso == "DE" and (.id == "de" or .id == "p001"))' <<<"$body" >/dev/null || return 1
    fi
    docker exec "$name" /matilda-geo -check >/dev/null
}
ready() {
    local attempt attempts=15
    [[ -z $catalogue_version ]] || attempts=60
    for ((attempt=0; attempt<attempts; attempt++)); do
        if health "$1"; then return 0; fi
        sleep 1
    done
    return 1
}
start() {
    local runtime=(--memory 256m)
    if [[ -n $catalogue_version ]]; then
        runtime=(--memory 768m --memory-swap 768m -e GOMEMLIMIT=480MiB
            -e MATILDA_GEO_STORE=/catalogue --mount "type=bind,src=$store,dst=/catalogue,readonly")
    fi
    docker run -d --name "$name" --label "$owner=true" --network host \
        --read-only --cap-drop ALL --security-opt no-new-privileges \
        --restart unless-stopped --pids-limit 64 "${runtime[@]}" \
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
    printf 'Git SHA: %s\nImage ID: %s\nAnonymous: 401\nCatalogue: %s\n' "$sha" "$1" "${catalogue_version:-embedded-sample}"
}
# Validation runs with the selected image, before stopping or signalling the service.
# The private staging store gives the unchanged CLI its normal owner-only writes.
staging=''
prepare_catalogue() {
    local image=$1 version=$2
    is_approved "$version" || return 1
    [[ -f $store/$version.json.gz && ! -L $store/$version.json.gz && $(stat -c %a "$store/$version.json.gz") == 644 ]] || return 1
    staging=$(mktemp -d "$state/catalogue-stage.XXXXXXXXXX") || return 1
    ln -- "$store/$version.json.gz" "$staging/$version.json.gz" || return 1
    docker run --rm --network none --read-only --cap-drop ALL --security-opt no-new-privileges \
        --memory 768m --memory-swap 768m --pids-limit 64 --user "$(id -u):$(id -g)" \
        -e GOMEMLIMIT=480MiB -e MATILDA_GEO_STORE=/catalogue-stage \
        --mount "type=bind,src=$staging,dst=/catalogue-stage" "$image" -activate "$version" || return 1
    [[ -f $staging/active && ! -L $staging/active && $(cat "$staging/active") == "$version" ]] || return 1
    chmod 644 "$staging/active" || return 1
    sync -f "$staging/active"
}
commit_selection() {
    mv -T -- "$staging/active" "$store/active" && sync -f "$store"
}
clear_stage() {
    if [[ -n $staging ]]; then rm -rf -- "$staging"; staging=''; fi
}

# Listing distinguishes an absent container from a failed inspect. Inspection
# failures must never be treated as permission to initialize a sample service.
known_container=$(docker container ls --all --no-trunc --filter "name=^/$name$" --format '{{.ID}}') || fail 'Cannot list current service containers'
if [[ -n $known_container ]]; then
    current_info=$(inspect) || fail 'Cannot read current service metadata'
    [[ $(jq -er '.[0].Id' <<<"$current_info") == "$known_container" ]] || fail 'Current service changed during preflight'
    jq -e --arg owner "$owner" '.[0].Config.Labels[$owner] == "true"' <<<"$current_info" >/dev/null || fail 'Container name belongs to an unmanaged container'
    store_attached=$(jq -r '.[0] | any(.Mounts[]?; .Destination == "/catalogue") or any(.Config.Env[]?; startswith("MATILDA_GEO_STORE="))' <<<"$current_info") || fail 'Cannot inspect current catalogue configuration'
    if [[ -z $catalogue_version && $store_attached == true ]]; then
        fail 'Store-backed service has lost its catalogue state; refusing sample fallback'
    fi
fi
if [[ $1 == status ]]; then
    (( ${#releases[@]} > 0 )) || fail 'No release history'
    health "${releases[0]}" || fail 'Service health check failed'
    report "${releases[0]}"
    exit 0
fi
if [[ $1 == catalogue-deploy || $1 == catalogue-rollback ]]; then
    (( ${#releases[@]} > 0 )) || fail 'Deploy a service image before installing a catalogue'
    image=${releases[0]}
    image_sha=$(revision "$image") || fail 'Cannot read service revision'
    validate_image "$image" "$image_sha" || fail 'Invalid service image'
    health "$image" || fail 'Service must be healthy before changing data'
    previous=$catalogue_version
    next_data=()
    incoming=''
    installed_new=false
    if [[ $1 == catalogue-deploy ]]; then
        incoming="$state/${2##*/}"
        target_version=$3
        is_approved "$target_version" || fail 'Catalogue release is not approved for distribution'
        [[ -f $incoming && ! -L $incoming && $(stat -c %s "$incoming") -le $((129 << 20)) ]] || fail 'Invalid uploaded catalogue artifact'
        mkdir -p "$store"
        chmod 755 "$store"
        if [[ -e $store/$target_version.json.gz || -L $store/$target_version.json.gz ]]; then
            [[ -f $store/$target_version.json.gz && ! -L $store/$target_version.json.gz ]] || fail 'Invalid retained catalogue artifact'
            cmp -- "$incoming" "$store/$target_version.json.gz" || fail 'Retained catalogue artifact differs from upload'
        else
            chmod 644 "$incoming"
            ln -- "$incoming" "$store/$target_version.json.gz"
            installed_new=true
            sync -f "$store"
        fi
        next_data=("$target_version")
        for id in "${data_releases[@]}"; do
            if [[ $id != "$target_version" && ${#next_data[@]} -lt 5 ]]; then next_data+=("$id"); fi
        done
    else
        (( ${#data_releases[@]} > 1 )) || fail 'No preceding catalogue release'
        next_data=("${data_releases[@]:1}")
        target_version=${next_data[0]}
    fi
    selection_changed=false
    candidate_verified=false
    data_tmp=''
    # shellcheck disable=SC2329 # Invoked by the EXIT trap
    recover_data() {
        local result=$?
        trap - EXIT INT TERM HUP
        if (( result != 0 )) && [[ $selection_changed == true ]]; then
            clear_stage || true
            if [[ -n $previous ]]; then
                catalogue_version=$previous
                if prepare_catalogue "$image" "$previous" && commit_selection && docker kill --signal HUP "$name" >/dev/null && ready "$image"; then
                    printf 'Previous catalogue restored\n' >&2
                else
                    printf 'Previous catalogue could not be restored; inspect selection and service\n' >&2
                fi
            else
                # The only permitted return to the embedded sample is failed first enablement.
                catalogue_version=''
                if mv -T -- "$store/active" "$state/failed-first-selection" && remove && start "$image" && ready "$image"; then
                    printf 'First catalogue installation failed; previous sample service restored\n' >&2
                else
                    printf 'Previous sample service could not be restored\n' >&2
                fi
            fi
        fi
        clear_stage || true
        if [[ $installed_new == true && $candidate_verified == false ]]; then rm -f -- "$store/$target_version.json.gz"; fi
        [[ -z $data_tmp ]] || rm -f -- "$data_tmp"
        [[ -z $incoming ]] || rm -f -- "$incoming"
        exit "$result"
    }
    trap recover_data EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM
    trap 'exit 129' HUP
    prepare_catalogue "$image" "$target_version" || fail 'Catalogue is corrupt or incompatible with the service image'
    candidate_verified=true
    data_tmp=$(mktemp "$state/catalogue-history.XXXXXXXXXX")
    printf '%s\n' "${next_data[@]}" >"$data_tmp"
    sync -f "$data_tmp"
    selection_changed=true
    commit_selection || fail 'Catalogue selection could not be committed'
    catalogue_version=$target_version
    if [[ -z $previous ]]; then
        remove
        start "$image"
    else
        docker kill --signal HUP "$name" >/dev/null
    fi
    ready "$image" || fail 'Selected catalogue failed readiness'
    report "$image"
    trap '' INT TERM HUP
    mv -T -- "$data_tmp" "$data_history"
    # The committed history and selector now agree. A durability failure must not
    # restore only the selector and thereby split the two records.
    selection_changed=false
    data_tmp=''
    sync -f "$state" || fail 'Catalogue promoted but state sync failed; inspect status and history'
    trap - EXIT INT TERM HUP
    clear_stage
    [[ -z $incoming ]] || rm -f -- "$incoming"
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
if [[ -n $catalogue_version ]]; then
    trap clear_stage EXIT
    prepare_catalogue "$target" "$catalogue_version" || fail 'Selected catalogue is incompatible with the requested image'
    clear_stage
    trap - EXIT
fi
# Reject port changes and unrelated listeners before stopping any service.
listeners=$(sudo -n ss -H -ltnp "sport = :$port") || fail 'Cannot inspect listener'
if exists; then
    [[ -n $known_container ]] || fail 'Current service appeared after preflight'
    current_info=$(inspect) || fail 'Cannot reread current service metadata'
    [[ $(jq -er '.[0].Id' <<<"$current_info") == "$known_container" ]] || fail 'Current service changed after preflight'
    jq -e --arg port "$port" '.[0].Config.Cmd == ["-port", $port]' <<<"$current_info" >/dev/null || fail 'Refusing to change the existing service port'
    if [[ -n $listeners ]]; then
        current_pid=$(jq -er '.[0].State.Pid | select(. > 0)' <<<"$current_info") || fail 'Port is occupied'
        [[ $(printf '%s\n' "$listeners" | wc -l) -eq 1 && $listeners == *"127.0.0.1:$port"* && $listeners == *"pid=$current_pid,"* ]] || fail 'Port belongs to another listener'
    fi
else
    [[ -z $known_container ]] || fail 'Current service disappeared after preflight'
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
