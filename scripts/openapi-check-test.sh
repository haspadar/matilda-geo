#!/bin/sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
vacuum=${1:?Missing absolute vacuum path}
oasdiff=${2:?Missing absolute oasdiff path}
temporary=$(mktemp -d)
trap 'rm -rf "$temporary"' EXIT HUP INT TERM
cd "$temporary"
git init -q
git config user.name 'Contract test'
git config user.email 'contract@example.test'
git config commit.gpgsign false
mkdir api
cat > api/openapi.yaml <<'EOF'
openapi: 3.1.0
info:
  title: Contract control
  description: An isolated compatibility fixture
  version: 1.0.0
paths:
  /v1/items:
    get:
      operationId: listItems
      responses:
        '200':
          description: A page
          content:
            application/json:
              schema:
                allOf:
                  - $ref: '#/components/schemas/Identity'
                  - type: object
                    required: [next_cursor]
                    properties:
                      next_cursor:
                        type: [string, 'null']
components:
  schemas:
    Identity:
      type: object
      required: [name]
      properties:
        name:
          type: string
EOF
git add api/openapi.yaml
git commit -qm 'Record the previous contract'
base=$(git rev-parse HEAD)
git update-ref refs/remotes/origin/main "$base"
git -c commit.gpgsign=false commit --allow-empty -qm 'Record the new revision'
cp api/openapi.yaml "$temporary/original.yaml"
export GITHUB_EVENT_PATH="$temporary/event.json"

check() {
    sh "$root/scripts/openapi-check.sh" "$vacuum" "$oasdiff" > "$temporary/result.log" 2>&1
}
reject() {
    if check; then
        printf 'Expected contract rejection: %s\n' "$1" >&2
        cat "$temporary/result.log" >&2
        exit 1
    fi
    if ! grep -F "$2" "$temporary/result.log" > /dev/null; then
        cat "$temporary/result.log" >&2
        exit 1
    fi
    printf 'Rejected: %s\n' "$1"
}

# Exercise 3.1 nullable types, allOf references and each event's base selection.
for event in local pull_request merge_group push tag; do
    export GITHUB_ACTIONS=true GITHUB_EVENT_NAME="$event" GITHUB_REF=refs/heads/main
    case "$event" in
        local) export GITHUB_ACTIONS=false ;;
        pull_request) jq -n --arg base "$base" '{pull_request:{base:{sha:$base}}}' > "$GITHUB_EVENT_PATH" ;;
        merge_group) jq -n --arg base "$base" '{merge_group:{base_sha:$base}}' > "$GITHUB_EVENT_PATH" ;;
        push) jq -n --arg base "$base" '{before:$base}' > "$GITHUB_EVENT_PATH" ;;
        tag) export GITHUB_EVENT_NAME=push GITHUB_REF=refs/tags/v1.0.0 ;;
    esac
    cp "$temporary/original.yaml" api/openapi.yaml
    if ! check; then cat "$temporary/result.log" >&2; exit 1; fi
    # Drop a required response property from both its declaration and required list.
    awk '/required: \[name\]/ {next} /^        name:/ {getline; next} {print}' \
        "$temporary/original.yaml" > api/openapi.yaml
    reject "$event required response property removal" 'response-required-property-removed'
done

cp "$temporary/original.yaml" api/openapi.yaml
export GITHUB_ACTIONS=true GITHUB_EVENT_NAME=push GITHUB_REF=refs/heads/main
jq -n '{before:"1111111111111111111111111111111111111111"}' > "$GITHUB_EVENT_PATH"
reject 'unavailable base' 'Needed a single revision'

export GITHUB_ACTIONS=false
awk '/\$ref:/ {sub("Identity", "Missing")} {print}' \
    "$temporary/original.yaml" > api/openapi.yaml
reject 'unresolved schema reference' 'Missing'
awk '/\$ref:/ {sub("#/components/schemas/Identity", "https://example.invalid/schema.yaml")} {print}' \
    "$temporary/original.yaml" > api/openapi.yaml
reject 'external schema reference' 'schema.yaml'
awk '/type: object/ {sub("object", "invalid")} {print}' \
    "$temporary/original.yaml" > api/openapi.yaml
reject 'invalid OpenAPI schema type' 'invalid'

# Removing an operation is rejected independently of its response schema.
cp "$temporary/original.yaml" api/openapi.yaml
awk '/^paths:/ {print "paths: {}"; skip=1; next} /^components:/ {skip=0} !skip {print}' \
    "$temporary/original.yaml" > api/openapi.yaml
reject 'operation removal' 'api-path-removed-without-deprecation'
printf 'OpenAPI negative controls passed\n'
