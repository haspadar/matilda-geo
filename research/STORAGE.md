# Catalogue storage measurements

The fixture generator extends [a synthetic release](../internal/release/testdata/first.json)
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
