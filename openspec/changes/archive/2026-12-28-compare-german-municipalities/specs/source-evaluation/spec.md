## ADDED Requirements

### Requirement: Compare dated geographic records

A comparison across releases SHALL identify the inputs, observation dates,
matching keys and unresolved cases. It SHALL distinguish settlement identity
from administrative membership.

#### Scenario: An administrative unit changes

- **WHEN** a settlement appears under a different municipality in a later release
- **THEN** the comparison reports the evidence for the change separately from any change to the settlement identifier

#### Scenario: Observations are incomplete

- **WHEN** an input is missing or dates differ
- **THEN** the comparison states which conclusions the observations cannot support
