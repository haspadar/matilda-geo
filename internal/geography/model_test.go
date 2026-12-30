package geography_test

import (
	"math"
	"reflect"
	"testing"

	geo "github.com/haspadar/matilda-geo/internal/geography"
)

func TestIdentityAcrossRolesAndCodes(t *testing.T) {
	settlement := geo.Place{ID: "town", Role: geo.Settlement}
	unit := geo.Place{ID: "unit", Role: geo.Municipality}
	source := geo.Evidence{Source: "directory", Revision: "1", Record: "entry", Observed: before, Basis: "direct", Support: "snapshot"}
	town := geo.Observation{Subject: settlement.ID, Evidence: source,
		Names:       []geo.Name{{Text: "München", Role: "label", Language: "de"}, {Text: "Minga", Role: "alias"}},
		ExternalIDs: []geo.ExternalID{{Namespace: "directory", Value: "042", Status: "candidate"}}}
	former := geo.Observation{Subject: unit.ID, Evidence: source, ExternalIDs: []geo.ExternalID{
		{Namespace: "directory", Value: "042", Status: "confirmed"},
		{Namespace: "code", Value: "001", Status: "confirmed"},
	}}
	current := geo.Observation{Subject: unit.ID, Evidence: source,
		ExternalIDs: []geo.ExternalID{{Namespace: "code", Value: "002", Status: "confirmed"}}}
	current.Evidence.Revision, current.Evidence.Observed = "2", day
	m := build(t, []geo.Place{settlement, unit}, town, former, current)
	for _, tc := range []struct {
		place geo.Place
		facts []geo.Observation
	}{
		{settlement, []geo.Observation{town}},
		{unit, []geo.Observation{former, current}},
	} {
		got, facts, ok := m.Place(tc.place.ID)
		if !ok || got != tc.place || !reflect.DeepEqual(facts, tc.facts) {
			t.Errorf("%+v: %+v", got, facts)
		}
	}
	if _, _, ok := m.Place("042"); ok {
		t.Error("external ID became a place")
	}
}

func TestModelOwnsObservations(t *testing.T) {
	sample := func() geo.Observation {
		o := observation("new")
		o.Names = []geo.Name{{Text: "Linda", Role: "label"}}
		o.ExternalIDs = []geo.ExternalID{{Namespace: "directory", Value: "07", Status: "candidate"}}
		o.Population, o.PopulationYear = new(0), new(2021)
		o.Point = &geo.Point{Latitude: new(0.0), Longitude: new(-180.0), Purpose: "seat", AccuracyMetres: new(0.0)}
		return o
	}
	change := func(o geo.Observation) {
		o.Names[0].Text = "changed"
		o.ExternalIDs[0].Value = "changed"
		o.Relationships[0].Target = "old"
		*o.Point.Latitude, *o.Point.Longitude, *o.Point.AccuracyMetres = 50, 10, 5
		o.Point.Purpose = "centroid"
		*o.Population, *o.PopulationYear = 100, 2022
	}
	input := sample()
	m := build(t, places(), input)
	change(input)
	_, facts, _ := m.Place("linda")
	if !reflect.DeepEqual(facts, []geo.Observation{sample()}) {
		t.Fatalf("shared input: %+v", facts)
	}
	change(facts[0])
	_, again, _ := m.Place("linda")
	if !reflect.DeepEqual(again, []geo.Observation{sample()}) {
		t.Fatalf("shared result: %+v", again)
	}
}

func TestPoints(t *testing.T) {
	for _, pair := range [][2]float64{{0, 0}, {-90, 180}, {90, -180}} {
		o := observation("new")
		o.Point = &geo.Point{Latitude: &pair[0], Longitude: &pair[1], Purpose: "centroid"}
		m := build(t, places(), o)
		_, got, _ := m.Place(o.Subject)
		if !reflect.DeepEqual(got, []geo.Observation{o}) {
			t.Errorf("%v lost point or added accuracy: %+v", pair, got)
		}
	}
}

