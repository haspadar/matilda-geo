// Package csc measures and selects records from a pinned Countries States Cities export.
package csc

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
)

const coveragePath = "openspec/specs/source-evaluation/coverage.csv"

type asset struct {
	path   string
	size   int64
	digest string
}

// Compare verifies all input bytes before decoding any of the four files.
func Compare(input, repository fs.FS) (Report, error) {
	return inspect(input, repository, nil)
}

func inspect(input, repository fs.FS, candidate *candidate) (Report, error) {
	coverage, err := (asset{
		coveragePath, 7947,
		"79d9c12f25ed2f3aa8cf8251448180de9039e59857df1b1e7eba6b935220b9c2",
	}).read(repository)
	if err != nil {
		return Report{}, err
	}
	countries, err := (asset{
		"countries.json", 504949,
		"0a8337ab54e640d30ad0c63eff9badaf0ee7277baaf5fcadf5debadfba7cdbd7",
	}).read(input)
	if err != nil {
		return Report{}, err
	}
	states, err := (asset{
		"states.json", 6803055,
		"7c07631c7b3cc43122ebc3945a6197f24868239821ca52be927e3888a257d273",
	}).read(input)
	if err != nil {
		return Report{}, err
	}
	cities, err := (asset{
		"json-cities.json.gz", 24815764,
		"b6edce759687feadc5c510d22adaa8d2812a34270434288045afac9f8c9f0259",
	}).read(input)
	if err != nil {
		return Report{}, err
	}
	return measure(coverage, countries, states, cities, candidate)
}

func (a asset) read(dir fs.FS) ([]byte, error) {
	file, err := dir.Open(a.path)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(file, a.size+1))
	closeErr := file.Close()
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", a.path, err)
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if int64(len(data)) != a.size || fmt.Sprintf("%x", sha256.Sum256(data)) != a.digest {
		return nil, fmt.Errorf("%s: SHA-256 mismatch", a.path)
	}
	return data, nil
}
