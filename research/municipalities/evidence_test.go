package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/sample/namesdata"
	"github.com/haspadar/matilda-geo/internal/settlements"
)

const lateGeoNamesRevision = "105818394c11d299b30affbb115e20c9cc6981ee4d10d832a5cdb2e1f07cde70"

func settlementID(item string) string {
	switch item {
	case "Q1726":
		return "city"
	case "Q1796772":
		return "koettendorf"
	case "Q1825828":
		return "linda"
	case "Q651563":
		return "mechelroda-village"
	case "Q651648":
		return "kiliansroda-village"
	}
	return ""
}

func addLocalNames(t *testing.T, in *projection.Input) {
	t.Helper()
	records, err := namesdata.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range records {
		id := settlementID(r.Item)
		if r.Date != in.Date || id == "" {
			continue
		}
		in.Places = append(in.Places, projection.Place{ID: id, Role: geography.Settlement, CountryID: "de"})
		o := geography.Observation{Subject: id, Evidence: geography.Evidence{
			Source: "wikidata", Revision: r.Revision, Record: r.Item, Observed: r.Date, Basis: "direct", Support: "snapshot"}}
		// Use a German default even when the first label in the source is Belarusian.
		for _, lang := range []string{"de", "ru", "en"} {
			for _, name := range r.Names {
				if name.Language == lang && name.Role == "label" {
					o.Names = append(o.Names, geography.Name{Language: lang, Text: name.Text, Role: "label"})
				}
			}
		}
		in.Observations = append(in.Observations, o)
	}
}

// GeoNames ADM5 rows checked individually against the Berlin district
// directory. The observation date comes from the pinned GeoNames snapshot.
func addBerlin(in *projection.Input) {
	districts := []struct{ id, record, name string }{
		{"d01", "2830841", "Bezirk Spandau"},
		{"d02", "2848755", "Bezirk Reinickendorf"},
		{"d03", "2855597", "Bezirk Pankow"},
		{"d04", "2864694", "Bezirk Neukölln"},
		{"d05", "2870912", "Bezirk Mitte"},
		{"d06", "2878100", "Bezirk Lichtenberg"},
		{"d07", "3336293", "Bezirk Steglitz-Zehlendorf"},
		{"d08", "3336294", "Bezirk Charlottenburg-Wilmersdorf"},
		{"d09", "3336295", "Bezirk Friedrichshain-Kreuzberg"},
		{"d10", "3336296", "Bezirk Marzahn-Hellersdorf"},
		{"d11", "3336297", "Bezirk Tempelhof-Schöneberg"},
		{"d12", "3336298", "Bezirk Treptow-Köpenick"},
	}
	for _, d := range districts {
		in.Places = append(in.Places, projection.Place{ID: d.id, Role: geography.District, CountryID: "de"})
		in.Observations = append(in.Observations, geography.Observation{Subject: d.id,
			Evidence: geography.Evidence{Source: "geonames", Revision: lateGeoNamesRevision,
				Record: d.record, Observed: lateCutoff, Basis: "direct", Support: "snapshot"},
			Names:         []geography.Name{{Text: d.name, Language: "de", Role: "label"}},
			Relationships: membershipIn("berlin"),
		})
	}
}

func membershipIn(id string) []geography.Relationship {
	return []geography.Relationship{{Kind: "membership", Target: id, System: "civil", Level: "municipality"}}
}

func addMemberships(t *testing.T, in *projection.Input) {
	t.Helper()
	raw, err := os.ReadFile("../settlements/sample.json")
	if err != nil {
		t.Fatal(err)
	}
	var snapshots []settlements.Snapshot
	if err = json.Unmarshal(raw, &snapshots); err != nil {
		t.Fatal(err)
	}
	for _, s := range snapshots {
		for _, entry := range s.Directory {
			id := settlementID(entry.Item)
			if id == "" || entry.Date > in.Date {
				continue
			}
			parent := map[string]string{"16071056": "mellingen", "16071055": "mechelroda", "16071038": "kiliansroda"}[entry.Code]
			e := geography.Evidence{Source: entry.Source, Record: entry.Item, Revision: entry.Date,
				Observed: entry.Date, Basis: "direct", Support: "snapshot"}
			if id == "linda" && parent == "mechelroda" {
				// The transfer notice closes the old membership at the start of January.
				e.Support, e.From, e.Until = "interval", entry.Date, "2026-01-01"
				e.Source += " + https://www.vgem-mellingen.de/verzeichnis/visitenkarte.php?mandat=267814"
			}
			if entry.Effective != "" {
				e.Support, e.From = "interval", entry.Effective
				e.Source += " + " + entry.Evidence
			}
			in.Observations = append(in.Observations, geography.Observation{
				Subject: id, Evidence: e, Relationships: membershipIn(parent)})
		}
	}
}