func TestInvalidPoint(t *testing.T) {
	zero := new(0.0)
	for _, tc := range []struct {
		name               string
		lat, lon, accuracy *float64
		purpose            string
	}{
		{"missing latitude", nil, zero, nil, "seat"},
		{"missing longitude", zero, nil, nil, "seat"},
		{"missing purpose", zero, zero, nil, " "},
		{"latitude", new(-90.1), zero, nil, "seat"},
		{"longitude", zero, new(180.1), nil, "seat"},
		{"infinity", new(math.Inf(1)), zero, nil, "seat"},
		{"NaN", zero, new(math.NaN()), nil, "seat"},
		{"negative accuracy", zero, zero, new(-0.1), "seat"},
		{"infinite accuracy", zero, zero, new(math.Inf(1)), "seat"},
		{"NaN accuracy", zero, zero, new(math.NaN()), "seat"},
	} {
		o := observation("new")
		o.Point = &geo.Point{Latitude: tc.lat, Longitude: tc.lon, AccuracyMetres: tc.accuracy, Purpose: tc.purpose}
		if _, err := geo.New(places(), []geo.Observation{o}); err == nil {
			t.Errorf("accepted %s", tc.name)
		}
	}
}

func TestPlaceRoles(t *testing.T) {
	for _, role := range []geo.Role{geo.Country, geo.Territory, geo.District} {
		p := geo.Place{ID: "place", Role: role}
		got, _, ok := build(t, []geo.Place{p}).Place(p.ID)
		if !ok || got != p {
			t.Errorf("lost %s", role)
		}
	}
	for _, p := range []geo.Place{{ID: " ", Role: geo.Country}, {ID: "other", Role: "node"}, {ID: "linda", Role: geo.District}} {
		if _, err := geo.New(append(places(), p), nil); err == nil {
			t.Errorf("accepted %+v", p)
		}
	}
}

func TestInvalidFacts(t *testing.T) {
	for name, change := range map[string]func(*geo.Observation){
		"population":       func(o *geo.Observation) { o.Population = new(-1) },
		"orphan year":      func(o *geo.Observation) { o.PopulationYear = new(2020) },
		"zero year":        func(o *geo.Observation) { o.Population, o.PopulationYear = new(1), new(0) },
		"long year":        func(o *geo.Observation) { o.Population, o.PopulationYear = new(1), new(10000) },
		"subject":          func(o *geo.Observation) { o.Subject = "unknown" },
		"source":           func(o *geo.Observation) { o.Evidence.Source = " " },
		"revision":         func(o *geo.Observation) { o.Evidence.Revision = "" },
		"record":           func(o *geo.Observation) { o.Evidence.Record = "" },
		"observation date": func(o *geo.Observation) { o.Evidence.Observed = "0000-01-01" },
		"basis":            func(o *geo.Observation) { o.Evidence.Basis = "unknown" },
		"support":          func(o *geo.Observation) { o.Evidence.Support = "unknown" },
		"snapshot start":   func(o *geo.Observation) { o.Evidence.From = day },
		"bad start":        func(o *geo.Observation) { o.Evidence.Support, o.Evidence.From = "interval", "2026-02-29" },
		"bad end":          func(o *geo.Observation) { o.Evidence.Support, o.Evidence.Until = "interval", "later" },
		"empty interval":   func(o *geo.Observation) { o.Evidence.Support, o.Evidence.From, o.Evidence.Until = "interval", day, day },
		"self":             func(o *geo.Observation) { o.Relationships[0].Target = o.Subject },
		"target":           func(o *geo.Observation) { o.Relationships[0].Target = "unknown" },
		"kind":             func(o *geo.Observation) { o.Relationships[0].Kind = "unknown" },
		"system":           func(o *geo.Observation) { o.Relationships[0].System = "" },
		"level":            func(o *geo.Observation) { o.Relationships[0].Level = "" },
		"name":             func(o *geo.Observation) { o.Names[0].Text = " " },
		"name role":        func(o *geo.Observation) { o.Names[0].Role = "unknown" },
		"language":         func(o *geo.Observation) { o.Names[0].Language = " " },
		"namespace":        func(o *geo.Observation) { o.ExternalIDs[0].Namespace = "" },
		"identifier":       func(o *geo.Observation) { o.ExternalIDs[0].Value = "" },
		"status":           func(o *geo.Observation) { o.ExternalIDs[0].Status = "unknown" },
	} {
		o := observation("new")
		o.Names = []geo.Name{{Text: "Linda", Role: "label"}}
		o.ExternalIDs = []geo.ExternalID{{Namespace: "directory", Value: "07", Status: "candidate"}}
		change(&o)
		if _, err := geo.New(places(), []geo.Observation{o}); err == nil {
			t.Errorf("accepted invalid %s", name)
		}
	}
}
