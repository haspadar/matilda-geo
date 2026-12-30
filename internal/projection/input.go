// Package projection builds a validated, immutable catalogue from release data.
package projection

import (
	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/geography"
)

// Input pins the observation cutoff and the one administrative system
// exposed by an API that has no system selector.
type Input struct {
	Date, System string
	Places       []Place
	Observations []geography.Observation
	Corrections  []Correction
	Attribution  string               `json:",omitempty"`
	Locations    []catalogue.Location `json:",omitempty"`
}

// Place holds release-wide metadata. Empty status means active.
// CountryID is optional and cannot establish dated membership.
type Place struct {
	ID                     string
	Role                   geography.Role
	ISO, CountryID, Status string
	History, Successors    []string
}

// Correction replaces one entire observation at its original zero-based
// index from Recorded onward. Each index can be corrected once per input.
type Correction struct {
	Index       *int // Required, including for the first observation.
	Recorded    string
	Replacement geography.Observation
}
