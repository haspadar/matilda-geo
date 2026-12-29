## Why

Trying a sample request currently requires a local Go build and a shared
credential. A disposable container can serve the public sample with one
command while keeping normal catalogue deployments protected.

## What Changes

- Add an explicit token-free demo limited to the embedded German sample.
- Publish a separate checked demo image with a loopback port mapping.
- Show a complete local start, requests and results in the README.

## Impact

The protected service keeps its Bearer requirement and loopback listener.
The demo shares its read operations, schemas and errors except for authentication.
