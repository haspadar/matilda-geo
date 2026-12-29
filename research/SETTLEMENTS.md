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

The [place identity model](MODEL.md) applies these findings to external
matches, dated municipal membership and unknown effective dates.

## Repeating the check

Set up Go as described in [Contributing](../CONTRIBUTING.md), then run from the
repository root.

```sh
go run ./cmd/de-settlements
```

Without arguments, the command compares the original six-item
[source projection](../cmd/de-settlements/sample.json). Both modes run offline
and write JSON to standard output without writing to a database. This settlement trial is separate from the
[municipal code comparison](IMPORT.md), which reads CSV from standard input.

| Cutoff | Direct settlement links | Candidates | Conditional code differences |
| --- | ---: | ---: | ---: |
| 23 March 2025 | 0 | 6 | 0 |
| 3 December 2026 | 1 | 5 | 3 |

The three differences concern Linda, Kiliansroda and Mechelroda. GeoNames
retained their former codes while the January 2026 directory lists all
three under Mellingen. The directory identifies places by name. Matching
those places to GeoNames remains conditional.

### Expanded comparison

```sh
go run ./cmd/de-settlements -expanded
```

This mode combines the original projection with
[19 additional items per cutoff](../cmd/de-settlements/expanded.json).
The 25 places on each date include all 16 state capitals and the nine
populated places under GeoNames municipal codes `16071025`, `16071042`,
`16071038`, `16071055` and `16071056`. Selection uses country `DE`, feature
class `P`, and feature codes `PPLA`/`PPLC` for the capitals. The regional
selection retains every `P` record under the five codes, not just municipal
seats. These rules select the same places at both cutoffs.

| Cutoff | Direct settlement links | Candidates | Unmatched items | Conditional code differences |
| --- | ---: | ---: | ---: | ---: |
| 23 March 2025 | 9 | 15 | 1 | 0 |
| 3 December 2026 | 11 | 14 | 0 | 4 |

The later conditional differences concern Linda, Kiliansroda, Mechelroda
and Kleinschwabhausen. The January 2026 directory places Kleinschwabhausen
in Großschwabhausen. [The local administration][klein] dates the transfer
to 1 January 2026. GeoNames retains its former code `16071042`.
The candidate link remains conditional despite that membership evidence.

