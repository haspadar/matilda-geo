## Why

A consumer may need just one city, its districts or an entire country
at one revision. Rebuilding the graph and repeating paged reads for an
unchanging selection makes a small local import depend on unrelated places.

## What Changes

- Add a filtered, single-document export at the release reference date.
- Index the release once and visit only the selected branch.
- Allow districts in exports while preserving the existing five operations.

## Impact

The new operation is additive on v2. Both versions keep their existing
lists and cursor semantics. The experiment uses a local release. It does
not extend the embedded sample or change the default deployment.
