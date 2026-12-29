## Why

Operators need to select a deployment target without embedding their host,
domain or port in the repository or rebuilding the image for each environment.

## What Changes

- Read non-secret target settings from an ignored .env.deploy or the environment.
- Ship a neutral example and use the selected port throughout the release lifecycle.
- Keep the bearer credential on the host and image builds independent of the target.

## Impact

Existing operators migrate the SSH alias from .deploy-host before the next release.
The domain identifies an optional HTTPS endpoint without provisioning DNS or TLS.
