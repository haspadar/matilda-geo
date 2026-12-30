# Catalogue storage measurements

The fixture generator extends [a synthetic release](../../../internal/release/testdata/first.json)
with settlements under one country. Each additional settlement has two
labels, a unique record locator and one dated link. Repeated strings
compress well. A multilingual import with many source revisions may differ.

```sh
go test ./internal/release -run '^$' -bench 'Benchmark(Storage|Reads)' -benchtime=3x -benchmem
mkdir -p .reports
go test -c -o .reports/storage.test ./internal/release
(cd internal/release && /usr/bin/time -l ../../.reports/storage.test -test.run '^$' -test.bench BenchmarkReload -test.benchtime=3x -test.benchmem)
```

On 2026-12-29, Go 1.27.5 on an Apple M4 running macOS produced these
three-iteration means. The storage comparison starts with bytes in memory
and includes decompression and strict JSON decoding. It excludes validation
and filesystem access.

| Places | Encoding | Bytes per release | Decode time |
| ---: | --- | ---: | ---: |
| 2,000 | JSON | 1,017,864 | 4.5 ms |
| 2,000 | gzip JSON | 29,213 | 4.4 ms |
| 22,000 | JSON | 11,197,864 | 36.8 ms |
| 22,000 | gzip JSON | 312,731 | 41.9 ms |

Reloading the larger compressed file from a warm filesystem took 66 ms
including verification, validation and projection while the previous
catalogue stayed reachable. Maximum resident size for the test process
was 105 MiB, including fixture generation and publication. On Linux use
`/usr/bin/time -v` for the process measurement.

| Read at 22,000 places | Mean | Allocated per operation |
| --- | ---: | ---: |
| Countries | 3.5 ms | 8.2 MB |
| Place | 3.0 ms | 8.2 MB |
| Membership | 3.3 µs | 760 B |
| All descendants | 12.0 ms | 34.7 MB |
| Single-match prefix | 9.5 ms | 20.2 MB |
| Broad prefix | 13.2 ms | 43.8 MB |

These are serial catalogue reads before HTTP encoding. The handler slices
a complete result for every page, so paging repeats the underlying work.
Concurrent broad searches and deeper hierarchies need separate measurements
with pilot data before sizing a deployment. Allocation totals do not
measure peak live memory.

## Filtered place exports

The export index stores confirmed links at the release date. This benchmark
keeps one municipality and its twelve districts fixed while adding unrelated
settlements elsewhere in the country.

```sh
go test ./internal/release -run '^$' -bench BenchmarkDistrictExport -benchtime=250ms -count=3 -benchmem
```

On the same machine, three runs on 2026-12-29 took 4.8–5.2 µs per selection
at 2,000 places and 4.4 µs at 22,000 places. Both allocated about 9.3 kB
per selection. This measures the indexed read before JSON encoding.
Filtering still visits the selected branch, including nonmatching children.

### German load trial

