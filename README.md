# Matilda Geo

Find places by name, look up their local names and check which municipality they belonged to on a given date.

## Quick start

Run the HTTP API with a small German sample. Docker is the only requirement for the server. No token or database is needed.

```sh
docker run --rm -p 127.0.0.1:8080:8080 ghcr.io/haspadar/matilda-geo
```

In another terminal, search for Munich and request German names. The examples use `jq` to show selected fields from the JSON responses.

```sh
curl -fsS 'http://127.0.0.1:8080/v2/search?q=munich&lang=de' \
  | jq -c '.items[] | {id, role, name: .display.text}'
```

```json
{"id":"p002","role":"municipality","name":"München"}
{"id":"p003","role":"settlement","name":"München"}
```

The municipality and the settlement share a name but have distinct IDs. Use the settlement ID to look up its Russian name.

```sh
curl -fsS 'http://127.0.0.1:8080/v2/places/p003?lang=ru' \
  | jq -c '.data | {id, role, name: .display.text}'
```

```json
{"id":"p003","role":"settlement","name":"Мюнхен"}
```

## Export settlements in a municipality

One request returns settlements with confirmed links to Mellingen (`p004`). The sample has unresolved links, so the result flags incomplete coverage.

```sh
curl -fsS 'http://127.0.0.1:8080/v2/places/p004/export?scope=descendants&role=settlement&lang=en' \
  | jq '{coverage_incomplete, settlements: [.items[].display.text]}'
```

```json
{
  "coverage_incomplete": true,
  "settlements": [
    "Mechelroda",
    "Kiliansroda",
    "Linda (Mechelroda)"
  ]
}
```

## API

| GET | Result |
| --- | --- |
| `/v2/countries` | Countries in the catalogue |
| `/v2/search` | Places matching a name or alias |
| `/v2/places/{id}` | Place details and localised name |
| `/v2/places/{id}/membership` | Administrative membership on a date |
| `/v2/places/{id}/descendants` | Confirmed descendants, one page at a time |
| `/v2/places/{id}/export` | A place or a whole selection in one JSON document |

The [integration guide](INTEGRATION.md) covers authentication, stable IDs, dates and pagination. The [OpenAPI contract](api/openapi.yaml) lists parameters and response schemas for v1 and v2.

## How it works

The demo serves only the embedded German sample. It covers a few places and has no districts. The Docker command publishes the port on host loopback. Other containers on the same Docker network may also reach the demo.

The standard server requires a Bearer token. Operators can [deploy the reviewed German catalogue](DEPLOYMENT.md#deploy-a-reviewed-catalogue) independently of the server image; the public demo image always serves the sample.
The reviewed catalogue retains nationwide municipal identities and selected populated places, with Berlin municipality `berlin` and its twelve districts. It omits regional membership evidence whose reuse terms remain unconfirmed. Snapshot dates do not prove continuous membership; [the integration guide](INTEGRATION.md#reviewed-german-catalogue) explains dated searches and coverage.

The server reads a [local catalogue store](DEPLOYMENT.md#operate-a-local-catalogue-store).
Each release starts as a [JSON file](internal/release/testdata/first.json) and is stored as an immutable `.json.gz` file.
At startup the Go server validates the selected release and builds indexes for IDs, normalized names and administrative links in memory. Requests read that snapshot without reopening the file.

Updates are operator-controlled. After activating a release, send `SIGHUP` to reload it. If loading fails, the server keeps serving the previous catalogue.
`task catalogue:import COUNTRY=DE` runs an [offline German sample](DEPLOYMENT.md#import-a-catalogue-candidate). To build the reviewed distribution, supply pinned inputs and `DISTRIBUTION=true` as described in [Deployment](DEPLOYMENT.md#import-a-pinned-german-snapshot). Neither import command publishes or activates data.

## Development

From the repository root with [Go](mise.toml) installed, run the same demo without Docker. Leave `MATILDA_GEO_STORE` and `MATILDA_GEO_TOKEN` unset.

```sh
go run ./cmd/matilda-geo -demo
```

[Contributing](CONTRIBUTING.md) · [Storage measurements](openspec/specs/catalogue-deployment/measurements.md) · [Deployment](DEPLOYMENT.md)
