// Package german compares municipal codes in a pair of German snapshots.
package german

import (
	"io"

	"github.com/haspadar/matilda-geo/internal/importer"
)

type Expected struct {
	Register int
	GeoNames int
}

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

type Record = importer.Record
type Collision = importer.Collision
type Variant = importer.Variant

func Compare(input io.Reader, expected Expected) (Report, error) {
	comparison, err := importer.Compare(Profile(), input, map[string]int{register: expected.Register, geonames: expected.GeoNames})
	if err != nil {
		return Report{}, err
	}
	report := Report{Groups: []Group{}, Collisions: comparison.Collisions}
	report.Summary.Collisions = len(report.Collisions)
	for _, g := range comparison.Groups {
		group := Group{Code: g.Code, Register: g.Records[register], GeoNames: g.Records[geonames]}
		group.Status = report.Summary.classify(g)
		report.Groups = append(report.Groups, group)
	}
	return report, nil
}

func (s *Summary) classify(group importer.Group) string {
	switch {
	case group.Ambiguous():
		s.Ambiguous++
		return "ambiguous"
	case len(group.Records[register]) == 0:
		s.GeoNamesOnly++
		return "geonames_only"
	case len(group.Records[geonames]) == 0:
		s.RegisterOnly++
		return "register_only"
	default:
		s.Shared++
		return "shared"
	}
}
