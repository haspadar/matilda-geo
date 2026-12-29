package catalogue

import (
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

func match(names []Name, prefix string) ([]Name, int) {
	var matches []Name
	best := noMatch
	for _, name := range names {
		text := fold(name.Text)
		if !strings.HasPrefix(text, prefix) {
			continue
		}
		matches = append(matches, name)
		switch {
		case text == prefix && name.Role == "label":
			best = exactLabel
		case text == prefix:
			best = min(best, exactAlias)
		case name.Role == "label":
			best = min(best, labelPrefix)
		default:
			best = min(best, aliasPrefix)
		}
	}
	return matches, best
}
