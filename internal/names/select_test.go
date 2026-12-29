package names_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/names"
)

func TestDisplayAndSearch(t *testing.T) {
	t.Parallel()
	input := names.Observation{Date: "2025-01-01", Item: "Q1", Revision: "1", Names: []names.Name{
		{Language: "fr", Role: "label", Text: "Cité"},
		{Language: "en", Role: "label", Text: "City"},
		{Language: "fr", Role: "alias", Text: "City"},
		{Language: "en", Role: "alias", Text: "City"},
		{Language: "es", Role: "alias", Text: "Cite"},
		{Language: "fr", Role: "alias", Text: "cité"},
	}}
	want := []names.Spelling{
		{Text: "Cite", Uses: []names.Use{{Language: "es", Role: "alias"}}},
		{Text: "City", Uses: []names.Use{{Language: "en", Role: "alias"}, {Language: "en", Role: "label"}, {Language: "fr", Role: "alias"}}},
		{Text: "Cité", Uses: []names.Use{{Language: "fr", Role: "label"}}},
		{Text: "cité", Uses: []names.Use{{Language: "fr", Role: "alias"}}},
	}
	for _, tc := range []struct {
		request, language, text string
		fallback                bool
	}{
		{"en", "en", "City", false},
		{"fr", "fr", "Cité", false},
		{"es", "fr", "Cité", true},
		{"zz", "fr", "Cité", true},
	} {
		reports, err := names.Select([]names.Observation{input}, "fr", tc.request)
		if err != nil || len(reports) != 1 {
			t.Fatalf("%s: got %v, %v", tc.request, reports, err)
		}
		r := reports[0]
		if r.Requested != tc.request || r.Display.Language != tc.language || r.Display.Text != tc.text || r.Fallback != tc.fallback {
			t.Errorf("%s: unexpected selection %+v", tc.request, r)
		}
		if !reflect.DeepEqual(r.Spellings, want) {
			t.Errorf("%s: spellings %+v", tc.request, r.Spellings)
		}
	}
}

func TestReorderedRetries(t *testing.T) {
	t.Parallel()
	first := names.Observation{Date: "2025-01-01", Item: "Q2", Revision: "5", Names: []names.Name{
		{Language: "en", Role: "label", Text: "York"}, {Language: "en", Role: "alias", Text: "Eboracum"},
	}}
	other, later, retry := first, first, first
	other.Item = "Q1"
	later.Date = "2026-01-01"
	retry.Names = []names.Name{first.Names[1], first.Names[0], first.Names[0], first.Names[1]}
	original := slices.Clone(first.Names)
	want, err := names.Select([]names.Observation{other, first, later}, "en", "en")
	if err != nil || len(want) != 3 {
		t.Fatalf("baseline: %v, %v", want, err)
	}
	got, err := names.Select([]names.Observation{later, retry, other, first}, "en", "en")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("retry: %v, %v", got, err)
	}
	if !slices.Equal(first.Names, original) {
		t.Error("selection mutated source names")
	}
}

func TestIncompleteOrConflictingObservations(t *testing.T) {
	t.Parallel()
	valid := names.Observation{Date: "2025-01-01", Item: "Q1", Revision: "1", Names: []names.Name{
		{Language: "fr", Role: "label", Text: "Lyon"},
	}}
	for _, tc := range []struct {
		reason string
		change func(*names.Observation)
	}{
		{"date", func(o *names.Observation) { o.Date = "" }},
		{"item", func(o *names.Observation) { o.Item = "" }},
		{"revision", func(o *names.Observation) { o.Revision = "" }},
		{"canonical", func(o *names.Observation) { o.Names[0].Language = "en" }},
		{"language", func(o *names.Observation) { o.Names[0].Language = " " }},
		{"role", func(o *names.Observation) {
			o.Names = append(o.Names, names.Name{Language: "fr", Role: "other", Text: "Lugdunum"})
		}},
		{"blank", func(o *names.Observation) {
			o.Names = append(o.Names, names.Name{Language: "fr", Role: "alias", Text: " \t"})
		}},
		{"labels", func(o *names.Observation) {
			o.Names = append(o.Names, names.Name{Language: "fr", Role: "label", Text: "Lugdunum"})
		}},
		{"reversed labels", func(o *names.Observation) {
			o.Names = append([]names.Name{{Language: "fr", Role: "label", Text: "Lugdunum"}}, o.Names...)
		}},
	} {
		invalid := valid
		invalid.Item = "Q2"
		invalid.Names = slices.Clone(valid.Names)
		tc.change(&invalid)
		reject(t, tc.reason, valid, invalid)
	}
	retry := valid
	retry.Revision = "2"
	reject(t, "another revision", valid, retry)
	retry = valid
	retry.Names = []names.Name{{Language: "fr", Role: "label", Text: "Lugdunum"}}
	reject(t, "changed names", valid, retry)
	reject(t, "no observations")
}

func reject(t *testing.T, reason string, input ...names.Observation) {
	t.Helper()
	for range 2 {
		if got, err := names.Select(input, "fr", "en"); err == nil || got != nil {
			t.Fatalf("%s: %v, %v", reason, got, err)
		}
		slices.Reverse(input)
	}
}

func TestInvalidRequestedLanguage(t *testing.T) {
	t.Parallel()
	input := []names.Observation{{Date: "2025-01-01", Item: "Q1", Revision: "1", Names: []names.Name{
		{Language: "fr", Role: "label", Text: "Lyon"},
	}}}
	for _, language := range []string{"e", "1a", "é", "Ka", " en", "", "a1"} {
		if got, err := names.Select(input, "fr", language); err == nil || got != nil {
			t.Errorf("%q: got %v, %v", language, got, err)
		}
	}
}
