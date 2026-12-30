package csc

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
)

func TestAppendRequiresPinnedExport(t *testing.T) {
	dest := projection.Input{Date: "2026-12-28", Places: []projection.Place{{ID: "de"}}}
	got, err := Append(fstest.MapFS{}, os.DirFS("../.."), &dest)
	if !errors.Is(err, fs.ErrNotExist) || !reflect.DeepEqual(got, Selection{}) || len(dest.Places) != 1 {
		t.Fatalf("unverified append: %+v, %+v, %v", got, dest, err)
	}
}

func TestSelectionFromCoverage(t *testing.T) {
	const countries = `[{"id":1,"iso2":"DE"},{"id":3,"iso2":"EH"},{"id":8,"iso2":"KG","name":"Kyrgyzstan","native":"Kyrgyzstan"}]`
	const states = `[{"id":4,"country_id":1,"country_code":"DE"},{"id":9,"country_id":8,"country_code":"KG"}]`
	cities := compressed(t, `[
  {"country_id":1,"country_code":"DE","state_id":4,"type":"city"},
  {"country_id":3,"country_code":"EH","type":"adm1"},
  {"country_id":8,"country_code":"KG","state_id":9,"type":"adm2"},
  {"country_id":8,"country_code":"KG","state_id":9,"type":null},
  {"country_id":8,"country_code":"KG","state_id":9,"id":2,"type":"town","name":"Toktogul","native":"Токтогул",
   "latitude":"41.9","longitude":"72.9","population":0,"population_year":2020,"wikiDataId":"Q1"},
  {"country_id":8,"country_code":"KG","state_id":9,"id":3,"type":"district","name":"Toktogul"},
  {"country_id":8,"country_code":"KG","state_id":9,"id":4,"type":"municipality","name":"Toktogul"}
 ]`)
	out := candidate{selection: Selection{Excluded: map[string]int{}}}
	_, err := measure([]byte("code\nDE\nKG\n"), []byte(countries), []byte(states), cities, &out)
	if err != nil {
		t.Fatal(err)
	}
	s := out.selection
	if s.Included != 3 || !maps.Equal(s.Excluded, map[string]int{"adm2": 1, "untyped": 1}) || !slices.Equal(s.Codes, []string{"DE", "KG"}) {
		t.Fatalf("selection: %+v", s)
	}
	want := []projection.Place{
		{ID: "kg", ISO: "KG", Role: geography.Country},
		{ID: "csc-2", CountryID: "kg", Role: geography.Settlement},
		{ID: "csc-3", CountryID: "kg", Role: geography.District},
		{ID: "csc-4", CountryID: "kg", Role: geography.Municipality},
	}
	obs := out.input.Observations
	if !reflect.DeepEqual(out.input.Places, want) || len(obs) != len(want) || len(obs[0].Names) != 1 || obs[2].Population != nil {
		t.Fatalf("records: %+v", out.input)
	}
	town := geography.Observation{
		Subject: "csc-2",
		Evidence: geography.Evidence{
			Source: "csc", Record: "cities/2", Revision: "v6.6.0-export.2",
			Observed: "2026-12-28", Basis: "direct", Support: "snapshot",
		},
		Names:       []geography.Name{{Text: "Toktogul", Role: "label"}, {Text: "Токтогул", Role: "alias"}},
		ExternalIDs: []geography.ExternalID{{Namespace: "wikidata", Value: "Q1", Status: "candidate"}},
		Point:       &geography.Point{Latitude: new(41.9), Longitude: new(72.9), Purpose: "location"},
		Population:  new(0), PopulationYear: new(2020),
	}
	if !reflect.DeepEqual(obs[1], town) {
		t.Fatalf("town: %+v", obs[1])
	}
}
