package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/settlements"
)

func TestExpanded(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	if err := run([]string{"settlements", "-expanded"}, nil, &out); err != nil {
		t.Fatal(err)
	}
	var reports []settlements.Report
	if err := json.Unmarshal(out.Bytes(), &reports); err != nil {
		t.Fatal(err)
	}
	if len(reports) != 2 {
		t.Fatalf("got %d cutoffs", len(reports))
	}
	for i, report := range reports {
		if len(report.Results) != 25 || report.Date != []string{"2025-03-23", "2026-12-03"}[i] {
			t.Fatalf("got %d items for %s", len(report.Results), report.Date)
		}
		checkExpandedEvidence(t, report, i)
	}
}

func checkExpandedEvidence(t *testing.T, report settlements.Report, cutoff int) {
	t.Helper()
	var capitals, district []string
	for _, r := range report.Results {
		d := r.Directory
		if d == nil || d.Item != r.Item.ID || d.Source == "" || d.Municipality == "" || len(d.Code) != 8 || r.Item.Revision == "" {
			t.Fatalf("missing evidence: %+v", r)
		}
		if d.Scope == "municipality_code_only" {
			capitals = append(capitals, r.Item.ID)
			checkRegister(t, *d, cutoff)
		} else {
			district = append(district, r.Item.ID)
			checkDistrictEntry(t, *d, cutoff)
		}
		checkExpandedMatch(t, r, cutoff)
	}
	if !slices.Equal(capitals, []string{
		"Q1022", "Q1055", "Q1707", "Q1709", "Q1711", "Q1715", "Q1718", "Q1720",
		"Q1721", "Q1724", "Q1726", "Q1729", "Q1731", "Q1733", "Q24879", "Q64",
	}) {
		t.Errorf("unexpected capitals: %v", capitals)
	}
	if !slices.Equal(district, []string{
		"Q1356127", "Q1423382", "Q1796772", "Q1825828", "Q608072", "Q651563", "Q651648", "Q684601", "Q684615",
	}) {
		t.Errorf("unexpected district items: %v", district)
	}
}

func checkDistrictEntry(t *testing.T, d settlements.Entry, cutoff int) {
	t.Helper()
	if d.Scope != "" || d.Revision != "" || d.Date != []string{"2025-06-01", "2026-01-01"}[cutoff] {
		t.Errorf("unexpected district evidence: %+v", d)
	}
}

func checkExpandedMatch(t *testing.T, r settlements.Result, cutoff int) {
	t.Helper()
	switch r.Item.ID {
	case "Q1726":
		want := []string{"conditional_same", "same"}[cutoff]
		if r.Directory.Code != "09162000" || len(r.Matches) != 1 || r.Matches[0].CodeComparison != want {
			t.Errorf("Munich code comparison: %+v", r)
		}
	case "Q1720":
		if cutoff == 0 && len(r.Matches) != 0 {
			t.Errorf("unexpected early Mainz match: %+v", r.Matches)
		}
		if cutoff == 1 && (len(r.Matches) != 1 || r.Matches[0].Reason != "direct") {
			t.Errorf("missing later Mainz link: %+v", r.Matches)
		}
	case "Q608072":
		checkKleinschwabhausen(t, r, cutoff)
	}
}

func checkRegister(t *testing.T, d settlements.Entry, cutoff int) {
	t.Helper()
	date := []string{"2024-12-31", "2026-11-30"}[cutoff]
	revision := []string{
		"622416035ecb6b2173682d650cbf7f5cfc7af82db4299bf6b9679fde39dfff80",
		"7d2dd41d9d428ba632fa333cc334ad177707cfd1c9b5d408ff9d65db6baa81db",
	}[cutoff]
	if d.Date != date || d.Revision != revision || !strings.Contains(d.Source, "GV100AD") || d.Effective != "" || d.Evidence != "" {
		t.Errorf("register evidence: %+v", d)
	}
}

func checkKleinschwabhausen(t *testing.T, r settlements.Result, cutoff int) {
	t.Helper()
	d := r.Directory
	if cutoff == 0 {
		if d.Code != "16071042" || d.Effective != "" || d.Evidence != "" {
			t.Errorf("before transfer: %+v", d)
		}
		return
	}
	if d.Code != "16071025" || d.Municipality != "Großschwabhausen" || d.Effective != "2026-01-01" || d.Evidence == "" {
		t.Errorf("after transfer: %+v", d)
	}
	if len(r.Matches) != 1 || r.Matches[0].Place.Code != "16071042" || r.Matches[0].CodeComparison != "conditional_different" {
		t.Errorf("stale GeoNames code: %+v", r.Matches)
	}
}
