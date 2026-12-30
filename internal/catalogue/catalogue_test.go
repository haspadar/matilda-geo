package catalogue_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

func read(t *testing.T, c *catalogue.Catalogue, q catalogue.Query) catalogue.Result {
	t.Helper()
	got, err := c.Read(q)
	if err != nil {
		t.Fatalf("Read(%+v): %v", q, err)
	}
	return got
}

func checkIDs(t *testing.T, result catalogue.Result, expected ...string) {
	t.Helper()
	var ids []string
	for _, item := range result.Items {
		ids = append(ids, item.ID)
	}
	if result.Items == nil || !slices.Equal(ids, expected) {
		t.Fatalf("got %#v, want IDs %v", result.Items, expected)
	}
}

func record(id, role, text string) catalogue.Record {
	return catalogue.Record{ID: id, Role: role, Names: []catalogue.Name{{Text: text, Lang: "de", Role: "label"}}}
}

func TestRejectedQueries(t *testing.T) {
	c := catalogue.New([]catalogue.Record{record("a", "settlement", "Iff")}, nil)
	for _, q := range []catalogue.Query{
		{Operation: "export", ID: "a", Scope: "all"}, {Operation: "export", ID: "a", Role: "region"},
		{Operation: "export", ID: "a", Date: catalogue.ReferenceDate}, {Operation: "export", ID: "a", Depth: 1},
		{}, {Operation: "place", ID: "A"}, {Operation: "place", ID: strings.Repeat("a", 65)},
		{Operation: "countries", Lang: "é"}, {Operation: "descendants", ID: "a", Depth: -1, Date: catalogue.ReferenceDate},
		{Operation: "descendants", ID: "a"}, {Operation: "membership", ID: "a", Level: "district", Date: catalogue.ReferenceDate},
		{Operation: "membership", ID: "a", Level: "country"}, {Operation: "search", Q: "\u2002\t "},
		{Operation: "search", Q: "I", Date: "2025-02-29"}, {Operation: "search", Q: "I", Date: "0000-01-01"},
		{Operation: "search", Q: "I", Country: "a"}, {Operation: "search", Q: "I", Ancestor: "a"}, {Operation: "search", Q: "I", Role: "city"},
	} {
		if _, err := c.Read(q); !errors.Is(err, catalogue.ErrInvalid) {
			t.Errorf("Read(%+v): %v", q, err)
		}
	}
	for _, q := range []catalogue.Query{
		{Operation: "export", ID: "b"},
		{Operation: "place", ID: "b"}, {Operation: "search", Q: "I", Country: "b"}, {Operation: "search", Q: "I", Ancestor: "b"},
	} {
		if _, err := c.Read(q); !errors.Is(err, catalogue.ErrUnknown) {
			t.Errorf("Read(%+v): %v", q, err)
		}
	}
}

func TestVersionOwnsItsRecords(t *testing.T) {
	old := record("old", "country", "Former")
	old.Status = "retired"
	old.Successors = []string{"a"}
	a := record("a", "country", "New")
	a.ISO = "AA"
	c := catalogue.New([]catalogue.Record{record("z", "country", "Last"), old, a}, nil)
	a.Names[0].Text = "Changed"
	list := read(t, c, catalogue.Query{Operation: "countries"})
	checkIDs(t, list, "a", "z")
	if list.Items[0].ISO != "AA" || list.Items[0].Display != (catalogue.Display{Text: "New", Lang: "de"}) {
		t.Fatal(list)
	}
	q := catalogue.Query{Operation: "place", ID: "old"}
	for range 2 {
		card, ok := read(t, c, q).Detail.(catalogue.Card)
		if !ok || card.ID != "old" || card.Status != "retired" || !slices.Equal(card.Successors, []string{"a"}) {
			t.Fatal(card)
		}
		card.Successors[0] = "changed"
	}
}

