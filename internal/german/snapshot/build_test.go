package snapshot

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/projection"
)

func TestBuildRejectsUnqualifiedProjection(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "earlier.csv")
	if raw, err := Build(dir); raw != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing projection: got %d bytes, %v", len(raw), err)
	}
	if err := os.WriteFile(path, []byte("malformed"), 0600); err != nil {
		t.Fatal(err)
	}
	if raw, err := Build(dir); raw != nil || err == nil || !strings.Contains(err.Error(), "earlier.csv SHA-256") {
		t.Fatalf("expected digest check before CSV parsing, got %d bytes, %v", len(raw), err)
	}
	if err := os.Truncate(path, 4<<20+1); err != nil {
		t.Fatal(err)
	}
	if raw, err := Build(dir); raw != nil || err == nil || !strings.Contains(err.Error(), "at most") {
		t.Fatalf("oversized projection: got %d bytes, %v", len(raw), err)
	}
}

func TestRegisterKeepsReviewedIdentities(t *testing.T) {
	t.Parallel()
	in := projection.Input{System: "civil", Observations: []geography.Observation{
		{Subject: "berlin", Evidence: geography.Evidence{Source: "gv100ad", Observed: registerDate, Record: "1"}},
		{Subject: "old", Evidence: geography.Evidence{Source: "gv100ad", Observed: "2024-12-31", Record: "3"}},
	}}
	addRegister(&in, []german.Group{
		{Code: "11000000", Register: []german.Record{{Locator: "1"}}},
		{Code: "09171113", Register: []german.Record{{Locator: "2"}}},
		{Code: "14522275", Register: []german.Record{{Locator: "3", Revision: "later"}}},
	})
	if len(in.Places) != 1 || len(in.Observations) != 4 || in.Observations[2].Subject != "burgkirchen" ||
		in.Observations[3].Subject != in.Places[0].ID || in.Places[0].ID == "old" || in.Places[0].Role != geography.Municipality {
		t.Fatalf("unexpected register expansion: %+v", in)
	}
}

func TestCandidateRejectsInvalidProjection(t *testing.T) {
	t.Parallel()
	if raw, err := candidate(projection.Input{}, comparisonID); err == nil || raw != nil {
		t.Fatalf("invalid projection: got %d bytes, %v", len(raw), err)
	}
}

func TestCandidateRejectsChangedRelease(t *testing.T) {
	t.Parallel()
	in := projection.Input{
		Date: lateCutoff, System: "civil",
		Places: []projection.Place{{ID: "de", Role: geography.Country, ISO: "DE"}},
		Observations: []geography.Observation{{
			Subject: "de",
			Evidence: geography.Evidence{Source: "geonames", Revision: "1", Record: "2921044",
				Observed: lateCutoff, Basis: "direct", Support: "snapshot"},
			Names: []geography.Name{{Text: "Deutschland", Role: "label"}},
		}},
	}
	if raw, err := candidate(in, comparisonID); raw != nil || err == nil || !strings.Contains(err.Error(), "national release = r1-") {
		t.Fatalf("expected release mismatch, got %d bytes, %v", len(raw), err)
	}
}
