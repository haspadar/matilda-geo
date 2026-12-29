# matilda-geo

matilda-geo is a geographic reference service written in Go. Applications
use its HTTP API to find places by name, save their IDs and check which
municipality a place belonged to on a given date. A single request can
[export a city and its districts](INTEGRATION.md#export-a-place-selection)
when the catalogue includes those relationships.

[Run the API locally](INTEGRATION.md#start-locally) with the built-in German
sample. It covers a few places and has no districts.

## How the catalogue works

The service needs no database. To use your own data, set `MATILDA_GEO_STORE`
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
