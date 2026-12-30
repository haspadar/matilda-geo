package sample_test

import (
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
	for _, want := range []struct{ id, kind, name string }{
		{"p001", "country", "Deutschland"},
		{"p002", "municipality", "München"},
		{"p003", "settlement", "München"},
		{"p004", "municipality", "Mellingen"},
		{"p006", "settlement", "Mechelroda"},
		{"p008", "settlement", "Kiliansroda"},
		{"p009", "settlement", "Linda (Mechelroda)"},
		{"p010", "settlement", "Köttendorf"},
	} {
		p, err := c.Browse(catalogue.Filter{ID: want.id, Limit: 1})
		if err != nil || len(p.Items) != 1 {
			t.Fatalf("%s: %+v, %v", want.id, p, err)
		}
		l := p.Items[0]
		if l.ID != want.id || l.Name != want.name || l.Type != want.kind ||
			(l.Type == "country" && l.ISO != "DE") || (l.Type != "country" && l.CountryID != "p001") {
			t.Errorf("want %+v, got %+v", want, l)
		}
	}
}

func TestReadersKeepTheirOwnLanguage(t *testing.T) {
	c := loadGermany(t)
	for lang, want := range map[string]string{"en": "Munich", "ru": "Мюнхен", "de": "München"} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			got, err := c.Browse(catalogue.Filter{Q: "Minga", Lang: lang, Type: "settlement", Limit: 2})
			if err != nil || len(got.Items) != 1 || got.Items[0].Name != want || got.Items[0].ID != "p003" {
				t.Fatalf("%s: %+v, %v", lang, got, err)
			}
		})
	}
}
