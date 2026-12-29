package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/haspadar/matilda-geo/internal/settlements"
)

func TestSample(t *testing.T) {
	var input []settlements.Snapshot
	if err := json.Unmarshal(sample, &input); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(nil, &out); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out.Bytes(), []byte(`"scope":`)) || bytes.Count(out.Bytes(), []byte(`"revision":`)) != 12 {
		t.Fatal("the original report must only include item revisions and no register scope")
	}
	var reports []settlements.Report
	if err := json.Unmarshal(out.Bytes(), &reports); err != nil {
		t.Fatal(err)
	}
	if len(input) != 2 || len(reports) != 2 {
		t.Fatalf("cutoffs: %d in, %d out", len(input), len(reports))
	}
	for i, expected := range []struct{ date, digest string }{
		{"2025-03-23", "753d3af7b796837e3c0d3fdb5988ff85cabdf639b6ab63bea035c0dda8bcdfb0"},
		{"2026-12-03", "105818394c11d299b30affbb115e20c9cc6981ee4d10d832a5cdb2e1f07cde70"},
	} {
		source, report := input[i], reports[i]
		if source.Digest != report.Digest || report.Digest != expected.digest || report.Date != expected.date {
			t.Fatalf("unexpected provenance: %s %s", report.Date, report.Digest)
		}
		checkCounts(t, source, report)
		checkResults(t, report.Results, i)
	}
}

func checkCounts(t *testing.T, source settlements.Snapshot, report settlements.Report) {
	t.Helper()
	var populated int
	for _, p := range source.Places {
		if p.Class == "P" {
			populated++
		}
	}
	if populated != 14 || len(source.Places) != 19 || len(source.Directory) != 5 || len(source.Items) != 6 || len(report.Results) != 6 {
		t.Fatalf("incomplete sample at %s", report.Date)
	}
}

func checkResults(t *testing.T, results []settlements.Result, cutoff int) {
	t.Helper()
	for i, expected := range []struct {
		id, place, code, before, after string
	}{
		{"Q1726", "2867714", "09162000", "2327715779", "2577495388"},
		{"Q1796772", "2885175", "16071056", "2206848990", "2569436698"},
		{"Q1825828", "2877607", "16071055", "1930688867", "2512526096"},
		{"Q651563", "2872617", "16071055", "2279268488", "2553222873"},
		{"Q651648", "2890919", "16071038", "2281385520", "2550401929"},
		{"Q684601", "2872057", "16071056", "2281386165", "2569890707"},
	} {
		r := results[i]
		revision := []string{expected.before, expected.after}[cutoff]
		if r.Item.ID != expected.id || r.Item.Revision != revision || len(r.Matches) != 1 {
			t.Fatalf("expected %s revision %s with one match, got %+v", expected.id, revision, r)
		}
		m := r.Matches[0]
		if m.Place.ID != expected.place || m.Place.Code != expected.code || m.Place.Class != "P" {
			t.Errorf("%s unexpected settlement: %+v", expected.id, m)
		}
		if expected.id == "Q1726" {
			checkMunich(t, r, m, cutoff)
			continue
		}
		checkDirectory(t, r, m, cutoff)
	}
}

func checkMunich(t *testing.T, r settlements.Result, m settlements.Match, cutoff int) {
	t.Helper()
	reason := []string{"candidate", "direct"}[cutoff]
	if m.Reason != reason || m.CodeComparison != "unavailable" || r.Directory != nil ||
		len(r.Administrative) != 1 || r.Administrative[0].ID != "6559171" || len(r.Deprecated) != 1 || r.Deprecated[0].ID != "3220837" {
		t.Errorf("Munich evidence: %+v", r)
	}
}

func checkDirectory(t *testing.T, r settlements.Result, m settlements.Match, cutoff int) {
	t.Helper()
	date := []string{"2025-06-01", "2026-01-01"}[cutoff]
	entry := r.Directory
	if entry == nil || entry.Item != r.Item.ID || entry.Date != date || entry.Source == "" || m.Reason != "candidate" {
		t.Fatalf("missing regional evidence: %+v", r)
	}
	if r.Item.ID == "Q1825828" && r.Item.Parent != "Q651563" {
		t.Errorf("Linda parent: %s", r.Item.Parent)
	}
	if cutoff == 1 && m.Place.Code != "16071056" {
		checkTransfer(t, *entry, m)
		return
	}
	if entry.Code != m.Place.Code || entry.Effective != "" || entry.Evidence != "" || m.CodeComparison != "conditional_same" {
		t.Errorf("directory observation: %+v, %+v", entry, m)
	}
}

func checkTransfer(t *testing.T, entry settlements.Entry, m settlements.Match) {
	t.Helper()
	if entry.Code != "16071056" || entry.Municipality != "Mellingen" || entry.Effective != "2026-01-01" ||
		entry.Evidence == "" || m.CodeComparison != "conditional_different" {
		t.Errorf("transfer: %+v, %+v", entry, m)
	}
}

func TestUnexpectedArguments(t *testing.T) {
	for _, args := range [][]string{{"file"}, {"-expanded", "file"}, {"-expanded", "-expanded"}} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil || out.Len() != 0 {
			t.Errorf("unexpected arguments %q: %v, %d output bytes", args, err, out.Len())
		}
	}
}
