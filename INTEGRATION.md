# Integrating with Matilda Geo

Read current places, store their IDs and browse direct parent links. The [OpenAPI contract](api/openapi.yaml) defines the three GET operations under `/v1`: countries, locations and location details.

## Start locally

The [Docker demo](README.md) accepts anonymous requests for its embedded German sample. The standard server requires a token, including when serving the sample. From the repository root with [Go installed](CONTRIBUTING.md):

```sh
mkdir -p .reports
go build -o .reports/matilda-geo ./cmd/matilda-geo
```

In a POSIX shell, start the server with a token kept in the same session:

```sh
export MATILDA_GEO_TOKEN="$(openssl rand -hex 32)"
.reports/matilda-geo &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
```

`MATILDA_GEO_PORT` sets the port; `-port` overrides it. The default is 8080 on IPv4 loopback, using plain HTTP. Tokens contain 32–128 ASCII letters or digits. Every standard-server request requires one `Authorization: Bearer <token>` header. A missing or invalid token prevents startup.

Without `MATILDA_GEO_STORE`, the standard server serves the embedded sample. With it, the server reads the active external release. [Deployment](DEPLOYMENT.md) describes release selection and reloads. Coverage depends on that release; the API does not expose historical relationships.

## Query locations

For an authenticated service, set `MATILDA_GEO_URL` to its base URL and obtain `MATILDA_GEO_TOKEN` through a protected channel. For the demo, use `http://127.0.0.1:8080` and omit the Authorization header.

```sh
curl -fsS -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  "$MATILDA_GEO_URL/v1/locations?q=munich&lang=ru" \
  | jq -c '.items[] | {id, type, name}'
```

The demo returns `p002` (municipality) and `p003` (settlement), both named `Мюнхен`. These sample IDs differ from the reviewed German distribution and CSC candidate IDs.

`q` matches name prefixes across names, native names, translations and aliases. Matching normalizes Unicode and ignores case; it does not remove accents, generate transliterations or correct spelling. All lists use ascending ID order. `lang` changes `name` when a translation exists; otherwise the canonical name remains. It does not change matching or ordering.

The location filters `country_id`, `state_id`, `parent_id` and `type` combine by intersection. `parent_id` selects direct children, not all descendants. Types retain source distinctions such as `city`, `town`, `village`, `section` and `state`; `type_local` preserves a source-specific label when available. Available types depend on the release.

## Reviewed German catalogue

The maintained German distribution is separate from the embedded demo and CSC
evaluation candidate. Its country ID is `de` and Berlin municipality is `berlin`.
Municipal identities come from the pinned GV100AD register; selected populated
places and Berlin districts come from GeoNames, with reviewed localized names.
The [source assessment](openspec/specs/source-evaluation/evidence.md#reuse-in-api-responses-and-exports)
records credits and reuse limits. The API exposes its current projection:

```sh
curl -fsS -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  "$MATILDA_GEO_URL/v1/locations/berlin"
curl -fsS -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  "$MATILDA_GEO_URL/v1/locations?parent_id=berlin&type=district"
```

## CSC IDs and Amsterdam

The offline CSC candidate uses lowercase ISO country IDs (`nl`), state IDs `csc-state-<source-id>`, place IDs `csc-<source-id>` and local additions prefixed `local-`. Germany also comes from CSC. IDs identify records; names and translations are not keys. Rebuilds retain these source IDs, but a missing saved ID returns `404 unknown_location`.

These requests describe a separately loaded CSC evaluation catalogue, not the public demo or reviewed German service. The candidate is [not approved for installation](DEPLOYMENT.md#build-an-offline-csc-candidate).

```sh
curl -fsS -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  "$MATILDA_GEO_URL/v1/locations/csc-77340" \
  | jq -c '.data | {id, type, name, country_id, state_id, parent_id}'
```

```json
{"id":"csc-77340","type":"city","name":"Amsterdam","country_id":"nl","state_id":"csc-state-2612","parent_id":"csc-state-2612"}
```

List its direct children:

```sh
curl -fsS -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  "$MATILDA_GEO_URL/v1/locations?parent_id=csc-77340" \
  | jq -c '.items[] | {id, name}'
```

Amsterdam is `csc-77340`. Its children include the bundled local sections and CSC's `csc-77341` (Amsterdam-Zuidoost), with the added alias `Zuidoost`. The [local change file](cmd/catalogue-import/additions.json) is the source for these additions. `country_id` and `state_id` provide context; `parent_id` identifies the immediate parent.

Optional fields include coordinates, population and its year, timezone, native name, translations, aliases and Wikidata ID. Countries can also include ISO codes, flag, capital, currency and phone code. Missing source values are omitted, not synthesized. In the CSC import, translations equal to the canonical name are removed after local changes; a missing translation falls back to `name`.

Successful responses from attributed releases carry `Catalogue-Attribution`. Preserve its source credits, license links and modification notice when redistributing data. The demo omits this header.

## Pagination and failures

List responses contain `version`, `items` and `next_cursor`. Detail responses contain `version` and `data`. Empty lists use `items: []`; the final page has `next_cursor: null`. `limit` defaults to 20 and accepts 1–100.

Continue with `next_cursor` as `cursor` on the same path, keeping all other parameters unchanged, including omitted parameters. Cursors expire after 15 minutes. A restart invalidates them. On `invalid_cursor` or `expired_cursor`, discard the partial list and restart without a cursor.

`version` pins the active catalogue, not the API format. Only the active release is available through HTTP. A reload can make a pinned request or old continuation return `410 version_unavailable`. Discard the partial list and cursor, retain saved IDs, and start again without `version`; pin the returned version from the first request when starting a new paginated list.

Application failures use `application/problem+json`:

```json
{"type":"about:blank","title":"Bad Request","status":400,"code":"invalid_request"}
```

Use `code` to distinguish invalid input, unauthorized access, unknown IDs, unavailable versions and temporary failures. The [contract](api/openapi.yaml) lists all codes and limits. Unsupported paths return 404 after authentication. Responses use `Cache-Control: no-store`. The HTTP server may reject malformed or oversized requests before routing with a plain-text response.
