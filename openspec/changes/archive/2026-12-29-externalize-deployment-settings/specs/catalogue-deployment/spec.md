## ADDED Requirements

### Requirement: Configure deployment targets outside version control

Release tasks SHALL accept DEPLOY_HOST, DEPLOY_PORT and optional DEPLOY_DOMAIN
from an ignored .env.deploy with explicit environment values taking precedence.
The file SHALL be parsed as data. The example SHALL contain no operator settings.
The same image SHALL support multiple loopback ports. Health checks, status,
deployment and rollback SHALL agree on the selected port. Building the image
SHALL work without any target configuration.

#### Scenario: An invalid target is selected

- **WHEN** a target setting is malformed or a required value is missing
- **THEN** the task fails before opening an SSH connection or switching releases

#### Scenario: A deployment uses a non-default port

- **WHEN** the operator deploys to an available configured port
- **THEN** the listener and authenticated probes use that port on loopback
- **AND** the bearer token stays on the host
