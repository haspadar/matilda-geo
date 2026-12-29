package importer

import (
	"cmp"
	"maps"
	"slices"
)

type Comparison struct {
	Groups     []Group
	Collisions []Collision
}

type Group struct {
	Code    string
	Records map[string][]Record
}

func (g Group) Ambiguous() bool {
	for _, records := range g.Records {
		if len(records) > 1 {
			return true
		}
	}
	return false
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

func compare(sources []Source, snapshots map[string]*snapshot) Comparison {
	report := Comparison{Groups: []Group{}, Collisions: []Collision{}}
	groups := make(map[string]map[string][]Record)
	for _, src := range sources {
		source := src.Name
		s := snapshots[source]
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
				if groups[value.Code] == nil {
					groups[value.Code] = emptyRecords(sources)
				}
				records := groups[value.Code]
				records[source] = append(records[source], Record{s.revision, s.observed, locator, value.Name})
			}
		}
	}
	for _, code := range slices.Sorted(maps.Keys(groups)) {
		report.Groups = append(report.Groups, Group{code, groups[code]})
	}
	return report
}

func emptyRecords(sources []Source) map[string][]Record {
	records := make(map[string][]Record, len(sources))
	for _, source := range sources {
		records[source.Name] = []Record{}
	}
	return records
}
