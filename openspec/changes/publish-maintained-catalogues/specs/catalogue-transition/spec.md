## ADDED Requirements

### Requirement: Establish a consumer baseline

Before migration, the assessment SHALL measure country, type, language,
coordinate and source coverage from a consistent dated snapshot. It SHALL
record dependencies and ambiguous identities separately from missing data.
Consumer-specific records and mappings SHALL remain outside public artefacts.

#### Scenario: An existing place has no source link

- **WHEN** a consumer has a place without a recorded source link
- **THEN** the inventory counts the place and reports the missing link without treating the place as invalid

### Requirement: Publish recoverable releases

The service SHALL expose only validated releases with reproducible inputs.
An incomplete import SHALL leave the active release available. A previous
release SHALL be recoverable without renumbering places.

#### Scenario: A refresh fails

- **WHEN** a source import stops before validation completes
- **THEN** clients can still read the previous complete catalogue

#### Scenario: Recover the pilot after switching releases

- **WHEN** the operator reselects and reloads the earlier release
- **THEN** both HTTP versions return its original IDs, roles and dated relationships
- **AND** restoring the pre-rollback selector and manifests into an empty store reproduces the later release without reimport
- **AND** the restored store still supports rollback to the earlier release

### Requirement: Keep a private, versioned reference map

For every saved reference in the pilot country, the consumer SHALL record
one decision per catalogue release against a consistent source snapshot.
Each decision SHALL retain the original reference, navigation role and
parent, candidate IDs and roles, evidence and a review state. Only a
verified match may select a target. Reviewed exceptions and unresolved
references SHALL keep the existing reference without selecting a target.
A pilot assignment SHALL NOT authorize production reads.

#### Scenario: An existing place has no candidate in a release

- **WHEN** a saved reference has no corresponding place in the pilot selection
- **THEN** the map records an unresolved decision with the reason for the gap
- **AND** a later candidate cannot change the earlier decision

#### Scenario: A label matches multiple geographic roles

- **WHEN** a navigation label identifies both a settlement and a municipality
- **THEN** both roles remain visible for review until independent evidence establishes the intended role

#### Scenario: A decision points outside its release

- **WHEN** a candidate ID or role is absent from the specified release
- **THEN** validation rejects the map before it replaces an earlier snapshot

### Requirement: Preserve consumer references during adoption

A country SHALL switch only after comparison of existing and proposed
consumer reads and verification of a fallback. The comparison SHALL account
for saved IDs, public addresses, localized labels, hierarchy, coordinates
and pagination. Unresolved references SHALL remain visible for review.

#### Scenario: Two places share a name

- **WHEN** a stored reference has multiple plausible matches
- **THEN** the consumer retains the existing reference until evidence resolves the match

#### Scenario: A known place has no consumer records

- **WHEN** a known place has no associated content
- **THEN** it remains distinguishable from an unknown place after migration

### Requirement: Retain immutable release inputs

A release SHALL preserve stable identities, dated observations and the
inputs needed to reproduce its public projection. Corrections SHALL create
a distinct release without modifying earlier evidence. Selection SHALL be
atomic and survive restart. A failed validation SHALL leave the previous
selection intact.

#### Scenario: An operator rolls back a correction

- **WHEN** the operator selects an earlier release and restarts the reader
- **THEN** the original facts, identifiers and reference date are available again

#### Scenario: Stored content no longer matches its manifest

- **WHEN** a stored release is truncated or its content changes
- **THEN** activation fails and a running reader keeps its last valid release

#### Scenario: An active country would exceed the health probe budget

- **WHEN** the canonical label, projected language and ISO code together exceed 8,192 UTF-8 bytes for an active country
- **THEN** publication fails before the oversized country page can be selected

#### Scenario: A source uses uppercase language codes

- **WHEN** the input has an English label tagged EN and the client requests en
- **THEN** the projection returns that label without fallback and the original observation retains its source spelling

### Requirement: Refresh maintained catalogues monthly

The importer SHALL check all configured sources once per calendar month,
independently of application deployments. Operators SHALL be able to run
the same refresh on demand through Task. Both paths SHALL use the same
validation and publication rules.

#### Scenario: An operator requests an early refresh

- **WHEN** an operator runs a refresh between monthly checks
- **THEN** the importer checks all configured sources and the next scheduled check stays in place

#### Scenario: The check finds no changes

- **WHEN** a refresh finds no changes to catalogue data or its supporting evidence
- **THEN** the check records its completion without publishing a release or changing the active version

