## Why

Reloading a large catalogue keeps the serving snapshot alive while the loader creates temporary copies of the input and its indexes. A simultaneous readiness check builds another snapshot.

## What Changes

- Stream bounded release data and remove redundant projection copies.
- Verify stored content against the version served by the validated live snapshot during readiness checks.
- Qualify a 48 MiB uncompressed input ceiling against a representative large catalogue.

## Impact

The JSON schema, release IDs, stored files and HTTP responses stay compatible. The byte ceiling alone cannot guarantee a memory budget for every distribution of records.
