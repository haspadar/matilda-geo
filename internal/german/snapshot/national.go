package snapshot

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"slices"
	"strconv"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/projection"
)

const registerDate = "2026-11-30"

// These IDs identify rows within the pinned snapshots only. No cross-release
// continuity or match between distinct sources follows from their construction.
func snapshotID(revision, locator string) string {
	digest := sha256.Sum256([]byte(revision + ":" + locator))
	return fmt.Sprintf("p%x", digest[:10])
}

func addRegister(in *projection.Input, groups []german.Group) {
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
				// The selection already contains the independently reviewed ADM4 spelling.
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

func addPopulated(in *projection.Input, dir string) error {
	const digest = "fa8a7087ff83e8ed3c7461bffcedd26d9122d2e3e70b69e44532a4aa48f76c23"
	raw, err := readPinned(dir, "populated.csv", digest)
	if err != nil {
		return err
	}
	rows, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil {
		return err
	}
	if len(rows) != 82556 || !slices.Equal(rows[0], []string{"locator", "feature", "name", "latitude", "longitude"}) {
		return fmt.Errorf("expected 82555 populated places with coordinates")
	}
	// These possible overlaps are neither new identities nor confirmed matches.
	pending := map[string]string{
		"2885175": "koettendorf", "2877607": "linda", "2872617": "mechelroda-village", "2890919": "kiliansroda-village",
	}
	var selected, held, reused int
	for _, row := range rows[1:] {
		switch row[1] {
		case "PPL", "PPLA", "PPLA2", "PPLA3", "PPLA4", "PPLA5", "PPLC", "PPLF", "PPLL":
			selected++
		default:
			continue
		}
		if _, ok := pending[row[0]]; ok {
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
		o, err := populatedObservation(id, row)
		if err != nil {
			return fmt.Errorf("GeoNames %s: %w", row[0], err)
		}
		in.Observations = append(in.Observations, o)
	}
	if selected != 77400 || held != len(pending) || reused != 1 {
		return fmt.Errorf("selected %d, unresolved %d, reused %d", selected, held, reused)
	}
	return nil
}

func populatedObservation(id string, row []string) (geography.Observation, error) {
	latitude, err := strconv.ParseFloat(row[3], 64)
	if err != nil {
		return geography.Observation{}, err
	}
	longitude, err := strconv.ParseFloat(row[4], 64)
	if err != nil {
		return geography.Observation{}, err
	}
	return geography.Observation{
		Subject: id,
		Evidence: geography.Evidence{Source: "geonames", Revision: lateGeoNamesRevision, Record: row[0],
			Observed: lateCutoff, Basis: "direct", Support: "snapshot"},
		Names: []geography.Name{{Text: row[2], Role: "label"}},
		Point: &geography.Point{Latitude: &latitude, Longitude: &longitude, Purpose: "populated place"},
	}, nil
}