Use the [December GeoNames conversion](../source-evaluation/evidence.md#input-versions-and-credits)
and filter country code to DE. The following two inputs exercise different
sizes of the same graph. These are capacity fixtures. Source hierarchy
codes alone do not verify administrative membership.

- Include the country (PCLI), municipalities (ADM4) and the twelve ADM5
  rows with admin4 code 11000000. Use the municipality as the Berlin root.
  Compare district names with the [Berlin directory](https://service.berlin.de/bezirksaemter/).
- For the larger input add all remaining ADM5 and all feature class P rows.
  Treat the latter as settlements for this load test, including historical
  entries. Keep rows without a matching municipality outside the traversal.

Use a prefixed GeoNames ID for each place. Include the primary name and
coordinates. Construct one snapshot observation per row on 2026-12-03.
Link municipalities to the country and children to municipalities by
admin4 for the trial. Add the two-letter language labels from
[Wikidata Q64](https://www.wikidata.org/wiki/Special:PermanentLink/2577490671)
to the Berlin root.

The smaller input (10,764 places, 4.71 MB) passed publication and activation.
Over loopback the node, subtree with a district filter, and descendants
with the same filter returned 1, 13 and 12 places respectively. The country
subtree returned all 10,764 places in a single 1.85 MB JSON response.

Before streaming, the larger input (93,544 places, 41.2 MB) exceeded the
16 MiB publication limit. For an isolated memory measurement, decode the JSON file into
`projection.Input`, call `projection.Build`, force garbage collection and
build the same input again while keeping the first catalogue reachable
with `runtime.KeepAlive`. With `GOMEMLIMIT=200MiB`, three fresh processes
peaked at 246–263 MiB RSS using `/usr/bin/time -l`. A separate in-process
HTTP check returned Berlin and the twelve districts even with 216 children
in the trial graph. These measurements exclude gzip loading and concurrent
requests.

### Streaming reloads

On 2026-12-29 the same 41,198,050-byte input passed publication and
activation. The stored gzip file occupied 2,752,408 bytes. On the same Mac,
using `release.Load` twice with the previous catalogue kept alive and
`GOMEMLIMIT=200MiB` took 235–236 MiB peak RSS across three processes.
The filtered HTTP export returned Berlin and its twelve districts.

For the container trial, publish a second copy with one newline appended.
Check that each ID matches the SHA-256 digest of its original bytes.
Mount a separate store read-only, set the container memory and swap limits
to 256 MiB each and use the image default `GOMEMLIMIT=180MiB`. After startup,
send SIGHUP with the same selection and run `-check` concurrently. Then
atomically switch the selector between the two published IDs three times.
After each switch send SIGHUP and wait for `-check` to confirm the new ID.
Read cgroup v2 `memory.peak` and `memory.events` before stopping the container.

Three fresh native Linux arm64 containers peaked at 194–204 MiB with no
OOM events. A separate run without the Go memory limit hit the 256 MiB
ceiling and the kernel killed the server. An emulated amd64 run also hit
that ceiling with the soft limit enabled. These results cover reloads and
readiness probes. They exclude concurrent broad searches and full exports.

### Name search index

The 2026-12-30 trial compared the scan in `25b12c9` with the sorted name index in
`5d55f5f` on native Linux arm64. The German distribution used 38,049,952
bytes of JSON. The offline international candidate used 111,519,112 bytes.
Only the experimental builds raised the input limit to 112 MiB via a Go
build overlay. At the time of this trial, the standard server accepted at most 48 MiB.

Load each catalogue with `release.Load`. Warm up each query once, then
average five `Catalogue.Read` calls per process. The table gives medians
across three processes, excluding HTTP and JSON encoding. Allocation is
the change in Go's `TotalAlloc` per call.

| Catalogue and query | Matches | Scan | Index | Allocated MiB, scan → index |
| --- | ---: | ---: | ---: | ---: |
| German, `berlin`, settlements | 12 | 46.77 ms | 0.82 ms | 21.8 → 2.0 |
| International, `berlin`, settlements | 18 | 94.99 ms | 0.74 ms | 48.6 → 2.0 |
| International, `a`, all roles | 11,688 | 127.87 ms | 6.55 ms | 80.5 → 13.0 |

The serialized results matched for 19 search strings across both catalogues
and four role selections (all roles, settlement, municipality and country).
Of the 152 comparisons, 62 had matches.

For the international candidate, live heap after GC rose from 87.9 to
99.1 MiB. In three fresh containers per build, switch between two copies
differing by a trailing newline three times per container. Use the external
store profile (768 MiB, no swap, `GOMEMLIMIT=480MiB`), send SIGHUP and
poll the countries endpoint for the selected version while one client
repeats the Berlin settlement search with a 60 ms pause between requests.
Verify each switch with `-check`.

Median startup rose from 933 to 1,198 ms and median reload from 1,039 to
1,142 ms. Container peaks ranged from 484–522 MiB before indexing and
490–500 MiB afterwards. No search failed or triggered an OOM event.
These timings include polling and can vary with host load.

### Native amd64 release capacity

On 2026-12-30 the standard 128 MiB build loaded the
[combined candidate](../source-evaluation/evidence.md#combined-candidate)
in an isolated Linux amd64 store. The 111,519,112-byte input occupied
10,395,939 bytes as a single gzip member. Keep a second copy with one
newline appended and retain the German distribution for rollback.
Publish each file and check that its ID matches the original bytes.

Use the external store profile (768 MiB, no swap, 480 MiB Go soft limit)
with a 1.5 CPU quota. In each fresh container, start with the international
candidate, then switch to the second copy, the first copy, Germany, the
first copy and Germany. Replace the selector atomically, send SIGHUP and
poll the countries endpoint for the expected version. Run a concurrent
readiness probe and require a successful `-check` after every switch.

| Search load during switches | Runs | Peak container memory | International to international reload |
| --- | ---: | ---: | ---: |
| One client, `berlin`, settlements | 3 | 486–516 MiB | 7.76–11.14 s |
| Four clients, `a`, all roles | 1 | 497 MiB | 18.58–18.59 s |

Clients paused 60 ms between requests. All 989 Berlin searches and 1,099
single-letter searches returned nonempty results with the old or new
version. No container reported an OOM event. A separate run used
`-activate` and the Docker health check with the same binary. Startup,
switching to the second copy and returning to Germany passed readiness.

The trial covers these data and request patterns. A different manifest
within the byte limit can require more memory. The deployment allowlist
still excludes both international versions.

### Current CSC snapshot on Linux arm64

On 2026-12-30 the [current candidate](../source-evaluation/evidence.md#current-csc-candidate)
loaded in 3.05 s under the same 768 MiB limit without swap and with
`GOMEMLIMIT=480MiB`. Switching to a copy with one extra newline and back
took 5.34 s and 5.74 s. One client queried `/v1/locations?q=berlin&country_id=de`
every 60 ms between responses. All 158 reads returned matches from either
the previous or selected version. Container memory peaked at 694,360 KiB
with no OOM events. Before removing redundant translations, the first
reload triggered an OOM kill. This single trial covers local capacity only.
