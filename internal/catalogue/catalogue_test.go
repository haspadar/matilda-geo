package catalogue_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

func snapshot() []catalogue.Location {
	return []catalogue.Location{
		{ID: "de", Type: "country", Name: "Germany", ISO: "DE"},
		{ID: "csc-state-1", Type: "state", Name: "Bavaria", CountryID: "de", ParentID: "de"},
		{ID: "csc-2", Type: "region", Name: "Munich", Native: "München", Aliases: []string{"Minga"},
			Translations: map[string]string{"pt-BR": "Munique", "ru": "Мюнхен"},
			CountryID:    "de", StateID: "csc-state-1", ParentID: "csc-state-1",
			Latitude: new(90.0), Longitude: new(-180.0), Population: new(0), PopulationYear: new(2026)},
		{ID: "csc-1", Type: "urban district", Name: "Munich East", CountryID: "de", StateID: "csc-state-1", ParentID: "csc-2"},
		{ID: "csc-state-2", Type: "state", Name: "Oberbayern", CountryID: "de", ParentID: "csc-state-1"},
		{ID: "mo", Type: "country", Name: "Macao", ISO: "MO"},
		{ID: "local-mo", Type: "section", Name: "Sé", CountryID: "mo", ParentID: "mo"},
	}
}

func build(t *testing.T, rows []catalogue.Location) *catalogue.Catalogue {
	t.Helper()
	c, err := catalogue.NewLocations("v", "2026-12-28", "CSC", rows)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func browse(t *testing.T, c *catalogue.Catalogue, f catalogue.Filter, ids ...string) catalogue.Page {
	t.Helper()
	page, err := c.Browse(f)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range page.Items {
		got = append(got, l.ID)
	}
	if page.Items == nil || !slices.Equal(got, ids) {
		t.Fatalf("Browse(%+v) returned %+v, want %v", f, page, ids)
	}
	return page
}

func TestCurrentPages(t *testing.T) {
	c := build(t, snapshot())
	f := catalogue.Filter{Q: " munich ", Limit: 1}
	if !browse(t, c, f, "csc-1").More {
		t.Fatal("missing continuation")
	}
	f.Offset = 1
	if browse(t, c, f, "csc-2").More {
		t.Fatal("spurious continuation")
	}
	f.Offset = math.MaxInt
	browse(t, c, f)
	browse(t, c, catalogue.Filter{ParentID: "csc-state-1", Limit: 100}, "csc-2", "csc-state-2")
	browse(t, c, catalogue.Filter{Type: "region", CountryID: "de", StateID: "csc-state-1",
		ParentID: "csc-state-1", Q: "min", Limit: 1}, "csc-2")
	browse(t, c, catalogue.Filter{StateID: "csc-state-2", CountryID: "de", Q: "Munich", Limit: 1})
	browse(t, c, catalogue.Filter{Type: "unknown", Limit: 1})
	browse(t, c, catalogue.Filter{CountryID: "at", Limit: 1})
}

func TestSearchSpellingsAndLocalization(t *testing.T) {
	c := build(t, snapshot())
	for _, tc := range []struct{ query, lang, want string }{
		{"Mu\u0308N", "pt-br", "Munique"}, {"Muniqu", "en", "Munich"}, {"MING", "ru", "Мюнхен"}, {"мюн", "fr", "Munich"},
	} {
		page := browse(t, c, catalogue.Filter{Q: tc.query, Lang: tc.lang, Limit: 2}, "csc-2")
		if page.Items[0].Name != tc.want {
			t.Errorf("%+v: %+v", tc, page)
		}
	}
}

func TestCurrentSnapshotOwnsAllValues(t *testing.T) {
	rows := snapshot()
	c := build(t, rows)
	change := func(l *catalogue.Location) {
		l.Translations["ru"] = "changed"
		l.Aliases[0] = "changed"
		*l.Latitude, *l.Longitude = 1, 2
		*l.Population, *l.PopulationYear = 1, 2
	}
	change(&rows[2])
	for range 2 {
		page := browse(t, c, catalogue.Filter{ID: "csc-2", Limit: 1}, "csc-2")
		l := &page.Items[0]
		if l.Translations["ru"] != "Мюнхен" || !slices.Equal(l.Aliases, []string{"Minga"}) ||
			*l.Latitude != 90 || *l.Longitude != -180 || *l.Population != 0 || *l.PopulationYear != 2026 {
			t.Fatal(l)
		}
		change(l)
	}
}

func TestInvalidFilter(t *testing.T) {
	c := build(t, snapshot())
	for _, f := range []catalogue.Filter{
		{}, {Limit: 101}, {Limit: 1, Offset: -1}, {Limit: 1, ID: "A"}, {Limit: 1, StateID: "a/b"},
		{Limit: 1, Type: " city"}, {Limit: 1, Q: " "}, {Limit: 1, Lang: "de-DE-"},
	} {
		if _, err := c.Browse(f); !errors.Is(err, catalogue.ErrInvalid) {
			t.Errorf("%+v: %v", f, err)
		}
	}
	if _, err := c.Browse(catalogue.Filter{ID: "at", Limit: 1}); !errors.Is(err, catalogue.ErrUnknown) {
		t.Fatal(err)
	}
}

func TestInvalidLocation(t *testing.T) {
	type row = catalogue.Location
	for name, change := range map[string]func([]row){
		"duplicate":          func(r []row) { r[2].ID = r[3].ID },
		"wrong ISO":          func(r []row) { r[0].ISO = "AT" },
		"country parent":     func(r []row) { r[0].ParentID = "mo" },
		"state identity":     func(r []row) { r[4].ID = "csc-42" },
		"state country":      func(r []row) { r[4].CountryID = "mo" },
		"city identity":      func(r []row) { r[3].ID = "csc-0" },
		"missing state":      func(r []row) { r[2].StateID = "" },
		"wrong state":        func(r []row) { r[3].StateID = r[4].ID },
		"wrong country":      func(r []row) { r[3].CountryID = "mo" },
		"missing country":    func(r []row) { r[3].CountryID = "at" },
		"missing parent":     func(r []row) { r[3].ParentID = "csc-4" },
		"cycle":              func(r []row) { r[2].ParentID = r[3].ID },
		"missing name":       func(r []row) { r[2].Name = " " },
		"control":            func(r []row) { r[2].Type = "bad\nvalue" },
		"empty alias":        func(r []row) { r[2].Aliases = []string{""} },
		"bad language":       func(r []row) { r[2].Translations["_"] = "A" },
		"duplicate language": func(r []row) { r[2].Translations["PT-br"] = "B" },
		"partial point":      func(r []row) { r[2].Latitude = nil },
		"latitude":           func(r []row) { r[2].Latitude = new(91.0) },
		"longitude":          func(r []row) { r[2].Longitude = new(math.NaN()) },
		"population":         func(r []row) { r[2].Population = new(-1) },
		"unassociated year":  func(r []row) { r[2].Population = nil },
	} {
		t.Run(name, func(t *testing.T) {
			rows := snapshot()
			change(rows)
			if c, err := catalogue.NewLocations("v", "2026-12-28", "CSC", rows); err == nil || c != nil {
				t.Fatal("accepted invalid location")
			}
		})
	}
}

func TestLegacyParentUsesLatestDirectObservation(t *testing.T) {
	records := []catalogue.Record{
		{ID: "de", Role: "country"},
		{ID: "east", Role: "municipality", CountryID: "de"},
		{ID: "west", Role: "municipality", CountryID: "de"},
		{ID: "old", Role: "municipality", CountryID: "de", Status: "retired"},
		{ID: "ward", Role: "district", CountryID: "de", Names: []catalogue.Name{
			{Role: "label", Text: "Mitte", Lang: "de"}, {Role: "alias", Text: "Centre"},
		}},
	}
	browse(t, catalogue.New(records, nil), catalogue.Filter{Type: "municipality", Limit: 10}, "east", "west")
	const date = "2026-01-01"
	newer := catalogue.Claim{Child: "ward", Level: "municipality", Parent: "east", Kind: "snapshot", Observed: "2025-12-01"}
	earlier := newer
	earlier.Parent, earlier.Observed = "west", "2025-01-01"
	for _, tc := range []struct{ name, kind, observed, parent string }{
		{"conflicting", "snapshot", newer.Observed, "de"},
		{"future", "snapshot", "2027-01-01", "east"},
		{"inferred", "inference", date, "east"},
		{"replaced", "interval", date, "west"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			other := earlier
			other.Kind, other.Observed = tc.kind, tc.observed
			c := catalogue.NewRelease("v", date, records, []catalogue.Claim{newer, earlier, other})
			browse(t, c, catalogue.Filter{ParentID: tc.parent, Q: "cent", Limit: 1}, "ward")
		})
	}
}
