package csc

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/projection"
)

const release = "v6.6.0-export.2"
const credits = "Countries States Cities Database https://github.com/dr5hn/countries-states-cities-database " +
	release + " (ODbL 1.0 https://opendatacommons.org/licenses/odbl/1-0/), filtered and adapted with local changes."

type Summary struct {
	Coverage  Report `json:"coverage"`
	Locations int    `json:"locations"`
	Bytes     int    `json:"bytes"`
	SHA256    string `json:"sha256"`
}

type candidate struct {
	rows []catalogue.Location
}

// CSC also uses an empty array for missing translations.
type translations map[string]string

func (m *translations) UnmarshalJSON(raw []byte) error {
	if bytes.Equal(raw, []byte("[]")) {
		*m = nil
		return nil
	}
	return json.Unmarshal(raw, (*map[string]string)(m))
}

type facts struct {
	ID             int          `json:"id"`
	Name           string       `json:"name"`
	Native         string       `json:"native"`
	Latitude       *float64     `json:"latitude,string"`
	Longitude      *float64     `json:"longitude,string"`
	Population     *int         `json:"population"`
	PopulationYear *int         `json:"population_year"`
	Wikidata       string       `json:"wikiDataId"`
	Translations   translations `json:"translations"`
	Timezone       string       `json:"timezone"`
	ParentID       string       `json:"parent_id"`
	TypeLocal      string       `json:"type_local"`
}

func (f facts) location(id, kind string) catalogue.Location {
	if f.Latitude == nil || f.Longitude == nil {
		f.Latitude, f.Longitude = nil, nil
	}
	for lang, name := range f.Translations {
		if strings.TrimSpace(name) == "" {
			delete(f.Translations, lang)
		}
	}
	return catalogue.Location{ID: id, Name: f.Name, Type: kind, Native: f.Native, Latitude: f.Latitude, Longitude: f.Longitude,
		Population: f.Population, PopulationYear: f.PopulationYear, WikidataID: f.Wikidata,
		Translations: f.Translations, Timezone: f.Timezone, TypeLocal: f.TypeLocal}
}

func (out *candidate) addCountry(c country) {
	l := c.location(strings.ToLower(c.Code), "country")
	l.ISO, l.ISO3, l.Flag = c.Code, c.ISO3, c.Emoji
	l.Capital, l.Currency, l.PhoneCode = c.Capital, c.Currency, c.PhoneCode
	out.rows = append(out.rows, l)
}

func (out *candidate) addState(s state) {
	l := s.location("csc-state-"+strconv.Itoa(s.ID), "state")
	l.CountryID = strings.ToLower(s.Code)
	l.ParentID = l.CountryID
	if s.ParentID != "" {
		l.ParentID = "csc-state-" + s.ParentID
	}
	out.rows = append(out.rows, l)
}

func (out *candidate) addCity(c city) {
	switch c.Type {
	case "historical", "abandoned", "destroyed":
		return
	case "":
		c.Type = "unknown"
	}
	l := c.location("csc-"+strconv.Itoa(c.ID), c.Type)
	l.CountryID = strings.ToLower(c.Code)
	l.StateID = "csc-state-" + strconv.Itoa(c.StateID)
	l.ParentID = l.StateID
	if c.ParentID != "" {
		l.ParentID = "csc-" + c.ParentID
	}
	out.rows = append(out.rows, l)
}

// Build reads only the pinned CSC assets and the local edits. It never activates a release.
func Build(input, repository fs.FS, edits []byte) ([]byte, Summary, error) {
	var out candidate
	coverage, err := inspect(input, repository, &out)
	if err != nil {
		return nil, Summary{}, err
	}
	if len(coverage.MissingCodes) > 0 {
		return nil, Summary{}, fmt.Errorf("missing CSC countries: %v", coverage.MissingCodes)
	}
	rows, err := Merge(out.rows, edits)
	if err != nil {
		return nil, Summary{}, err
	}
	return encode(rows, coverage)
}

func encode(rows []catalogue.Location, coverage Report) ([]byte, Summary, error) {
	in := projection.Input{System: "csc", Date: "2026-12-28", Attribution: credits, Locations: rows}
	if _, err := projection.Build("candidate", in); err != nil {
		return nil, Summary{}, err
	}
	// The API falls back to Name for any language without a distinct spelling.
	for i := range rows {
		for lang, name := range rows[i].Translations {
			if name == rows[i].Name {
				delete(rows[i].Translations, lang)
			}
		}
	}
	raw, err := json.Marshal(in, json.Deterministic(true), json.OmitZeroStructFields(true))
	if err != nil {
		return nil, Summary{}, err
	}
	return raw, Summary{Coverage: coverage, Locations: len(rows), Bytes: len(raw), SHA256: fmt.Sprintf("%x", sha256.Sum256(raw))}, nil
}
