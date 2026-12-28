package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/names"
)

func TestPinnedRevisions(t *testing.T) {
	t.Parallel()
	reports := sampleReports(t, "RU")
	for i, expected := range []struct{ item, early, late string }{
		{"Q1726", "2327715779", "2577495388"},
		{"Q1796772", "2206848990", "2569436698"},
		{"Q1825828", "1930688867", "2512526096"},
		{"Q651563", "2279268488", "2553222873"},
		{"Q651648", "2281385520", "2550401929"},
		{"Q684601", "2281386165", "2569890707"},
	} {
		for j, revision := range []string{expected.early, expected.late} {
			r := reports[i+6*j]
			date := []string{"2025-03-23", "2026-12-03"}[j]
			if r.Requested != "ru" || r.Date != date || r.Item != expected.item || r.Revision != revision {
				t.Errorf("expected %s %s revision %s for ru, got %+v", date, expected.item, revision, r)
			}
		}
	}
	for _, r := range []names.Report{reports[0], reports[6]} {
		if r.Display.Language != "ru" || r.Display.Text != "Мюнхен" || r.Fallback {
			t.Errorf("Munich: %+v", r)
		}
	}
	checkUses(t, reports[0], "Minga", "alias", "de", "en", "fr")
	checkUses(t, reports[6], "Minga", "alias", "mul")
	checkUses(t, reports[1], "Köttendorf", "label", "de", "en")
}

func TestEnglishFallback(t *testing.T) {
	t.Parallel()
	reports := sampleReports(t, "en")
	for _, r := range []names.Report{reports[2], reports[8]} {
		if !r.Fallback || r.Display.Language != "de" || r.Display.Text != "Linda (Mechelroda)" {
			t.Errorf("Linda: %+v", r)
		}
	}
}

func sampleReports(t *testing.T, language string) []names.Report {
	t.Helper()
	var output bytes.Buffer
	if err := run([]string{"-lang", language}, &output); err != nil {
		t.Fatal(err)
	}
	var reports []names.Report
	if err := json.Unmarshal(output.Bytes(), &reports); err != nil {
		t.Fatal(err)
	}
	if len(reports) != 12 {
		t.Fatalf("got %d reports", len(reports))
	}
	return reports
}

func checkUses(t *testing.T, report names.Report, text, role string, languages ...string) {
	t.Helper()
	var got []names.Use
	for _, s := range report.Spellings {
		if s.Text == text {
			if got != nil {
				t.Fatalf("%s appears twice", text)
			}
			got = s.Uses
		}
	}
	var want []names.Use
	for _, language := range languages {
		want = append(want, names.Use{Language: language, Role: role})
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s %s: got %+v, want %+v", report.Date, text, got, want)
	}
}

func TestInvalidRequests(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		nil, {"-lang"}, {"-other", "en"}, {"-lang", "en", "-lang", "fr"},
		{"-lang", "en-US"}, {"-lang", "e"}, {"-lang", "1a"}, {"-lang", "é"}, {"-lang", "Ka"}, {"-lang", " en"},
		{"-lang", ""}, {"-lang", "a1"},
	} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil || out.Len() != 0 {
			t.Errorf("%q: error %v and %d output bytes", args, err, out.Len())
		}
	}
}
