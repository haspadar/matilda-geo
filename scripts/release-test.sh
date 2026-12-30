#!/usr/bin/env bash
# Exercise local deployment gates without a network or a Docker engine.
set -euo pipefail

runner=${RELEASE_TEST_BASH:-bash}
release=$(cd "$(dirname "$0")" && pwd)/release.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin" "$tmp/deploy"
cp deploy/catalogue-releases.txt "$tmp/deploy/catalogue-releases.txt"
cat >"$tmp/bin/git" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
case "$*" in
    'rev-parse HEAD') printf '%s\n' "$HEAD_SHA" ;;
    'branch --show-current') printf '%s\n' "$BRANCH" ;;
    'status --porcelain')
        if [[ $DIRTY == unavailable ]]; then printf 'Index unreadable\n' >&2; exit 1; fi
        printf '%s' "$DIRTY" ;;
    clone*) printf 'build\n' >>"$BOUNDARY"; exit 86 ;;
    *) printf 'Unexpected git arguments: %s\n' "$*" >&2; exit 99 ;;
esac
FAKE
cat >"$tmp/bin/gh" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 && $3 == --jq ]] || exit 99
case "${2:-}" in
    *'/actions/workflows/checks.yml/runs?'*)
        status=completed conclusion=success
        case "$CHECKS" in
            success) ;;
            failed) conclusion=failure ;;
            pending) status=in_progress ;;
            missing) printf '{"workflow_runs":[]}' | jq -r "$4"; exit ;;
            unavailable) printf 'API unavailable\n' >&2; exit 1 ;;
            *) exit 99 ;;
        esac
        printf '{"workflow_runs":[{"status":"%s","conclusion":"%s","head_sha":"%s"}]}' \
            "$status" "$conclusion" "$CHECK_SHA" | jq -r "$4" ;;
    */git/ref/heads/main) printf '{"object":{"sha":"%s"}}' "$REMOTE_SHA" | jq -r "$4" ;;
    *) printf 'Unexpected gh arguments: %s\n' "$*" >&2; exit 99 ;;
esac
FAKE
cat >"$tmp/bin/ssh" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "${0##*/}" >>"$BOUNDARY"
exit 99
FAKE
cp "$tmp/bin/ssh" "$tmp/bin/docker"
chmod +x "$tmp/bin/"*
export PATH="$tmp/bin:$PATH" BOUNDARY="$tmp/boundary"
export HEAD_SHA=1111111111111111111111111111111111111111
other=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa

# Each row removes one prerequisite from an otherwise valid deployment.
while IFS='|' read -r scenario message; do
    export BRANCH=main DIRTY='' CHECKS=success CHECK_SHA="$HEAD_SHA" REMOTE_SHA="$HEAD_SHA" DEPLOY_HOST=catalogue DEPLOY_PORT=8080 DEPLOY_DOMAIN=
    case "$scenario" in
        failed|pending|missing|unavailable) CHECKS=$scenario ;;
        wrong-check-sha) CHECK_SHA=$other ;;
        wrong-upstream-sha) REMOTE_SHA=$other ;;
        dirty) DIRTY='?? local-data' ;;
        status-error) DIRTY=unavailable ;;
        branch) BRANCH=topic ;;
        invalid-alias) DEPLOY_HOST='catalogue extra' ;;
        valid) ;;
        *) exit 99 ;;
    esac
    : >"$BOUNDARY"
    result=0
    (cd "$tmp" && "$runner" "$release" deploy) >"$tmp/output" 2>&1 || result=$?
    if [[ $scenario == valid ]]; then
        # A positive control proves that the fakes do not reject all inputs.
        [[ $result == 86 && $(cat "$BOUNDARY") == build ]] || {
            printf 'Valid prerequisites did not reach the build gate\n' >&2; exit 1;
        }
    else
        if [[ $result != 1 || -s $BOUNDARY ]] || ! grep -Fxq "$message" "$tmp/output"; then
            printf 'Unexpected result for %s (exit %s)\n' "$scenario" "$result" >&2
            cat "$tmp/output" >&2
            cat "$BOUNDARY" >&2
            exit 1
        fi
    fi
    printf 'PASS %s\n' "$scenario"
done <<'CASES'
failed|Expected successful push checks for the current upstream main revision
pending|Expected successful push checks for the current upstream main revision
missing|Expected successful push checks for the current upstream main revision
unavailable|API unavailable
wrong-check-sha|Expected successful push checks for the current upstream main revision
wrong-upstream-sha|Expected successful push checks for the current upstream main revision
dirty|Clean the checkout before deployment
status-error|Index unreadable
branch|Deploy from main only
invalid-alias|Set DEPLOY_HOST to a single SSH alias
valid|
CASES

