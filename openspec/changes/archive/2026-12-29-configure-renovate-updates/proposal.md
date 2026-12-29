## Why

Pinned build and release tools need regular updates alongside the application
modules. Related version checks must stay consistent so a bot can open a usable PR.

## What Changes

- Configure Renovate for the Go module, toolchain, CI actions and release scanner.
- Let Renovate merge eligible updates only through checked pull requests.
- Use the existing tool version manifests as the source for local checks.

## Impact

The repository needs a Renovate runner and a required GitHub Actions check.
Dependency proposals do not provision hosts or deploy the service.