func TestSearchPreservesAssociationsAndRanksBestMatch(t *testing.T) {
	a := record("a", "settlement", "Stadt")
	a.Names = append(a.Names, catalogue.Name{Text: "Yorke", Lang: "en", Role: "alias"})
	c := record("c", "municipality", "Yorkshire")
	c.Names = append(c.Names,
		catalogue.Name{Text: "York", Lang: "en", Role: "alias"},
		catalogue.Name{Text: "York", Lang: "mul", Role: "alias"},
	)
	d := record("d", "settlement", "York")
	d.Names = append(d.Names, catalogue.Name{Text: "Йорк", Lang: "ru", Role: "label"})
	f := record("f", "settlement", "York")
	f.Status = "retired"
	data := catalogue.New([]catalogue.Record{a, record("b", "municipality", "Yorkshire"), c, record("e", "municipality", "York"), d, f}, nil)
	for _, lang := range []string{"", "RU", "en"} {
		result := read(t, data, catalogue.Query{Operation: "search", Q: " York ", Lang: lang})
		checkIDs(t, result, "d", "e", "c", "b", "a")
		hit := result.Items[2]
		if !slices.Equal(hit.Matches, c.Names) {
			t.Fatal(hit)
		}
		hit.Matches[0].Text = "Changed"
		if lang == "en" && hit.Display != (catalogue.Display{Text: "Yorkshire", Lang: "de", RequestedLang: "en", Fallback: true}) {
			t.Fatal(hit)
		}
		if lang == "RU" && result.Items[0].Display != (catalogue.Display{Text: "Йорк", Lang: "ru", RequestedLang: "ru"}) {
			t.Fatal(result)
		}
	}
	// Sorting broad results must not disturb a subsequent narrower lookup.
	checkIDs(t, read(t, data, catalogue.Query{Operation: "search", Q: "Yorksh"}), "b", "c")
}

func TestSearchKeepsReleaseSpellingsSeparate(t *testing.T) {
	place := record("x", "settlement", "Linden")
	old := catalogue.NewRelease("old", "2024-01-01", []catalogue.Record{place}, nil)
	place.Names[0].Text = "Birken"
	current := catalogue.NewRelease("new", "2025-01-01", []catalogue.Record{place}, nil)
	for _, tc := range []struct {
		data         *catalogue.Catalogue
		text, absent string
	}{
		{old, "Linden", "Birken"}, {current, "Birken", "Linden"},
	} {
		got := read(t, tc.data, catalogue.Query{Operation: "search", Q: tc.text})
		checkIDs(t, got, "x")
		if got.Items[0].Display.Text != tc.text {
			t.Fatal(got)
		}
		checkIDs(t, read(t, tc.data, catalogue.Query{Operation: "search", Q: tc.absent}))
	}
}

func TestUnicodePrefix(t *testing.T) {
	c := catalogue.New([]catalogue.Record{record("a", "settlement", " Köln\u2002"), record("b", "settlement", "Straße")}, nil)
	for _, tc := range []struct{ q, text string }{
		{"\u00a0KO\u0308LN", " Köln\u2002"}, {"STRASSE", "Straße"}, {"ALTSTRASSE", ""}, {"Koln", ""},
	} {
		got := read(t, c, catalogue.Query{Operation: "search", Q: tc.q})
		if tc.text == "" {
			checkIDs(t, got)
			continue
		}
		if len(got.Items) != 1 || len(got.Items[0].Matches) != 1 || got.Items[0].Matches[0].Text != tc.text {
			t.Errorf("%s: %+v", tc.q, got)
		}
	}
}

func TestOmittedLanguageKeepsCanonicalLabel(t *testing.T) {
	place := record("x", "settlement", "Eiche")
	place.Names = append(place.Names, catalogue.Name{Role: "label", Text: "Oak"})
	data := catalogue.New([]catalogue.Record{place}, nil)
	card, ok := read(t, data, catalogue.Query{Operation: "place", ID: "x"}).Detail.(catalogue.Card)
	if !ok || card.Display != (catalogue.Display{Text: "Eiche", Lang: "de"}) {
		t.Fatalf("default display: %+v", card.Display)
	}
}