#### Scenario: A refresh needs review

- **WHEN** validation flags a suspicious coverage change or an unresolved conflict that blocks publication
- **THEN** the importer alerts the operator with the reason and keeps the previous release active

### Requirement: Build an offline candidate from reviewed observations

The importer SHALL check both counts and require
evidence for each assignment to a municipality ID.
The review SHALL bind to the exact source, revision, date, locator and record
values. Codes and names alone SHALL NOT confer identity or membership.
The report SHALL retain missing and ambiguous matches separately, with
candidate reasons and collision variants. Only confirmed records SHALL
enter a validated candidate. Selection SHALL remain separate.

#### Scenario: An operator reviews a subset

- **WHEN** a complete comparison has confirmed observations, unreviewed records and competing candidates
- **THEN** the manifest preserves the confirmed observations and the report distinguishes the remaining records without assigning them IDs

#### Scenario: A reviewed record changes

- **WHEN** a review no longer matches its input or a locator has conflicting values
- **THEN** the build fails without producing a candidate or changing the active release

### Requirement: Select import sources by country

The shared command SHALL select one country profile or combined mode
before reading inputs. Adapters SHALL own parsing and identifier rules.
Shared processing SHALL validate and reconcile observations independently
of country. The command SHALL identify samples explicitly and SHALL NOT
fall back to a sample for custom inputs, publish or activate releases.

#### Scenario: An operator chooses combined mode

- **WHEN** the operator supplies the CSC directory
- **THEN** the command requires the German snapshot directory and a new output path and rejects a country selector

#### Scenario: An operator chooses an unsupported country

- **WHEN** a single-country import omits the country, selects an unsupported country or differs from the review country
- **THEN** the command fails without installing a candidate

#### Scenario: Reproduce the German example

- **WHEN** the operator runs the shared import with the bundled DE inputs
- **THEN** the candidate and reconciliation report match the previous offline example byte for byte
- **AND** the original source comparisons remain reproducible independently of the import

### Requirement: Qualify two dated inputs for the country pilot

The first pilot SHALL use Germany and two independently dated pairs of
GV100AD and GeoNames ADM4 observations. The nationwide comparison SHALL
verify the pinned projections and the selected changes in source records.
Shared codes SHALL NOT confirm identity. Pilot acceptance SHALL distinguish
input coverage, reviewed catalogue facts and preservation of consumer
references.

#### Scenario: An input has the expected number of rows but a different name

- **WHEN** a projected file differs from the pinned input despite equal counts
- **THEN** it fails qualification for the reference run

#### Scenario: A municipality changes code

- **WHEN** a register event and a source snapshot disagree about the current code
- **THEN** the pilot checks the event date and preserves each original observation
- **AND** the code change alone neither creates a new place nor proves continuity

#### Scenario: The input comparison passes

- **WHEN** both nationwide comparisons reproduce their expected results
- **THEN** adoption still requires reviewed identities, dated relationships, compatible reads and recovery checks

### Requirement: Compare two isolated pilot releases over HTTP

The pilot SHALL build each release from its qualified nationwide input
and explicitly reviewed sample. Every remaining observation SHALL stay
accounted for outside the published selection. Both API versions SHALL
serve each release from an isolated store without modifying the live service.

#### Scenario: Compare two cutoffs

- **WHEN** each published release is selected and loaded
- **THEN** both HTTP versions return its own version, reviewed IDs, names and dated relationships
- **AND** the same ordered results are obtained at page sizes one and one hundred, including empty results
- **AND** a later observation cannot supply a missing fact to the earlier release

#### Scenario: Compare the Berlin selection

- **WHEN** the later v2 subtree export is filtered to districts
- **THEN** it contains the Berlin municipality and the twelve individually verified districts exactly once

### Requirement: Rehearse nationwide coverage before resolving references

The isolated candidate SHALL account for each current register municipality
and each selected populated place once, preserving reviewed pilot identities
and history without inferring administrative links from proximity or codes.

#### Scenario: Expand the later pilot

- **WHEN** the pinned inputs are expanded and loaded from a fresh release store
- **THEN** both API versions distinguish settlements from municipalities
- **AND** no unreviewed district is added to the Berlin export
- **AND** private candidate decisions refer to this release and leave ambiguous targets unassigned

### Requirement: Reproduce a nationwide candidate through the shared importer

The shared import command SHALL build the pinned nationwide release from
the three source projections without test code, network access or a prior
manifest. It SHALL preserve the bundled sample and custom configuration
modes. Source comparisons SHALL remain independently reproducible.

