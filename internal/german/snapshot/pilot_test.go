package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/haspadar/matilda-geo/internal/german"
)

type pilotGroup struct {
	code, status, registerName, geoNamesID, geoNamesName string
}

type pilotCase struct {
	pilotPair
	changes []pilotGroup
	absent  []string
}

func pilotDir(t *testing.T) string {
	t.Helper()
	dir, set := os.LookupEnv("PILOT_INPUT_DIR")
	if !set {
		t.Skip("set PILOT_INPUT_DIR to the absolute directory containing earlier.csv and later.csv")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("PILOT_INPUT_DIR must be an absolute path")
	}

	return dir
}

func TestPilotInputs(t *testing.T) {
	dir := pilotDir(t)
	inputs := pairs()
	unchanged := []pilotGroup{
		{"11000000", "shared", "Berlin, Stadt", "6547539", "Berlin"},
		{"09162000", "shared", "München, Landeshauptstadt", "6559171", "München, Landeshauptstadt"},
		{"16071056", "shared", "Mellingen", "6550263", "Mellingen"},
		{"07134006", "shared", "Bergen", "6553572", "Bergen"},
		{"09189113", "shared", "Bergen", "6556395", "Bergen"},
		{"09577115", "shared", "Bergen", "6556927", "Bergen"},
		{"14523050", "shared", "Bergen", "6548528", "Bergen (Vogtland)"},
	}
	for _, pair := range []pilotCase{
		{
			pilotPair: inputs[0],
			changes: []pilotGroup{
				{"06435014", "shared", "Hanau, Brüder-Grimm-Stadt", "6557738", "Hanau"},
				{"07232096", "shared", "Obergeckler", "6554480", "Obergeckler"},
				{"07232089", "shared", "Niedergeckler", "6554473", "Niedergeckler"},
				{"16071038", "shared", "Kiliansroda", "6550251", "Kiliansroda"},
				{"16071055", "shared", "Mechelroda", "6550262", "Mechelroda"},
				{"14522275", "register_only", "Jahnatal", "", ""},
				{"14522450", "geonames_only", "", "6548755", "Jahnatal"},
				{"09171113", "shared", "Burgkirchen a.d.Alz", "6559172", "Burgkirchen a.d.Alz"},
			},
			absent: []string{"06415000", "07232503"},
		},
		{
			pilotPair: inputs[1],
			changes: []pilotGroup{
				{"06435014", "geonames_only", "", "6557738", "Hanau"},
				{"06415000", "register_only", "Hanau, Brüder-Grimm-Stadt", "", ""},
				{"07232503", "shared", "Obergeckler", "6554480", "Obergeckler"},
				{"16071038", "geonames_only", "", "6550251", "Kiliansroda"},
				{"16071055", "geonames_only", "", "6550262", "Mechelroda"},
				{"14522275", "shared", "Jahnatal", "13526918", "Jahnatal"},
				{"09171113", "shared", "Burgkirchen a.d.Alz", "6559172", "Burgkirchen an der Alz"},
			},
			absent: []string{"07232096", "07232089", "14522450"},
		},
	} {
		if !t.Run(pair.file, func(t *testing.T) {
			_, report, err := pair.read(dir)
			if err != nil {
				t.Fatal(err)
			}
			pair.checkGroups(t, report.Groups, unchanged)
		}) {
			return
		}
	}
}

func (pair pilotCase) checkGroups(t *testing.T, groups []german.Group, unchanged []pilotGroup) {
	t.Helper()
	var counts german.Expected
	byCode := make(map[string]german.Group, len(groups))
	for _, group := range groups {
		if _, exists := byCode[group.Code]; exists {
			t.Fatalf("duplicate group %s", group.Code)
		}
		byCode[group.Code] = group
		counts.Register += len(group.Register)
		counts.GeoNames += len(group.GeoNames)
		checkPilotDate(t, group.Code, "GV100AD", group.Register, pair.registerDate)
		checkPilotDate(t, group.Code, "GeoNames", group.GeoNames, pair.geoNamesDate)
	}
	if counts != pair.counts {
		t.Errorf("reported observations = %+v, want %+v", counts, pair.counts)
	}
	for _, code := range pair.absent {
		if group, exists := byCode[code]; exists {
			t.Errorf("unexpected group %+v", group)
		}
	}
	for _, want := range append(unchanged, pair.changes...) {
		group := byCode[want.code]
		if group.Status != want.status || !matchesPilotRecord(group.Register, want.registerName, "") ||
			!matchesPilotRecord(group.GeoNames, want.geoNamesName, want.geoNamesID) {
			t.Errorf("group %s = %+v, want %+v", want.code, group, want)
		}
	}
}

func matchesPilotRecord(records []german.Record, name, locator string) bool {
	if name == "" {
		return len(records) == 0
	}
	return len(records) == 1 && records[0].Name == name && (locator == "" || records[0].Locator == locator)
}

func checkPilotDate(t *testing.T, code, source string, records []german.Record, date string) {
	t.Helper()
	if len(records) > 1 {
		t.Fatalf("%s %s has %d observations, want at most one", source, code, len(records))
	}
	if len(records) == 1 && records[0].Observed != date {
		t.Fatalf("%s %s observed on %s, want %s", source, code, records[0].Observed, date)
	}
}
