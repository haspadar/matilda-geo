package csc

import (
	"testing"
)

func TestSelectCurrentHierarchy(t *testing.T) {
	const countries = `[{"id":1,"iso2":"DE","iso3":"DEU","emoji":"🇩🇪","name":"Germany"}]`
	const states = `[{"id":4,"country_id":1,"country_code":"DE","name":"Berlin","translations":[]}]`
	cities := compressed(t, `[
 {"id":11,"name":"Mitte","type":"section","parent_id":"10","country_id":1,"country_code":"DE","state_id":4,"type_local":"Bezirk"},
 {"id":10,"name":"Berlin","country_id":1,"country_code":"DE","state_id":4,"type":"city","population":0,"timezone":"Europe/Berlin","latitude":"52.5","longitude":"13.4","translations":{"ru":"Берлин","fr":""}},
 {"id":12,"country_id":1,"country_code":"DE","state_id":4,"type":"historical"}
 ]`)
	var out candidate
	_, err := measure([]byte("code\nDE\n"), []byte(countries), []byte(states), cities, &out)
	if err != nil || len(out.rows) != 4 {
		t.Fatalf("rows: %+v, %v", out.rows, err)
	}
	country, state, district, city := out.rows[0], out.rows[1], out.rows[2], out.rows[3]
	if country.ID != "de" || country.Flag != "🇩🇪" || country.ISO3 != "DEU" || state.ID != "csc-state-4" || state.ParentID != country.ID ||
		city.ID != "csc-10" || city.ParentID != state.ID || district.ParentID != city.ID || district.TypeLocal != "Bezirk" ||
		city.Population == nil || *city.Population != 0 || city.Timezone != "Europe/Berlin" || city.Latitude == nil || *city.Latitude != 52.5 ||
		len(city.Translations) != 1 || city.Translations["ru"] != "Берлин" {
		t.Fatal(out.rows)
	}
}
