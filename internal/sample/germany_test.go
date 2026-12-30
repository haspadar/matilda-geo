package sample_test

import (
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/sample"
)

func TestReadersKeepTheirOwnLanguage(t *testing.T) {
	c, err := sample.Germany()
	if err != nil {
		t.Fatal(err)
	}
	for lang, want := range map[string]string{"en": "Munich", "ru": "Мюнхен", "de": "München"} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			got, err := c.Browse(catalogue.Filter{Q: "Minga", Lang: lang, ParentID: "csc-state-3009", Type: "city", Limit: 2})
			if err != nil || len(got.Items) != 1 || got.Items[0].Name != want || got.Items[0].ID != "csc-27540" {
				t.Fatalf("%s: %+v, %v", lang, got, err)
			}
		})
	}
}
