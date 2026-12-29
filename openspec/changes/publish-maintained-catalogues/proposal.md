## Why

The HTTP service reads a fixed German sample. The offline import experiments
do not yet produce a release that the service can load, update or roll back.
Existing applications need to keep their saved place references and public
addresses when they adopt a maintained catalogue.

## What Changes

- Establish the coverage and compatibility baseline of an existing consumer.
- Extend the identity model and persist dated observations and release history.
- Publish a reproducible pilot release before expanding country coverage.
- Compare consumer results in parallel and switch one country at a time.

## Impact

The service owns geographic facts and their provenance. Consumer-specific
URLs, content, ranking and source mappings remain with the consumer.
The transition preserves both published HTTP versions. Storage technology,
data providers and the first country remain open decisions.
