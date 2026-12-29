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

The current HTTP specification requires the embedded German sample.
Before activation, revise that requirement for both HTTP versions together.
Each request reads one immutable release. After a switch, a continuation
pinned to a previous release must either finish against that release or
return `410 version_unavailable`. The client discards the partial list
before restarting. A cursor cannot move between HTTP versions.

## Release gate

For each existing reference, record a verified match, a reviewed exception
or an unresolved case. Name collisions within a country and role require
additional evidence. Unresolved cases block replacement of the affected
references. Track preservation of existing references separately from
coverage against an independent geographic register.

A pilot must exercise a complete import, a second dated update and a
rollback. Recovery must preserve the previous consumer projection even
when a new catalogue release is unavailable.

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

The sample reader stays independent of the new model until release loading
is available. A new role or level outside the published OpenAPI enums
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
projection in memory. [Synthetic measurements](../../../research/STORAGE.md)
show that compression reduces retained history substantially with a small
decode cost. Reads operate on a complete snapshot. A single publisher
can prepare that snapshot offline without coordinating database writes
with HTTP requests. Revisit indexing and memory limits before the pilot,
especially for broad searches that rebuild a full result on each page.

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
[source assessment](../../../research/SOURCES.md#what-each-source-can-establish)
shows that frequent upstream releases can still contain stale municipal
links. Track actual changes and their effective dates to evaluate the
interval after the pilot.

Use a systemd timer and an on-demand Task entry point for the same import.
The proposed window is the first Sunday night of the month. Record check
times outside the release manifest so a poll alone cannot change its r1 ID.
