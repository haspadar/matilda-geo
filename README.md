# Matilda Geo

Find places by name and browse their current hierarchy.

With Docker running, start the public demo:

```fish
docker run --pull=always --rm -p 127.0.0.1:8080:8080 ghcr.io/haspadar/matilda-geo
```

In another terminal, with curl and jq installed:

```fish
curl -fsS 'http://127.0.0.1:8080/v1/locations?q=munich&lang=de' \
  | jq -c '.items[] | {id, type, name}'
```

```json
{"id":"csc-27540","type":"city","name":"München"}
```

[Countries States Cities Database](https://github.com/dr5hn/countries-states-cities-database)
(CSC) supplies the full catalogue, including Germany, for the
[224 target countries and territories](openspec/specs/source-evaluation/coverage.csv).
The hand-written demo contains only Germany → Bavaria → Munich and needs no token.

The full catalogue is installed separately for private use behind Bearer authentication;
it is never included in Git or the public GHCR image. Public serving and redistribution
require a separate review of the [source terms](openspec/specs/source-evaluation/evidence.md#international-source).
The server reads a local catalogue into memory, without a database or live source requests.
Updates are explicit; failed reloads preserve the previous catalogue.

[Integration](INTEGRATION.md) · [OpenAPI](api/openapi.yaml) · [Development](CONTRIBUTING.md) · [Import, deployment and recovery](DEPLOYMENT.md)
