# Integrating with Matilda Geo

Use the [OpenAPI contract](api/openapi.yaml) for the `/v1/countries`,
`/v1/locations` and `/v1/locations/{id}` GET operations.
The [public demo](README.md) contains Germany, Bavaria and Munich.
The full catalogue is available only through an operator-managed private service.

## Connect and query

Obtain the service base URL and token through a protected channel and set
`MATILDA_GEO_URL` and `MATILDA_GEO_TOKEN` in your environment.
The token is required on every private-service request. For the demo, use
`http://127.0.0.1:8080` and omit the Authorization header.

```fish
curl -fsS -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  "$MATILDA_GEO_URL/v1/locations/csc-27540" \
  | jq -c '.data | {id, type, name, country_id, state_id, parent_id}'
```

```json
{"id":"csc-27540","type":"city","name":"Munich","country_id":"de","state_id":"csc-state-3009","parent_id":"csc-state-3009"}
```

Country IDs are lowercase country codes (`de`), state IDs are `csc-state-<source-id>`,
and place IDs are `csc-<source-id>`. Local additions use `local-` IDs.
A missing ID returns `404 unknown_location`. Map saved German IDs from the previous
source to CSC records before switching a consumer. Names alone are ambiguous.
`country_id` and `state_id` give context; `parent_id` identifies the direct parent.

```fish
curl -fsS -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  "$MATILDA_GEO_URL/v1/locations?q=munich&lang=de"
curl -fsS -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  "$MATILDA_GEO_URL/v1/locations?parent_id=csc-state-3009&type=city"
```

`q` matches prefixes across names, native names, translations and aliases after
Unicode normalization and case folding. It does not remove accents, transliterate
or correct spelling. `lang` selects a translated display name when present,
falling back to the canonical name. It does not change matching or order.
Filters combine by intersection; `parent_id` selects direct children only.
Lists use ascending ID order. Types and optional fields retain available source
values; missing values are omitted. Source coverage is not a guarantee of complete
settlement coverage; Macao has a country record without cities in the pinned input.

Successful full-catalogue reads include `Catalogue-Attribution`. Preserve its
credits, license links and modification notice with derived data. Private access
does not authorize public serving or redistribution; see the
[source terms](openspec/specs/source-evaluation/evidence.md#international-source).

## Pagination and failures

Lists return `version`, `items` and `next_cursor`; details return `version` and
`data`. Empty lists use `items: []`, and the last page has `next_cursor: null`.
`limit` defaults to 20 and accepts 1–100.

Pass `next_cursor` as `cursor` on the same path with all other parameters unchanged,
including omitted parameters. Cursors expire after 15 minutes; restarts invalidate
them. On `invalid_cursor` or `expired_cursor`, discard the partial list and restart.

Each cursor already pins the catalogue version. If the first request omitted
`version`, omit it on subsequent pages too. To pin an independent query, pass
the earlier response's `version` from its first request onward. On
`410 version_unavailable`, discard partial results and restart without `version`.

Application errors use `application/problem+json` with `type`, `title`, `status`
and `code`. Handle `code` rather than matching error text. The
[contract](api/openapi.yaml) defines codes and input limits. Responses use
`Cache-Control: no-store`; malformed HTTP can be rejected before routing with
plain text.
