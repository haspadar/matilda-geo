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
