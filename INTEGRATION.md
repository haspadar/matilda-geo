# Integrating with matilda-geo

The HTTP API lets applications select places, store catalogue IDs and read
dated administrative relationships. Without `MATILDA_GEO_STORE`, it serves the
embedded German sample `de-demo-1`, with reference date `2026-12-03`. This is not
a complete German or worldwide catalogue. With that variable set, it serves the
selected external release. Coverage and reference date depend on its input.
The service does not fetch live data. Operators manage releases through the
[local catalogue store](DEPLOYMENT.md#operate-a-local-catalogue-store).

The [OpenAPI 3.1 contract](api/openapi.yaml) describes all five GET operations,
parameters, response schemas and error codes for `/v1` and `/v2`. The examples
below use v2. Both versions use the same catalogue, filters, ordering and access
policy. The path selects the HTTP version; the `version` query parameter selects
the catalogue version. Unversioned and unsupported paths return 404 without a
redirect after authentication.

## Start locally

[Contributing](CONTRIBUTING.md) lists the required Go version. These POSIX shell
commands build and start the service from the repository root, with the token
kept in one session.

```sh
mkdir -p .reports
go build -o .reports/matilda-geo ./cmd/matilda-geo
export MATILDA_GEO_TOKEN="$(openssl rand -hex 32)"
.reports/matilda-geo &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
```

`Listening on http://127.0.0.1:8080` confirms the service is accepting requests.

```sh
curl --fail-with-body --silent --show-error \
  -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  'http://127.0.0.1:8080/v2/countries'
```

The response contains `version: "de-demo-1"`, `reference_date: "2026-12-03"`
and Germany (`id: "p001"`, `iso: "DE"`) in `items` when `MATILDA_GEO_STORE` is unset.
The final page has
`complete: true` and `next_cursor: null`. The remaining examples use the same
process; `kill "$pid"` stops it and `trap - EXIT` clears the cleanup trap.

Without a port setting, the service uses 8080. Set `MATILDA_GEO_PORT` to
change the default, or use `-port 8081` to override it explicitly; request URLs
must use the selected port. For remote deployment settings,
see [Deploying](DEPLOYMENT.md). The service binds only to IPv4
loopback and provides plain HTTP for local use. Every request, including each
continuation page, requires a single `Authorization: Bearer <token>` header.
A missing or invalid `MATILDA_GEO_TOKEN` prevents startup. Tokens must contain
32–128 ASCII letters or digits and must remain private.

## Catalogue IDs and dated relationships

Catalogue IDs are opaque and remain the references stored by an application.
Names and external codes can change. Retired IDs remain readable and are not
redirected to successors. Omitting `version` selects the active catalogue.
Only the active release is available through HTTP, even when older releases
remain in the operator's store. Each request reads one immutable release.

Search defaults to the reference date. Membership and descendants require an
explicit date. The `country` search filter takes a catalogue ID, not an ISO
code. Country and ancestor filters follow confirmed paths on that date;
the contextual `country_id` field does not prove a relationship.

## Names and sample evidence

These IDs, names and dates describe the embedded sample. An external release
can contain different places and evidence.

```sh
curl --fail-with-body --silent --show-error \
  -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  'http://127.0.0.1:8080/v2/search?q=muen&lang=ru&limit=1'
curl --fail-with-body --silent --show-error \
  -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  'http://127.0.0.1:8080/v2/places/p009/membership?level=municipality&date=2026-01-01'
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
Historical name observations are in [the offline name trial](research/NAMES.md).
The membership example confirms Linda in Mellingen (`parent_id: "p004"`)
using direct regional evidence. Status is `confirmed`, `insufficient_evidence`
or `conflict`. Only confirmed results have `parent_id`; observations and
inferences in `other_claims` do not establish membership. Snapshots support
their observation date only. Observations do not prove continuity.
Country-filtered search can omit places found without that filter.
`/v2/places/p005` returns retired Mechelroda municipality and successor `p004`.
Descendants follow confirmed links and preserve their parent links.
[The identity model](research/MODEL.md) explains observations and effective dates.

## Pagination and failures

`limit` defaults to 20 and accepts 1–100. A continuation uses `next_cursor`
as `cursor` on the same path with all other query parameters unchanged,
including `version`, `lang` and `limit`. Omitted parameters stay omitted.
Cursors cannot be transferred between HTTP versions, operations or queries.
Each cursor expires after 15 minutes. A service restart invalidates existing
cursors with `invalid_cursor`; an expired cursor returns `expired_cursor`.
Either condition requires discarding the partial list and restarting without
a cursor, with the same catalogue version if it remains available.

In store mode, activating and reloading another release makes a continuation
from the previous release return `410 version_unavailable`, including when the
query omitted `version`. The service does not continue against stored historical
releases. The recovery procedure is in [Migrating saved references](#migrating-saved-references).

Countries and descendants are ordered by ID; search uses the ranking above, with ID breaking
ties. Queries against an unchanged release page through a stable result without gaps
or duplicates. On v2, `next_cursor: null` and `complete: true` end pagination;
an empty result has `items: []`. `coverage_incomplete: true` separately warns
of gaps or disputes, even on a final page. Completion does not imply full
geographic coverage. Failed pages do not justify deleting saved IDs.

V2 application errors use `application/problem+json`, for example:

```json
{"type":"about:blank","title":"Bad Request","status":400,"code":"invalid_request"}
```

`title` is the HTTP status text and `status` matches the response status.
Clients distinguish causes by `code`. Invalid input requires correction;
`unauthorized` requires the configured token. `unknown_place` identifies a
missing saved ID. `hierarchy_cycle` means traversal failed; `temporary_failure`
can be retried without treating it as an empty result. Catalogue replacement
is handled below. The OpenAPI contract lists all statuses, codes and limits.

API responses use `Cache-Control: no-store`. The Go HTTP server can reject
oversized or malformed requests before routing, such as HTTP 431 with plain
text; such responses do not follow the application error schema.

## Migrating from v1 to v2

V1 remains supported with the same five operations and behavior. Its application
errors retain `{"error":"invalid_request"}` and its final `next_cursor` remains
an empty string. V2 changes those errors to problem details and the final cursor
to `null`; catalogue IDs, data, filters, status codes and error codes stay the same.

A client switches request paths from `/v1/` to `/v2/`, reads failures from `code`
and accepts `null` at the end of pagination. Any partial v1 list and its cursor
are discarded before starting the v2 list. Saved place IDs remain valid.

## Migrating saved references

A client keeps place IDs across releases and refreshes labels, status and
dated memberships by ID. A retired place remains readable with any known
successors. An unknown ID returns `unknown_place`.

On `410 version_unavailable`, the client discards the partial list, version
and cursor while retaining saved IDs. A request without `version` returns
the available version. The client pins it on the first page of the new list
and every continuation. Adding `version` midway invalidates the cursor.

The migration test starts with simulated HTTP responses dated `2025-06-01`
and switches to the embedded `de-demo-1` handler (`2026-12-03`). Linda keeps
ID `p009` when its municipality changes from `p005` on `2025-12-31` to
`p004` on `2026-01-01`. The retired municipality `p005` lists `p004` as its
successor. A separate fictional example covers a name change.

```sh
go test ./internal/api -run '^TestCatalogueMigration$' -count=1
```
