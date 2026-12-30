package csc

import (
	"bytes"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

func TestSelectCurrentHierarchy(t *testing.T) {
	const countries = `[{"id":1,"iso2":"DE","iso3":"DEU","emoji":"🇩🇪","name":"Germany"}]`
	const states = `[{"id":4,"country_id":1,"country_code":"DE","name":"Berlin","translations":[]}]`
	cities := compressed(t, `[
 {"id":11,"name":"Mitte","type":"section","parent_id":"10","country_id":1,"country_code":"DE","state_id":4,"type_local":"Bezirk"},
 {"id":10,"name":"Berlin","country_id":1,"country_code":"DE","state_id":4,"type":"city","population":0,
 "timezone":"Europe/Berlin","latitude":"52.5","longitude":"13.4","translations":{"ru":"Берлин","fr":""}},
 {"id":12,"country_id":1,"country_code":"DE","state_id":4,"type":"historical"}
 ]`)
	var out candidate
	_, err := measure([]byte("code\nDE\n"), []byte(countries), []byte(states), cities, &out)
	if err != nil || len(out.rows) != 4 {
		t.Fatalf("rows: %+v, %v", out.rows, err)
	}
	country, state, district, city := out.rows[0], out.rows[1], out.rows[2], out.rows[3]
	if country.ID != "de" || country.Flag != "🇩🇪" || country.ISO3 != "DEU" || state.ID != "csc-state-4" || state.ParentID != country.ID ||
		city.ID != "csc-10" || city.ParentID != state.ID || district.ParentID != city.ID || district.TypeLocal != "Bezirk" {
		t.Fatal(out.rows)
	}
	checkCityDetails(t, city)
}

func checkCityDetails(t *testing.T, city catalogue.Location) {
	t.Helper()
	if city.Population == nil || *city.Population != 0 || city.Timezone != "Europe/Berlin" || city.Latitude == nil || *city.Latitude != 52.5 ||
		len(city.Translations) != 1 || city.Translations["ru"] != "Берлин" {
		t.Fatal(city)
	}
}

func TestValidateBeforeOmittingRepeatedSpellings(t *testing.T) {
	row := catalogue.Location{ID: "nl", Type: "country", Name: "Netherlands", ISO: "NL", ISO3: "NLD"}
	for _, labels := range []map[string]string{{"!": row.Name}, {"en": row.Name, "EN": "Holland"}} {
		row.Translations = labels
		if _, _, err := encode([]catalogue.Location{row}, Report{}); err == nil {
			t.Errorf("accepted invalid language keys: %v", labels)
		}
	}
	row.Translations = map[string]string{"en": row.Name, "nl": "Nederland"}
	raw, _, err := encode([]catalogue.Location{row}, Report{})
	if err != nil || !bytes.Contains(raw, []byte(`"translations":{"nl":"Nederland"}`)) {
		t.Fatalf("%s, %v", raw, err)
	}
}

func TestExcludedParentPreventsPublication(t *testing.T) {
	rows := []catalogue.Location{
		{ID: "nl", Type: "country", Name: "Netherlands", ISO: "NL"},
		{ID: "csc-state-1", Type: "state", Name: "North Holland", CountryID: "nl", ParentID: "nl"},
		{ID: "csc-2", Type: "city", Name: "Amsterdam", CountryID: "nl", ParentID: "csc-state-1", StateID: "csc-state-1"},
	}
	remaining, err := Merge(rows, []byte(`{"exclude":["csc-state-1"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if raw, _, err := encode(remaining, Report{}); err == nil || raw != nil {
		t.Fatalf("published dangling city: %s", raw)
	}
}
