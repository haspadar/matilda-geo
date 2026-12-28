// Package german compares municipal codes in a pair of German snapshots.
package german

import (
	"cmp"
	"maps"
	"slices"
)

const (
	register = "gv100ad"
	geonames = "geonames"
)

type Report struct {
	Summary    Summary     `json:"summary"`
	Groups     []Group     `json:"groups"`
	Collisions []Collision `json:"collisions"`
}

type Summary struct {
	Shared       int `json:"shared"`
	RegisterOnly int `json:"register_only"`
	GeoNamesOnly int `json:"geonames_only"`
	Ambiguous    int `json:"ambiguous"`
	Collisions   int `json:"collisions"`
}

type Group struct {
	Code     string   `json:"code"`
	Status   string   `json:"status"`
	Register []Record `json:"gv100ad"`
	GeoNames []Record `json:"geonames"`
}

type Record struct {
	Revision string `json:"revision"`
	Observed string `json:"observed"`
	Locator  string `json:"locator"`
	Name     string `json:"name"`
}

type Collision struct {
	Source   string    `json:"source"`
	Revision string    `json:"revision"`
	Observed string    `json:"observed"`
	Locator  string    `json:"locator"`
	Variants []Variant `json:"variants"`
}

type Variant struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type snapshot struct {
	revision, observed string
	records            map[string]map[Variant]struct{}
}

func compare(pair map[string]*snapshot) Report {
	report := Report{Groups: []Group{}, Collisions: []Collision{}}
	groups := make(codeGroups)
	for _, source := range []string{register, geonames} {
		s := pair[source]
		for _, locator := range slices.Sorted(maps.Keys(s.records)) {
			values := s.records[locator]
			if len(values) > 1 {
				variants := slices.SortedFunc(maps.Keys(values), func(a, b Variant) int {
					return cmp.Or(cmp.Compare(a.Code, b.Code), cmp.Compare(a.Name, b.Name))
				})
				report.Collisions = append(report.Collisions, Collision{source, s.revision, s.observed, locator, variants})
				continue
			}
			for value := range values {
				groups.add(source, value.Code, Record{s.revision, s.observed, locator, value.Name})
			}
		}
	}
	report.Summary.Collisions = len(report.Collisions)
	for _, code := range slices.Sorted(maps.Keys(groups)) {
		group := groups[code]
		group.Status = report.Summary.classify(*group)
		report.Groups = append(report.Groups, *group)
	}
	return report
}

func (s *Summary) classify(group Group) string {
	switch {
	case len(group.Register) > 1 || len(group.GeoNames) > 1:
		s.Ambiguous++
		return "ambiguous"
	case len(group.Register) == 0:
		s.GeoNamesOnly++
		return "geonames_only"
	case len(group.GeoNames) == 0:
		s.RegisterOnly++
		return "register_only"
	default:
		s.Shared++
		return "shared"
	}
}

type codeGroups map[string]*Group

func (groups codeGroups) add(source, code string, record Record) {
	if groups[code] == nil {
		groups[code] = &Group{Code: code, Register: []Record{}, GeoNames: []Record{}}
	}
	group := groups[code]
	if source == register {
		group.Register = append(group.Register, record)
	} else {
		group.GeoNames = append(group.GeoNames, record)
	}
}
