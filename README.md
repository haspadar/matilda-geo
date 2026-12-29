# Matilda Geo

Find places by name and check [which municipality they belonged to on a given date](INTEGRATION.md#catalogue-ids-and-dated-relationships).

[Start the local API](INTEGRATION.md#start-locally), then search for Munich in the same shell.
The examples use `jq` to show the ID, role and localised name.

```sh
curl --fail --silent --show-error \
  -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  'http://127.0.0.1:8080/v2/search?q=munich&lang=de' \
  | jq -r '.items[] | [.id, .role, .display.text] | @tsv'
```

```text
p002	municipality	München
p003	settlement	München
```

The municipality and the settlement have different IDs. Export the municipality
by its stable ID `p002` and request its English name.

```sh
curl --fail --silent --show-error \
  -H "Authorization: Bearer $MATILDA_GEO_TOKEN" \
  'http://127.0.0.1:8080/v2/places/p002/export?lang=en' \
  | jq -r '.items[] | [.id, .role, .display.text] | @tsv'
```

```text
p002	municipality	Munich
```

Export can also return [a city and its districts](INTEGRATION.md#export-a-place-selection)
when the catalogue includes those relationships. The built-in German sample
covers a few places and has no districts.

## How the catalogue works

The Go service needs no database. To use your own data, set `MATILDA_GEO_STORE`
to a local directory and [publish and select a catalogue](DEPLOYMENT.md#operate-a-local-catalogue-store).
Each release starts as a complete [JSON file](internal/release/testdata/first.json)
and is stored as an immutable `.json.gz` file.

At startup the server validates the selected release and builds indexes
for place IDs and administrative links in memory. Requests read that
snapshot without reopening the file.

The service does not fetch updates automatically. To switch versions
without restarting, activate a new release and send `SIGHUP`. If loading
fails, the server keeps serving the previous catalogue.

[Contributing](CONTRIBUTING.md) · [Storage measurements](research/STORAGE.md) · [Deployment](DEPLOYMENT.md)
