package german_test

import (
	"encoding/json/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/importer"
	"github.com/haspadar/matilda-geo/internal/projection"
)

func build(review importer.Review) (projection.Input, importer.ReviewReport, error) {
	return importer.Build(german.Profile(), strings.NewReader(candidateCSV), map[string]int{"gv100ad": 2, "geonames": 2}, review)
}

const candidateCSV = header + register + "1,01000001,West\n" + register + "2,01000002,East\n" +
	geo + "3,01000002,North\n" + geo + "4,01000002,South\n"

func sampleReview() importer.Review {
	d := importer.Decision{
		Record: importer.Observation{Source: "gv100ad", Code: "01000001", Record: importer.Record{
			Revision: digest, Observed: date, Locator: "1", Name: "West",
		}},
		Status: "confirmed", Candidates: []importer.Match{{ID: "west", Reason: "Registry link 1"}},
	}
	return importer.Review{
		Date: date, System: "civil", Decisions: []importer.Decision{d},
		Country: importer.Country{ID: "de", ISO: "DE", Name: "Deutschland", Language: "de",
			Source: "atlas", Revision: "1", Observed: date, Locator: "DE"},
	}
}

func TestConfirmedSubset(t *testing.T) {
	t.Parallel()
	review := sampleReview()
	in, report, err := build(review)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Available() || len(report.Missing) != 3 || !reflect.DeepEqual(report.Confirmed, review.Decisions) {
		t.Fatalf("report: %+v", report)
	}
	if len(in.Places) != 2 || len(in.Observations) != 2 || in.Places[1].Role != geography.Municipality || in.Places[1].CountryID != "de" {
		t.Fatalf("places: %+v", in)
	}
	want := geography.Observation{
		Subject:     "west",
		Evidence:    geography.Evidence{Source: "gv100ad", Revision: digest, Record: "1", Observed: date, Basis: "direct", Support: "snapshot"},
		Names:       []geography.Name{{Text: "West", Role: "label"}},
		ExternalIDs: []geography.ExternalID{{Namespace: "AGS", Value: "01000001", Status: "confirmed"}},
	}
	if !reflect.DeepEqual(in.Observations[1], want) {
		t.Fatalf("observation: %+v", in.Observations[1])
	}
}

func TestExactReview(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func(*importer.Observation)
	}{
		{"source", func(o *importer.Observation) { o.Source = "geonames" }},
		{"revision", func(o *importer.Observation) { o.Revision = strings.Repeat("a", 64) }},
		{"date", func(o *importer.Observation) { o.Observed = "2024-02-28" }},
		{"locator", func(o *importer.Observation) { o.Locator = "2" }},
		{"code", func(o *importer.Observation) { o.Code = "01000002" }},
		{"name", func(o *importer.Observation) { o.Name = "West " }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			review := sampleReview()
			tc.change(&review.Decisions[0].Record)
			in, _, err := build(review)
			if err == nil || !strings.Contains(err.Error(), "no exact observation") || len(in.Places) != 0 {
				t.Fatalf("input: %+v, error: %v", in, err)
			}
		})
	}
}

func TestInvalidReview(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func(*importer.Review)
	}{
		{"wrong country", func(r *importer.Review) { r.Country.ISO = "FR" }},
		{"blank language", func(r *importer.Review) { r.Country.Language = " " }},
		{"no provenance", func(r *importer.Review) { r.Country.Revision = "" }},
		{"future country", func(r *importer.Review) { r.Country.Observed = "2025-01-01" }},
		{"invalid system", func(r *importer.Review) { r.System = " " }},
		{"before snapshot", func(r *importer.Review) { r.Date = "2024-02-28" }},
		{"duplicate", func(r *importer.Review) { r.Decisions = slices.Repeat(r.Decisions, 2) }},
		{"unknown status", func(r *importer.Review) { r.Decisions[0].Status = "possible" }},
		{"no match", func(r *importer.Review) { r.Decisions[0].Candidates = nil }},
		{"no confirmation", func(r *importer.Review) { r.Decisions[0].Status = "candidate" }},
		{"one alternative", func(r *importer.Review) { r.Decisions[0].Status = "ambiguous" }},
		{"no reason", func(r *importer.Review) { r.Decisions[0].Candidates[0].Reason = " " }},
		{"wrong role", func(r *importer.Review) { r.Decisions[0].Candidates[0].ID = "de" }},
		{"duplicate ID", func(r *importer.Review) {
			d := &r.Decisions[0]
			d.Status = "ambiguous"
			d.Candidates = slices.Repeat(d.Candidates, 2)
		}},
		{"incompatible codes", func(r *importer.Review) {
			d := r.Decisions[0]
			d.Record.Code, d.Record.Name, d.Record.Locator = "01000002", "East", "2"
			r.Decisions = append(r.Decisions, d)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			review := sampleReview()
			tc.change(&review)
			if in, _, err := build(review); err == nil || len(in.Places) != 0 {
				t.Fatalf("input: %+v, error: %v", in, err)
			}
		})
	}
}

func TestCountryNeedsIndependentProvenance(t *testing.T) {
	t.Parallel()
	for _, locator := range []string{"1", "2", "3"} {
		review := sampleReview()
		c := &review.Country
		c.Source, c.Revision, c.Locator = "gv100ad", digest, locator
		_, _, err := build(review)
		if (err == nil) != (locator == "3") {
			t.Fatalf("country locator %s: %v", locator, err)
		}
	}
}

func TestAmbiguousDecisionOrder(t *testing.T) {
	t.Parallel()
	review := sampleReview()
	d := importer.Decision{
		Record: importer.Observation{Source: "geonames", Code: "01000002", Record: importer.Record{
			Revision: digest, Observed: date, Locator: "3", Name: "North",
		}},
		Status: "ambiguous", Candidates: []importer.Match{{ID: "west", Reason: "Border"}, {ID: "north", Reason: "Name"}},
	}
	review.Decisions = append(review.Decisions, d)
	in, report, err := build(review)
	if err != nil || len(report.Ambiguous) != 1 || len(in.Observations) != 2 {
		t.Fatalf("report: %+v, error: %v", report, err)
	}
	slices.Reverse(review.Decisions)
	slices.Reverse(d.Candidates)
	repeated, reordered, err := build(review)
	if err != nil || !reflect.DeepEqual(in, repeated) || !reflect.DeepEqual(report, reordered) {
		t.Fatalf("reordered: %+v, error: %v", reordered, err)
	}
}

func TestAmbiguousCodeJSON(t *testing.T) {
	t.Parallel()
	_, report, err := build(sampleReview())
	if err != nil {
		t.Fatal(err)
	}
	comp, err := german.Compare(strings.NewReader(candidateCSV), german.Expected{Register: 2, GeoNames: 2})
	if err != nil || len(comp.Groups) != 2 {
		t.Fatalf("comparison: %+v, %v", comp, err)
	}
	wantGroups, err := json.Marshal(comp.Groups[1:])
	if err != nil {
		t.Fatal(err)
	}
	groups, err := json.Marshal(report.AmbiguousCodes)
	if err != nil || string(groups) != string(wantGroups) {
		t.Fatalf("ambiguous codes: %s, error: %v, want %s", groups, err, wantGroups)
	}
	var decoded []importer.AmbiguousCode
	if err := json.Unmarshal(groups, &decoded, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 1 || len(report.AmbiguousCodes) != 1 || !reflect.DeepEqual(decoded[0].Records, report.AmbiguousCodes[0].Records) {
		t.Fatalf("decoded source records: %+v", decoded)
	}
}
