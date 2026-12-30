package csc

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

func TestMergeAdditions(t *testing.T) {
	rows := []catalogue.Location{
		{ID: "mo", Type: "country"},
		{ID: "csc-state-1", Type: "state"},
		{ID: "csc-2", StateID: "csc-state-1", Name: "Amsterdam"},
	}
	raw := []byte(`{"add":[
		{"id":"local-b","name":"B","aliases":["Bee"],"translations":{"de":"Be"},"native":"Bē",
				"latitude":0,"longitude":0,"population":1,"timezone":"Europe/Amsterdam","type":"district","parent_id":"local-a","country_code":"NL"},
		{"id":"local-a","name":"Centrum","type":"section","type_local":"stadsdeel","parent_id":2,"country_code":"NL"},
		{"id":"local-c","name":"C","type":"city","parent_id":"csc-state-1","country_code":"NL"},
		{"id":"local-d","name":"D","type":"city","parent_id":"mo","country_code":"MO"}
	]}`)
	got, err := Merge(rows, raw)
	if err != nil || len(got) != 7 {
		t.Fatalf("merge = %v, %v", got, err)
	}
	want := catalogue.Location{
		ID: "local-b", Name: "B", Type: "district", ParentID: "local-a", CountryID: "nl", StateID: "csc-state-1",
		Native: "Bē", Aliases: []string{"Bee"}, Translations: map[string]string{"de": "Be"},
		Population: new(1), Timezone: "Europe/Amsterdam", Latitude: new(0.0), Longitude: new(0.0),
	}
	if !reflect.DeepEqual(got[3], want) {
		t.Errorf("missing metadata: %+v", got[3])
	}
	for _, row := range got[4:6] {
		if row.StateID != "csc-state-1" || row.CountryID != "nl" {
			t.Errorf("incorrect hierarchy for %+v", row)
		}
	}
	if got[4].ParentID != "csc-2" || got[4].TypeLocal != "stadsdeel" || got[6].StateID != "" || got[6].ParentID != "mo" {
		t.Errorf("incorrect additions: %+v", got[3:])
	}
}

func TestMergeAmendments(t *testing.T) {
	aliases := []string{"A", "untouched"}
	rows := []catalogue.Location{
		{ID: "csc-1", Name: "old", Aliases: aliases[:1], Translations: map[string]string{"fr": "F", "de": "D"}, Longitude: new(3.0)},
		{ID: "csc-2"},
	}
	got, err := Merge(rows, []byte(`{
		"override":[{"id":"csc-1","name":"new","aliases":["A","B","B"],"translations":{"de":"N"},"latitude":0,"longitude":4}],
		"exclude":["csc-2"]
	}`))
	if err != nil || len(got) != 1 {
		t.Fatalf("merge = %v, %v", got, err)
	}
	row := got[0]
	if row.ID != "csc-1" || row.Name != "new" || !slices.Equal(row.Aliases, []string{"A", "B"}) ||
		!maps.Equal(row.Translations, map[string]string{"fr": "F", "de": "N"}) ||
		row.Latitude == nil || *row.Latitude != 0 || row.Longitude == nil || *row.Longitude != 4 {
		t.Errorf("incorrect override: %+v", row)
	}
	if aliases[1] != "untouched" || rows[0].Name != "old" || rows[0].Translations["de"] != "D" || rows[1].ID != "csc-2" {
		t.Errorf("modified input: %+v", rows)
	}
}

func TestMergeConflictingNames(t *testing.T) {
	const raw = `{"add":[{"id":"local-a","name":"Café","type":"section","parent_id":1,"country_code":"NL"}]}`
	for name, sibling := range map[string]catalogue.Location{
		"name":        {Name: "CAFE\u0301"},
		"alias":       {Aliases: []string{"café"}},
		"native":      {Native: "Café"},
		"translation": {Translations: map[string]string{"fr": "Café"}},
	} {
		t.Run(name, func(t *testing.T) {
			sibling.ID, sibling.ParentID = "csc-2", "csc-1"
			rows := []catalogue.Location{{ID: "csc-1", Name: "Café"}, sibling}
			_, err := Merge(rows, []byte(raw))
			if err == nil || !strings.Contains(err.Error(), "local-a") || !strings.Contains(err.Error(), "csc-2") {
				t.Fatalf("expected both IDs, got %v", err)
			}
		})
	}
}

