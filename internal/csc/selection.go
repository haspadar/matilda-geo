package csc

import (
	"io/fs"
	"strconv"
	"strings"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
)

const release = "v6.6.0-export.2"

type Selection struct {
	Report   Report         `json:"coverage"`
	Included int            `json:"included"`
	Excluded map[string]int `json:"excluded"`
	Codes    []string       `json:"-"`
}

type candidate struct {
	input     projection.Input
	selection Selection
}

type facts struct {
	ID             int      `json:"id"`
	Name           string   `json:"name"`
	Native         string   `json:"native"`
	Latitude       *float64 `json:"latitude,string"`
	Longitude      *float64 `json:"longitude,string"`
	Population     *int     `json:"population"`
	PopulationYear *int     `json:"population_year"`
	Wikidata       string   `json:"wikiDataId"`
}

// Append extends dest only after all pinned files and source links pass verification.
// Included and Excluded count target city rows outside Germany.
func Append(input, repository fs.FS, dest *projection.Input) (Selection, error) {
	out := candidate{input: *dest, selection: Selection{Excluded: make(map[string]int)}}
	report, err := inspect(input, repository, &out)
	if err != nil {
		return Selection{}, err
	}
	*dest = out.input
	out.selection.Report = report
	return out.selection, nil
}

func (out *candidate) addCountry(c country) {
	out.add(projection.Place{ID: strings.ToLower(c.Code), Role: geography.Country, ISO: c.Code}, c.facts, "countries")
}

func (out *candidate) addCity(c city) {
	var role geography.Role
	switch c.Type {
	case "city", "town", "village", "capital", "settlement", "locality":
		role = geography.Settlement
	case "municipality":
		role = geography.Municipality
	case "district", "borough", "section":
		role = geography.District
	default:
		kind := c.Type
		if kind == "" {
			kind = "untyped"
		}
		out.selection.Excluded[kind]++
		return
	}
	out.add(projection.Place{
		ID: "csc-" + strconv.Itoa(c.ID), CountryID: strings.ToLower(c.Code), Role: role,
	}, c.facts, "cities")
	out.selection.Included++
}

func (out *candidate) add(place projection.Place, f facts, collection string) {
	o := geography.Observation{
		Subject: place.ID,
		Evidence: geography.Evidence{
			Source: "csc", Revision: release, Record: collection + "/" + strconv.Itoa(f.ID),
			Observed: "2026-12-28", Basis: "direct", Support: "snapshot",
		},
		Names:      []geography.Name{{Text: f.Name, Role: "label"}},
		Population: f.Population, PopulationYear: f.PopulationYear,
	}
	if f.Native != "" && f.Native != f.Name {
		o.Names = append(o.Names, geography.Name{Text: f.Native, Role: "alias"})
	}
	if f.Latitude != nil || f.Longitude != nil {
		o.Point = &geography.Point{Latitude: f.Latitude, Longitude: f.Longitude, Purpose: "location"}
	}
	if f.Wikidata != "" {
		o.ExternalIDs = []geography.ExternalID{{Namespace: "wikidata", Value: f.Wikidata, Status: "candidate"}}
	}
	out.input.Places = append(out.input.Places, place)
	out.input.Observations = append(out.input.Observations, o)
}
