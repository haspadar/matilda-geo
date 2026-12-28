package settlements_test

import (
	"math"
	"reflect"
	"slices"
	"testing"

	s "github.com/haspadar/matilda-geo/internal/settlements"
)

func compare(t *testing.T, input ...s.Snapshot) []s.Report {
	t.Helper()
	got, err := s.Compare(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || len(got[0].Results) == 0 {
		t.Fatal("missing item")
	}
	return got
}

func TestCandidates(t *testing.T) {
	const degreesPerMetre = 180 / (math.Pi * 6371000)
	near := s.Place{ID: "2", Class: "P", Name: "Ort", Lat: 2 * degreesPerMetre}
	edge := s.Place{ID: "1", Class: "P", Name: "Ort", Lat: 1000 * degreesPerMetre}
	far := s.Place{ID: "3", Class: "P", Name: "Ort", Lat: 1000.01 * degreesPerMetre}
	other := s.Place{ID: "4", Class: "P", Name: "ort"}
	admin := s.Place{ID: "5", Class: "ADM4", Name: "Ort"}
	for _, tt := range []struct {
		name   string
		places []s.Place
		want   []s.Place
	}{
		{"include every namesake through one kilometre", []s.Place{near, edge, far, other, admin}, []s.Place{edge, near}},
		{"do not round a distant namesake into range", []s.Place{far}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := s.Snapshot{Items: []s.Item{{ID: "Q1", Names: []string{"Ort"}}}, Places: tt.places}
			matches := compare(t, input)[0].Results[0].Matches
			if matches == nil || len(matches) != len(tt.want) {
				t.Fatalf("matches: %#v", matches)
			}
			for i, m := range matches {
				if m.Place != tt.want[i] || m.Reason != "candidate" || math.Abs(m.Distance-m.Place.Lat/degreesPerMetre) > 1e-8 {
					t.Errorf("unexpected candidate: %+v", m)
				}
			}
		})
	}
}

func TestLinkRoles(t *testing.T) {
	input := s.Snapshot{
		Items: []s.Item{{ID: "Q1", Names: []string{"Ort"}, Links: []s.Link{
			{ID: "1", Rank: "normal"}, {ID: "2", Rank: "deprecated"}, {ID: "3", Rank: "preferred"},
		}}},
		Places: []s.Place{
			{ID: "1", Name: "Other", Class: "P", Lat: 1, Code: "B"},
			{ID: "2", Name: "Ort", Class: "P"},
			{ID: "3", Name: "Ort", Class: "ADM4"},
			{ID: "4", Name: "Ort", Class: "P", Code: "A"},
		},
		Directory: []s.Entry{{Item: "Q1", Code: "A"}},
	}
	result := compare(t, input)[0].Results[0]
	if !slices.Equal(result.Deprecated, input.Places[1:2]) || !slices.Equal(result.Administrative, input.Places[2:3]) {
		t.Fatalf("link roles: %+v", result)
	}
	if len(result.Matches) != 3 {
		t.Fatalf("matches: %+v", result.Matches)
	}
	direct, deprecated, candidate := result.Matches[0], result.Matches[1], result.Matches[2]
	if deprecated.Place.ID != "2" || deprecated.Reason != "candidate" || deprecated.CodeComparison != "unavailable" ||
		direct.Place.ID != "1" || direct.Reason != "direct" || direct.Distance < 1000 || direct.CodeComparison != "different" ||
		candidate.Place.ID != "4" || candidate.Reason != "candidate" || candidate.CodeComparison != "conditional_same" {
		t.Errorf("unexpected evidence: %+v", result.Matches)
	}
}

func TestGreatCircleDistance(t *testing.T) {
	for _, tt := range []struct {
		name                   string
		latitude, from, to     float64
		angularDistanceDegrees float64
	}{
		{"opposite meridians at sixty degrees north", 60, 0, 180, 60},
		{"short path across the antimeridian", 0, 179, -179, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := s.Snapshot{
				Items:  []s.Item{{ID: "Q1", Lat: tt.latitude, Lon: tt.from, Links: []s.Link{{ID: "1", Rank: "preferred"}}}},
				Places: []s.Place{{ID: "1", Class: "P", Lat: tt.latitude, Lon: tt.to}},
			}
			matches := compare(t, input)[0].Results[0].Matches
			if len(matches) != 1 {
				t.Fatalf("expected one direct match, got %+v", matches)
			}
			want := tt.angularDistanceDegrees * math.Pi / 180 * 6371000
			if matches[0].Reason != "direct" || math.Abs(matches[0].Distance-want) > 1e-6 {
				t.Errorf("distance: %+v, want %f metres", matches[0], want)
			}
		})
	}
}