func TestMergeInvalidChanges(t *testing.T) {
	rows := []catalogue.Location{{ID: "nl", Type: "country"}, {ID: "csc-1"}}
	for name, raw := range map[string]string{
		"partial point":   `{"override":[{"id":"csc-1","longitude":4}]}`,
		"rename country":  `{"override":[{"id":"nl","name":"A"}]}`,
		"empty file":      "",
		"null":            "null",
		"duplicate key":   `{"add":[],"add":[]}`,
		"unknown field":   `{"override":[{"id":"csc-1","type":"state"}]}`,
		"null name":       `{"override":[{"id":"csc-1","name":null,"latitude":0,"longitude":4}]}`,
		"empty change":    `{"override":[{"id":"csc-1"}]}`,
		"unknown target":  `{"exclude":["csc-9"]}`,
		"country":         `{"exclude":["nl"]}`,
		"duplicate":       `{"exclude":["csc-1","csc-1"]}`,
		"conflict":        `{"exclude":["csc-1"],"override":[{"id":"csc-1","name":"A"}]}`,
		"wrong namespace": `{"add":[{"id":"csc-9","type":"city","name":"A","parent_id":1,"country_code":"NL"}]}`,
		"absent parent":   `{"add":[{"id":"local-a","type":"city","name":"A","country_code":"NL"}]}`,
		"missing parent":  `{"add":[{"id":"local-a","type":"city","name":"A","parent_id":8,"country_code":"NL"}]}`,
		"fraction":        `{"add":[{"id":"local-a","type":"city","name":"A","parent_id":1.5,"country_code":"NL"}]}`,
		"cycle":           `{"add":[{"id":"local-a","type":"city","name":"A","parent_id":"local-a","country_code":"NL"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := Merge(rows, []byte(raw)); err == nil || got != nil {
				t.Fatalf("merge = %v, %v", got, err)
			}
		})
	}
}

func TestMergeCountryNames(t *testing.T) {
	rows := []catalogue.Location{{ID: "nl", Type: "country", Name: "Netherlands"}}
	got, err := Merge(rows, []byte(`{"override":[{"id":"nl","translations":{"nl":"Nederland"}}]}`))
	if err != nil || len(got) != 1 || got[0].Name != "Netherlands" || got[0].Translations["nl"] != "Nederland" {
		t.Fatalf("country = %v, %v", got, err)
	}
}

func TestMergeLocalConflicts(t *testing.T) {
	rows := []catalogue.Location{{ID: "csc-1"}}
	for _, second := range []string{
		`{"id":"local-a","name":"B","type":"district","parent_id":1,"country_code":"NL"}`,
		`{"id":"local-b","name":"B","aliases":["a"],"type":"district","parent_id":1,"country_code":"NL"}`,
	} {
		raw := `{"add":[{"id":"local-a","name":"A","type":"district","parent_id":1,"country_code":"NL"},` + second + `]}`
		if _, err := Merge(rows, []byte(raw)); err == nil || !strings.Contains(err.Error(), "local-a") {
			t.Errorf("expected conflict with local-a, got %v", err)
		}
	}
}

func TestMergeSource(t *testing.T) {
	rows := []catalogue.Location{{ID: "csc-1", Name: "source"}}
	got, err := Merge(rows, nil)
	if err != nil || !reflect.DeepEqual(got, rows) {
		t.Fatalf("unmodified source = %v, %v", got, err)
	}
	if _, err := Merge(append(rows, rows[0]), []byte("{}")); err == nil || !strings.Contains(err.Error(), "csc-1") {
		t.Errorf("expected a duplicate source ID, got %v", err)
	}
}
