package importer

import (
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
)

func TestCountrySet(t *testing.T) {
	de := projection.Place{Role: geography.Country, ID: "de", ISO: "DE"}
	mo := projection.Place{Role: geography.Country, ID: "mo", ISO: "MO"}
	for _, tc := range []struct {
		name   string
		places []projection.Place
	}{
		{"missing", []projection.Place{de}},
		{"duplicate", []projection.Place{de, de}},
		{"substituted", []projection.Place{de, {ID: "hk", ISO: "HK", Role: geography.Country}}},
		{"wrong identity", []projection.Place{de, {ID: "other", ISO: "MO", Role: geography.Country}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := checkCoverage(tc.places, []string{"DE", "MO"}); err == nil {
				t.Fatal("accepted invalid coverage")
			}
		})
	}
	missing, err := checkCoverage([]projection.Place{de, mo, {Role: geography.Municipality, CountryID: "mo"},
		{Role: geography.Settlement, CountryID: "de"}}, []string{"MO", "DE"})
	if err != nil || !slices.Equal(missing, []string{"MO"}) {
		t.Fatalf("missing settlements: %v, %v", missing, err)
	}
}

func TestSupplementIdentities(t *testing.T) {
	var in projection.Input
	if addCapitals(&in) != 13 || len(in.Places) != 13 || len(in.Observations) != 13 {
		t.Fatal("missing GeoNames supplements")
	}
	for i, code := range []string{"hk", "mo", "bl", "gf", "gp", "im", "mc", "mf", "mq", "pm", "pw", "re", "tf"} {
		p, o := in.Places[i], in.Observations[i]
		if p.CountryID != code || p.Role != geography.Settlement || p.ID == code || p.ID != o.Subject || len(o.Relationships) != 0 ||
			o.Evidence.Source != "geonames" || o.Evidence.Observed != "2026-12-03" || o.Evidence.Support != "snapshot" {
			t.Fatalf("unexpected identity or evidence: %+v %+v", p, o)
		}
	}
}
