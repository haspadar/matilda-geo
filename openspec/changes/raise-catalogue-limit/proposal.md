## Why

The offline international candidate needs 111,519,112 bytes before
compression. The current 48 MiB limit prevents a full-scale reload trial
with the standard binary.

## What Changes

- Allow 128 MiB of JSON and 129 MiB for a single gzip artifact.
- Test native amd64 reloads and rollback under the existing container budget.
- Keep the deployment allowlist, active data and API unchanged.
