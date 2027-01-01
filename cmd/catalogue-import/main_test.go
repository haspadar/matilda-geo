package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/csc"
)

func TestCSCImportModes(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-country", "DE"}, "flag provided but not defined: -country"},
		{[]string{"-additions", ""}, "empty additions path"},
		{[]string{"extra"}, "expected -csc"},
	} {
		args := []string{"-csc", "input", "-out", "output"}
		err := run(append(args, tc.args...), io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("arguments %q: %v", tc.args, err)
		}
	}
}

func TestInvalidAdditionsPath(t *testing.T) {
	err := run([]string{"-additions", filepath.Join(t.TempDir(), "missing")}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("missing file: %v", err)
	}
}

func TestCSCImportRejectsMissingInputs(t *testing.T) {
	t.Chdir("../..")
	dir := t.TempDir()
	var report bytes.Buffer
	args := []string{"-csc", dir, "-out", filepath.Join(dir, "candidate")}
	if err := run(args, &report, io.Discard); err == nil || !strings.Contains(err.Error(), "countries.json") || report.Len() != 0 {
		t.Fatalf("missing CSC source: %v, %q", err, report.String())
	}
}

func TestCSCReportFailureAfterSave(t *testing.T) {
	out := filepath.Join(t.TempDir(), "candidate.json")
	_, writer := io.Pipe()
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	report := csc.Summary{}
	data := []byte("complete candidate")
	err := saveCSC(out, data, report, writer)
	if !errors.Is(err, io.ErrClosedPipe) || !strings.Contains(err.Error(), "saved "+out) {
		t.Fatalf("missing saved path: %v", err)
	}
	if err := saveCSC(out, nil, report, io.Discard); !errors.Is(err, os.ErrExist) {
		t.Fatalf("retry: %v", err)
	}
	if read(t, out) != string(data) {
		t.Fatal("candidate changed after report failure")
	}
}

func bundledLocations(t *testing.T) []catalogue.Location {
	t.Helper()
	source := []catalogue.Location{
		{ID: "csc-77340", CountryID: "nl", StateID: "csc-state-2612", Name: "Amsterdam", Type: "city"},
		{ID: "csc-77341", CountryID: "nl", StateID: "csc-state-2612", Name: "Amsterdam-Zuidoost", Type: "section", ParentID: "csc-77340"},
		{ID: "csc-30620", CountryID: "dk", StateID: "csc-state-1530", Name: "Copenhagen", Type: "capital"},
		{ID: "csc-state-1376", CountryID: "be", Name: "Brussels-Capital", Type: "state"},
		{ID: "csc-state-4991", CountryID: "fr", Name: "Doubs", Type: "state"},
	}
	rows, err := csc.Merge(source, defaultChanges)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestBundledLocalities(t *testing.T) {
	rows := bundledLocations(t)
	for _, want := range []catalogue.Location{
		{ID: "local-copenhagen-valby", CountryID: "dk", Name: "Valby", Type: "section", TypeLocal: "bydel",
			ParentID: "csc-30620", StateID: "csc-state-1530"},
		{ID: "local-doubs-abbans-dessus", CountryID: "fr", Name: "Abbans-Dessus", Type: "municipality", TypeLocal: "commune",
			ParentID: "csc-state-4991", StateID: "csc-state-4991", Aliases: []string{"Abbans Dessus"}},
	} {
		t.Run(want.Name, func(t *testing.T) {
			i := slices.IndexFunc(rows, func(row catalogue.Location) bool { return row.ID == want.ID })
			if i < 0 {
				t.Fatalf("missing location %s", want.ID)
			}
			got := rows[i]
			if got.Name != want.Name || got.Type != want.Type || got.TypeLocal != want.TypeLocal ||
				got.ParentID != want.ParentID || got.CountryID != want.CountryID || got.StateID != want.StateID ||
				!slices.Equal(got.Aliases, want.Aliases) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestBundledAmsterdamDistricts(t *testing.T) {
	rows := bundledLocations(t)
	want := map[string]string{"csc-77341": "Amsterdam-Zuidoost",
		"local-amsterdam-centrum":    "Centrum",
		"local-amsterdam-oost":       "Oost",
		"local-amsterdam-noord":      "Noord",
		"local-amsterdam-west":       "West",
		"local-amsterdam-zuid":       "Zuid",
		"local-amsterdam-nieuw-west": "Nieuw-West",
		"local-amsterdam-westpoort":  "Westpoort"}
	for _, row := range rows {
		if row.ParentID != "csc-77340" {
			continue
		}
		if row.ID == "csc-77341" && !slices.Equal(row.Aliases, []string{"Zuidoost"}) {
			t.Fatal(row)
		}
		if want[row.ID] != row.Name {
			t.Fatalf("unexpected district %s %s", row.ID, row.Name)
		}
		delete(want, row.ID)
		if row.CountryID != "nl" || row.StateID != "csc-state-2612" || row.Type != "section" {
			t.Fatal(row)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing districts: %v", want)
	}
}

func TestBrusselsMunicipalities(t *testing.T) {
	names := map[string]string{}
	for _, row := range bundledLocations(t) {
		if row.ParentID != "csc-state-1376" {
			continue
		}
		if row.Type != "municipality" || row.CountryID != "be" || row.StateID != row.ParentID ||
			row.Translations["fr"] != row.Name || row.Translations["nl"] == "" {
			t.Fatalf("incomplete municipality: %+v", row)
		}
		names[row.Name] = row.Translations["nl"]
	}
	if len(names) != 17 || names["Watermael-Boitsfort"] != "Watermaal-Bosvoorde" || names["Ixelles"] != "Elsene" {
		t.Errorf("unexpected Brussels additions: %v", names)
	}
}
