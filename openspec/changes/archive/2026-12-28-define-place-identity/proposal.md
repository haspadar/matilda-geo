## Why

Applications need to keep references to a settlement when its municipality
changes. A source may reuse one record for several roles or retain an old
municipal code after a merger.

## What Changes

- Define how the catalogue distinguishes objects from source records
- Describe what evidence supports an administrative relationship on a date
- Apply the rules to the German comparison before designing an import

## Capabilities

### New Capabilities

- `place-identity` — Stable geographic identities and dated administrative relationships

## Impact

This design leaves data providers, storage, identifier formats and API
contracts open. It adds no runtime behavior.
