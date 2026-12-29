# Examples of place identity and administrative history

These cases help catalogue developers interpret geographic evidence. The
[place identity requirements](../openspec/specs/place-identity/spec.md) define
the rules. The [integration guide](../INTEGRATION.md#names-and-sample-evidence)
shows how to query the embedded demonstration catalogue. Source references
and observation details are in the linked research below.

## Munich: one source item, two geographic roles

Wikidata Q1726 carries GeoNames municipal ID 6559171 and settlement ID
2867714. The settlement identifier was added on 16 October 2026 and preferred
by the December observation. That edit dates a catalogue link, not a change
to Munich's municipal status. The shared Wikidata item describes both roles
without making the municipality and settlement the same catalogue object.
See [the cross-catalogue comparison](SETTLEMENTS.md#linking-the-catalogues).

## Obergeckler: a continuing identifier and a changed code

GeoNames ID 6554480 continued while its municipal code changed from
`07232096` to `07232503`. Destatis event 07/2025/0004-R dates the new code
and Niedergeckler's incorporation to 1 January 2025. The earlier snapshots
both retained the old code despite the intervening event. The event supplies
the effective date that the snapshot comparison alone cannot establish.
See [the German comparison](GERMANY.md#places-and-administrative-units).

## Linda: membership, source parent and external match

Regional evidence dates Linda's membership in Mellingen to 1 January 2026,
when Kiliansroda and Mechelroda ceased to be municipalities. Linda's old
municipal membership excludes that day. Its new membership includes it.
The regional sources establish this date independently of Wikidata edits.

Linda's recorded Wikidata parent remained Mechelroda. The later path was
Linda → Mechelroda → Mellingen, while the district directory listed Linda
and Mechelroda as peers within Mellingen. The two sources describe different
relationships. The directory does not establish a subordinate relationship
between those localities. GeoNames also retained the former municipal codes
after the merger, so their continued resolution did not establish current
membership.

Matching Linda to GeoNames 2877607 by name, context and coordinates remains
a candidate. The regional evidence confirms membership by name without
confirming that external ID. It also avoids relying on a membership inference
from the municipal merger alone. See [the regional evidence](SETTLEMENTS.md#regional-evidence)
and [dated Wikidata observations](SETTLEMENTS.md#wikidata-at-the-two-geonames-observation-dates).

## Köttendorf: observations without an admission date

The district directories list Köttendorf in Mellingen on 1 June 2025 and
1 January 2026. Neither dates its admission, establishes continuous membership
between the observations or supplies evidence for dates beyond them. Its
membership start therefore remains unknown. Matching Köttendorf to GeoNames
2885175 remains a candidate independently of the membership evidence.
See [the regional evidence](SETTLEMENTS.md#regional-evidence) and
[candidate matches](SETTLEMENTS.md#linking-the-catalogues).
