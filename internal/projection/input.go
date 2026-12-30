// Package projection builds a validated, immutable catalogue from release data.
package projection

import "github.com/haspadar/matilda-geo/internal/catalogue"

// Input preserves the field order used to compute the release digest.
type Input struct {
	Date, System string
	Attribution  string
	Locations    []catalogue.Location
}
