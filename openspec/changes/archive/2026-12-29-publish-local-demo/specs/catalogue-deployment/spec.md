## ADDED Requirements

### Requirement: Distribute a standalone demo

The public container image SHALL start the token-free embedded demo without
configuration. Publication SHALL use a checked main revision, scan the image
and verify sample reads before promotion. The production deployment SHALL
continue to use the protected image. The documented host port SHALL be
published on IPv4 loopback only.

#### Scenario: Start a local container

- **WHEN** a user runs the published demo with the documented port mapping
- **THEN** the first sample request succeeds without a registry login or API token

#### Scenario: Image verification fails

- **WHEN** the image fails scanning or its sample check
- **THEN** the published latest tag remains unchanged
