package api

import (
	"fmt"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/sample"
)

const exportPath = "/v2/places/{id}/export"

func TestExportContract(t *testing.T) {
	doc := loadContract(t)
	data, err := sample.Germany()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query  string
		status int
		code   string
	}{
		{"?scope=other", 400, "invalid_request"},
		{"?role=city", 400, "invalid_request"},
		{"?scope=node&scope=subtree", 400, "invalid_request"},
		{"?date=2026-01-01", 400, "invalid_request"},
		{"?depth=1", 400, "invalid_request"},
		{"?limit=1", 400, "invalid_request"},
		{"?cursor=x", 400, "invalid_request"},
		{"", 401, "unauthorized"},
		{"", 404, "unknown_place"},
		{"?scope=subtree", 409, "hierarchy_cycle"},
		{"?version=old", 410, "version_unavailable"},
		{"", 503, "temporary_failure"},
	} {
		t.Run(tc.code+tc.query, func(t *testing.T) {
			req := contractCase{exportPath, tc.query, tc.status}
			body := doc.validate(t, req, contractRead(t, req, data, strings.Repeat("x", 32)))
			if body["code"] != tc.code || body["status"] != float64(tc.status) {
				t.Fatalf("unexpected problem: %v", body)
			}
		})
	}
}

func TestExportSelection(t *testing.T) {
	const date = "2026-02-01"
	records := []catalogue.Record{{ID: "p009", Role: "municipality"}}
	var claims []catalogue.Claim
	for i := range 102 {
		id := fmt.Sprintf("d%03d", i)
		records = append(records, catalogue.Record{ID: id, Role: "district",
			Names: []catalogue.Name{{Text: id, Lang: "de", Role: "label"}}})
		observed := date
		if i == 101 {
			observed = "2026-01-01"
		}
		claims = append(claims, catalogue.Claim{Child: id, Parent: "p009", Level: "municipality", Kind: "snapshot", Observed: observed})
	}
	data := catalogue.NewRelease("city", date, records, claims)
	doc := loadContract(t)
	for _, tc := range []struct {
		query      string
		count      int
		incomplete bool
	}{
		{"", 1, false},
		{"?scope=node&role=district", 0, false},
		{"?scope=descendants&role=district&lang=EN&version=city", 101, true},
		{"?scope=subtree&role=district&lang=EN", 102, true},
	} {
		t.Run(tc.query, func(t *testing.T) {
			req := contractCase{exportPath, tc.query, 200}
			body := doc.validate(t, req, contractRead(t, req, data, strings.Repeat("x", 32)))
			items, ok := body["items"].([]any)
			if !ok || len(items) != tc.count || len(body) != 5 || body["root_id"] != "p009" ||
				body["version"] != "city" || body["reference_date"] != date || body["coverage_incomplete"] != tc.incomplete {
				t.Fatalf("unexpected export for %s: %v", tc.query, body)
			}
			if tc.count > 100 {
				checkDistricts(t, items)
			}
		})
	}
}

func checkDistricts(t *testing.T, items []any) {
	t.Helper()
	if len(items) == 102 {
		root, ok := items[101].(map[string]any)
		if !ok || root["id"] != "p009" || root["role"] != "municipality" {
			t.Fatalf("expected the municipality after its districts in ID order: %v", root)
		}
		items = items[:101]
	}
	for i, item := range items {
		district, ok := item.(map[string]any)
		if !ok || district["id"] != fmt.Sprintf("d%03d", i) || district["role"] != "district" {
			t.Fatalf("unexpected district at %d: %v", i, item)
		}
		display, ok := district["display"].(map[string]any)
		if !ok || display["requested_lang"] != "en" || display["fallback"] != true {
			t.Fatalf("missing language fallback: %v", district)
		}
	}
}
