# dependency-updates Specification

## Purpose

Keep dependencies and build tools current through checked pull requests.

## Requirements

### Requirement: Check dependency proposals before merging

The repository SHALL track Go modules, runtime and tool versions, GitHub
Actions pins and the image scanner with Renovate. It SHALL keep linked Go
versions together. Eligible patch, minor, digest and digest pin updates MAY
merge automatically through a pull request after required checks on the
current base. Major upgrades SHALL require separate review.

#### Scenario: An update has no passing check

- **WHEN** a dependency pull request lacks the required successful check
- **THEN** the bot cannot merge it

#### Scenario: A tool version changes

- **WHEN** a supported build tool is updated in its version manifest
- **THEN** the local and CI checks use the updated pin

#### Scenario: An image scanner update is proposed

- **WHEN** a pull request changes the release scanner
- **THEN** the required check scans a built catalogue image using the release scanner
