package catalogue_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

func TestExportSelection(t *testing.T) {
	rows := append(records(), record("a", "district", "West"))
	c := catalogue.New(rows, []catalogue.Claim{
		edge("m", "de", "country"), edge("x", "m", "municipality"), edge("x", "de", "country"),
		edge("a", "m", "municipality"), edge("y", "m", "municipality"), edge("y", "n", "municipality"),
	})
	for _, tc := range []struct {
		id, scope, role string
		want            []string
		gap             bool
	}{
		{"m", "", "", []string{"m"}, false},
		{"a", "node", "municipality", nil, false},
		{"m", "subtree", "district", []string{"a", "m"}, true},
		{"de", "subtree", "", []string{"a", "de", "m", "x"}, true},
		{"de", "descendants", "district", []string{"a"}, true},
		{"n", "descendants", "", nil, true},
		{"x", "descendants", "", nil, false},
	} {
		q := catalogue.Query{Operation: "export", ID: tc.id, Scope: tc.scope, Role: tc.role}
		got := read(t, c, q)
		checkIDs(t, got, tc.want...)
		if got.Incomplete != tc.gap || got.Detail != nil {
			t.Errorf("%+v: %+v", q, got)
		}
	}
}

func TestExportOwnsAllParents(t *testing.T) {
	c := catalogue.New(records(), []catalogue.Claim{edge("x", "m", "municipality"), edge("x", "de", "country")})
	q := catalogue.Query{Operation: "export", ID: "m", Scope: "descendants", Role: "settlement", Lang: "EN"}
	want := []catalogue.Parent{{ID: "de", Level: "country"}, {ID: "m", Level: "municipality"}}
	for range 2 {
		got := read(t, c, q)
		checkIDs(t, got, "x")
		item := got.Items[0]
		if !slices.Equal(item.Parents, want) || !item.Display.Fallback || item.Display.RequestedLang != "en" {
			t.Fatal(item)
		}
		item.Parents[0].ID = "changed"
	}
}

func TestDistrictsAreExportOnly(t *testing.T) {
	rows := append(records(), record("d", "district", "Oaks"), record("e", "district", "East"))
	rows[1].Successors = []string{"d", "n"}
	c := catalogue.New(rows, []catalogue.Claim{
		edge("d", "m", "municipality"), edge("e", "m", "municipality"), edge("e", "n", "municipality"),
	})
	for _, q := range []catalogue.Query{
		{Operation: "place", ID: "d"}, {Operation: "search", Q: "Oak", Ancestor: "d"},
		{Operation: "descendants", ID: "d", Date: catalogue.ReferenceDate},
		{Operation: "membership", ID: "d", Level: "municipality", Date: catalogue.ReferenceDate},
	} {
		if _, err := c.Read(q); !errors.Is(err, catalogue.ErrUnknown) {
			t.Errorf("%+v: %v", q, err)
		}
	}
	checkIDs(t, read(t, c, catalogue.Query{Operation: "search", Q: "Oaks"}))
	q := catalogue.Query{Operation: "descendants", ID: "m", Date: catalogue.ReferenceDate}
	got := read(t, c, q)
	checkIDs(t, got)
	if got.Incomplete {
		t.Fatal("district conflict leaked into descendants")
	}
	card, ok := read(t, c, catalogue.Query{Operation: "place", ID: "m"}).Detail.(catalogue.Card)
	if !ok || !slices.Equal(card.Successors, []string{"n"}) {
		t.Fatal(card)
	}
}