func TestCodeEvidence(t *testing.T) {
	for _, tt := range []struct {
		name      string
		code      string
		directory []s.Entry
		want      string
	}{
		{"direct agreement preserves leading zeros", "01234000", []s.Entry{{Item: "Q1", Code: "01234000"}}, "same"},
		{"unknown directory code", "07232096", []s.Entry{{Item: "Q1"}}, "unavailable"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := s.Snapshot{
				Items:     []s.Item{{ID: "Q1", Links: []s.Link{{ID: "1", Rank: "normal"}}}},
				Places:    []s.Place{{ID: "1", Class: "P", Code: tt.code}},
				Directory: tt.directory,
			}
			matches := compare(t, input)[0].Results[0].Matches
			if len(matches) != 1 {
				t.Fatalf("expected one match, got %+v", matches)
			}
			if matches[0].CodeComparison != tt.want || matches[0].Place.Code != tt.code {
				t.Errorf("code evidence: %+v, want %s", matches[0], tt.want)
			}
		})
	}
}

func TestRetries(t *testing.T) {
	a := s.Place{ID: "1", Class: "P", Code: "16071055"}
	later := a
	later.Code = "16071056"
	b := s.Place{ID: "2", Class: "ADM4"}
	link := s.Link{ID: "1", Rank: "normal"}
	admin := s.Link{ID: "2", Rank: "preferred"}
	item := s.Item{ID: "Q1", Names: []string{"A", "B"}, Links: []s.Link{link, admin}}
	other := s.Item{ID: "Q2"}
	entry := s.Entry{Item: "Q1"}
	first := s.Snapshot{Date: "2025-03-23", Places: []s.Place{a, b}, Items: []s.Item{item, other}, Directory: []s.Entry{entry}}
	second := s.Snapshot{Date: "2026-12-03", Places: []s.Place{later, b}, Items: []s.Item{item}}
	want := compare(t, first, second)
	retry := item
	retry.Names = []string{"B", "B", "A"}
	retry.Links = []s.Link{admin, link, link}
	repeated := s.Snapshot{
		Date: first.Date, Places: []s.Place{b, b, a},
		Items: []s.Item{other, retry, item}, Directory: []s.Entry{entry, entry},
	}
	got := compare(t, second, repeated, first)
	for _, reports := range [][]s.Report{want, got} {
		if len(reports) != 2 {
			t.Fatalf("expected two cutoffs, got %d", len(reports))
		}
		for i, expected := range []s.Place{a, later} {
			report := reports[i]
			date := []string{first.Date, second.Date}[i]
			if report.Date != date || len(report.Results) == 0 || len(report.Results[0].Matches) != 1 ||
				report.Results[0].Matches[0].Place != expected {
				t.Errorf("expected %+v on %s, got %+v", expected, date, report)
			}
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("retries changed results: %+v", got)
	}
}

func TestConflicts(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input s.Snapshot
	}{
		{"place", s.Snapshot{Places: []s.Place{{ID: "1", Code: "A"}, {ID: "1", Code: "B"}}}},
		{"item", s.Snapshot{Items: []s.Item{{ID: "Q1", Parent: "Q2"}, {ID: "Q1", Parent: "Q3"}}}},
		{"directory", s.Snapshot{Directory: []s.Entry{{Item: "Q1", Code: "A"}, {Item: "Q1", Code: "B"}}}},
		{"rank", s.Snapshot{Items: []s.Item{{Links: []s.Link{{ID: "1", Rank: "normal"}, {ID: "1", Rank: "deprecated"}}}},
			Places: []s.Place{{ID: "1", Class: "P"}}}},
		{"unknown rank", s.Snapshot{Items: []s.Item{{Links: []s.Link{{ID: "1", Rank: "invalid"}}}}, Places: []s.Place{{ID: "1"}}}},
		{"missing target", s.Snapshot{Items: []s.Item{{Links: []s.Link{{ID: "1", Rank: "normal"}}}}}},
		{"digest", s.Snapshot{Date: "2025-03-23", Digest: "other"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reports, err := s.Compare([]s.Snapshot{{Date: "2025-03-23", Digest: "original"}, tt.input})
			if err == nil || reports != nil {
				t.Fatalf("got %+v, %v", reports, err)
			}
		})
	}
}
