package snapshot

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/projection"
)

type pilotPair struct {
	file, digest               string
	registerDate, geoNamesDate string
	counts                     german.Expected
	summary                    german.Summary
}

func pairs() [2]pilotPair {
	return [2]pilotPair{
		{file: "earlier.csv", digest: "d103aae2df2e802828fe8ae528c991daa913c8d8b6a0ce446c7469ddb4224733",
			registerDate: "2024-12-31", geoNamesDate: "2025-03-23",
			counts:  german.Expected{Register: 10752, GeoNames: 10784},
			summary: german.Summary{Shared: 10749, RegisterOnly: 3, GeoNamesOnly: 35},
		},
		{file: "later.csv", digest: "8f97315d1c5baa077e8e1aababbe618c35cc659adb030180862d3a6986d5cb2d",
			registerDate: "2026-11-30", geoNamesDate: "2026-12-03",
			counts:  german.Expected{Register: 10743, GeoNames: 10751},
			summary: german.Summary{Shared: 10741, RegisterOnly: 2, GeoNamesOnly: 10},
		},
	}
}

func readPinned(dir, name, digest string) ([]byte, error) {
	const maxBytes = 4 << 20
	files := os.DirFS(dir)
	info, err := fs.Stat(files, name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxBytes {
		return nil, fmt.Errorf("%s must be a regular file of at most %d bytes", name, maxBytes)
	}
	f, err := files.Open(name)
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err = errors.Join(err, f.Close()); err != nil {
		return nil, err
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != digest {
		return nil, fmt.Errorf("%s SHA-256 = %s, want %s", name, got, digest)
	}
	return raw, nil
}

func (pair pilotPair) read(dir string) ([]byte, german.Report, error) {
	raw, err := readPinned(dir, pair.file, pair.digest)
	if err != nil {
		return nil, german.Report{}, err
	}
	report, err := german.Compare(bytes.NewReader(raw), pair.counts)
	if err != nil {
		return nil, german.Report{}, fmt.Errorf("%s: %w", pair.file, err)
	}
	if report.Summary != pair.summary || len(report.Collisions) != 0 {
		return nil, german.Report{}, fmt.Errorf("%s: summary = %+v, collisions = %d, want %+v",
			pair.file, report.Summary, len(report.Collisions), pair.summary)
	}
	return raw, report, nil
}

func (pair pilotPair) selection(dir string) (projection.Input, []german.Group, error) {
	raw, report, err := pair.read(dir)
	if err != nil {
		return projection.Input{}, nil, err
	}
	in, err := pair.importSelection(raw, report.Groups)
	if err != nil {
		return projection.Input{}, nil, fmt.Errorf("%s: %w", pair.file, err)
	}
	return in, report.Groups, nil
}
