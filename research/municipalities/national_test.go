package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/release"
)

const registerDate = "2026-11-30"

func TestNationalPilot(t *testing.T) {
	dir, set := os.LookupEnv("NATIONAL_INPUT_DIR")
	if !set {
		t.Skip("set NATIONAL_INPUT_DIR to the absolute directory containing all three pilot CSV files")
	}
	t.Setenv("PILOT_INPUT_DIR", dir)
	withPilotSeed(t, func(t *testing.T, in projection.Input, groups []german.Group) {
		if in.Date != lateCutoff {
			return
		}
		addRegister(t, &in, groups)
		addPopulated(t, &in, dir)
		checkNational(t, in)
	})
}

// These IDs identify rows within the pinned snapshots only. No cross-release
// continuity or match between distinct sources follows from their construction.
func snapshotID(revision, locator string) string {
	digest := sha256.Sum256([]byte(revision + ":" + locator))
	return fmt.Sprintf("p%x", digest[:10])
}

func addRegister(t *testing.T, in *projection.Input, groups []german.Group) {
	t.Helper()
	reviewed := make(map[string]bool)
	for _, o := range in.Observations {
		if o.Evidence.Source == "gv100ad" && o.Evidence.Observed == registerDate {
			reviewed[o.Evidence.Record] = true
		}
	}
	for _, g := range groups {
		for _, r := range g.Register {
			if reviewed[r.Locator] {
				continue
			}
			id := snapshotID(r.Revision, r.Locator)
			if g.Code == "09171113" {
				// The seed already contains the independently reviewed ADM4 spelling.
				id = "burgkirchen"
			} else {
				in.Places = append(in.Places, projection.Place{ID: id, Role: geography.Municipality, CountryID: "de"})
			}
			in.Observations = append(in.Observations, geography.Observation{
				Subject: id,
				Evidence: geography.Evidence{Source: "gv100ad", Revision: r.Revision, Record: r.Locator,
					Observed: r.Observed, Basis: "direct", Support: "snapshot"},
				Names:         []geography.Name{{Text: r.Name, Role: "label"}},
				ExternalIDs:   []geography.ExternalID{{Namespace: "AGS", Value: g.Code, Status: "confirmed"}},
				Relationships: []geography.Relationship{{Kind: "membership", Target: "de", System: in.System, Level: "country"}},
			})
		}
	}
}

func populatedRows(t *testing.T, dir string) [][]string {
	t.Helper()
	raw, err := fs.ReadFile(os.DirFS(dir), "populated.csv")
	if err != nil {
		t.Fatal(err)
	}
	const digest = "fa8a7087ff83e8ed3c7461bffcedd26d9122d2e3e70b69e44532a4aa48f76c23"
	if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != digest {
		t.Fatalf("populated.csv SHA-256 = %s, want %s", got, digest)
	}
	rows, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 82556 || !slices.Equal(rows[0], []string{"locator", "feature", "name", "latitude", "longitude"}) {
		t.Fatal("expected 82555 populated places with coordinates")
	}
	return rows[1:]
}

func addPopulated(t *testing.T, in *projection.Input, dir string) {
	t.Helper()
	// These possible overlaps are neither new identities nor confirmed matches.
	pending := map[string]string{
		"2885175": "koettendorf", "2877607": "linda", "2872617": "mechelroda-village", "2890919": "kiliansroda-village",
	}
	var selected, held, reused int
	for _, row := range populatedRows(t, dir) {
		switch row[1] {
		case "PPL", "PPLA", "PPLA2", "PPLA3", "PPLA4", "PPLA5", "PPLC", "PPLF", "PPLL":
			selected++
		default:
			continue
		}
		if candidate, ok := pending[row[0]]; ok {
			t.Logf("unresolved GeoNames %s for %s", row[0], candidate)
			held++
			continue
		}
		id := snapshotID(lateGeoNamesRevision, row[0])
		if row[0] == "2867714" {
			id = "city"
			reused++
		} else {
			in.Places = append(in.Places, projection.Place{ID: id, Role: geography.Settlement, CountryID: "de"})
		}
		in.Observations = append(in.Observations, populatedObservation(t, id, row))
	}
	if selected != 77400 || held != len(pending) || reused != 1 {
		t.Fatalf("selected %d, unresolved %d, reused %d", selected, held, reused)
	}
}

func populatedObservation(t *testing.T, id string, row []string) geography.Observation {
	t.Helper()
	latitude, err := strconv.ParseFloat(row[3], 64)
	if err != nil {
		t.Fatal(err)
	}
	longitude, err := strconv.ParseFloat(row[4], 64)
	if err != nil {
		t.Fatal(err)
	}
	return geography.Observation{
		Subject: id,
		Evidence: geography.Evidence{Source: "geonames", Revision: lateGeoNamesRevision, Record: row[0],
			Observed: lateCutoff, Basis: "direct", Support: "snapshot"},
		Names: []geography.Name{{Text: row[2], Role: "label"}},
		Point: &geography.Point{Latitude: &latitude, Longitude: &longitude, Purpose: "populated place"},
	}
}

func checkNational(t *testing.T, in projection.Input) {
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
	raw, err := json.Marshal(in, json.OmitZeroStructFields(true))
	if err != nil {
		t.Fatal(err)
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
	if out, set := os.LookupEnv("NATIONAL_OUTPUT"); set && !t.Failed() {
		if err := writeNational(out, raw); err != nil {
			t.Fatal(err)
		}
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

func writeNational(path string, raw []byte) error {
	if !filepath.IsAbs(path) {
		return errors.New("NATIONAL_OUTPUT must be an absolute path")
	}
	dir, name := filepath.Split(path)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errors.Join(err, root.Close())
	}
	_, err = f.Write(raw)
	if err = errors.Join(err, f.Close()); err != nil {
		err = errors.Join(err, root.Remove(name))
	}
	return errors.Join(err, root.Close())
}

func TestNationalOutput(t *testing.T) {
	if err := writeNational("relative.json", nil); err == nil {
		t.Fatal("accepted a relative output path")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "candidate.json")
	if err := writeNational(path, []byte("original")); err != nil {
		t.Fatal(err)
	}
	if err := writeNational(path, []byte("replacement")); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("want existing file error, got %v", err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("expected private file, got %v, %v", info, err)
	}
	got, err := fs.ReadFile(os.DirFS(dir), "candidate.json")
	if err != nil || string(got) != "original" {
		t.Fatalf("expected original output, got %q, %v", got, err)
	}
}
