## Why

Selecting a geographic release does not migrate consumer references.
Existing URLs and stored IDs must survive adoption of CSC.

## What Changes

- Verify each saved reference against one catalogue version.
- Compare complete consumer reads and test fallback before switching.
- Keep consumer data and mapping decisions private.
- Qualify future updates and recovery separately from initial selection.
