package german_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/german"
)

func comparison(t *testing.T) (german.Report, german.Review) {
	t.Helper()
	csv := header + register + "1,01000001,West\n" + register + "2,01000002,East\n" +
		geo + "3,01000002,North\n" + geo + "4,01000002,South\n"
	comp, err := german.Compare(strings.NewReader(csv), german.Expected{Register: 2, GeoNames: 2})
	if err != nil {
		t.Fatal(err)
	}
	d := german.Decision{
		Record: german.Observation{Source: "gv100ad", Code: "01000001", Record: german.Record{
			Revision: digest, Observed: date, Locator: "1", Name: "West",
		}},
		Status: "confirmed", Candidates: []german.Match{{ID: "west", Reason: "Registry link 1"}},
	}
	return comp, german.Review{
		Date: date, System: "civil", Decisions: []german.Decision{d},
		Country: german.Country{ID: "de", ISO: "DE", Name: "Deutschland", Language: "de",
			Source: "atlas", Revision: "1", Observed: date, Locator: "DE"},
	}
}

func TestConfirmedSubset(t *testing.T) {
	t.Parallel()
	comp, review := comparison(t)
	in, report, err := german.BuildCandidate(comp, review)
	if err != nil {
		t.Fatal(err)
	}
	if len(comp.Groups) != 2 || !reflect.DeepEqual(report.AmbiguousCodes, comp.Groups[1:]) || len(report.Missing) != 3 ||
		!reflect.DeepEqual(report.Confirmed, review.Decisions) {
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
		change func(*german.Observation)
	}{
		{"source", func(o *german.Observation) { o.Source = "geonames" }},
		{"revision", func(o *german.Observation) { o.Revision = strings.Repeat("a", 64) }},
		{"date", func(o *german.Observation) { o.Observed = "2024-02-28" }},
		{"locator", func(o *german.Observation) { o.Locator = "2" }},
		{"code", func(o *german.Observation) { o.Code = "01000002" }},
		{"name", func(o *german.Observation) { o.Name = "West " }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			comp, review := comparison(t)
			tc.change(&review.Decisions[0].Record)
			in, _, err := german.BuildCandidate(comp, review)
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
		change func(*german.Review)
	}{
		{"wrong country", func(r *german.Review) { r.Country.ISO = "FR" }},
		{"no provenance", func(r *german.Review) { r.Country.Revision = "" }},
		{"future country", func(r *german.Review) { r.Country.Observed = "2025-01-01" }},
		{"invalid system", func(r *german.Review) { r.System = " " }},
		{"before snapshot", func(r *german.Review) { r.Date = "2024-02-28" }},
		{"duplicate", func(r *german.Review) { r.Decisions = slices.Repeat(r.Decisions, 2) }},
		{"unknown status", func(r *german.Review) { r.Decisions[0].Status = "possible" }},
		{"no match", func(r *german.Review) { r.Decisions[0].Candidates = nil }},
		{"no confirmation", func(r *german.Review) { r.Decisions[0].Status = "candidate" }},
		{"one alternative", func(r *german.Review) { r.Decisions[0].Status = "ambiguous" }},
		{"no reason", func(r *german.Review) { r.Decisions[0].Candidates[0].Reason = " " }},
		{"wrong role", func(r *german.Review) { r.Decisions[0].Candidates[0].ID = "de" }},
		{"duplicate ID", func(r *german.Review) {
			d := &r.Decisions[0]
			d.Status = "ambiguous"
			d.Candidates = slices.Repeat(d.Candidates, 2)
		}},
		{"incompatible codes", func(r *german.Review) {
			d := r.Decisions[0]
			d.Record.Code, d.Record.Name, d.Record.Locator = "01000002", "East", "2"
			r.Decisions = append(r.Decisions, d)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			comp, review := comparison(t)
			tc.change(&review)
			if in, _, err := german.BuildCandidate(comp, review); err == nil || len(in.Places) != 0 {
				t.Fatalf("input: %+v, error: %v", in, err)
			}
		})
	}
}

func TestCountryNeedsIndependentProvenance(t *testing.T) {
	t.Parallel()
	for _, locator := range []string{"1", "2", "3"} {
		comp, review := comparison(t)
		c := &review.Country
		c.Source, c.Revision, c.Locator = "gv100ad", digest, locator
		_, _, err := german.BuildCandidate(comp, review)
		if (err == nil) != (locator == "3") {
			t.Fatalf("country locator %s: %v", locator, err)
		}
	}
}

func TestAmbiguousDecisionOrder(t *testing.T) {
	t.Parallel()
	comp, review := comparison(t)
	d := german.Decision{
		Record: german.Observation{Source: "geonames", Code: "01000002", Record: german.Record{
			Revision: digest, Observed: date, Locator: "3", Name: "North",
		}},
		Status: "ambiguous", Candidates: []german.Match{{ID: "west", Reason: "Border"}, {ID: "north", Reason: "Name"}},
	}
	review.Decisions = append(review.Decisions, d)
	in, report, err := german.BuildCandidate(comp, review)
	if err != nil || len(report.Ambiguous) != 1 || len(in.Observations) != 2 {
		t.Fatalf("report: %+v, error: %v", report, err)
	}
	slices.Reverse(review.Decisions)
	slices.Reverse(d.Candidates)
	repeated, reordered, err := german.BuildCandidate(comp, review)
	if err != nil || !reflect.DeepEqual(in, repeated) || !reflect.DeepEqual(report, reordered) {
		t.Fatalf("reordered: %+v, error: %v", reordered, err)
	}
}
