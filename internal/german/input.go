package german

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	revisionPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	locatorPattern  = regexp.MustCompile(`^[1-9][0-9]*$`)
	codePattern     = regexp.MustCompile(`^[0-9]{8}$`)
)

type Expected struct {
	Register int
	GeoNames int
}

// Compare checks a CSV projection against independently supplied observation counts.
func Compare(input io.Reader, expected Expected) (Report, error) {
	if expected.Register <= 0 || expected.GeoNames <= 0 {
		return Report{}, errors.New("-register and -geonames must both be positive")
	}
	reader := csv.NewReader(input)
	header, err := reader.Read()
	if err != nil {
		return Report{}, fmt.Errorf("CSV header: %w", err)
	}
	const columns = "source,revision,observed,locator,code,name"
	if !slices.Equal(header, strings.Split(columns, ",")) {
		return Report{}, fmt.Errorf("CSV header: expected %s", columns)
	}
	pair := map[string]*snapshot{register: {}, geonames: {}}
	for n := 2; ; n++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Report{}, fmt.Errorf("CSV record %d: %w", n, err)
		}
		if err := pair[row[0]].add(row); err != nil {
			line, _ := reader.FieldPos(0)
			return Report{}, fmt.Errorf("CSV line %d: %w", line, err)
		}
	}
	for _, source := range []string{register, geonames} {
		want := expected.Register
		if source == geonames {
			want = expected.GeoNames
		}
		if got := len(pair[source].records); got != want {
			return Report{}, fmt.Errorf("end of CSV: incomplete comparison for %s: got %d distinct observations, expected %d", source, got, want)
		}
	}
	return compare(pair), nil
}

func (s *snapshot) add(row []string) error {
	if s == nil {
		return errors.New("source must be gv100ad or geonames")
	}
	revision, observed, locator, code, name := row[1], row[2], row[3], row[4], row[5]
	if !revisionPattern.MatchString(revision) {
		return errors.New("revision must be a lowercase SHA-256 digest")
	}
	if _, err := time.Parse(time.DateOnly, observed); err != nil {
		return fmt.Errorf("observed: %w", err)
	}
	if !locatorPattern.MatchString(locator) {
		return errors.New("locator must be a positive decimal integer without leading zeros")
	}
	if !codePattern.MatchString(code) {
		return errors.New("code must contain eight ASCII digits")
	}
	if !utf8.ValidString(name) || strings.TrimSpace(name) == "" {
		return errors.New("name must be nonblank UTF-8")
	}
	if s.records == nil {
		s.revision, s.observed = revision, observed
		s.records = make(map[string]map[Variant]struct{})
	}
	if s.revision != revision || s.observed != observed {
		return fmt.Errorf("mixed revision or observation date for %s", row[0])
	}
	if s.records[locator] == nil {
		s.records[locator] = make(map[Variant]struct{})
	}
	s.records[locator][Variant{code, name}] = struct{}{}
	return nil
}
