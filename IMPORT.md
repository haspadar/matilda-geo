# Importing source records

The importer is still at the design stage. The [import requirements](openspec/changes/design-record-import/specs/record-import/spec.md)
apply the [place identity model](MODEL.md). Providers, storage, identifier
formats and the API remain undecided.

## From an observation to a claim

Identify an observation by its source, exact revision or snapshot, record
locator within that version and observation date. Keep the source reference
and a release identifier or checksum when a URL can serve changing files.
Processing time does not replace the observation date or establish when a
geographic change took effect.

Before matching, check that this provenance is present. Report missing
provenance with the available input location and reason. Derive no claims
from that record. Mark an interrupted load incomplete. A missing record,
including an omission from a complete load, does not retract earlier
evidence or establish dissolution.

| Input case | Decision |
| --- | --- |
| The same observation is retried tomorrow | Keep its original date and conclusions. Do not duplicate claims, matches or conflicts |
| A new snapshot at the same URL repeats the record | Retain both versions, even if the value is unchanged |
| Different content uses the same observation identity | Report an observation collision. Do not replace evidence silently or let arrival order establish either value |
| A record lacks an observation date | Report the rejected input and derive no claim |
| A load ends before all records arrive | Report an incomplete load and retain earlier evidence |

An observation collision concerns the identity of the input evidence.
Retain both variants for review. Reassess earlier conclusions that depend
on the disputed input. Neither variant alone can establish a fact while
the collision remains unresolved.

For each valid observation, consider the object's role before attaching it
to a place. Keep unmatched observations and all plausible candidates with
their reasons. Name, context and coordinates alone do not confirm a match.
Confirmation needs traceable evidence linking that record to that specific
object in the relevant role. Candidate claims do not become established
facts about the candidate place. Record each inference with its supporting
claims and reasoning.

In Munich, the settlement and municipality require separate matching decisions,
even when one source item describes both. In the [settlement check](SETTLEMENTS.md#linking-the-catalogues),
Linda's and Köttendorf's GeoNames links remain candidates. Direct evidence
of membership by name does not confirm those external links.

## Decide whether claims conflict

Compare the subject, relationship, administrative level and applicable
date before reporting a conflict. Preserve each claim's evidence and keep
direct evidence separate from inference. Reversing the input order must
leave the same matching decisions and conflict report.

Linda's recorded parent Mechelroda and documented municipal membership in
Mellingen describe different relationships. Keep both. Their difference
alone is not a municipal conflict. The documented effective date of
1 January 2026 comes from regional evidence, not an edit or import date.

Köttendorf's membership observations on 1 June 2025 and 1 January 2026 do
not establish an admission date or continuous membership between them.
If two observations instead named different municipalities on separate
dates, without evidence covering the intervening period, report a gap in
temporal evidence. Do not invent a transfer date or simultaneous conflict.

### Example of a true conflict report

Everything in the following example is fictional. It illustrates report
content, not a file format or API contract. Assume the evidence confirms
that both records describe the same settlement and give mutually exclusive
municipal memberships on the stated day.

| Report detail | Fictional example |
| --- | --- |
| Subject and role | Example Hamlet, settlement. Both source matches confirmed with evidence in their respective records |
| Relationship and level | Membership at municipal level |
| Proven common date | 1 June 2026. Both records explicitly state membership on this day |
| Alternative A | Example North Municipality, fictional Register A, snapshot `a-1`, record `17`, observed 2 June 2026 |
| Alternative B | Example South Municipality, fictional Directory B, revision `b-4`, record `29`, observed 3 June 2026 |
| Grounds | Each record directly identifies the settlement and its municipality for 1 June. The two memberships cannot both hold |
| Conclusion | Unresolved. Keep both alternatives and their supporting evidence |

Directory B's later observation does not settle this dispute. Swapping the
records leaves the same disputed day, alternatives and unresolved result.
