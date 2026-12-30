## ADDED Requirements

### Requirement: Operate a private current catalogue
The service SHALL accept current location manifests only. The full database
SHALL stay outside Git and public demo images. A switch from a legacy release
SHALL select the validated current data on a compatible image before
installing an image that only reads current data.

#### Scenario: Recover across the format boundary
- **WHEN** an operator must restore the legacy selection
- **THEN** the compatible image is restored before the legacy data
- **AND** an incompatible selection fails without replacing the active serving release

#### Scenario: Public demo
- **WHEN** a caller starts the public demo
- **THEN** the embedded example serves the current v1 model without private data
