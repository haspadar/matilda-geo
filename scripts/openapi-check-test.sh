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

# Use the actual approved blobs, without permitting fixture-specific overrides
# in the production gate. Both blobs remain reachable in project history.
git -C "$root" cat-file blob a172a865c6a9595e001d86ad9873bbbc17cedb7f > "$temporary/approved-base.yaml"
git -C "$root" cat-file blob e0454c0094df979b8db59555f3d798b4fb34517e > "$temporary/approved-current.yaml"
cp "$temporary/approved-base.yaml" api/openapi.yaml
git add api/openapi.yaml
git commit -qm 'Record the approved pre-launch baseline'
base=$(git rev-parse HEAD)
git update-ref refs/remotes/origin/main "$base"
git commit --allow-empty -qm 'Compare the approved pre-launch replacement'
for event in local pull_request merge_group push tag; do
    export GITHUB_ACTIONS=true GITHUB_EVENT_NAME="$event" GITHUB_REF=refs/heads/main
    case "$event" in
        local) export GITHUB_ACTIONS=false ;;
        pull_request) jq -n --arg base "$base" '{pull_request:{base:{sha:$base}}}' > "$GITHUB_EVENT_PATH" ;;
        merge_group) jq -n --arg base "$base" '{merge_group:{base_sha:$base}}' > "$GITHUB_EVENT_PATH" ;;
        push) jq -n --arg base "$base" '{before:$base}' > "$GITHUB_EVENT_PATH" ;;
        tag) export GITHUB_EVENT_NAME=push GITHUB_REF=refs/tags/v1.0.0 ;;
    esac
    cp "$temporary/approved-current.yaml" api/openapi.yaml
    if ! check; then cat "$temporary/result.log" >&2; exit 1; fi
    grep -F 'Accepted the exact approved' "$temporary/result.log" > /dev/null
    # Even a description edit changes the approved blob and restores strictness.
    printf '\n# Unapproved contract revision\n' >> api/openapi.yaml
    reject "$event changed approved revision" 'api-path-removed-without-deprecation'
done

export GITHUB_ACTIONS=false
cp "$temporary/approved-current.yaml" api/openapi.yaml
real_oasdiff=$oasdiff
export REAL_OASDIFF="$real_oasdiff"
cat > "$temporary/oasdiff-control" <<'EOF'
#!/bin/sh
set -eu
if [ "$OASDIFF_TEST_MODE" = self-error ]; then
    printf 'Simulated self-validation error\n' >&2
    exit 2
fi
case " $* " in
    *' --format json '*)
        case "$OASDIFF_TEST_MODE" in
            error) printf 'Simulated tool error\n' >&2; exit 2 ;;
            success) printf '[]\n'; exit 0 ;;
            empty) printf '[]\n'; exit 1 ;;
            malformed) printf 'invalid JSON\n'; exit 1 ;;
            missing|extra|severity)
                result=0
                report=$("$REAL_OASDIFF" "$@") || result=$?
                test "$result" -eq 1
                case "$OASDIFF_TEST_MODE" in
                    missing) printf '%s' "$report" | jq '.[1:]' ;;
                    extra) printf '%s' "$report" | jq '. + [.[0]]' ;;
                    severity) printf '%s' "$report" | jq '.[0].level = 2' ;;
                esac
                exit 1
                ;;
        esac
        ;;
esac
exec "$REAL_OASDIFF" "$@"
EOF
chmod +x "$temporary/oasdiff-control"
oasdiff="$temporary/oasdiff-control"
for mode in self-error error success empty malformed missing extra severity; do
    export OASDIFF_TEST_MODE="$mode"
    reject "approved pair with $mode oasdiff result" ''
done
oasdiff=$real_oasdiff

# Changing only the baseline must not qualify for the one-time exception.
cp "$temporary/approved-base.yaml" api/openapi.yaml
printf '\n# Unapproved baseline\n' >> api/openapi.yaml
git add api/openapi.yaml
git commit -qm 'Record a different baseline'
git update-ref refs/remotes/origin/main HEAD
cp "$temporary/approved-current.yaml" api/openapi.yaml
reject 'changed approved baseline' 'api-path-removed-without-deprecation'

# The replacement becomes the ordinary baseline after merge. Future breaking
# changes must fail even though one side is still the approved file.
git add api/openapi.yaml
git commit -qm 'Record the launched contract'
git update-ref refs/remotes/origin/main HEAD
if ! check; then cat "$temporary/result.log" >&2; exit 1; fi
awk '/^  \/v1\/countries:/ {skip=1; next} /^  \/v1\/locations:/ {skip=0} !skip {print}' \
    "$temporary/approved-current.yaml" > api/openapi.yaml
reject 'future operation removal' 'api-path-removed-without-deprecation'
printf 'OpenAPI negative controls passed\n'
