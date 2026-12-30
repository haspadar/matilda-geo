## Why

The HTTP service serves an embedded German sample or a validated external
release from a local store, with explicit reload and rollback. The offline
import produces a sample candidate. A maintained nationwide catalogue still
needs qualified inputs and reviewed geographic evidence before publication.
Existing applications need to keep their saved place references and public
addresses when they adopt a maintained catalogue.

## What Changes

- Establish the coverage and compatibility baseline of an existing consumer.
- Extend the identity model and persist dated observations and release history.
- Publish a reproducible pilot release before expanding country coverage.
- Define the target of 224 countries and territories independently of publication and consumer adoption.
- Use Countries States Cities (CSC) for the entire offline candidate. Keep the installed German release separate.
- Compare consumer results in parallel and switch one country at a time.

## Impact

The service owns geographic facts and their provenance. Consumer-specific
URLs, content, ranking and source mappings remain with the consumer.
The current API serves one release through /v1. Germany is the first
pilot, using two dated pairs of GV100AD and GeoNames ADM4 observations and
Destatis change records. The [pilot design](design.md#german-pilot) records
the inventory-based selection, evidence and acceptance gates.

## Import ownership

Retire the separate research workspace. The shared importer must reproduce
the qualified nationwide candidate without a test runner. Preserve the
independent source comparisons, attribution and release verification.
