## Catalogue and consumer boundaries

A consumer's navigation tree can contain a city directly under a country,
a city under another city, or nested regions. Its parent links describe
navigation. An administrative relationship on a date requires independent
evidence. The mapping retains the original role and parent for comparison
even when the geographic interpretation differs.

The catalogue owns place identity, names, geography and the evidence behind
each claim. A consumer owns its public IDs, URL slugs, localized fallback
policy, ranking, content and links to its own sources. Missing links do not
exclude a reference place. An absent coordinate pair represents missing
information. Range checks alone cannot confirm the location.

## Compatibility baseline

A consumer adapter preserves the existing ID order and pagination contract.
A cursor based on the last public ID cannot be replaced with a catalogue
continuation. Compare entire result sets, including the final empty page
where required, across the old and proposed implementations. Compare
localized and default reads separately and check that names never change
public addresses.

## HTTP release selection

With a configured store, both HTTP versions read the selected release.
Without one they serve the embedded German sample. Each request captures
one immutable release. After a reload, a continuation from the previous
release returns `410 version_unavailable`. The client discards the partial
list before restarting. A cursor cannot move between HTTP versions.

## Release gate

For each existing reference, record a verified match, a reviewed exception
or an unresolved case. Name collisions within a country and role require
additional evidence. Unresolved cases block replacement of the affected
references. Track preservation of existing references separately from
coverage against an independent geographic register.

A pilot must exercise a complete import, a second dated update and a
rollback. Recovery must preserve the previous consumer projection even
when a new catalogue release is unavailable.

## German pilot

Germany exercises all four navigation roles in the consumer inventory.
It includes nested regions, cities under other cities, districts without
source links, repeated names under different parents and missing coordinates
and translations. Two nationwide municipal comparisons and dated regional
evidence let us test those risks independently of the consumer's hierarchy.
Keep consumer IDs, addresses, counts and mapping decisions private.

### Reference inputs

