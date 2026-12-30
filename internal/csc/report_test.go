package csc

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRejectUnverifiedInputs(t *testing.T) {
	repo := os.DirFS("../..")
	for _, tc := range []struct {
		name       string
		repository fs.FS
		input      fs.FS
		file       string
		missing    bool
	}{
		{"substituted scope", fstest.MapFS{coveragePath: {Data: make([]byte, 7947)}}, nil, coveragePath, false},
		{"missing export", repo, fstest.MapFS{}, "countries.json", true},
		{"corrupt export", repo, fstest.MapFS{"countries.json": {Data: []byte("[")}}, "countries.json", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := inspect(tc.input, tc.repository, &candidate{})
			if err == nil || !strings.Contains(err.Error(), tc.file) || !reflect.DeepEqual(got, Report{}) {
				t.Fatalf("got %+v, %v", got, err)
			}
			if tc.missing && !errors.Is(err, fs.ErrNotExist) || !tc.missing && !strings.Contains(err.Error(), "SHA-256") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

const (
	scope     = "code\nZZ\nMO\nDE\nAA\n"
	countries = `[{"id":1,"iso2":"DE"},{"id":2,"iso2":"MO"},{"id":3,"iso2":"EH"}]`
	states    = `[{"id":4,"country_id":1,"country_code":"DE"},{"id":5,"country_id":3,"country_code":"EH"}]`
)

func compressed(t *testing.T, data string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write([]byte(data)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSourceCoverage(t *testing.T) {
	cities := compressed(t, `[
		{"country_id":1,"country_code":"DE","state_id":4,"population":1},
		{"country_id":1,"country_code":"DE","state_id":4,"population":null},
		{"country_id":1,"country_code":"DE","state_id":4,"population":0},
		{"country_id":3,"country_code":"EH","state_id":null,"population":8},
		{"country_id":3,"country_code":"EH","state_id":5}
	]`)
	got, err := measure([]byte(scope), []byte(countries), []byte(states), cities, &candidate{})
	want := Report{
		Release: "v6.6.0-export.2", TargetCodes: 4, SourceCountries: 3, SourceStates: 2,
		TargetCountries: 2, TargetStates: 1, TargetCityRows: 3,
		OutOfScopeCityRows: 2, OutOfScopeUnresolvedStates: 1, TargetPositivePopulation: 1,
		TargetMissingPopulation: 1, TargetZeroPopulation: 1,
		MissingCodes: []string{"AA", "ZZ"}, CodesWithoutCities: []string{"MO"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
}

func TestInvalidReferences(t *testing.T) {
	for _, tc := range []struct{ name, countries, states, cities, problem string }{
		{"ambiguous ID", `[{"id":1,"iso2":"DE"},{"id":1,"iso2":"MO"}]`, states, "[]", "duplicate country"},
		{"state country", countries, `[{"id":4,"country_id":2,"country_code":"DE"}]`, "[]", "invalid or duplicate state"},
		{"city country", countries, states, `[{"country_id":3,"country_code":"DE","state_id":5}]`, "invalid city country"},
		{"foreign state", countries, states, `[{"country_id":1,"country_code":"DE","state_id":5}]`, "invalid city state"},
		{"trailing data", countries, states, "[] null", "unexpected data"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := measure([]byte(scope), []byte(tc.countries), []byte(tc.states), compressed(t, tc.cities), &candidate{})
			if err == nil || !strings.Contains(err.Error(), tc.problem) || !reflect.DeepEqual(got, Report{}) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}
