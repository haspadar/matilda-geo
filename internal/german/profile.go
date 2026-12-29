package german

import (
	"errors"
	"regexp"

	"github.com/haspadar/matilda-geo/internal/importer"
)

var (
	revisionPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	locatorPattern  = regexp.MustCompile(`^[1-9][0-9]*$`)
	codePattern     = regexp.MustCompile(`^[0-9]{8}$`)
)

func Profile() importer.Profile {
	return importer.Profile{
		ISO: "DE", Namespace: "AGS",
		Sources: []importer.Source{
			{Name: register, Parse: parseMunicipality},
			{Name: geonames, Parse: parseMunicipality},
		},
	}
}

// Both projections use a snapshot digest, a positive decimal locator
// (register row or GeoNames ID) and the original eight-digit AGS.
func parseMunicipality(revision, observed, locator, code, name string) (importer.Record, string, error) {
	if !revisionPattern.MatchString(revision) {
		return importer.Record{}, "", errors.New("revision must be a lowercase SHA-256 digest")
	}
	if !locatorPattern.MatchString(locator) {
		return importer.Record{}, "", errors.New("locator must be a positive decimal integer without leading zeros")
	}
	if !codePattern.MatchString(code) {
		return importer.Record{}, "", errors.New("code must contain eight ASCII digits")
	}
	return importer.Record{Revision: revision, Observed: observed, Locator: locator, Name: name}, code, nil
}
