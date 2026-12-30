# Current catalogue capacity

On 30 December 2026, the [pinned CSC inputs](../source-evaluation/evidence.md#international-source)
with local changes produced 184,020 locations. Omitting translations identical
to the default name reduced JSON from 121,371,992 to 91,193,893 bytes.
The resulting SHA-256 is `14d899d95802cf4968f95f8324a037a1c88332dfdac4dd6ae91ea586ea9d34d8`.

## Linux amd64

An isolated container using the transition image, 1.5 CPUs, 768 MiB RAM,
no swap and `GOMEMLIMIT=480MiB` switched between the previous German
release, CSC and a copy of CSC with an extra newline. Each switch replaced
the selector atomically, sent SIGHUP and polled the country list for the
new version. A parallel client searched for Berlin in Germany, pausing
60 ms after each response. The trial ran a concurrent readiness probe
and required a successful `-check` after each switch.

| Switch | Time | Successful searches |
| --- | ---: | ---: |
| Germany to CSC | 12.27 s | 145 |
| CSC to second copy | 35.61 s | 333 |
| Second copy to CSC | 16.28 s | 190 |
| CSC to Germany | 3.57 s | 39 |

All 707 searches returned matches with the old or new version. Peak cgroup
memory was 673,892 KiB with no OOM events. A full reload exceeded 30 seconds.

## Linux arm64

On 2026-12-30 the same snapshot
loaded in 3.05 s under the same 768 MiB limit without swap and with
`GOMEMLIMIT=480MiB`. Switching to a copy with one extra newline and back
took 5.34 s and 5.74 s. One client queried `/v1/locations?q=berlin&country_id=de`
every 60 ms between responses. All 158 reads returned matches from either
the previous or selected version. Container memory peaked at 694,360 KiB
with no OOM events. Before removing redundant translations, the first
reload triggered an OOM kill. This single trial covers local capacity only.
