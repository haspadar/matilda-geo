// Package names selects display labels and groups exact search spellings.
package names

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Observation struct {
	Date     string `json:"date"`
	Item     string `json:"item"`
	Revision string `json:"revision"`
	Names    []Name `json:"names"`
}

type Name struct {
	Language string `json:"language"`
	Role     string `json:"role"`
	Text     string `json:"text"`
}

type Report struct {
	Date      string     `json:"date"`
	Item      string     `json:"item"`
	Revision  string     `json:"revision"`
	Requested string     `json:"requested"`
	Display   Label      `json:"display"`
	Fallback  bool       `json:"fallback"`
	Spellings []Spelling `json:"spellings"`
}

type Label struct {
	Language string `json:"language"`
	Text     string `json:"text"`
}

type Spelling struct {
	Text string `json:"text"`
	Uses []Use  `json:"uses"`
}

type Use struct {
	Language string `json:"language"`
	Role     string `json:"role"`
}

// Select returns one report per date and item. Source languages use lowercase
// codes and may include the multilingual Wikidata code mul.
func Select(input []Observation, canonical, requested string) ([]Report, error) {
	if len(requested) != 2 || !asciiLetter(requested[0]) || !asciiLetter(requested[1]) {
		return nil, errors.New("requested language must be two ASCII letters")
	}
	requested = strings.ToLower(requested)
	if len(input) == 0 {
		return nil, errors.New("missing name observations")
	}
	type key struct{ date, item string }
	seen := make(map[key]Observation)
	reports := make([]Report, 0, len(input))
	for _, o := range input {
		k := key{o.Date, o.Item}
		o.Names = ordered(o.Names)
		if prior, ok := seen[k]; ok {
			if prior.Revision != o.Revision || !slices.Equal(prior.Names, o.Names) {
				return nil, fmt.Errorf("%s %s: conflicting observations", o.Date, o.Item)
			}
			continue
		}
		report, err := selectNames(o, canonical, requested)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", o.Date, o.Item, err)
		}
		seen[k] = o
		reports = append(reports, report)
	}
	slices.SortFunc(reports, func(a, b Report) int {
		return cmp.Or(cmp.Compare(a.Date, b.Date), cmp.Compare(a.Item, b.Item))
	})
	return reports, nil
}

func asciiLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func ordered(input []Name) []Name {
	result := slices.Clone(input)
	slices.SortFunc(result, func(a, b Name) int {
		return cmp.Or(cmp.Compare(a.Text, b.Text), cmp.Compare(a.Language, b.Language), cmp.Compare(a.Role, b.Role))
	})
	return slices.Compact(result)
}

func selectNames(o Observation, canonical, requested string) (Report, error) {
	if strings.TrimSpace(o.Date) == "" || strings.TrimSpace(o.Item) == "" || strings.TrimSpace(o.Revision) == "" {
		return Report{}, errors.New("missing date, item or revision")
	}
	labels := make(map[string]string)
	var spellings []Spelling
	for _, n := range o.Names {
		if strings.TrimSpace(n.Text) == "" || strings.TrimSpace(n.Language) == "" {
			return Report{}, errors.New("blank name or language")
		}
		switch n.Role {
		case "label":
			if _, ok := labels[n.Language]; ok {
				return Report{}, fmt.Errorf("conflicting labels for %s", n.Language)
			}
			labels[n.Language] = n.Text
		case "alias":
		default:
			return Report{}, fmt.Errorf("unknown role %q", n.Role)
		}
		if len(spellings) == 0 || spellings[len(spellings)-1].Text != n.Text {
			spellings = append(spellings, Spelling{Text: n.Text})
		}
		spelling := &spellings[len(spellings)-1]
		spelling.Uses = append(spelling.Uses, Use{Language: n.Language, Role: n.Role})
	}
	if _, ok := labels[canonical]; !ok {
		return Report{}, fmt.Errorf("missing canonical label for %s", canonical)
	}
	actual := requested
	if _, ok := labels[actual]; !ok {
		actual = canonical
	}
	return Report{
		Date: o.Date, Item: o.Item, Revision: o.Revision, Requested: requested,
		Display: Label{Language: actual, Text: labels[actual]}, Fallback: actual != requested, Spellings: spellings,
	}, nil
}
