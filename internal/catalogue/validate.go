package catalogue

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
)

var (
	countryCode = regexp.MustCompile(`^[A-Z]{2}$`)
	stateID     = regexp.MustCompile(`^csc-state-[1-9][0-9]*$`)
	cityID      = regexp.MustCompile(`^(csc-[1-9][0-9]*|local-[a-z0-9][a-z0-9-]*)$`)
)

// NewLocations validates and copies a current snapshot, including local additions.
func NewLocations(version, date, attribution string, locations []Location) (*Catalogue, error) {
	if len(locations) == 0 {
		return nil, errors.New("empty snapshot")
	}
	index := make(map[string]int, len(locations))
	for i := range locations {
		row := &locations[i]
		if _, ok := index[row.ID]; ok {
			return nil, fmt.Errorf("duplicate location %q", row.ID)
		}
		if err := row.validate(); err != nil {
			return nil, fmt.Errorf("location %q: %w", row.ID, err)
		}
		index[row.ID] = i
	}
	for i := range locations {
		if !locations[i].validLinks(locations, index) {
			return nil, fmt.Errorf("invalid hierarchy for %q", locations[i].ID)
		}
	}
	if err := checkCycles(index, func(i int) string { return locations[i].ParentID }); err != nil {
		return nil, err
	}
	c := &Catalogue{version: version, referenceDate: date, attribution: attribution, current: make([]entry, 0, len(index))}
	for _, id := range slices.Sorted(maps.Keys(index)) {
		c.current = append(c.current, newEntry(locations[index[id]]))
	}
	return c, nil
}

func (l *Location) validate() error {
	if !identifier.MatchString(l.ID) || !validText(l.Type) || !validText(l.Name) {
		return errors.New("invalid ID, type or name")
	}
	if (l.Latitude == nil) != (l.Longitude == nil) || l.Latitude != nil && !(math.Abs(*l.Latitude) <= 90 && math.Abs(*l.Longitude) <= 180) {
		return errors.New("invalid coordinates")
	}
	if l.Population != nil && *l.Population < 0 ||
		l.PopulationYear != nil && (l.Population == nil || *l.PopulationYear < 1 || *l.PopulationYear > 9999) {
		return errors.New("invalid population or year")
	}
	return l.validateSpellings()
}

func (l *Location) validateSpellings() error {
	for _, a := range l.Aliases {
		if !validText(a) {
			return errors.New("invalid alias")
		}
	}
	seen := make(map[string]bool, len(l.Translations))
	for lang, text := range l.Translations {
		key := strings.ToLower(lang)
		if !locale.MatchString(lang) || seen[key] || !validText(text) {
			return fmt.Errorf("invalid or duplicate translation %q", lang)
		}
		seen[key] = true
	}
	return nil
}

func (l *Location) validLinks(rows []Location, index map[string]int) bool {
	if l.Type == "country" {
		return l.validCountry()
	}
	country, ok := index[l.CountryID]
	if !ok || rows[country].Type != "country" {
		return false
	}
	p, ok := index[l.ParentID]
	if !ok {
		return false
	}
	parent := &rows[p]
	if l.Type == "state" {
		return stateID.MatchString(l.ID) && l.StateID == "" && (p == country || parent.Type == "state" && parent.CountryID == l.CountryID)
	}
	return l.validPlace(rows, index, parent)
}

func (l *Location) validCountry() bool {
	return countryCode.MatchString(l.ISO) && l.ID == strings.ToLower(l.ISO) &&
		l.CountryID == "" && l.StateID == "" && l.ParentID == ""
}

func (l *Location) validPlace(rows []Location, index map[string]int, parent *Location) bool {
	if !cityID.MatchString(l.ID) {
		return false
	}
	if l.StateID == "" {
		return strings.HasPrefix(l.ID, "local-") && (parent.ID == l.CountryID ||
			strings.HasPrefix(parent.ID, "local-") && parent.CountryID == l.CountryID && parent.StateID == "")
	}
	state, ok := index[l.StateID]
	return ok && rows[state].Type == "state" && rows[state].CountryID == l.CountryID &&
		(parent.ID == l.StateID || parent.StateID == l.StateID && parent.CountryID == l.CountryID)
}

// Follow each chain once without growing the call stack on untrusted input.
func checkCycles(index map[string]int, parent func(int) string) error {
	const (
		visiting = 1
		done     = 2
	)
	marks := make([]byte, len(index))
	for start := range index {
		for id := start; id != ""; id = parent(index[id]) {
			n := index[id]
			if marks[n] == done {
				break
			}
			if marks[n] == visiting {
				return fmt.Errorf("%w at %q", ErrCycle, id)
			}
			marks[n] = visiting
		}
		for id := start; id != "" && marks[index[id]] == visiting; id = parent(index[id]) {
			marks[index[id]] = done
		}
	}
	return nil
}
