package settlements_test

import (
	"reflect"
	"testing"

	s "github.com/haspadar/matilda-geo/internal/settlements"
)

func TestExpandedPairs(t *testing.T) {
	first := s.Snapshot{Date: "2025-03-23", Digest: "a"}
	last := s.Snapshot{Date: "2026-12-03", Digest: "b"}
	changed := first
	changed.Items = []s.Item{{ID: "Q1"}}
	for _, tt := range []struct {
		name        string
		base, extra []s.Snapshot
	}{
		{"empty", nil, nil},
		{"missing", []s.Snapshot{first, last}, []s.Snapshot{first}},
		{"extra", []s.Snapshot{first}, []s.Snapshot{first, last}},
		{"unknown date", []s.Snapshot{first}, []s.Snapshot{{Date: last.Date, Digest: first.Digest}}},
		{"different digest", []s.Snapshot{first}, []s.Snapshot{{Date: first.Date, Digest: last.Digest}}},
		{"missing supplement after retry", []s.Snapshot{first, last}, []s.Snapshot{first, first}},
		{"missing base after retry", []s.Snapshot{first, first}, []s.Snapshot{first, last}},
		{"conflicting base retry", []s.Snapshot{first, changed}, []s.Snapshot{first}},
		{"conflicting supplement retry", []s.Snapshot{first}, []s.Snapshot{first, changed}},
		{"missing digest", []s.Snapshot{{Date: first.Date}}, []s.Snapshot{{Date: first.Date}}},
		{"missing date", []s.Snapshot{{Digest: "a"}}, []s.Snapshot{{Digest: "a"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := s.CompareExpanded(tt.base, tt.extra); err == nil || got != nil {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestExpandedReordered(t *testing.T) {
	base := []s.Snapshot{
		{Date: "2025-03-23", Digest: "a", Items: []s.Item{{ID: "Q1"}}},
		{Date: "2026-12-03", Digest: "b", Items: []s.Item{{ID: "Q1"}}},
	}
	extra := []s.Snapshot{
		{Date: base[1].Date, Digest: "b", Directory: []s.Entry{{Item: "Q1", Code: "B"}}},
		{Date: base[0].Date, Digest: "a", Directory: []s.Entry{{Item: "Q1", Code: "A"}}},
	}
	got, err := s.CompareExpanded(base, extra)
	if err != nil || len(got) != 2 {
		t.Fatalf("reports: %+v, %v", got, err)
	}
	for i, code := range []string{"A", "B"} {
		r := got[i]
		if r.Date != base[i].Date || len(r.Results) != 1 || r.Results[0].Directory == nil || r.Results[0].Directory.Code != code {
			t.Errorf("expected %s on %s, got %+v", code, base[i].Date, r)
		}
		if base[i].Directory != nil || extra[i].Items != nil {
			t.Error("comparison modified its input")
		}
	}
}

func TestExpandedConflicts(t *testing.T) {
	for _, tt := range []struct {
		name        string
		base, extra s.Snapshot
	}{
		{
			"place code",
			s.Snapshot{Places: []s.Place{{ID: "2877607", Code: "16071055"}}},
			s.Snapshot{Places: []s.Place{{ID: "2877607", Code: "16071056"}}},
		},
		{
			"item parent",
			s.Snapshot{Items: []s.Item{{ID: "Q1825828", Parent: "Q651563"}}},
			s.Snapshot{Items: []s.Item{{ID: "Q1825828", Parent: "Q684601"}}},
		},
		{
			"evidence scope",
			s.Snapshot{Directory: []s.Entry{{Item: "Q1726", Code: "09162000"}}},
			s.Snapshot{Directory: []s.Entry{{Item: "Q1726", Code: "09162000", Scope: "municipality_code_only"}}},
		},
		{
			"register release",
			s.Snapshot{Directory: []s.Entry{{Item: "Q1055", Revision: "before"}}},
			s.Snapshot{Directory: []s.Entry{{Item: "Q1055", Revision: "after"}}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			first := s.Snapshot{Date: "2025-03-23", Digest: "earlier", Items: []s.Item{{ID: "Q64"}}}
			tt.base.Date, tt.extra.Date = "2026-12-03", "2026-12-03"
			tt.base.Digest, tt.extra.Digest = "later", "later"
			base := []s.Snapshot{first, tt.base}
			extra := []s.Snapshot{{Date: first.Date, Digest: first.Digest}, tt.extra}
			if got, err := s.CompareExpanded(base, extra); err == nil || got != nil {
				t.Fatalf("expected conflicting supplemental evidence to prevent every report, got %+v, %v", got, err)
			}
		})
	}
}

func TestExpandedRetries(t *testing.T) {
	base := s.Snapshot{Date: "2025-03-23", Digest: "a", Items: []s.Item{{ID: "Q1"}, {ID: "Q2"}}}
	extra := s.Snapshot{Date: base.Date, Digest: base.Digest, Directory: []s.Entry{{Item: "Q1", Code: "A"}, {Item: "Q2", Code: "B"}}}
	reorderedBase, reorderedExtra := base, extra
	reorderedBase.Items = []s.Item{base.Items[1], base.Items[0]}
	reorderedExtra.Directory = []s.Entry{extra.Directory[1], extra.Directory[0]}
	want := compare(t, s.Snapshot{Date: base.Date, Digest: base.Digest, Items: base.Items, Directory: extra.Directory})
	for _, tt := range []struct {
		name        string
		base, extra []s.Snapshot
	}{
		{"whole pair", []s.Snapshot{base, base}, []s.Snapshot{extra, extra}},
		{"reordered base", []s.Snapshot{base, reorderedBase}, []s.Snapshot{extra}},
		{"reordered supplement", []s.Snapshot{base}, []s.Snapshot{extra, reorderedExtra}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.CompareExpanded(tt.base, tt.extra)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("retry changed report: %+v, %v", got, err)
			}
		})
	}
}
