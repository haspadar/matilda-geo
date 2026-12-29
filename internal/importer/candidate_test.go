package importer_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/importer"
)

func TestSingleSourceProfile(t *testing.T) {
	t.Parallel()
	const date = "2024-06-07"
	const input = "source,revision,observed,locator,code,name\nindex,r2," + date + ",line-b,N-9,North\n"
	source := importer.Source{Name: "index", Parse: func(revision, observed, locator, code, name string) (importer.Record, string, error) {
		if !strings.HasPrefix(code, "N-") {
			return importer.Record{}, "", errors.New("expected northern code")
		}
		return importer.Record{Revision: revision, Observed: observed, Locator: locator, Name: name}, code, nil
	}}
	profile := importer.Profile{ISO: "XX", Namespace: "district-code", Sources: []importer.Source{source}}
	review := importer.Review{
		Date: date, System: "civil",
		Country: importer.Country{ID: "xx", ISO: "XX", Name: "Example", Language: "en",
			Source: "atlas", Revision: "v1", Observed: date, Locator: "xx"},
		Decisions: []importer.Decision{{
			Record: importer.Observation{Source: "index", Code: "N-9",
				Record: importer.Record{Revision: "r2", Observed: date, Locator: "line-b", Name: "North"}},
			Status: "confirmed", Candidates: []importer.Match{{ID: "north", Reason: "Registry entry"}},
		}},
	}
	counts := map[string]int{"index": 1}
	in, report, err := importer.Build(profile, strings.NewReader(input), counts, review)
	if err != nil || len(report.Confirmed) != 1 || len(in.Places) != 2 || in.Places[0].ISO != "XX" || len(in.Observations) != 2 {
		t.Fatalf("candidate: %+v, report: %+v, error: %v", in, report, err)
	}
	o := in.Observations[1]
	if o.Evidence.Source != "index" || o.Evidence.Record != "line-b" || len(o.ExternalIDs) != 1 ||
		o.ExternalIDs[0].Namespace != "district-code" || o.ExternalIDs[0].Value != "N-9" {
		t.Fatalf("source observation: %+v", o)
	}
}

func TestInvalidSourceConfiguration(t *testing.T) {
	t.Parallel()
	parse := func(_, _, _, _, _ string) (importer.Record, string, error) {
		return importer.Record{}, "", errors.New("unexpected parse")
	}
	for _, tc := range []struct {
		name   string
		source importer.Source
	}{
		{"duplicate", importer.Source{Name: "first", Parse: parse}},
		{"missing parser", importer.Source{Name: "second"}},
		{"report field", importer.Source{Name: "status", Parse: parse}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := importer.Profile{Sources: []importer.Source{{Name: "first", Parse: parse}, tc.source}}
			_, err := importer.Compare(p, strings.NewReader(""), map[string]int{"first": 1, "second": 1})
			if err == nil || !strings.Contains(err.Error(), "invalid or duplicate source") {
				t.Fatalf("configuration: %v", err)
			}
		})
	}
}
