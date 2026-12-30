package catalogue

import (
	"cmp"
	"slices"
	"sort"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

type Name struct {
	Text string `json:"text"`
	Lang string `json:"lang"`
	Role string `json:"role"`
}

type Display struct {
	Text          string `json:"text"`
	Lang          string `json:"lang"`
	RequestedLang string `json:"requested_lang,omitempty"`
	Fallback      bool   `json:"fallback"`
}

func display(names []Name, lang string) Display {
	var selected Name
	for _, name := range names {
		if name.Role != "label" {
			continue
		}
		if selected.Text == "" {
			selected = name
		}
		if lang == "" {
			break
		}
		if name.Lang == lang {
			selected = name
			break
		}
	}
	return Display{Text: selected.Text, Lang: selected.Lang, RequestedLang: lang, Fallback: lang != "" && selected.Lang != lang}
}

func fold(s string) string {
	canonical := norm.NFC.String(strings.TrimSpace(s))
	return norm.NFC.String(cases.Fold().String(canonical))
}

const (
	exactLabel = iota
	exactAlias
	labelPrefix
	aliasPrefix
	noMatch
)

type nameKey struct {
	text        string
	place, name int
}

type nameIndex []nameKey

func (c *Catalogue) indexNames() nameIndex {
	count := 0
	for _, id := range c.ids {
		if r := c.records[id]; r.Status == "active" {
			count += len(r.Names)
		}
	}
	keys := make(nameIndex, 0, count)
	for i, id := range c.ids {
		r := c.records[id]
		if r.Status != "active" {
			continue
		}
		for j, name := range r.Names {
			keys = append(keys, nameKey{text: fold(name.Text), place: i, name: j})
		}
	}
	slices.SortFunc(keys, func(a, b nameKey) int { return strings.Compare(a.text, b.text) })
	return keys
}

func (keys nameIndex) matching(prefix string) []nameKey {
	start := sort.Search(len(keys), func(i int) bool { return keys[i].text >= prefix })
	tail := keys[start:]
	end := sort.Search(len(tail), func(i int) bool { return !strings.HasPrefix(tail[i].text, prefix) })

	// Restore ID and source-name order without changing the shared index.
	hits := slices.Clone(tail[:end])
	slices.SortFunc(hits, func(a, b nameKey) int {
		return cmp.Or(cmp.Compare(a.place, b.place), cmp.Compare(a.name, b.name))
	})
	return hits
}

func match(names []Name, hits []nameKey, prefix string) ([]Name, int) {
	matches := make([]Name, 0, len(hits))
	best := noMatch
	for _, hit := range hits {
		name := names[hit.name]
		matches = append(matches, name)
		switch {
		case hit.text == prefix && name.Role == "label":
			best = exactLabel
		case hit.text == prefix:
			best = min(best, exactAlias)
		case name.Role == "label":
			best = min(best, labelPrefix)
		default:
			best = min(best, aliasPrefix)
		}
	}
	return matches, best
}
