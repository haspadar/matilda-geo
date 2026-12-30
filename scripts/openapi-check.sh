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

"$oasdiff" breaking --allow-external-refs=false --flatten-allof --fail-on ERR "$temporary/base.yaml" "$contract"
