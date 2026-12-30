package importer

import (
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/haspadar/matilda-geo/internal/csc"
	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
)

const internationalCredits = " Countries States Cities Database https://github.com/dr5hn/countries-states-cities-database " +
	"(ODbL 1.0 https://opendatacommons.org/licenses/odbl/1-0/), filtered and adapted for internal evaluation. " +
	"Not approved for redistribution."

type CombinedReport struct {
	Selection                   csc.Selection `json:"csc"`
	Supplements                 int           `json:"geonames_settlements"`
	CountriesWithoutSettlements []string      `json:"countries_without_settlements"`
	Places                      int           `json:"places"`
	Bytes                       int           `json:"bytes"`
	SHA256                      string        `json:"sha256"`
}

// Combine extends the verified German distribution without publishing it.
func Combine(base []byte, input, repository fs.FS) ([]byte, CombinedReport, error) {
	var in projection.Input
	if err := json.Unmarshal(base, &in, json.RejectUnknownMembers(true)); err != nil {
		return nil, CombinedReport{}, err
	}
	selection, err := csc.Append(input, repository, &in)
	if err != nil {
		return nil, CombinedReport{}, err
	}
	in.Date = "2026-12-28"
	in.Attribution += internationalCredits
	supplements := addCapitals(&in)
	report := CombinedReport{Selection: selection, Supplements: supplements, Places: len(in.Places)}
	report.CountriesWithoutSettlements, err = checkCoverage(in.Places, selection.Codes)
	if err != nil {
		return nil, CombinedReport{}, err
	}
	if _, err := projection.Build("international-candidate", in); err != nil {
		return nil, CombinedReport{}, err
	}
	data, err := json.Marshal(in, json.OmitZeroStructFields(true))
	if err != nil {
		return nil, CombinedReport{}, err
	}
	report.Bytes = len(data)
	report.SHA256 = fmt.Sprintf("%x", sha256.Sum256(data))
	return data, report, nil
}

func checkCoverage(places []projection.Place, codes []string) ([]string, error) {
	pending := make(map[string]bool, len(codes))
	hasSettlement := make(map[string]bool)
	for _, code := range codes {
		pending[code] = true
	}
	for _, p := range places {
		if p.Status == "retired" {
			continue
		}
		switch p.Role {
		case geography.Country:
			if !pending[p.ISO] || p.ID != strings.ToLower(p.ISO) {
				return nil, fmt.Errorf("unexpected or repeated country %q (%s)", p.ISO, p.ID)
			}
			delete(pending, p.ISO)
		case geography.Settlement:
			hasSettlement[p.CountryID] = true
		}
	}
	if len(pending) > 0 {
		return nil, errors.New("incomplete international country coverage")
	}
	missing := []string{}
	for _, code := range codes {
		if !hasSettlement[strings.ToLower(code)] {
			missing = append(missing, code)
		}
	}
	slices.Sort(missing)
	return missing, nil
}

// Selected GeoNames PPLC observations (CC BY 4.0, converted by do-me).
// The source and selection rationale are in source-evaluation/evidence.md.
func addCapitals(in *projection.Input) int {
	const revision = "105818394c11d299b30affbb115e20c9cc6981ee4d10d832a5cdb2e1f07cde70"
	entries := []struct {
		record, country, name string
		lat, lon              float64
		population            int
	}{
		{"1819729", "hk", "Hong Kong", 22.27832, 114.17469, 7396076},
		{"1821274", "mo", "Macau", 22.20056, 113.54611, 649335},
		{"3579132", "bl", "Gustavia", 17.895, -62.851, 5988},
		{"3382160", "gf", "Cayenne", 4.9381, -52.33455, 61550},
		{"3579732", "gp", "Basse-Terre", 15.99714, -61.73214, 11472},
		{"3042237", "im", "Douglas", 54.15, -4.48333, 26218},
		{"2993458", "mc", "Monaco", 43.73718, 7.42145, 32965},
		{"3578851", "mf", "Marigot", 18.06819, -63.08302, 5700},
		{"3570675", "mq", "Fort-de-France", 14.60365, -61.07418, 89995},
		{"3424934", "pm", "Saint-Pierre", 46.77914, -56.1773, 6200},
		{"8063361", "pw", "Ngerulmud", 7.50077, 134.6238, 0},
		{"935264", "re", "Saint-Denis", -20.88231, 55.4504, 154765},
		{"1546102", "tf", "Port-aux-Français", -49.34916, 70.21937, 45},
	}
	for _, e := range entries {
		id := "gn-" + e.record
		var population *int
		if e.population > 0 {
			population = &e.population
		}
		in.Places = append(in.Places, projection.Place{ID: id, Role: geography.Settlement, CountryID: e.country})
		in.Observations = append(in.Observations, geography.Observation{
			Subject: id, Evidence: geography.Evidence{Source: "geonames", Revision: revision, Record: e.record,
				Observed: "2026-12-03", Basis: "direct", Support: "snapshot"},
			Names:      []geography.Name{{Text: e.name, Role: "label"}},
			Population: population,
			Point:      &geography.Point{Latitude: &e.lat, Longitude: &e.lon, Purpose: "populated place"},
		})
	}
	return len(entries)
}
