# Matilda Geo

Find places by name and browse their current hierarchy.

```sh
docker run --rm -p 127.0.0.1:8080:8080 ghcr.io/haspadar/matilda-geo
```

With Docker running, search the German demo without a token. The query uses curl and jq:

```sh
curl -fsS 'http://127.0.0.1:8080/v1/locations?q=munich&lang=de' \
  | jq -c '.items[] | {id, type, name}'
```

```json
{"id":"p002","type":"municipality","name":"München"}
{"id":"p003","type":"settlement","name":"München"}
```

The municipality and settlement have separate IDs. The demo contains a small German sample; the port is published on host loopback.

The authenticated service reads an operator-selected local catalogue into memory. The reviewed German distribution is separate from the demo. A pinned CSC import covers the [224 target countries and territories](openspec/specs/source-evaluation/coverage.csv), including Germany from CSC; it remains an offline evaluation candidate and is not approved for installation.

Catalogue updates are explicit: publish a release, activate it and send `SIGHUP`. Failed reloads keep the previous catalogue. The server does not fetch live data or require a database.

[Integration and API examples](INTEGRATION.md) · [OpenAPI](api/openapi.yaml) · [Development](CONTRIBUTING.md) · [Import and deployment](DEPLOYMENT.md)
