package german_test

import (
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/haspadar/matilda-geo/internal/german"
)

const (
	header   = "source,revision,observed,locator,code,name\n"
	digest   = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	date     = "2024-02-29"
	register = "gv100ad," + digest + "," + date + ","
	geo      = "geonames," + digest + "," + date + ","
)

func TestRetriesAndCollisions(t *testing.T) {
	t.Parallel()
	rows := []string{
		register + "1,01000001,West",
		geo + "1,01000001,West",
		register + "1,01000001,East",
		register + "1,01000002,East",
		register + "2,01000003,North",
		register + "3,01000003,South",
		geo + "2,01000003,North",
	}
	want := german.Report{
		Summary: german.Summary{GeoNamesOnly: 1, Ambiguous: 1, Collisions: 1},
		Groups: []german.Group{
			{Code: "01000001", Status: "geonames_only", Register: []german.Record{}, GeoNames: []german.Record{
				{Revision: digest, Observed: date, Locator: "1", Name: "West"},
			}},
			{Code: "01000003", Status: "ambiguous", Register: []german.Record{
				{Revision: digest, Observed: date, Locator: "2", Name: "North"},
				{Revision: digest, Observed: date, Locator: "3", Name: "South"},
			}, GeoNames: []german.Record{{Revision: digest, Observed: date, Locator: "2", Name: "North"}}},
		},
		Collisions: []german.Collision{{
			Source: "gv100ad", Revision: digest, Observed: date, Locator: "1",
			Variants: []german.Variant{{Code: "01000001", Name: "East"}, {Code: "01000001", Name: "West"}, {Code: "01000002", Name: "East"}},
		}},
	}
	for _, tc := range []struct {
		name     string
		rows     []string
		expected german.Expected
		want     german.Report
	}{
		{"register collision", rows, german.Expected{Register: 3, GeoNames: 2}, want},
		{"geonames collision and unmatched ambiguity", []string{
			register + "5,02000001,Harbor", geo + "8,02000001,Harbor", geo + "8,02000002,Valley",
			geo + "9,02000003,Elm", geo + "10,02000003,Ash",
		}, german.Expected{Register: 1, GeoNames: 3}, german.Report{
			Summary: german.Summary{RegisterOnly: 1, Ambiguous: 1, Collisions: 1},
			Groups: []german.Group{
				{Code: "02000001", Status: "register_only", Register: []german.Record{
					{Revision: digest, Observed: date, Locator: "5", Name: "Harbor"},
				}, GeoNames: []german.Record{}},
				{Code: "02000003", Status: "ambiguous", Register: []german.Record{}, GeoNames: []german.Record{
					{Revision: digest, Observed: date, Locator: "10", Name: "Ash"},
					{Revision: digest, Observed: date, Locator: "9", Name: "Elm"},
				}},
			},
			Collisions: []german.Collision{{
				Source: "geonames", Revision: digest, Observed: date, Locator: "8",
				Variants: []german.Variant{{Code: "02000001", Name: "Harbor"}, {Code: "02000002", Name: "Valley"}},
			}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, input := range [][]string{tc.rows, slices.Concat(tc.rows, tc.rows)} {
				if len(input) > len(tc.rows) {
					slices.Reverse(input)
				}
				got, err := german.Compare(strings.NewReader(header+strings.Join(input, "\n")), tc.expected)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("report = %+v, error = %v, want %+v", got, err, tc.want)
				}
			}
		})
	}
}

func TestInvalidProjection(t *testing.T) {
	t.Parallel()
	const first = register + "1,01000001,West\n"
	const second = geo + "1,01000002,East\n"
	for _, tc := range []struct{ name, input, location, reason string }{
		{"empty", "", "header", "EOF"},
		{"changed header", "source,revision,observed,locator,name,code\n", "header", "expected"},
		{"short row", header + "x,y", "record 2", "fields"},
		{"open quote", header + first + geo + "1,01000002,\"East", "record 3", "quote"},
		{"unknown source", header + "other,x,x,x,x,x", "line 2", "source"},
		{"uppercase digest", header + strings.Replace(first, digest, strings.ToUpper(digest), 1), "line 2", "revision"},
		{"missing date", header + strings.Replace(first, date, "", 1), "line 2", "observed"},
		{"invalid date", header + strings.Replace(first, date, "2025-02-29", 1), "line 2", "observed"},
		{"noncanonical locator", header + geo + "01,01000002,x", "line 2", "locator"},
		{"zero locator", header + geo + "0,01000002,x", "line 2", "locator"},
		{"short code", header + geo + "1,1000002,x", "line 2", "code"},
		{"unicode digit", header + geo + "1,0100000２,x", "line 2", "code"},
		{"blank name", header + geo + "1,01000002, ", "line 2", "name"},
		{"invalid UTF-8", header + geo + "1,01000002,\xff", "line 2", "name"},
		{"mixed releases", header + first + second + strings.Replace(first, digest, strings.Repeat("a", 64), 1), "line 4", "mixed"},
		{"mixed dates", header + first + second + strings.Replace(second, date, "2024-03-01", 1), "line 4", "mixed"},
		{"missing register", header + second, "end of CSV", "gv100ad"},
		{"missing geonames", header + first, "end of CSV", "geonames"},
		{"extra observation", header + first + second + geo + "2,01000002,East", "end of CSV", "got 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := german.Compare(strings.NewReader(tc.input), german.Expected{Register: 1, GeoNames: 1})
			if err == nil || !strings.Contains(err.Error(), tc.location) || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("error = %v, want %q and %q", err, tc.location, tc.reason)
			}
		})
	}
}

func TestReadFailureAfterDeclaredCounts(t *testing.T) {
	t.Parallel()
	input := strings.NewReader(header + register + "1,01000001,West\n" + geo + "1,01000001,West\n")
	_, err := german.Compare(io.MultiReader(input, iotest.ErrReader(io.ErrUnexpectedEOF)), german.Expected{Register: 1, GeoNames: 1})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("error = %v, want unexpected EOF", err)
	}
}
