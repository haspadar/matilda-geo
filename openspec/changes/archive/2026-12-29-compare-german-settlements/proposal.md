## Why

The municipal trial cannot tell which populated place a Wikidata item
describes. A municipality and its settlement can share a name, and a
settlement can retain a former municipal code after a transfer.

## What Changes

- Compare German GeoNames populated places with six Wikidata items at two cutoffs
- Separate direct settlement links from name and distance candidates
- Compare recorded codes with dated regional evidence independently of source parents

## Capabilities

### New Capabilities

- `settlement-comparison` — Offline settlement matching and membership checks

## Impact

A separate Go command uses attributed, bundled source projections. The
municipal import, API availability and choice of providers remain unchanged.
