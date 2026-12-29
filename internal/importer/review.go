package importer

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Review binds each decision to the exact observation and payload.
type Review struct {
	Date      string     `json:"date"`
	System    string     `json:"system"`
	Country   Country    `json:"country"`
	Decisions []Decision `json:"decisions"`
}

type Country struct {
	ID       string `json:"id"`
	ISO      string `json:"iso"`
	Name     string `json:"name"`
	Language string `json:"language"`
	Source   string `json:"source"`
	Revision string `json:"revision"`
	Observed string `json:"observed"`
	Locator  string `json:"locator"`
}

type Observation struct {
	Source string `json:"source"`
	Code   string `json:"code"`
	Record
}

type Decision struct {
	Record     Observation `json:"record"`
	Status     string      `json:"status"`
	Candidates []Match     `json:"candidates"`
}

type Match struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type ReviewReport struct {
	AmbiguousCodes []AmbiguousCode `json:"ambiguous_codes"`
	Confirmed      []Decision      `json:"confirmed"`
	Candidate      []Decision      `json:"candidate"`
	Ambiguous      []Decision      `json:"ambiguous"`
	Missing        []Observation   `json:"missing"`
	Collisions     []Collision     `json:"collisions"`
}

// Available reports whether the source comparison completed. A zero-value
// report is unavailable. A completed comparison always has a collision list,
// even if that list is empty or a subsequent review check fails.
func (r ReviewReport) Available() bool {
	return r.Collisions != nil
}

// Unconfirmed candidates also need valid catalogue IDs, even though
// projection.Build will never see them.
var placeID = regexp.MustCompile("^[a-z0-9-]{1,64}$")

func (d Decision) validate(countryID string) error {
	switch d.Status {
	case "confirmed", "candidate":
		if len(d.Candidates) != 1 {
			return fmt.Errorf("%s requires exactly one match", d.Status)
		}
	case "ambiguous":
		if len(d.Candidates) < 2 {
			return errors.New("ambiguous requires at least two matches")
		}
	default:
		return fmt.Errorf("unknown decision status %q", d.Status)
	}
	seen := make(map[string]bool)
	for _, m := range d.Candidates {
		if !placeID.MatchString(m.ID) || m.ID == countryID || seen[m.ID] {
			return fmt.Errorf("invalid or duplicate municipality ID %q", m.ID)
		}
		if strings.TrimSpace(m.Reason) == "" {
			return fmt.Errorf("missing reason for %q", m.ID)
		}
		seen[m.ID] = true
	}
	return nil
}

func (r Review) index() (map[Observation]Decision, error) {
	index := make(map[Observation]Decision, len(r.Decisions))
	for i, d := range r.Decisions {
		if _, ok := index[d.Record]; ok {
			return nil, fmt.Errorf("duplicate decision at index %d", i)
		}
		if err := d.validate(r.Country.ID); err != nil {
			return nil, fmt.Errorf("decision %d: %w", i, err)
		}
		d.Candidates = slices.Clone(d.Candidates)
		slices.SortFunc(d.Candidates, func(a, b Match) int { return cmp.Compare(a.ID, b.ID) })
		index[d.Record] = d
	}
	return index, nil
}

func (r *ReviewReport) classify(records []Record, source, code string, index map[Observation]Decision) {
	for _, record := range records {
		o := Observation{source, code, record}
		d, ok := index[o]
		if !ok {
			r.Missing = append(r.Missing, o)
			continue
		}
		delete(index, o)
		switch d.Status {
		case "confirmed":
			r.Confirmed = append(r.Confirmed, d)
		case "candidate":
			r.Candidate = append(r.Candidate, d)
		case "ambiguous":
			r.Ambiguous = append(r.Ambiguous, d)
		}
	}
}
