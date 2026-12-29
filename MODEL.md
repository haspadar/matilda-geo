# Place identity and administrative history

This model helps developers keep references to a place when its name,
municipal code or administrative membership changes. It applies the
[place identity requirements](openspec/specs/place-identity/spec.md)
to the evidence in [Germany](GERMANY.md) and [the settlement check](SETTLEMENTS.md).
The [API design](INTEGRATION.md) applies these rules to catalogue reads.
Providers, storage and identifier formats remain open.

## Objects and source records

A settlement and an administrative unit have separate identities, even
when they share a name or a source record. A settlement keeps its identity
through a name or membership change. A dissolved municipality retains its
history. Its namesake settlement can continue independently.

Munich illustrates why an external identifier cannot define the object.
Wikidata Q1726 carries both municipal GeoNames ID 6559171 and settlement
ID 2867714. Adding or preferring the settlement identifier does not merge
the two identities or establish a change in municipal status.

For Obergeckler, GeoNames ID 6554480 continued while its municipal code
changed from `07232096` to `07232503`. The documented event dates the new
code and Niedergeckler's incorporation to 1 January 2025. Keep the code
history and event evidence separate from identity. The changed code alone
does not establish a new object or prove continuity. Likewise, a missing
source record does not establish dissolution.

## Claims and their evidence

Keep each external match or administrative claim traceable to its subject,
relationship, target, applicable administrative level, source reference,
observation date and basis. Identify the revision or snapshot used for
each claim. When a publisher replaces files at the same URL, keep a
release identifier or a checksum to distinguish the versions.

Record whether a match is a candidate or
confirmed, and whether the claim has direct evidence or follows by inference.

The regional directory confirms Linda's membership by name. Matching Linda
to GeoNames 2877607 by name, context and coordinates remains a candidate.
Confirmed membership does not confirm that external match. The same limit
applies to Köttendorf's candidate match to GeoNames 2885175.

A merger establishes succession between municipalities. If it does not
name a settlement, deriving that settlement's membership from the merger
is an inference. Linda's membership in Mellingen has separate, direct
regional evidence, so it need not rest on that inference.

## Membership at a level and on a date

A source's direct parent is not necessarily the municipality. Linda's
Wikidata parent remained Mechelroda, while the later path was
Linda → Mechelroda → Mellingen. The district directory lists Linda and
Mechelroda as peers within Mellingen. It does not confirm a subordinate
relationship between them. Preserve the source parent claim separately
from membership at municipal level.

Kiliansroda and Mechelroda ceased to be municipalities on 1 January 2026.
Keep their municipal histories and continuing settlements distinct.
Linda's old municipal membership ends immediately before that date.
Membership in Mellingen includes 1 January. The effective date comes from
regional evidence, not the Wikidata edit or observation date.

Köttendorf is listed in Mellingen on 1 June 2025 and 1 January 2026, but
these observations do not date its admission. Leave the start unknown.
The snapshots alone establish neither continuous membership between those
dates nor membership beyond them. Apply the same rule to unknown end dates.
An observation is not an effective boundary or a promise of continuation.

## Conflicts stay visible

GeoNames retained former municipal codes for Kiliansroda and Mechelroda
after the documented merger. An internally resolvable code is therefore
insufficient evidence of current municipal membership.

When claims disagree, first compare their subject, relationship,
administrative level and applicable date. A source-parent claim and a
municipal-membership claim need not describe the same relationship. If
all four dimensions agree but the claims give incompatible answers,
keep both claims and their evidence. Leave the answer unresolved until
further evidence settles it. A later observation alone cannot do that.
