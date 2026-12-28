## Why

The German comparison gives us a baseline for testing the import design
against real records. A shared municipal code can survive a merger in one
source, so applications cannot safely treat it as confirmed identity.

## What Changes

- Run an offline Go trial on German municipal records from two dated sources
- Report candidate codes, gaps and conflicting input with traceable evidence
- Supply a small real sample and repeat both nationwide comparisons

## Capabilities

### New Capabilities

- `german-import` — Offline comparison of one pair of municipal snapshots

## Impact

The trial accepts prepared projections. It makes no persistent changes and
does not determine settlement membership, select providers or expose an API.
