## Why

Applications need stable place references when sources disagree or a load
repeats. A candidate match or an incomplete snapshot can otherwise change
what the catalogue says about a place.

## What Changes

- Define how to identify observations and handle retries and incomplete inputs
- Specify the evidence needed to attach a record to an existing place
- Describe how to report incompatible claims and gaps in their dates

## Capabilities

### New Capabilities

- `record-import` — Traceable import, matching and conflict reporting

## Impact

This design applies the existing place identity rules. It leaves providers,
storage, identifier formats and API contracts open. No importer runs yet.
