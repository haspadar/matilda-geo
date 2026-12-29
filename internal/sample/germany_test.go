package sample_test

import (
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/sample"
)

func loadGermany(t *testing.T) *catalogue.Catalogue {
	t.Helper()
	c, err := sample.Germany()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIdentities(t *testing.T) {
	t.Parallel()
	c := loadGermany(t)
	for _, want := range []struct{ id, role, name, status string }{
		{"p001", "country", "Deutschland", "active"},
		{"p002", "municipality", "München", "active"},
		{"p003", "settlement", "München", "active"},
		{"p004", "municipality", "Mellingen", "active"},
		{"p005", "municipality", "Mechelroda", "retired"},
		{"p006", "settlement", "Mechelroda", "active"},
		{"p007", "municipality", "Kiliansroda", "retired"},
		{"p008", "settlement", "Kiliansroda", "active"},
		{"p009", "settlement", "Linda (Mechelroda)", "active"},
		{"p010", "settlement", "Köttendorf", "active"},
	} {
		result, err := c.Read(catalogue.Query{Operation: "place", ID: want.id})
		if err != nil {
			t.Fatal(err)
		}
		card, ok := result.Detail.(catalogue.Card)
		if !ok || card.ID != want.id || card.Role != want.role || card.Display.Text != want.name ||
			card.Display.Lang != "de" || card.Status != want.status || len(card.Sources) == 0 {
			t.Fatalf("want %+v, got %+v", want, result.Detail)
		}
		checkContext(t, card)
	}
}

func checkContext(t *testing.T, card catalogue.Card) {
	t.Helper()
	if card.Role == "country" && card.ISO != "DE" || card.Role != "country" && card.CountryID != "p001" {
		t.Errorf("missing German context: %+v", card)
	}
	if card.Status == "retired" && (!slices.Equal(card.Successors, []string{"p004"}) || len(card.History) == 0) {
		t.Errorf("missing dissolution: %+v", card)
	}
}

func TestMunichDecemberAttribution(t *testing.T) {
	t.Parallel()
	result, err := loadGermany(t).Read(catalogue.Query{Operation: "search", Q: "Minga"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("expected both Munich identities, got %+v", result.Items)
	}
	want := []catalogue.Name{{Text: "Minga", Lang: "mul", Role: "alias"}}
	for _, hit := range result.Items {
		if !slices.Equal(hit.Matches, want) {
			t.Errorf("%s: unexpected associations %+v", hit.ID, hit.Matches)
		}
	}
}

func TestMunicipalEvidence(t *testing.T) {
	t.Parallel()
	c := loadGermany(t)
	for _, want := range []struct{ id, date, parent, observed string }{
		{"p003", "2026-12-03", "", ""},
		{"p006", "2026-01-01", "p004", "2026-01-01"},
		{"p008", "2026-01-01", "p004", "2026-01-01"},
		{"p009", "2025-12-31", "p005", "2025-06-01"},
		{"p009", "2026-01-01", "p004", "2026-01-01"},
		{"p010", "2025-06-01", "p004", "2025-06-01"},
		{"p010", "2025-12-31", "", ""},
		{"p010", "2026-01-01", "p004", "2026-01-01"},
		{"p010", "2026-12-03", "", ""},
	} {
		result, err := c.Read(catalogue.Query{Operation: "membership", ID: want.id, Level: "municipality", Date: want.date})
		if err != nil {
			t.Fatal(err)
		}
		m, ok := result.Detail.(catalogue.Membership)
		if !ok || m.ParentID != want.parent {
			t.Fatalf("want %+v, got %+v", want, result.Detail)
		}
		if want.parent == "" {
			if m.Status != "insufficient_evidence" || len(m.OtherClaims) == 0 {
				t.Errorf("missing evidence gap: %+v", m)
			}
			continue
		}
		if len(m.Claims) != 1 || m.Claims[0].Observed != want.observed || m.Claims[0].Source == "" {
			t.Errorf("want %+v, got %+v", want, m)
		}
	}
}

func TestLindaSourceParent(t *testing.T) {
	t.Parallel()
	result, err := loadGermany(t).Read(catalogue.Query{
		Operation: "membership", ID: "p009", Level: "municipality", Date: "2026-12-03",
	})
	if err != nil {
		t.Fatal(err)
	}
	m, ok := result.Detail.(catalogue.Membership)
	want := catalogue.Claim{
		Child: "p009", Parent: "p006", Level: "municipality", Kind: "source_parent",
		Observed: "2026-12-03", Source: "https://www.wikidata.org/wiki/Special:PermanentLink/2512526096",
	}
	if !ok || m.ParentID != "p004" || !slices.Contains(m.OtherClaims, want) {
		t.Errorf("expected a separate Wikidata parent, got %+v", result.Detail)
	}
}

func TestReadersKeepTheirOwnLanguage(t *testing.T) {
	c := loadGermany(t)
	for lang, want := range map[string]string{"en": "Munich", "ru": "Мюнхен", "de": "München"} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			got, err := c.Read(catalogue.Query{Operation: "search", Q: "muen", Lang: lang, Role: "settlement"})
			if err != nil || len(got.Items) != 1 || got.Items[0].Display.Text != want || got.Items[0].ID != "p003" {
				t.Fatalf("%s: %+v, %v", lang, got, err)
			}
		})
	}
}

func TestGermanyCoverageByDepth(t *testing.T) {
	t.Parallel()
	c := loadGermany(t)
	for _, want := range []struct {
		depth      int
		ids        []string
		incomplete bool
	}{
		{1, []string{"p002", "p004"}, false},
		{0, []string{"p002", "p004", "p006", "p008", "p009"}, true},
	} {
		result, err := c.Read(catalogue.Query{
			Operation: "descendants", ID: "p001", Date: "2026-12-03", Depth: want.depth,
		})
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, place := range result.Items {
			ids = append(ids, place.ID)
		}
		if !slices.Equal(ids, want.ids) || result.Incomplete != want.incomplete {
			t.Errorf("depth %d: got %v, incomplete=%t", want.depth, ids, result.Incomplete)
		}
	}
}