Use the [pinned projections](../../../CONTRIBUTING.md#prepare-pinned-german-inputs)
with these evidence cutoffs. The register describes territorial status
on its own date. Use [Destatis events](../../specs/source-evaluation/evidence.md#what-happened-to-the-exceptions)
for effective dates and GeoNames ADM4 for candidate matches.

| Cutoff | GV100AD | GeoNames | Expected comparison |
| --- | --- | --- | --- |
| 2025-03-23 | 2024-12-31 | 2025-03-23 | 10,749 shared, 3 register only, 35 GeoNames only |
| 2026-12-03 | 2026-11-30 | 2026-12-03 | 10,741 shared, 2 register only, 10 GeoNames only |

Require zero ambiguous codes and zero locator collisions for these exact
files. Account for every observation in the reconciliation report. Keep
one-sided records for review. A passing comparison establishes neither
catalogue coverage nor a right to distribute the results.

### Acceptance sample

| Case | Expected result |
| --- | --- |
| Berlin and Munich | Preserve Berlin municipality `11000000` and Munich `09162000` across both snapshots. Keep [Munich's two roles](../../specs/settlement-comparison/evidence.md#linking-the-catalogues) on separate IDs. |
| Bergen | Keep four GV100AD records with the same label distinct (`07134006`, `09189113`, `09577115`, `14523050`). No name-only match may merge them. |
| Hanau and Jahnatal | Report the later register code `06415000` separately from the older GeoNames code `06435014`. Jahnatal `14522275` goes from register only to shared. |
| Obergeckler and Niedergeckler | Check [the 2025-01-01 change](../../specs/source-evaluation/evidence.md#places-and-administrative-units) even though both early snapshots show the old Obergeckler code. Retain the prior evidence and review continuity separately from succession. |
| Burgkirchen | Preserve both GeoNames spellings for `6559172` and their observation dates. The spelling change alone must not allocate a new ID. |
| Mellingen | The later register omits the former Kiliansroda and Mechelroda codes still present in GeoNames. Keep retired municipal IDs readable and separate from settlements. |

Run the [25-place comparison](../../specs/settlement-comparison/evidence.md#expanded-comparison)
at both cutoffs. Reproduce its direct, candidate, unmatched and conditional
difference counts. In the later release, check [Linda and Köttendorf](../../specs/settlement-comparison/evidence.md#regional-evidence)
on 2025-06-01 and 2026-01-01. Linda moves from Mechelroda to Mellingen.
Köttendorf belongs to Mellingen on both dates and has insufficient evidence
on 2025-12-31. Neither directory was available at the earlier cutoff.
Keep source parents and unconfirmed external links separate from membership.

Use the [pinned labels](../../specs/localized-names/spec.md#pinned-name-evidence)
for Russian Munich and English fallback for Linda. For the later Berlin
municipality, compare a v2 subtree export filtered to districts with the
official district list linked from the [load trial](../../specs/catalogue-deployment/measurements.md#german-load-trial).
Require the root and twelve distinct verified districts. A load-test edge
or an administrative code alone cannot establish that link.

### Release acceptance

Before the HTTP trial, obtain a sourced country record and reviewed assignments
for both dates. Preserve the decision evidence alongside each input. The
[isolated HTTP trial](../../specs/german-import/evidence.md)
uses reviewed selections and supplemental dated evidence. The bundled CLI
example uses fictional decisions. Custom configuration mode supplies reviewed
municipal observations. The pinned snapshot mode supplies the nationwide
selection and its supplemental names, districts and dated membership.
Track missing evidence as a blocker for the corresponding checks.

For each release and API version, compare the complete ordered IDs against
the reviewed expectations at `limit=1` and `limit=100`. Include a Bergen
search, an empty result and a confirmed descendants list. Check for omitted
and repeated IDs across pages, [terminal cursors and coverage](../../../INTEGRATION.md#pagination-and-failures).
Verify the same IDs and roles after reload and rollback, accounting for
reviewed changes. Keep trials isolated until [reuse and attribution](../../specs/source-evaluation/evidence.md#reuse-in-api-responses-and-exports)
are resolved for both HTTP responses and exports. Consumer adoption requires
a separate comparison of every saved reference, including places without
source links.

## Geographic facts

The in-memory domain model in `internal/geography` separates a place from
observations about it. One ID identifies one role. A country or territory
can anchor an administrative system. A region can represent a province
or another subdivision at a named level. A settlement represents a populated
place, a municipality a governing unit, and a district a subdivision whose
administrative status needs evidence. These roles impose no fixed hierarchy.

An administrative lookup takes a place ID, system, level, effective date
and release cutoff. A source parent describes the source's hierarchy.
Succession records which object follows a retired one. Neither implies a
transfer of its settlements. Inferred and candidate claims remain distinct
from direct support. A documented interval with no known start cannot
support dates before observation. Its unknown start stays unset. An open
end supports reads only through the cutoff. Two snapshots leave a gap
even if their parents agree.

Names preserve the supplied spelling, language when known, and label or
alias role. An identifier is a string in its publisher's namespace, so
leading zeros survive. A changed code can refer to the same place. A point
is a latitude and longitude pair in WGS84 degrees with a purpose such as a
centroid or administrative seat. Latitude runs from -90 to 90 and longitude
from -180 to 180. Horizontal accuracy in metres is optional. Missing facts
make no assertion and cannot retract earlier evidence.

## Compatibility checks before publication

A new role or level outside the published OpenAPI enums
requires a versioning decision before exposure. Reclassifying a district
as a settlement to fit an existing response would lose its meaning.

| Change | Required check |
| --- | --- |
| New projection of an existing release | Compare all five reads on v1 and v2 for the same IDs, language, filters and date. Preserve role, membership status, ordered IDs, coverage and terminal cursor representation. |
| New catalogue release | Repeat the saved-reference trial across a transfer and a retirement. Check the last old day, first new day and a gap between snapshots. |
| New field | Test known, missing and conflicting evidence against response schemas. Preserve older clients' decoding and distinguish absence from zero. |
| Changed errors or pagination | Check status, media type and machine code, expired and cross-version cursors, and interruption between pinned pages on both HTTP versions. |

The HTTP date parameter continues to select relationships. Display names
come from the selected release. A historical label lookup would need a
separate contract.

## Release storage

Use one gzip-compressed JSON manifest per release and build the read
projection in memory. [Synthetic measurements](../../specs/catalogue-deployment/measurements.md)
show that compression reduces retained history substantially with a small
decode cost. Reads operate on a complete snapshot. A single publisher
can prepare that snapshot offline without coordinating database writes
with HTTP requests. Build a sorted index of normalized labels and aliases before publishing
each in-memory catalogue. Use the same Unicode folding for the query and
index. Search only the matching prefix range, then recover the existing
rank, ID and source-name order. Index data belongs to the release and
never enters the manifest or HTTP response. Broad searches still produce
a full result before pagination.

The r1 identifier contains the SHA-256 digest of the original JSON bytes.
It identifies the exact input, including whitespace, correction history,
source revisions, administrative system and cutoff. A trusted publisher
owns the directory. The digest detects corruption, not an unauthorized
publisher. A hard link installs a new manifest without overwriting an
existing file. The selector changes by atomic rename on the same filesystem.
A directory sync failure after rename leaves the outcome uncertain.

The server validates the selection on startup and on explicit reload.
A single pointer swap publishes a complete reader. Each authenticated
request captures that pointer once. Continuations authenticate the release
ID alongside the HTTP version and query. Only the current release is
served. Older files remain available for explicit rollback.

## Refresh cadence

Start with one monthly check across sources. The
[source assessment](../../specs/source-evaluation/evidence.md#what-each-source-can-establish)
shows that frequent upstream releases can still contain stale municipal
links. Track actual changes and their effective dates to evaluate the
interval after the pilot.

Use a systemd timer and an on-demand Task entry point for the same import.
The proposed window is the first Sunday night of the month. Record check
times outside the release manifest so a poll alone cannot change its r1 ID.

## Nationwide coverage rehearsal

Extend the later reviewed pilot in isolation. Keep its IDs, history and
verified links. Use the November register for current municipalities and
the December GeoNames snapshot for populated places. Preserve distinct
roles even for identical names. Assign new IDs only within this frozen
snapshot. A later import needs an explicit continuity review.

Include PPL, PPLA through PPLA5, PPLC, PPLF and PPLL. Count other P rows
separately. PPLX and ADM5 alone cannot establish administrative districts.
Keep the reviewed Berlin selection. Check the release size and actual API
reads before comparing the same private snapshot. Public distribution,
automatic matching and consumer cutover remain separate decisions.

## Import and verification boundaries

The country adapter owns pinned projections, reviewed evidence and the
construction of dated inputs. The shared import command accepts a snapshot
directory and a new output file as an alternative to the existing sample
and reviewed configuration. Tests exercise those builders and check the
result through the release store and HTTP. They never supply production
code or a prebuilt national manifest. Source comparisons remain available
through a single offline comparison command. Keep active operating procedures
in the guides and historical findings with their OpenSpec evidence.

## Distribution boundary

Keep the complete comparison snapshot isolated. Build a separately pinned distribution from the same projections, omitting regional membership observations whose reuse terms remain unconfirmed. Keep the names and identities and preserve the original dates of evidence. Carry source credits in the manifest so concurrent requests and offline exports retain the credits of their own release.

Approve exact distribution IDs before transport. Keep the read-only store outside the image and serialize code and data promotions. Validate the candidate before activation, check the selected version over HTTP and restore the previous selection on failure. Refuse an incompatible image rollback. The standalone demo retains its bundled sample. Consumer matching remains a separate decision.

## International source

Use [Countries States Cities](../../specs/source-evaluation/evidence.md#international-source)
as the primary international input. Keep complete, versioned source files
outside the repository. Compare the three inputs from one release against
the target list before selecting records. Retain all population values,
including missing values, during acquisition. Population filters apply
downstream. Keep the existing German profile and its IDs. Use GeoNames
for cross-checks and gaps such as Macao, with independent provenance.

The source type can describe a legal municipality, a populated place or
an administrative role. Keep source IDs scoped to the source and entity
type. Differences in spelling or coordinates alone need not block intake.
Review ambiguous identity, role and membership before assigning public IDs.
A missing row in a later snapshot is a reconciliation case, not evidence
of dissolution. Check redistribution terms before promoting any derived
catalogue, including public API responses and exports.

## Country and territory coverage

The [target list](../../specs/source-evaluation/coverage.csv) fixes the catalogue
scope independently of data releases. It covers 224 countries and territories,
including Macao and Hong Kong.
The codes are source keys. XK is a catalogue code, without an assertion of
ISO assignment. A country-level entry may represent a territory.

The [source check](../../specs/source-evaluation/evidence.md#country-and-territory-coverage)
qualifies source identities only. Check settlements independently, including
Hong Kong city, Sha Tin and Tuen Mun. Districts and residential complexes
must not fill a city quota. Preserve small places and unknown population at
import. Review ambiguous types independently of population.
A directory listing alone does not qualify a settlement.
A source country code alone does not establish
dated administrative membership.

Retain the German distribution once, including its existing country ID.
Before a combined release, verify the full country set across cursors and
probe the German ID directly instead of depending on its position on page
one. Test the previous release, the combined candidate and rollback under
the documented size and memory limits. This work can proceed independently
of unresolved consumer references.

## Combined offline candidate

Build one projection from the verified German distribution and the pinned
international snapshot. Use the later cutoff while preserving original
observation dates, German IDs, correction indexes and attribution. Exclude
German CSC rows and non-target codes before mapping other records. Use
stable, distinct ID namespaces for country and city records. Retain the
source name, distinct native alias, coordinates, population and reporting
year where available. Country references are metadata only.

Map city, town, village, capital, settlement and locality rows to candidate
settlements, municipalities to municipalities, and district, borough and
section rows to districts. Hold back other types, including untyped rows
and administrative levels that can denote either a seat or a region.
Account for them in the import report. State rows validate source links.
Use the pinned GeoNames PPLC records for the two namesake cities in HK
and MO and the eleven additional targets with no candidate settlements.
A low population or an existing municipal identity does not disqualify a
separate populated place. Treat zero in the GeoNames extract as unknown. These candidate roles require review before publication.

Validate the complete projection offline. The [release size limits](../../../DEPLOYMENT.md#operate-a-local-catalogue-store)
allow 128 MiB of JSON and a 129 MiB gzip artifact for capacity trials.
Keep the independent deployment allowlist: fitting these limits does not
authorize installing or distributing the candidate. Local `-publish` validates
the artifact without enforcing that allowlist. Measure reloads under the
deployment memory profile before qualifying a larger catalogue.
