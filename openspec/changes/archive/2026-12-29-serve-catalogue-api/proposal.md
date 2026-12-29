## Why

Applications need a working local endpoint to check the catalogue contract
before choosing production storage or migrating references.

## What Changes

- Serve the five catalogue reads over HTTP with JSON on loopback
- Use a mandatory bearer token and bounded, versioned pages
- Publish one embedded German demonstration snapshot with explicit evidence gaps
- Provide verified connection examples

## Capabilities

### New Capabilities

- `catalogue-http` provides a local transport for the existing catalogue API

## Impact

Adds a Go command and Unicode text dependency. Production hosting, remote
transport security, updates and migration remain outside this change.
