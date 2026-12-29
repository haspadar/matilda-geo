// Package importer reconciles reviewed municipal observations offline.
package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Profile struct {
	ISO       string
	Namespace string
	Sources   []Source // order of observations and report fields
}

// Source parses the five fields following the source name in a projected CSV row.
type Source struct {
	Name  string
	Parse func(revision, observed, locator, code, name string) (Record, string, error)
}

type snapshot struct {
	source             Source
	revision, observed string
	records            map[string]map[Variant]struct{}
}

func (p Profile) snapshots(counts map[string]int) (map[string]*snapshot, error) {
	if len(p.Sources) == 0 || len(counts) != len(p.Sources) {
		return nil, errors.New("expected a count for each configured source")
	}
	snapshots := make(map[string]*snapshot, len(p.Sources))
	for _, source := range p.Sources {
		name := source.Name
		if name == "" || name == "code" || name == "status" || source.Parse == nil || snapshots[name] != nil {
			return nil, fmt.Errorf("invalid or duplicate source %q", name)
		}
		if counts[name] <= 0 {
			return nil, fmt.Errorf("expected a positive count for %s", name)
		}
		snapshots[name] = &snapshot{source: source}
	}
	return snapshots, nil
}

// Compare checks a CSV projection against independently supplied observation counts.
func Compare(profile Profile, input io.Reader, counts map[string]int) (Comparison, error) {
	snapshots, err := profile.snapshots(counts)
	if err != nil {
		return Comparison{}, err
	}
	reader := csv.NewReader(input)
	header, err := reader.Read()
	if err != nil {
		return Comparison{}, fmt.Errorf("CSV header: %w", err)
	}
	const columns = "source,revision,observed,locator,code,name"
	if !slices.Equal(header, strings.Split(columns, ",")) {
		return Comparison{}, fmt.Errorf("CSV header: expected %s", columns)
	}
	for n := 2; ; n++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Comparison{}, fmt.Errorf("CSV record %d: %w", n, err)
		}
		if err := snapshots[row[0]].add(row); err != nil {
			line, _ := reader.FieldPos(0)
			return Comparison{}, fmt.Errorf("CSV line %d: %w", line, err)
		}
	}
	for _, source := range profile.Sources {
		got, want := len(snapshots[source.Name].records), counts[source.Name]
		if got != want {
			return Comparison{}, fmt.Errorf("end of CSV: incomplete comparison for %s: got %d distinct observations, expected %d",
				source.Name, got, want)
		}
	}
	return compare(profile.Sources, snapshots), nil
}

func (s *snapshot) add(row []string) error {
	if s == nil {
		return fmt.Errorf("unknown source %q", row[0])
	}
	record, code, err := s.source.Parse(row[1], row[2], row[3], row[4], row[5])
	if err != nil {
		return err
	}
	if _, err := time.Parse(time.DateOnly, record.Observed); err != nil {
		return fmt.Errorf("observed: %w", err)
	}
	for _, v := range []string{record.Revision, record.Locator, code, record.Name} {
		if !utf8.ValidString(v) || strings.TrimSpace(v) == "" {
			return errors.New("revision, locator, code and name must be nonblank UTF-8")
		}
	}
	if s.records == nil {
		s.revision, s.observed = record.Revision, record.Observed
		s.records = make(map[string]map[Variant]struct{})
	}
	if s.revision != record.Revision || s.observed != record.Observed {
		return fmt.Errorf("mixed revision or observation date for %s", row[0])
	}
	if s.records[record.Locator] == nil {
		s.records[record.Locator] = make(map[Variant]struct{})
	}
	s.records[record.Locator][Variant{code, record.Name}] = struct{}{}
	return nil
}