# Observe the SSH arguments without reaching a real target.
mkdir "$tmp/scripts"
touch "$tmp/scripts/release-host.sh"
cat >"$tmp/bin/ssh" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$BOUNDARY"
FAKE
(
    cd "$tmp"
    unset DEPLOY_HOST DEPLOY_PORT DEPLOY_DOMAIN
    : >"$BOUNDARY"
    reject() {
        printf '%s\n' "$@" >.env.deploy
        if "$runner" "$release" status >output 2>&1 || [[ -s $BOUNDARY || -e injected ]]; then
            echo 'Unsafe or incomplete deployment target accepted' >&2
            exit 1
        fi
    }
    reject DEPLOY_HOST=catalogue
    reject DEPLOY_PORT=1024
    reject DEPLOY_HOST=catalogue DEPLOY_PORT=1023
    reject DEPLOY_HOST=catalogue DEPLOY_PORT=65536
    reject DEPLOY_HOST=catalogue DEPLOY_PORT=08080
    reject DEPLOY_HOST=catalogue DEPLOY_PORT=8080 DEPLOY_PORT=8081
    reject DEPLOY_HOST=catalogue DEPLOY_PORT=8080 BAD_KEY=x
    reject "DEPLOY_HOST=\$(touch injected)" DEPLOY_PORT=8080
    reject DEPLOY_HOST=catalogue DEPLOY_PORT=8080 DEPLOY_DOMAIN='bad..example'
    printf '# target\r\n\r\nDEPLOY_PORT=1024\r\nDEPLOY_HOST=first\r\nDEPLOY_DOMAIN=geo.example.org' >.env.deploy
    "$runner" "$release" status >output
    grep -Fxq 'Configured endpoint: https://geo.example.org' output
    DEPLOY_HOST=second DEPLOY_PORT=65535 DEPLOY_DOMAIN='' "$runner" "$release" rollback
    "$runner" "$release" history
    diff - "$BOUNDARY" <<'EXPECTED'
-o BatchMode=yes first bash -s -- 1024 status
-o BatchMode=yes second bash -s -- 65535 rollback
-o BatchMode=yes first bash -s -- 1024 history
EXPECTED
    echo 'PASS deployment settings'
)

# The host script needs Bash 4+ and Linux utilities. Exercise its history
# path in CI without a daemon, a network connection or real operator state.
if [[ $OSTYPE == linux* ]]; then
    export HOME="$tmp/home"
    state="$HOME/.local/share/matilda-geo"
    mkdir -p "$state"
    id="sha256:$(printf '%064d' 1)"
    printf '%s\n' "$id" >"$state/history"
    for tool in sudo ss; do cp "$tmp/bin/ssh" "$tmp/bin/$tool"; done
    cat >"$tmp/bin/docker" <<'FAKE'
#!/usr/bin/env bash
[[ $1 == image && $2 == inspect && $3 == sha256:* && -n $HEAD_SHA ]] || exit 1
printf '[{"Config":{"Labels":{"org.opencontainers.image.revision":"%s"}}}]\n' "$HEAD_SHA"
FAKE
    host_script="$(dirname "$release")/release-host.sh"
    [[ $(bash "$host_script" 8080 history) == "$HEAD_SHA $id" ]]
    if HEAD_SHA='' bash "$host_script" 8080 history >"$tmp/report"; then
        echo 'History accepted an unreadable image revision' >&2
        exit 1
    fi
    test ! -s "$tmp/report"
    echo 'PASS history metadata'
fi

# Distribution cannot silently become an unreviewed full import after a typo.
for distribution in tru TRUE yes ''; do
    if task catalogue:import COUNTRY=DE DISTRIBUTION="$distribution" >"$tmp/output" 2>&1; then
        echo 'Invalid distribution flag was accepted' >&2; exit 1
    fi
    grep -Fq 'DISTRIBUTION must be true or false' "$tmp/output"
done
if task catalogue:import COUNTRY=DE DISTRIBUTION=true >"$tmp/output" 2>&1; then
    echo 'Distribution without a pinned snapshot was accepted' >&2; exit 1
fi
grep -Fq 'DISTRIBUTION requires SNAPSHOT_DIR' "$tmp/output"
printf 'PASS strict distribution task flags\n'

# A remote mktemp response remains untrusted until fully validated, even on failure.
cat >"$tmp/bin/go" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
while [[ $1 != -o ]]; do shift; done
cat >"$2" <<'PUBLISHER'
#!/usr/bin/env bash
printf 'artifact' >"$MATILDA_GEO_STORE/$APPROVED_TEST_ID.json.gz"
printf '%s\n' "$APPROVED_TEST_ID"
PUBLISHER
chmod +x "$2"
FAKE
cat >"$tmp/bin/ssh" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$BOUNDARY"
if [[ $* == *'mktemp .local/share/matilda-geo/upload.XXXXXXXXXX' ]]; then
    printf '%s' "$UPLOAD_RESPONSE"
    exit "$UPLOAD_RESULT"
fi
exit 99
FAKE
chmod +x "$tmp/bin/go" "$tmp/bin/ssh"
APPROVED_TEST_ID=$(awk '!/^#/ && NF {print; exit}' deploy/catalogue-releases.txt)
export APPROVED_TEST_ID UPLOAD_RESPONSE UPLOAD_RESULT
for response_case in invalid partial-error; do
    UPLOAD_RESULT=0
    UPLOAD_RESPONSE='; touch injected'
    if [[ $response_case == partial-error ]]; then
        UPLOAD_RESPONSE='.local/share/matilda-geo/upload.0123456789'
        UPLOAD_RESULT=1
    fi
    : >"$BOUNDARY"
    printf '{}' >"$tmp/input.json"
    if (cd "$tmp" && "$runner" "$release" catalogue-deploy "$tmp/input.json") >"$tmp/output" 2>&1; then
        echo 'Invalid upload location was accepted' >&2; exit 1
    fi
    [[ $(wc -l <"$BOUNDARY") -eq 1 ]]
    grep -Fxq -- '-o BatchMode=yes catalogue mktemp .local/share/matilda-geo/upload.XXXXXXXXXX' "$BOUNDARY"
    printf 'PASS upload response %s triggered neither transfer nor removal\n' "$response_case"
done
