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
	for _, prefix := range []string{"/v1", "/v2"} {
		client := pilotClient{store.handler, version, in.Date, prefix}
		client.checkNationalHTTP(t)
	}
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
	for _, tc := range []struct{ date, status, parent string }{
		{registerDate, "confirmed", "de"}, {lateCutoff, "insufficient_evidence", ""},
	} {
		got := c.get(t, "/places/burgkirchen/membership?level=country&date="+tc.date).Data
		if got.Status != tc.status || got.ParentID != tc.parent {
			t.Fatalf("unexpected membership on %s: %+v", tc.date, got)
		}
	}
	berlin := snapshotID(lateGeoNamesRevision, "2950159")
	card := c.get(t, "/places/"+berlin).Data
	if card.ID != berlin || card.Role != "settlement" || card.Display.Text != "Berlin" || len(card.Parents) != 0 {
		t.Fatalf("unexpected Berlin settlement: %+v", card)
	}
	c.pages(t, "/places/berlin/descendants?date="+c.date, 100, false, nil)
	if c.prefix == "/v2" {
		c.checkBerlin(t)
	}
}
