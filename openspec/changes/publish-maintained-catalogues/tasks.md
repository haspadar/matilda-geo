## 1. Inventory

- [x] 1.1 Measure current coverage by country, place type and language in one read-only snapshot.
- [x] 1.2 Count source links, coordinates, parent gaps, naming collisions and dependent records.
- [x] 1.3 Identify consumer-owned identifiers, addresses, paging behavior and fields that must survive migration.

## 2. Geographic model

- [x] 2.1 Map regions, settlements, municipalities and districts to distinct roles with dated relationships.
- [x] 2.2 Define provenance, precision and missing values for coordinates, localized names and external IDs.
- [x] 2.3 Define compatibility tests for existing reads and any new API fields.

## 3. Storage and releases

- [x] 3.1 Select storage using measured access patterns and release sizes.
- [x] 3.2 Persist observations, stable identities, corrections and immutable release manifests.
- [x] 3.3 Update the catalogue-http sample requirement for both API versions before enabling a maintained release.
- [x] 3.4 Load a validated release into the service and test atomic activation, restart and rollback.

## 4. Import and reconciliation

- [x] 4.1 Assess [source coverage, update cadence and reuse rights](../../specs/source-evaluation/evidence.md) for API responses and exports.
- [x] 4.2 Connect import, matching and validation to release construction. Report ambiguous and missing evidence separately.
- [x] 4.3 Replay a snapshot and simulate partial, corrupt and conflicting inputs without damaging the active release.
- [x] 4.4 Select sources by country in a shared import command and retain independent source comparisons.

## 5. Country pilot

- [x] 5.1 Select a country and reference sources against the inventory and define its [acceptance sample](design.md#german-pilot).
- [x] 5.2 Publish two [dated pilot imports](../../specs/german-import/evidence.md) through the HTTP API and compare IDs, names, geography and page boundaries.
- [x] 5.3 Switch releases between pinned pages on v1 and v2. Continue the pinned release or return 410 version_unavailable.
- [x] 5.4 Exercise rollback and restore before consumer adoption.

## 6. Consumer mapping

- [x] 6.1 Build a private mapping from existing references to catalogue IDs with evidence and review states.
- [x] 6.1a Expand the isolated German pilot to nationwide municipalities and selected populated places. Rebuild the private candidate inventory against the expanded release.
- [x] 6.1b Move nationwide construction into the shared importer, consolidate source comparisons and retire the research directory. Verify output parity, attribution, both dated releases and recovery.
- [x] 6.1c Build a reviewed distribution with source credits and independent data activation and rollback. Verify the selected release and dated reads through the service before consumer matching.
- [ ] 6.2 Resolve namesakes, duplicate nodes, changed parents and distinct geographic roles without automatic name-only matches.
- [ ] 6.3 Verify existing public IDs, slugs, localized names and dependent records against the mapping.

## 7. Cutover

- [ ] 7.1 Compare complete consumer reads in parallel, including empty places, missing IDs and pagination.
- [ ] 7.2 Switch one country with fallback to the previous projection and verify a subsequent update.
- [ ] 7.3 Repeat per country. Retire a legacy import only after dependent readers and recovery have been verified.

## 8. Routine operation

- [ ] 8.1 Configure monthly and on-demand refreshes. Verify unchanged runs, alerts and preservation of the active release. Monitor freshness, coverage changes, conflicts and failed publications.
- [ ] 8.2 Define retention and recovery targets. Rehearse restoring a known release from backup.

## 9. Country and territory coverage

- [x] 9.1 Pin the agreed set of 224 codes and verify country identities against the dated source, including the Hong Kong territory and city distinction.
- [x] 9.1a Pin the primary international source and verify the full offline snapshot against the target list without population filtering.
- [ ] 9.2 Qualify settlement selection and exceptions per code. Check local names, small territories, ambiguous features and evidence for country filters separately.
- [x] 9.3a Build and measure a combined offline candidate through the shared importer. Verify source accounting, attribution, repeatability and German IDs.
- [x] 9.3b Assess reuse, attribution and access obligations for HTTP and exports. Record unresolved conditions.
- [ ] 9.3c Resolve redistribution terms and test the delivery of applicable notices and database access.
- [ ] 9.3d Resolve the release size and memory budget. Verify retained versions and memory during reload.
- [ ] 9.3e Verify country-scoped search and Berlin district exports at the combined cutoff without extending dated claims beyond the evidence.
- [x] 9.3f Prepare search keys per release and measure query cost, load time and peak memory while checking result parity.
- [ ] 9.4 Remove the first-page assumption in deployment health checks. Exercise all pages in v1 and v2, including Germany beyond page one, before promoting and rehearsing rollback.
