package snapshot

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/release"
)

func TestNationalPilot(t *testing.T) {
	dir, set := os.LookupEnv("NATIONAL_INPUT_DIR")
	if !set {
		t.Skip("set NATIONAL_INPUT_DIR to the absolute directory containing all three pilot CSV files")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("NATIONAL_INPUT_DIR must be an absolute path")
	}
	t.Run("distribution", func(t *testing.T) {
		raw, err := BuildDistribution(dir)
		if err != nil {
			t.Fatal(err)
		}
		var in projection.Input
		if err := json.Unmarshal(raw, &in); err != nil {
			t.Fatal(err)
		}
		checkNationalCounts(t, in)
		if in.Attribution == "" {
			t.Fatal("missing source credits")
		}
		for _, o := range in.Observations {
			switch o.Evidence.Source {
			case "gv100ad", "geonames", "wikidata":
			default:
				t.Fatalf("unapproved observation for %q from %q", o.Subject, o.Evidence.Source)
			}
		}
	})
	raw, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	var in projection.Input
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	checkNationalCounts(t, in)
	if len(raw) != 38_052_834 {
		t.Fatalf("national release = %d bytes", len(raw))
	}
	if len(raw) >= release.MaxInputBytes {
		t.Fatalf("candidate too large: %d bytes", len(raw))
	}
	store := newPilotStore(t)
	version := store.publish(t, raw)
	// Pin the independently checked row assignments, including coordinates and AGS.
	const expected = "r1-5a400609e27480cefa4d09df49a42357223f75d7f36427639cf583c49825bc44"
	if version != expected {
		t.Fatalf("national release = %s, want %s", version, expected)
	}
	store.load(t)
	t.Logf("%s: %d places, %d observations, %d bytes", version, len(in.Places), len(in.Observations), len(raw))
	client := pilotClient{store.handler, version, in.Date}
	client.checkNationalHTTP(t)
}

func checkNationalCounts(t *testing.T, in projection.Input) {
	t.Helper()
	counts := make(map[geography.Role]int)
	retired := 0
	for _, p := range in.Places {
		if p.Status == "retired" {
			retired++
			continue
		}
		counts[p.Role]++
	}
	if counts[geography.Municipality] != 10743 || counts[geography.Settlement] != 77400 ||
		counts[geography.District] != 12 || counts[geography.Country] != 1 || retired != 3 {
		t.Fatalf("unexpected active places %v, retired %d", counts, retired)
	}
}

func (c pilotClient) checkNationalHTTP(t *testing.T) {
	t.Helper()
	c.checkCards(t)
	berlin := snapshotID(lateGeoNamesRevision, "2950159")
	card := c.get(t, "/locations/"+berlin).Data
	if card.ID != berlin || card.Type != "settlement" || card.Name != "Berlin" || card.ParentID != "de" {
		t.Fatalf("unexpected Berlin settlement: %+v", card)
	}
	c.checkBerlin(t)
}
