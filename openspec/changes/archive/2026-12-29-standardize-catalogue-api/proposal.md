## Why

The published v1 API returns single-field JSON errors and a string cursor.
Consumers need a machine-readable contract and a way to adopt problem
details and a nullable final cursor without breaking existing reads.

## What Changes

- Serve the same catalogue through a second major version with RFC 9457 errors.
- Describe both versions in one OpenAPI 3.1 document.
- Verify routes, response shapes and compatibility in the existing checks.

## Impact

Both versions share the embedded sample, access policy and query semantics.
The existing health checks continue to use v1. Retirement of v1 requires a
separate migration decision.