#### Scenario: An operator provides the qualified snapshot

- **WHEN** the operator selects DE with a snapshot directory and a new output file
- **THEN** the resulting bytes match the independently verified national release
- **AND** the importer neither publishes nor activates the candidate

#### Scenario: An input is invalid

- **WHEN** a projection is missing or altered, modes conflict or the output already exists
- **THEN** the command fails without replacing a file or falling back to the sample

### Requirement: Serve reviewed data independently of application releases

The deployment SHALL accept only approved distribution versions, preserve the active catalogue across compatible image upgrades and support rollback independently of code. The distribution SHALL omit unapproved regional observations and retain all national identities.

#### Scenario: A client saves data

- **WHEN** a client reads an attributed distribution through v1 or v2
- **THEN** each successful catalogue response carries Catalogue-Attribution from the selected snapshot and the v2 export also includes the same attribution in its body

#### Scenario: A promotion fails

- **WHEN** an unapproved, corrupt or incompatible release is proposed or the HTTP selection cannot be confirmed
- **THEN** the deployment rejects it or restores the previous working selection and reports the failure

### Requirement: Limit the maintained catalogue to the agreed coverage

The target for the maintained catalogue SHALL be the exact set of 224 country
and territory codes in `openspec/specs/source-evaluation/coverage.csv`.
Each code SHALL have one distinct country-level identity. New coverage requires
an explicit change to the list. A source refresh SHALL NOT expand it implicitly.

#### Scenario: Assess a proposed release

- **WHEN** a release claims full target coverage
- **THEN** its active country-level identities match the target set exactly, including XK, HK, MO, PF and PR
- **AND** matching the count with a missing, duplicated or substituted code fails qualification
- **AND** the German identities remain stable and searchable across the transition

#### Scenario: Account for Hong Kong

- **WHEN** the service adds Hong Kong
- **THEN** it distinguishes the territory from the populated place with the same name
- **AND** a country record alone does not count as city coverage

#### Scenario: Report progress without changing consumer data

- **WHEN** an input is qualified or a partial catalogue is published
- **THEN** the operator distinguishes target coverage, available source records and the countries and settlements served by the active release
- **AND** adoption by a consumer remains independent of catalogue publication

### Requirement: Qualify the primary international source

The maintained catalogue SHALL use Countries States Cities as its primary
international source. Offline comparison SHALL verify pinned country, state
and city inputs from one release against the agreed coverage without filtering
by population. The German national profile SHALL retain its identifiers.

#### Scenario: Assess a complete snapshot

- **WHEN** an operator compares a verified snapshot
- **THEN** the report accounts for target and out-of-scope city rows separately
- **AND** a target country with no city rows is distinguishable from a missing country
- **AND** source rows do not establish public settlement identities or dated membership

#### Scenario: Reject an incomplete or changed input

- **WHEN** a required input is missing or fails the pinned digest check
- **THEN** comparison fails without reporting success or modifying any served release

### Requirement: Build an isolated international candidate

The shared importer SHALL build a deterministic offline projection from
verified German and CSC inputs, independently of distribution approval.

#### Scenario: Combine source observations

- **WHEN** the operator supplies both pinned inputs and a new output path
- **THEN** the candidate contains exactly one active country for each target code and preserves German identities and observation dates
- **AND** the importer accounts for excluded source rows without applying a population threshold
- **AND** Hong Kong and Macau settlements have separate IDs from their countries
- **AND** source country codes alone create no dated membership claims

#### Scenario: Protect published data

- **WHEN** a combined candidate exceeds the release size limit
- **THEN** the offline file retains the complete selection and the operator sees the size and installation restriction
- **AND** the import neither overwrites an existing output nor changes release limits, approvals or the active catalogue

### Requirement: Prepare name search on catalogue load

Each catalogue SHALL prepare its own immutable lookup for normalized
labels and aliases before serving requests. Search SHALL retain the existing
Unicode matching, role and scope filters, coverage flags and response order.

#### Scenario: An alias and a label match the same prefix

- **WHEN** a query matches several names of an active place
- **THEN** the place appears once at its best rank with matching names in source order
- **AND** equal ranks retain place ID order across page boundaries

#### Scenario: A release changes a spelling

- **WHEN** the server switches catalogues while an earlier request is running
- **THEN** each request uses only names from its captured catalogue
- **AND** neither release gains searchable districts or retired places
