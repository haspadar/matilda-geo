#!/bin/sh
set -eu

vacuum=${1:?Missing vacuum path}
oasdiff=${2:?Missing oasdiff path}
contract=api/openapi.yaml
temporary=$(mktemp -d)
trap 'rm -rf "$temporary"' EXIT HUP INT TERM
cat > "$temporary/rules.yaml" <<'EOF'
extends: [[spectral:oas, off]]
rules:
  oas3-schema: error
EOF

# Both tools consume the same self-contained contract; disable reference fetching.
validate() {
    "$vacuum" lint --no-banner --details --no-style --no-update-check --remote=false \
        --ruleset "$temporary/rules.yaml" --fail-severity=error "$1"
    # Also reject external references on a first contract, before any comparison.
    "$oasdiff" breaking --allow-external-refs=false --flatten-allof --fail-on ERR "$1" "$1"
}
validate "$contract"

if [ "${GITHUB_ACTIONS:-false}" = true ]; then
    case "${GITHUB_EVENT_NAME:?Missing GitHub event}" in
        pull_request) base=$(jq -er '.pull_request.base.sha' "$GITHUB_EVENT_PATH") ;;
        merge_group) base=$(jq -er '.merge_group.base_sha' "$GITHUB_EVENT_PATH") ;;
        push)
            case "${GITHUB_REF:?Missing GitHub ref}" in
                refs/tags/*) base=$(git rev-parse --verify 'HEAD^1^{commit}') ;;
                refs/heads/main) base=$(jq -er '.before' "$GITHUB_EVENT_PATH") ;;
                *) printf 'Unsupported push ref: %s\n' "$GITHUB_REF" >&2; exit 1 ;;
            esac
            ;;
        *) printf 'Unsupported GitHub event: %s\n' "$GITHUB_EVENT_NAME" >&2; exit 1 ;;
    esac
else
    base=$(git merge-base HEAD refs/remotes/origin/main)
fi

# Resolve an existing commit before deciding whether this is the first contract.
base=$(git rev-parse --verify --end-of-options "$base^{commit}")
entry=$(git ls-tree "$base" -- "$contract")
if [ -z "$entry" ]; then
    printf 'First OpenAPI contract: %s has no %s\n' "$base" "$contract"
    exit 0
fi

git show "$base:$contract" > "$temporary/base.yaml"
validate "$temporary/base.yaml"

# One pre-launch replacement was approved, from d1b8175 to c47cdab. Pin file
# contents, not branch names, so this cannot exempt subsequent API changes.
base_blob=$(git hash-object "$temporary/base.yaml")
current_blob=$(git hash-object "$contract")
if [ "$base_blob" = a172a865c6a9595e001d86ad9873bbbc17cedb7f ] &&
    [ "$current_blob" = e0454c0094df979b8db59555f3d798b4fb34517e ]; then
    result=0
    "$oasdiff" breaking --allow-external-refs=false --flatten-allof --fail-on ERR \
        --format json "$temporary/base.yaml" "$contract" > "$temporary/changes.json" || result=$?
    # Exit 1 is the expected breaking result, never an arbitrary tool failure.
    test "$result" -eq 1
    jq -er 'sort_by(.fingerprint) | .[] | "\(.fingerprint):\(.level)"' \
        "$temporary/changes.json" > "$temporary/actual.txt"
    # The reviewed report contains 37 errors and one warning. Include severity
    # and every fingerprint to reject missing, extra or changed findings.
    cat > "$temporary/expected.txt" <<'EOF'
00a5df07667b:3
077885532df3:3
07dfc21e0a64:3
1c5d013a6e89:3
1d9ff35e49f9:3
24026328e2bc:3
30bc096decd6:3
35d264c21c28:3
3ee2c6bed13b:3
3f5d078254d1:3
45f164049cfb:3
47bdc9f56ada:3
4e7e51642151:2
508df06f9f62:3
54cd06172360:3
65d7c0180722:3
681cdf292f25:3
6f9d4d37d05e:3
7bf0fe2cf0d5:3
906ec3abeef8:3
91c7d76da1d3:3
95433ec75de4:3
9bb4567d5cab:3
a5af4dd0c9ec:3
af4b6e38db21:3
b6a458392fdf:3
bed93383135a:3
bfd811149ee1:3
c4fe04fa379e:3
d332d129f379:3
d724ff74d041:3
de216b0fe593:3
e058c93af5ec:3
e840296e559d:3
eaceb6723573:3
eb6d3cedd9e8:3
ee83e585d9db:3
f2729e2874fc:3
EOF
    diff -u "$temporary/expected.txt" "$temporary/actual.txt"
    printf 'Accepted the exact approved pre-launch OpenAPI replacement\n'
    exit 0
fi
"$oasdiff" breaking --allow-external-refs=false --flatten-allof --fail-on ERR "$temporary/base.yaml" "$contract"
