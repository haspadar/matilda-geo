package importer

import (
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"reflect"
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

func TestCombinedProjectionRoundTrip(t *testing.T) {
	in := projection.Input{
		Date: "2026-01-02", System: "civil",
		Places: []projection.Place{{Role: geography.Country, ID: "ee", ISO: "EE"}},
		Observations: []geography.Observation{{
			Subject: "ee", Names: []geography.Name{{Text: "Eesti", Role: "label"}},
			Evidence:   geography.Evidence{Source: "test", Revision: "1", Record: "1", Observed: "2026-01-01", Support: "snapshot", Basis: "direct"},
			Population: new(0),
		}},
	}
	data, stats, err := BuildCombined(in, []string{"EE"})
	if err != nil {
		t.Fatal(err)
	}
	if stats.Bytes != len(data) || stats.SHA256 != fmt.Sprintf("%x", sha256.Sum256(data)) || stats.Places != 1 {
		t.Fatalf("stats: %+v", stats)
	}
	var got projection.Input
	if err := json.Unmarshal(data, &got, json.RejectUnknownMembers(true)); err != nil || !reflect.DeepEqual(in, got) {
		t.Fatalf("round trip: %+v, %v", got, err)
	}
	in.Observations[0].Names = nil
	if invalid, _, err := BuildCombined(in, []string{"EE"}); err == nil || len(invalid) != 0 {
		t.Fatal("serialized a place without a label")
	}
}
