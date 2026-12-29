## Why

Operators need repeatable releases of the local catalogue on a Linux host
without provisioning the machine or exposing the API to the public network.

## What Changes

- Build and scan a minimal image from the checked main revision
- Transfer it over SSH to an existing Docker engine
- Check authenticated catalogue responses, preserve the previous release and support rollback

## Capabilities

### New Capabilities

- `catalogue-deployment` defines host-local releases and recovery

## Impact

Adds operator tasks and a runbook. No change to HTTP behavior, machine
provisioning or access from outside the host.
