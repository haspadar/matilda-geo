package projection_test

import (
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/projection"
)

func snapshot() projection.Input {
	return projection.Input{System: "csc", Date: "2026-12-28", Attribution: "CSC", Locations: []catalogue.Location{
		{ID: "de", ISO: "DE", Type: "country", Name: "Germany", Flag: "🇩🇪"},
	}}
}

func TestSnapshotFormat(t *testing.T) {
	in := snapshot()
	in.Attribution = strings.Repeat("x", 2048)
	c, err := projection.Build("v", in)
	if err != nil {
		t.Fatal(err)
	}
	if c.Version() != "v" || c.ReferenceDate() != in.Date || c.Attribution() != in.Attribution {
		t.Fatal("snapshot metadata changed")
	}
	page, err := c.Browse(catalogue.Filter{Type: "country", Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].Flag != "🇩🇪" {
		t.Fatalf("country page: %+v, %v", page, err)
	}
}

func TestInvalidRelease(t *testing.T) {
	if c, err := projection.Build(" ", snapshot()); err == nil || c != nil {
		t.Fatal("accepted a blank version")
	}
	type input = projection.Input
	for name, change := range map[string]func(*input){
		"empty":                 func(in *input) { in.Locations = nil },
		"other date":            func(in *input) { in.Date = "2026-12-27" },
		"other system":          func(in *input) { in.System = "civil" },
		"missing attribution":   func(in *input) { in.Attribution = "" },
		"oversized attribution": func(in *input) { in.Attribution = strings.Repeat("x", 2049) },
		"header injection":      func(in *input) { in.Attribution = "Source\r\nX-Test: value" },
		"control character":     func(in *input) { in.Attribution = "a\tb" },
		"non-ASCII attribution": func(in *input) { in.Attribution = "©" },
		"padded attribution":    func(in *input) { in.Attribution = " Source" },
	} {
		t.Run(name, func(t *testing.T) {
			in := snapshot()
			change(&in)
			if c, err := projection.Build("v", in); err == nil || c != nil {
				t.Fatal("accepted invalid snapshot")
			}
		})
	}
}

func TestCountryProbeBudget(t *testing.T) {
	// Escaped JSON takes six bytes per ampersand. Only the combined page exceeds the probe budget.
	text := strings.Repeat("&", 90000)
	in := snapshot()
	in.Locations[0].Capital = text
	in.Locations = append(in.Locations, catalogue.Location{ID: "at", ISO: "AT", Type: "country", Name: "Austria", Capital: text})
	if c, err := projection.Build("v", in); err == nil || c != nil {
		t.Fatal("accepted oversized country page")
	}
}
