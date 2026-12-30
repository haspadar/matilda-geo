package catalogue

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Record and Name preserve the installed German release and sample inputs.
type Record struct {
	ID, Role, ISO, Status, CountryID string
	Names                            []Name
	Sources, History, Successors     []string
}

type Name struct{ Text, Lang, Role string }

func New(records []Record, claims []Claim) *Catalogue {
	return NewRelease(Version, ReferenceDate, records, claims)
}

func NewRelease(version, date string, records []Record, claims []Claim) *Catalogue {
	byID := make(map[string]*Record, len(records))
	for i := range records {
		byID[records[i].ID] = &records[i]
	}
	index := make(ClaimIndex)
	for _, claim := range claims {
		index.Add(claim)
	}
	return NewOwnedRelease(version, date, "", byID, index)
}

// NewOwnedRelease converts validated evidence to the current view once.
func NewOwnedRelease(version, date, attribution string, records map[string]*Record, evidence ClaimIndex) *Catalogue {
	c := &Catalogue{version: version, referenceDate: date, attribution: attribution, current: make([]entry, 0, len(records))}
	for _, id := range slices.Sorted(maps.Keys(records)) {
		r := records[id]
		if r.Status == "retired" {
			continue
		}
		l := r.location()
		parent := latestParent(evidence[relationship{id, "municipality"}], date)
		if p := records[parent]; p != nil && p.Status != "retired" && p.Role == "municipality" {
			l.ParentID = parent
			l.CountryID = cmp.Or(l.CountryID, p.CountryID)
		} else {
			l.ParentID = l.CountryID
		}
		c.current = append(c.current, newEntry(l))
	}
	return c
}

func (r *Record) location() Location {
	l := Location{ID: r.ID, Type: r.Role, ISO: r.ISO, CountryID: r.CountryID, Translations: map[string]string{}}
	for _, name := range r.Names {
		if name.Role == "label" {
			l.Name = cmp.Or(l.Name, name.Text)
			key := strings.ToLower(name.Lang)
			if key != "" && l.Translations[key] == "" {
				l.Translations[key] = name.Text
				continue
			}
		}
		if name.Text != l.Name && !slices.Contains(l.Aliases, name.Text) {
			l.Aliases = append(l.Aliases, name.Text)
		}
	}
	return l
}

// Conflicting observations on the most recent date cannot identify a parent.
func latestParent(claims []Claim, date string) string {
	var latest, parent string
	for _, claim := range claims {
		if claim.Kind != "snapshot" && claim.Kind != "interval" {
			continue
		}
		if claim.Observed > date || claim.From > date || claim.Until != "" && date >= claim.Until {
			continue
		}
		switch {
		case claim.Observed > latest:
			latest, parent = claim.Observed, claim.Parent
		case claim.Observed == latest && parent != claim.Parent:
			parent = ""
		}
	}
	return parent
}

// ValidateLegacyHierarchy checks the links visible after resolving observations
// and excluding retired records. Historical links need not still be active.
func (c *Catalogue) ValidateLegacyHierarchy() error {
	index := make(map[string]int, len(c.current))
	for i := range c.current {
		index[c.current[i].location.ID] = i
	}
	for i := range c.current {
		l := &c.current[i].location
		for _, id := range []string{l.CountryID, l.ParentID} {
			if _, active := index[id]; id != "" && !active {
				return fmt.Errorf("unavailable parent %q for %q", id, l.ID)
			}
		}
	}
	return checkCycles(index, func(i int) string { return c.current[i].location.ParentID })
}
