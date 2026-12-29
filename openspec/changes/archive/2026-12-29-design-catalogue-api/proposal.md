## Why

Applications need to select a place, keep its reference after a rename and
read an administrative hierarchy without losing uncertainty or mixing
catalogue versions. The offline comparisons exercise parts of these tasks
but do not provide an integration contract.

## What Changes

- Define country listing, place lookup, membership, descendants and name search
- Specify matching, ranking, localization and continuation across pages
- Explain which client workflows the proposed contract covers

## Capabilities

### New Capabilities

- `catalogue-api` — Read operations for geographic catalogue clients

## Impact

This is a behavioral design. Transport, authentication, deployment, storage,
external record resolution, proximity search and incremental synchronization
remain open. No running service or migration is introduced.
