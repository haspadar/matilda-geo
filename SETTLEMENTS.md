# Which municipality does a settlement belong to?

Linda became part of Mellingen on **1 January 2026**. Its direct Wikidata
parent stayed the same. What changed was the administrative status of that
parent, Mechelroda. Taking the first parent as the municipality would have
returned a former municipality.

## Regional evidence

Page 7 of the Weimarer Land district directories shows the membership of
each municipality. Both pages group several municipalities under the
Mellingen administrative association (*Verwaltungsgemeinschaft*). Within
that group, read the municipality (*Gemeinde*) and its localities (*Ortsteile*,
abbreviated OT) separately.

| Place | [1 June 2025][before] | [1 January 2026][after] |
| --- | --- | --- |
| Mellingen | Municipality | Municipality |
| Köttendorf | Part of Mellingen | Part of Mellingen |
| Kiliansroda | Municipality | Part of Mellingen |
| Mechelroda | Municipality | Part of Mellingen |
| Linda | Part of Mechelroda | Part of Mellingen |

The [regional statistics office][stats] dates the dissolution of both
municipalities. The local administration explicitly dates the incorporation
of [Kiliansroda][kil] and [Mechelroda and Linda][lin] to 1 January 2026.
Its [official bulletin][bulletin] lists all four localities under Mellingen.
These sources establish Linda's membership independently of the merger
inference. The directories do not identify GeoNames records or date the
start of Köttendorf's membership.

## Wikidata at the two GeoNames observation dates

Each date links to the last Wikidata revision available by 23:59:59 UTC
that day. The columns show the administrative parent (P131). For Munich,
the table shows the preferred statement and excludes historical parents
whose end dates precede both observations.

| Place and Wikidata item | 23 March 2025 | 3 December 2026 |
| --- | --- | --- |
| Mellingen Q684601 | [Weimarer Land district][m1] | [Weimarer Land district][m2] |
| Köttendorf Q1796772 | [Mellingen][ko1] | [Mellingen][ko2] |
| Kiliansroda Q651648 | [Weimarer Land district][ki1] | [Mellingen][ki2] |
| Mechelroda Q651563 | [Weimarer Land district][me1] | [Mellingen][me2] |
| Linda Q1825828 | [Mechelroda][l1] | [Mechelroda][l2] |
| Munich Q1726 | [Upper Bavaria][mu1] | [Upper Bavaria][mu2] |

For Kiliansroda and Mechelroda, the later revisions date the change of
type (P31) from municipality through 31 December 2025 to locality from
1 January 2026. The replacement P131 statements have no start date.
Editors changed [Kiliansroda's parent][ke] at 18:03 UTC and
[Mechelroda's parent][me] at 18:04 UTC on 1 January. These are edit times.
The effective date comes from the regional evidence.

[An earlier edit that day][le] changed Linda's German Wikipedia link to
*Linda (Mellingen)*. P131 still pointed to Mechelroda. At the second cutoff
the path was Linda → Mechelroda → Mellingen. That path reaches the correct
municipality, but the district directory lists Linda and Mechelroda as
peers. It does not confirm a subordinate relationship between them.

## Linking the catalogues

- In both observations, Mellingen, Kiliansroda and Mechelroda carried
  GeoNames IDs (P1566) for the **administrative units** in the
  [German comparison](GERMANY.md#places-and-administrative-units).
  The latter two also retained their former municipal codes (P439).
  A code on its own does not establish current status.
- Linda and Köttendorf had no P1566 in either revision. Their names,
  regional context and coordinates suggest GeoNames settlements 2877607
  and 2885175 respectively. Their December points were about 326 m and
  144 m apart across sources (great-circle distance using a 6,371 km
  radius). Treat these as candidate matches. The regional evidence
  confirms membership by name, not the external IDs.
- [Bavaria's directory][by] identifies Munich as a district-free city.
  The same Wikidata item carried municipal ID 6559171 at both cutoffs.
  [An edit on 16 October 2026][mue] added settlement ID 2867714, preferred
  by December. ID 3220837 was deprecated at both cutoffs. The addition
  dates a catalogue link, not a change to Munich's municipal status.

For the next design exercise, keep a place's identity separate from its
dated municipal membership. Test whether a proposed match preserves the
object type, the source and the evidence for the effective date. If only
a later observation is available, leave the start date unknown.

## Repeating the check

Use the [Wikidata revisions API][api] with each item ID as `titles`,
`rvstart` set to the UTC cutoff, `rvdir=older`, `rvlimit=1`,
`rvslots=main` and `rvprop=ids|timestamp|content`. Compare P131 and P31,
their ranks and start/end qualifiers (P580 and P582), then check P439,
P1566 and coordinates (P625). Compare the linked edits with their parent
revisions. Two snapshots cannot rule out intervening edits.

[before]: https://weimarerland.de/datei/anzeigen/id/44406%2C31/adressverzeichnis_der_gemeinden_und_st_dten_stand_01.06.2025.pdf#page=7
[after]: https://weimarerland.de/datei/anzeigen/id/50499%2C31/adressverzeichnis_der_gemeinden_und_st_dten_stand_01.01.2026.pdf#page=7
[lin]: https://www.vgem-mellingen.de/verzeichnis/visitenkarte.php?mandat=267814
[stats]: https://statistik.thueringen.de/DatenBank/gebiet3.asp?nr=71056
[kil]: https://www.vgem-mellingen.de/verzeichnis/visitenkarte.php?mandat=270227
[bulletin]: https://www.vgem-mellingen.de/amtsblatt
[by]: https://www.bayernportal.de/dokumente/behoerde/88887100385?localize=false
[api]: https://www.wikidata.org/w/api.php?action=help&modules=query%2Brevisions
[m1]: https://www.wikidata.org/wiki/Special:PermanentLink/2281386165
[m2]: https://www.wikidata.org/wiki/Special:PermanentLink/2569890707
[ko1]: https://www.wikidata.org/wiki/Special:PermanentLink/2206848990
[ko2]: https://www.wikidata.org/wiki/Special:PermanentLink/2569436698
[ki1]: https://www.wikidata.org/wiki/Special:PermanentLink/2281385520
[ki2]: https://www.wikidata.org/wiki/Special:PermanentLink/2550401929
[me1]: https://www.wikidata.org/wiki/Special:PermanentLink/2279268488
[me2]: https://www.wikidata.org/wiki/Special:PermanentLink/2553222873
[l1]: https://www.wikidata.org/wiki/Special:PermanentLink/1930688867
[l2]: https://www.wikidata.org/wiki/Special:PermanentLink/2512526096
[mu1]: https://www.wikidata.org/wiki/Special:PermanentLink/2327715779
[mu2]: https://www.wikidata.org/wiki/Special:PermanentLink/2577495388
[ke]: https://www.wikidata.org/wiki/Special:Diff/2450322403
[me]: https://www.wikidata.org/wiki/Special:Diff/2450322715
[le]: https://www.wikidata.org/wiki/Special:Diff/2450278784
[mue]: https://www.wikidata.org/wiki/Special:Diff/2557692157
