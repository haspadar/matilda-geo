// Package sample assembles the German demonstration catalogue.
package sample

import (
	"fmt"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/names"
	"github.com/haspadar/matilda-geo/internal/sample/namesdata"
)

const (
	germany           = "p001"
	munichCity        = "p002"
	munich            = "p003"
	mellingen         = "p004"
	formerMechelroda  = "p005"
	mechelroda        = "p006"
	formerKiliansroda = "p007"
	kiliansroda       = "p008"
	linda             = "p009"
	koettendorf       = "p010"

	cutoff = catalogue.ReferenceDate
)

// Germany loads the December name projection and the dated regional evidence.
func Germany() (*catalogue.Catalogue, error) {
	input, err := namesdata.Load()
	if err != nil {
		return nil, err
	}
	reports, err := names.Select(input, "de", "de")
	if err != nil {
		return nil, err
	}
	byItem := make(map[string]names.Report)
	for _, report := range reports {
		if report.Date == cutoff {
			byItem[report.Item] = report
		}
	}
	records := []catalogue.Record{country()}
	for _, entry := range places() {
		report, ok := byItem[entry.item]
		if !ok {
			return nil, fmt.Errorf("missing %s names for %s", cutoff, entry.item)
		}
		record := entry.record
		record.CountryID = germany
		record.Names = spellings(report)
		record.Sources = append(record.Sources, revision(report))
		records = append(records, record)
	}
	return catalogue.New(records, claims(byItem)), nil
}

func country() catalogue.Record {
	return catalogue.Record{
		ID: germany, Role: "country", ISO: "DE",
		Names: []catalogue.Name{
			{Text: "Deutschland", Lang: "de", Role: "label"},
			{Text: "Germany", Lang: "en", Role: "label"},
		},
		Sources: []string{catalogue.Version + ": German sample scope"},
	}
}

type entry struct {
	item   string
	record catalogue.Record
}

func places() []entry {
	return []entry{
		{"Q1726", catalogue.Record{ID: munichCity, Role: "municipality", Sources: []string{bavaria}}},
		{"Q1726", catalogue.Record{ID: munich, Role: "settlement"}},
		{"Q684601", catalogue.Record{ID: mellingen, Role: "municipality", Sources: []string{before, after}}},
		{"Q651563", dissolved(formerMechelroda, lindaTransfer)},
		{"Q651563", incorporated(mechelroda, lindaTransfer)},
		{"Q651648", dissolved(formerKiliansroda, kiliansrodaTransfer)},
		{"Q651648", incorporated(kiliansroda, kiliansrodaTransfer)},
		{"Q1825828", incorporated(linda, lindaTransfer)},
		{"Q1796772", catalogue.Record{ID: koettendorf, Role: "settlement", Sources: []string{before, after}}},
	}
}

func dissolved(id, evidence string) catalogue.Record {
	return catalogue.Record{
		ID: id, Role: "municipality", Status: "retired", Successors: []string{mellingen},
		History: []string{"Dissolved into Mellingen on " + transfer},
		Sources: []string{before, evidence, after},
	}
}

func incorporated(id, evidence string) catalogue.Record {
	return catalogue.Record{
		ID: id, Role: "settlement",
		History: []string{"Incorporated into Mellingen on " + transfer},
		Sources: []string{before, evidence, after},
	}
}

func revision(report names.Report) string {
	return "https://www.wikidata.org/wiki/Special:PermanentLink/" + report.Revision
}

func spellings(report names.Report) []catalogue.Name {
	canonical := catalogue.Name{Text: report.Display.Text, Lang: report.Display.Language, Role: "label"}
	result := []catalogue.Name{canonical}
	for _, spelling := range report.Spellings {
		for _, use := range spelling.Uses {
			name := catalogue.Name{Text: spelling.Text, Lang: use.Language, Role: use.Role}
			if name != canonical {
				result = append(result, name)
			}
		}
	}
	return result
}
