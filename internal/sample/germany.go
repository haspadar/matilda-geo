// Package sample provides a hand-written example independent of the installed catalogue.
package sample

import "github.com/haspadar/matilda-geo/internal/catalogue"

func Germany() (*catalogue.Catalogue, error) {
	return catalogue.NewLocations(catalogue.Version, "2026-12-28", "", []catalogue.Location{
		{ID: "de", Type: "country", Name: "Germany", ISO: "DE"},
		{ID: "csc-state-3009", Type: "state", Name: "Bavaria", CountryID: "de", ParentID: "de"},
		{
			ID: "csc-27540", Type: "city", Name: "Munich", CountryID: "de",
			StateID: "csc-state-3009", ParentID: "csc-state-3009",
			Aliases: []string{"Minga"}, Translations: map[string]string{"de": "München", "ru": "Мюнхен"},
		},
	})
}
