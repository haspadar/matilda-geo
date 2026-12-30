package international

import (
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
)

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
