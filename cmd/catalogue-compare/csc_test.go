package main

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/csc"
)

func TestMissingCSCInput(t *testing.T) {
	dir := t.TempDir()
	t.Chdir("../..")
	var out bytes.Buffer
	err := run([]string{"csc", "-input", dir}, nil, &out)
	if err == nil || !strings.Contains(err.Error(), "countries.json") || out.Len() != 0 {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

func TestCSCExport(t *testing.T) {
	dir := os.Getenv("CSC_INPUT_DIR")
	if dir == "" {
		t.Skip("set CSC_INPUT_DIR to the pinned CSC export directory")
	}
	t.Chdir("../..")
	var out bytes.Buffer
	if err := run([]string{"csc", "-input", dir}, nil, &out); err != nil {
		t.Fatal(err)
	}
	var report csc.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.TargetCodes != 224 || report.TargetCountries != 224 || report.TargetCityRows != 178543 ||
		report.GermanCityRows != 7601 || report.TargetPositivePopulation != 164442 || report.OutOfScopeCityRows != 3 ||
		report.TargetMissingPopulation != 14086 || report.TargetZeroPopulation != 15 ||
		report.OutOfScopeUnresolvedStates != 3 || len(report.MissingCodes) != 0 || !slices.Equal(report.CodesWithoutCities, []string{"MO"}) {
		t.Fatalf("unexpected release coverage: %s", out.String())
	}
}
