# Integrating with matilda-geo

The HTTP API lets applications select places, store catalogue IDs and read
dated administrative relationships. It serves the embedded German sample
`de-demo-1`, with reference date `2026-12-03`. This is not a complete German
or worldwide catalogue. The service does not import live data or persist changes.
Only the embedded catalogue version is available.

## Start locally

Set up Go as described in [Contributing](CONTRIBUTING.md). From the repository
root, build and start the service, then make an authenticated GET request.
The following commands use a POSIX shell and keep the token in one session.

```sh
mkdir -p .reports
go build -o .reports/matilda-geo ./cmd/matilda-geo
export MATILDA_GEO_TOKEN="$(openssl rand -hex 32)"
.reports/matilda-geo &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
```

Wait for `Listening on http://127.0.0.1:8080` before sending the token.
If the port is busy, choose a free port and update the URLs below.

```sh
curl --fail-with-body --silent --show-error \
  -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  'http://127.0.0.1:8080/v1/countries'
```

The response contains `version: "de-demo-1"`, `reference_date: "2026-12-03"`
and Germany (`id: "p001"`, `iso: "DE"`) in `items`.
Keep the process running for the examples below, then stop it
with `kill "$pid"` and clear the trap with `trap - EXIT`.

Without a port setting, the service uses 8080. Set `MATILDA_GEO_PORT` to
change the default, or use `-port 8081` to override it explicitly. Update the
request URLs to match the selected port. For remote deployment settings,
see [Deploying](DEPLOYMENT.md). The service binds only to IPv4
loopback and provides plain HTTP for local use. All endpoints require a
single `Authorization: Bearer <token>` header. Missing or invalid tokens
prevent startup. Tokens must contain 32–128 ASCII letters or digits.
Keep the generated token private.

## Read operations

All paths accept GET at `http://127.0.0.1:8080`, with optional `version=de-demo-1`
and `lang`, a case-insensitive two-letter ASCII
language code. Omitting `version` selects the available version. No other
version is retained.

| Path | Parameters | Result |
| --- | --- | --- |
| `/v1/countries` | `limit`, `cursor` | Active countries |
| `/v1/places/{id}` | Only common parameters | Card including status, history, sources and successors |
| `/v1/search` | Required `q`; optional `role`, `country`, `ancestor`, `date`, `limit`, `cursor` | Active places matching a recorded name prefix |
| `/v1/places/{id}/membership` | Required `level`, `date` | Membership evidence at that level and date |
| `/v1/places/{id}/descendants` | Required `date`; optional `depth`, `limit`, `cursor` | Confirmed descendants, excluding the root |

Dates use `YYYY-MM-DD`. Search defaults to the reference date. Membership
and descendants require an explicit date. Roles are `country`,
`municipality` and `settlement`. Membership levels are `country` and
`municipality`. `country` takes a country catalogue ID, not an ISO code.
`ancestor` takes a country or municipality ID. Both filters follow confirmed
paths on the date, rather than the contextual `country_id` field.
`depth=1` means immediate children. Omit depth for all confirmed descendants.
A supplied depth must be positive.
Place and membership responses contain `version`, `reference_date` and
`data`. Lists contain `version`, `reference_date`, `items`, `complete`,
`coverage_incomplete` and `next_cursor`. Summaries expose `id`, `role` and
`display`, with optional `iso`, `country_id`, confirmed `parents` and search
`matches`. Save opaque catalogue IDs rather than names or external codes.
Retired IDs remain readable and are not redirected to successors.

## Names and sample evidence

```sh
curl --fail-with-body --silent --show-error \
  -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  'http://127.0.0.1:8080/v1/search?q=muen&lang=ru&limit=1'
curl --fail-with-body --silent --show-error \
  -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  'http://127.0.0.1:8080/v1/places/p009/membership?level=municipality&date=2026-01-01'
```