At the first cutoff, [Mainz](https://www.wikidata.org/wiki/Special:PermanentLink/2325065189)
links only to an administrative unit. The nearest namesake is 1,741 m away,
outside the candidate radius. At the second
cutoff a [direct settlement link](https://www.wikidata.org/wiki/Special:PermanentLink/2577498406)
qualifies despite a distance of 2,010 m.

For [Kiel](https://www.wikidata.org/wiki/Special:PermanentLink/2577498709),
link 2891122 is deprecated. The same record qualifies independently as a
candidate at both cutoffs because its name matches and it is 370 m away.
This selection cannot establish nationwide match rates or source accuracy.

### Prepare the projection again

Use the two GeoNames Parquet files and the corresponding GV100AD releases
in [Input versions and credits](GERMANY.md#input-versions-and-credits).
Verify their SHA-256 digests before projecting data. The bundled snapshot
`digest` identifies its GeoNames Parquet input, not the projection itself.

Use the [Wikidata revisions API][api] with each item ID as `titles`,
`rvstart` set to the UTC cutoff, `rvdir=older`, `rvlimit=1`,
`rvslots=main` and `rvprop=ids|timestamp|content`. Compare P131 and P31,
their ranks and start/end qualifiers (P580 and P582), then check P439,
P1566 and coordinates (P625). Compare the linked edits with their parent
revisions. The twelve pinned revisions are linked in the table above.
Two snapshots cannot rule out intervening edits.

Repeat these steps for each cutoff.

1. Retain the six items' IDs, revision IDs, German display labels, coordinates
   from P625 and all P1566 IDs with their ranks. Project P131 as in the table
   above, including the preferred contemporary parent for Munich
2. Build each item's `names` from its distinct German and English labels.
   For Linda only, manually use `Linda` instead of `Linda (Mechelroda)`.
   This is a sample-specific choice, not a general rule for removing qualifiers
3. Filter GeoNames column `8` to `DE` and column `6` to class `P`. Keep every
   row whose primary name in column `1` exactly matches any projected name,
   including distant namesakes. Also retain every target of the projected
   P1566 links, including administrative records and deprecated links
4. Project GeoNames ID (`0`), name (`1`), latitude (`4`), longitude (`5`)
   and municipal code (`13`). For `class`, use `P` for populated places
   and the feature code (`7`) for the administrative targets. Keep codes
   as text so their leading zeros survive
5. Manually associate names on page 7 of the two district directories with
   the items by name and regional context. Record each directory's own date
   and source URL. Resolve the municipality names against the corresponding
   GV100AD release to obtain their municipal codes. The earlier directory
   is dated 1 June 2025, later than the first GeoNames cutoff
6. Fill `effective` and its `evidence` only where the transition sources
   cited above document the effective date. Leave them empty for directory
   observations alone. Munich has no directory entry in this projection

For expanded mode, retain the original six projections and prepare the
19 additional items at each cutoff as follows.

1. Apply the selection above to each GeoNames input. Identify Wikidata QIDs
   through the corresponding German Wikipedia articles, including
   *Hohlstedt (Großschwabhausen)* and *Kötschau (Großschwabhausen)* to avoid
   namesakes. Fetch the last revision by each UTC cutoff with the same API
   parameters used for the base sample
2. Keep distinct German and English labels as `names`, all P1566 statements
   with their ranks, and P625 coordinates. Where several coordinate statements
   exist, use the preferred one. For P131, exclude statements whose end date
   precedes the cutoff. Use the preferred remaining statement, or the sole
   remaining statement when none is preferred
3. Retain every German class `P` record whose primary name exactly matches
   a projected name, including distant namesakes, and every P1566 target,
   including administrative and deprecated records. Project the same columns
   as for the base sample
4. For all 16 capitals, resolve the named municipality against GV100AD dated
   31 December 2024 or 30 November 2026 respectively. Preserve register names,
   including `Schwerin, Landeshauptstadt`, and the release date, source URL,
   digest in `revision`, and municipal code. Set
   `scope` to `municipality_code_only`. This checks the municipal code only,
   including for Munich. Leave the transfer date and evidence empty
5. For Großschwabhausen, Hohlstedt, Kötschau and Kleinschwabhausen, transcribe
   named membership from page 7 of the same two district directories. Resolve
   municipality codes against the corresponding GV100AD release. Only
   Kleinschwabhausen's documented transfer supplies a new `effective` date
   and transition `evidence`. Leave those fields empty for the other three
6. Preserve each QID and revision in `items`, and dated sources in `directory`.
   Open a revision at
   `https://www.wikidata.org/wiki/Special:PermanentLink/<revision>` to inspect
   its pinned content. The supplemental snapshot's date and GeoNames digest
   must match its base snapshot. Missing or conflicting pairs fail without a
   successful report

Preparation is manual. The command does not query Wikidata, parse the
directories or authenticate the original files. Preserve the source dates
instead of assigning a directory observation to a GeoNames cutoff.

### Read the JSON report

Each snapshot identifies the GeoNames file by its SHA-256 digest and date.
In each result, `item` includes the Wikidata revision, P131 parent and ranked
links. The report lists administrative and deprecated targets separately.
An empty `matches` array means no settlement qualified.

Each match contains `place`, `reason`, `distance_m` and `code_comparison`.
`direct` means a non-deprecated P1566 link targets a populated place.
`candidate` means an exact projected name and an unrounded great-circle
distance of at most 1,000 metres, using a 6,371 km Earth radius. All qualifying
candidates remain visible. Proximity alone cannot establish identity.
Direct links remain eligible regardless of the name and distance filter.
The one-kilometre limit is experimental.

| `code_comparison` | Meaning |
| --- | --- |
| `same` / `different` | A directly linked settlement's municipal code agrees / disagrees with the code derived from the named municipality |
| `conditional_same` / `conditional_different` | The codes agree / disagree if the candidate is the same settlement |
| `unavailable` | There is no usable directory comparison or municipal code |

The `directory` observation has its own date and source. Only a documented
transition supplies `effective` and `evidence`. Köttendorf's start date is
unknown. For Munich, `directory` is null in the base sample. In expanded
mode, capital observations have `scope: municipality_code_only` and a register
`revision`. They compare codes without establishing settlement membership.
A difference across observation
dates does not prove a simultaneous dispute. P131 alone cannot establish
municipal membership.

The report is deterministic under reordering and identical retries.
Conflicting records for the same identity prevent a successful report.
The [place identity model](MODEL.md) explains the distinction between
candidate matches, confirmed links and relationship evidence.

### Source credits

The projection selects and reshapes data from [GeoNames](https://www.geonames.org/)
under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), converted to
Parquet by do-me. The input hashes and credits for Statistisches Bundesamt
(Destatis), on behalf of the German federal and state statistical offices,
are maintained in [the German comparison](GERMANY.md#input-versions-and-credits).
Wikidata structured data is available under CC0. The revision table above
and the revision IDs in both projections identify the extracts.
The regional observations are manually transcribed
from the Weimarer Land district directories, page 7, with transition evidence
from the Thuringian statistical office and the Mellingen local administration
linked above. These regional sources establish named membership, not GeoNames
identity. See [source licensing](SOURCES.md#reuse-in-api-responses-and-exports) before
redistributing combined data.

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

[klein]: https://www.vgem-mellingen.de/verzeichnis/visitenkarte.php?mandat=270228
