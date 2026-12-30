package csc

import (
	"bytes"
	"compress/gzip"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

type Report struct {
	Release                    string   `json:"release"`
	TargetCodes                int      `json:"target_codes"`
	SourceCountries            int      `json:"source_countries"`
	SourceStates               int      `json:"source_states"`
	TargetCountries            int      `json:"target_countries"`
	TargetStates               int      `json:"target_states"`
	TargetCityRows             int      `json:"target_city_rows"`
	OutOfScopeCityRows         int      `json:"out_of_scope_city_rows"`
	GermanCityRows             int      `json:"german_city_rows"`
	TargetMissingPopulation    int      `json:"target_missing_population"`
	TargetZeroPopulation       int      `json:"target_zero_population"`
	TargetPositivePopulation   int      `json:"target_positive_population"`
	MissingCodes               []string `json:"missing_codes"`
	CodesWithoutCities         []string `json:"codes_without_cities"`
	OutOfScopeUnresolvedStates int      `json:"out_of_scope_unresolved_states"`
}

type country struct {
	facts
	Code      string `json:"iso2"`
	ISO3      string `json:"iso3"`
	Emoji     string `json:"emoji"`
	Capital   string `json:"capital"`
	Currency  string `json:"currency"`
	PhoneCode string `json:"phonecode"`
}

type parent struct {
	CountryID int    `json:"country_id"`
	Code      string `json:"country_code"`
}

type state struct {
	facts
	parent
}

type city struct {
	parent
	facts
	StateID int    `json:"state_id"`
	Type    string `json:"type"`
}

type index struct {
	candidate *candidate
	target    map[string]bool
	countries map[string]int
	states    map[int]int
	hasCities map[string]bool
}

func measure(coverage, countries, states, cities []byte, output *candidate) (Report, error) {
	rows, err := csv.NewReader(bytes.NewReader(coverage)).ReadAll()
	if err != nil {
		return Report{}, err
	}
	idx := index{
		candidate: output,
		target:    map[string]bool{}, countries: map[string]int{},
		states: map[int]int{}, hasCities: map[string]bool{},
	}
	for _, row := range rows[1:] {
		idx.target[row[0]] = true
	}
	report := Report{
		Release: release, TargetCodes: len(idx.target),
		MissingCodes: []string{}, CodesWithoutCities: []string{},
	}
	if err := idx.loadCountries(countries, &report); err != nil {
		return Report{}, err
	}
	if err := idx.loadStates(states, &report); err != nil {
		return Report{}, err
	}
	if err := idx.countCities(cities, &report); err != nil {
		return Report{}, fmt.Errorf("json-cities.json.gz: %w", err)
	}
	for code := range idx.target {
		switch {
		case idx.countries[code] == 0:
			report.MissingCodes = append(report.MissingCodes, code)
		case !idx.hasCities[code]:
			report.CodesWithoutCities = append(report.CodesWithoutCities, code)
		}
	}
	slices.Sort(report.MissingCodes)
	slices.Sort(report.CodesWithoutCities)
	return report, nil
}

func (idx index) loadCountries(countries []byte, report *Report) error {
	var records []country
	if err := json.Unmarshal(countries, &records); err != nil {
		return fmt.Errorf("countries.json: %w", err)
	}
	ids := map[int]bool{}
	for _, c := range records {
		if c.ID <= 0 || ids[c.ID] || c.Code == "" || idx.countries[c.Code] != 0 {
			return fmt.Errorf("invalid or duplicate country %d (%s)", c.ID, c.Code)
		}
		ids[c.ID] = true
		idx.countries[c.Code] = c.ID
		if idx.target[c.Code] {
			report.TargetCountries++
			if idx.candidate != nil {
				idx.candidate.addCountry(c)
			}
		}
	}
	report.SourceCountries = len(records)
	return nil
}

func (idx index) loadStates(states []byte, report *Report) error {
	var regions []state
	if err := json.Unmarshal(states, &regions); err != nil {
		return fmt.Errorf("states.json: %w", err)
	}
	for _, s := range regions {
		if s.ID <= 0 || idx.states[s.ID] != 0 || !idx.validCountry(s.parent) {
			return fmt.Errorf("invalid or duplicate state %d (%s)", s.ID, s.Code)
		}
		idx.states[s.ID] = s.CountryID
		if idx.target[s.Code] {
			report.TargetStates++
			if idx.candidate != nil {
				idx.candidate.addState(s)
			}
		}
	}
	report.SourceStates = len(regions)
	return nil
}

func (idx index) validCountry(p parent) bool {
	return p.CountryID > 0 && idx.countries[p.Code] == p.CountryID
}

func (idx index) countCities(data []byte, report *Report) error {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	err = idx.readCities(json.NewDecoder(reader), report)
	return errors.Join(err, reader.Close())
}

func (idx index) readCities(dec *json.Decoder, report *Report) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('[') {
		return errors.New("expected a city array")
	}
	for dec.More() {
		var c city
		if err := dec.Decode(&c); err != nil {
			return err
		}
		if err := idx.count(c, report); err != nil {
			return err
		}
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return err
		}
		return errors.New("unexpected data after city array")
	}
	return nil
}

func (idx index) count(c city, report *Report) error {
	if !idx.validCountry(c.parent) {
		return fmt.Errorf("invalid city country %d (%s)", c.CountryID, c.Code)
	}
	validState := idx.states[c.StateID] == c.CountryID
	if !idx.target[c.Code] {
		report.OutOfScopeCityRows++
		if !validState {
			report.OutOfScopeUnresolvedStates++
		}
		return nil
	}
	if !validState {
		return fmt.Errorf("invalid city state %d (%s)", c.StateID, c.Code)
	}
	idx.hasCities[c.Code] = true
	report.TargetCityRows++
	switch {
	case c.Population == nil:
		report.TargetMissingPopulation++
	case *c.Population == 0:
		report.TargetZeroPopulation++
	case *c.Population > 0:
		report.TargetPositivePopulation++
	}
	if c.Code == "DE" {
		report.GermanCityRows++
	}
	if idx.candidate != nil {
		idx.candidate.addCity(c)
	}
	return nil
}