Search returns Munich municipality `p002` displayed as `Мюнхен`, matching
English alias `Muenchen`. The next page contains separate settlement `p003`.
Search trims outer whitespace, normalizes Unicode and ignores case. It does
not generate transliterations, remove accents or correct spelling. Exact
labels rank before exact aliases, then label prefixes and alias prefixes.
ID breaks ties. Each active place appears once with its matching spellings.
`lang` changes display, not matching or ranking. `display.lang` is the actual
language, `requested_lang` records a supplied request, and `fallback` signals
use of the canonical German label. Aliases do not replace missing labels.
Search uses December 2026 names even when `date` scopes older relationships.
See [the offline name trial](research/NAMES.md) for historical name observations.
The membership example confirms Linda in Mellingen (`parent_id: "p004"`)
using direct regional evidence. Status is `confirmed`, `insufficient_evidence`
or `conflict`. Only confirmed results have `parent_id`. Applicable evidence
is in `claims`, while `other_claims` preserves other observations,
source-parent statements and inferences without treating them as proof.
Intervals include `from` and exclude `until`. Without a known start, they do
not prove dates before `observed`. Open-ended intervals stop supporting dates
at the reference date. Snapshots support only their observation date.
Köttendorf (`p010`) is confirmed on `2025-06-01` and `2026-01-01`, but returns
`insufficient_evidence` on `2025-11-01`. Observations do not prove continuity.

`country_id: "p001"` records German sample context, not a confirmed path.
Munich's shared Wikidata item supplies names for both roles but does not
prove municipal membership for settlement `p003`. Country-filtered search
can omit places found without that filter. `/v1/places/p005` returns retired
Mechelroda municipality and successor `p004`. Descendants follow confirmed
links and preserve their parent links. See [the identity model](research/MODEL.md)
for the distinction between identity, observations and effective dates.

## Pagination and failures

`limit` defaults to 20 and accepts 1–100. Copy `next_cursor` into `cursor`
on the same path with all other query parameters unchanged, including
`version`, `lang` and `limit`. Keep omitted parameters omitted. Each opaque
cursor expires after 15 minutes and is invalidated by a service restart.
Restart from the first page with the same version if it remains available.
`complete: true` ends pagination. `coverage_incomplete: true` separately
warns of gaps or disputes. Even complete results cover only this sample.
Never treat a failed page as completion or delete references because of it.

Handler errors are JSON objects such as `{"error":"invalid_request"}`.
| HTTP status | Error codes | Client action |
| --- | --- | --- |
| 400 | `invalid_request`, `invalid_cursor` | Correct input or restart pagination |
| 401 | `unauthorized` | Supply the configured Bearer token |
| 404 | `not_found`, `unknown_place` | Check the path or referenced ID |
| 405 | `method_not_allowed` | Use GET |
| 409 | `hierarchy_cycle` | Treat traversal as failed |
| 410 | `expired_cursor`, `version_unavailable` | Restart pagination or explicitly choose an available version |
| 503 | `temporary_failure` | Retry without treating failure as an empty result |

A restart makes old cursors `invalid_cursor`. Unknown, duplicate or blank
parameters are rejected. Raw queries are limited to 4096 bytes without a
cursor and 4608 with one. Cursors are limited to 512 bytes. The Go HTTP server uses a 16 KiB
header budget with additional parsing space. It may reject oversized or
malformed requests before routing, for example with HTTP 431 and plain text.
API responses use JSON and `Cache-Control: no-store`. The [API requirements](openspec/specs/catalogue-api/spec.md)
define behavior independently of this transport.

## Migrating saved references

Stored IDs survive catalogue changes; labels, status and dated memberships
come from re-reading those IDs. Retirement preserves the original card and
records successors; `unknown_place` is a separate outcome.

A paginated read holds partial results, version and cursor together.
`410 version_unavailable` requires discarding all three, preserving saved
references. A preliminary request without `version` obtains the new version;
the fresh list specifies it from its first page through every continuation.
Another version failure repeats this procedure. Cursors require unchanged
parameters, including whether `version` was supplied.

The trial switches one consumer from a test-only HTTP fixture dated
`2025-06-01` to the real `de-demo-1` handler (`2026-12-03`). Linda retains
ID `p009`: its municipality is `p005` on `2025-12-31` and `p004` on
`2026-01-01`. Municipality `p005` remains readable as retired with successor
`p004`. The restarted list matches a clean read. A separate fictional rename
preserves identity across labels; it does not establish a sample-place rename.

```sh
go test ./internal/api -run '^TestCatalogueMigration$' -count=1
```

The earlier fixture is not a published release. The service retains only
its embedded version; the trial adds no production migration tool or live imports.
