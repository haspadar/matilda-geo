package catalogue

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var locale = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})*$`)

func validText(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}

func (f Filter) valid() bool {
	if f.Limit < 1 || f.Limit > 100 || f.Offset < 0 {
		return false
	}
	for _, id := range []string{f.ID, f.CountryID, f.StateID, f.ParentID} {
		if id != "" && !identifier.MatchString(id) {
			return false
		}
	}
	return (f.Lang == "" || locale.MatchString(f.Lang)) &&
		(f.Type == "" || validText(f.Type)) && (f.Q == "" || validText(strings.TrimSpace(f.Q)))
}

// Browse returns a detached page in ascending ID order. ParentID is a direct edge.
func (c *Catalogue) Browse(f Filter) (Page, error) {
	if !f.valid() {
		return Page{}, ErrInvalid
	}
	rows := c.current
	if f.ID != "" {
		index, found := slices.BinarySearchFunc(rows, f.ID, func(row entry, id string) int { return strings.Compare(row.location.ID, id) })
		if !found {
			return Page{}, ErrUnknown
		}
		rows = rows[index : index+1]
	}
	f.Q = Fold(f.Q)
	page := Page{Items: []Location{}}
	for i := range rows {
		row := &rows[i]
		if !row.matches(f) {
			continue
		}
		if f.Offset > 0 {
			f.Offset--
			continue
		}
		if len(page.Items) == f.Limit {
			page.More = true
			break
		}
		page.Items = append(page.Items, row.localized(f.Lang))
	}
	return page, nil
}

// Flatten translations so the snapshot does not need to retain a map per place.
type entry struct {
	location     Location
	translations []translation
	prefixes     []string
}

type translation struct{ language, text string }

func (e *entry) matches(f Filter) bool {
	l := &e.location
	if (f.Type != "" && f.Type != l.Type) || (f.CountryID != "" && f.CountryID != l.CountryID) ||
		(f.StateID != "" && f.StateID != l.StateID) || (f.ParentID != "" && f.ParentID != l.ParentID) {
		return false
	}
	return f.Q == "" || slices.ContainsFunc(e.prefixes, func(s string) bool { return strings.HasPrefix(s, f.Q) })
}

func (e *entry) localized(lang string) Location {
	l := e.location.copyFields()
	if len(e.translations) > 0 {
		l.Translations = make(map[string]string, len(e.translations))
		for _, t := range e.translations {
			l.Translations[t.language] = t.text
			if strings.EqualFold(t.language, lang) {
				l.Name = t.text
			}
		}
	}
	return l
}

func (l Location) copyFields() Location {
	l.Translations = nil
	l.Aliases = slices.Clone(l.Aliases)
	if l.Latitude != nil {
		l.Latitude = new(*l.Latitude)
	}
	if l.Longitude != nil {
		l.Longitude = new(*l.Longitude)
	}
	if l.Population != nil {
		l.Population = new(*l.Population)
	}
	if l.PopulationYear != nil {
		l.PopulationYear = new(*l.PopulationYear)
	}
	return l
}

func newEntry(l Location) entry {
	e := entry{location: l.copyFields(), translations: make([]translation, 0, len(l.Translations))}
	e.addSpelling(l.Name)
	e.addSpelling(l.Native)
	for _, alias := range l.Aliases {
		e.addSpelling(alias)
	}
	for key, text := range l.Translations {
		// Reuse the canonical spelling when many locales have the same value.
		if text == l.Name {
			text = l.Name
		} else {
			e.addSpelling(text)
		}
		e.translations = append(e.translations, translation{key, text})
	}
	return e
}

func (e *entry) addSpelling(text string) {
	if text == "" {
		return
	}
	key := Fold(text)
	if !slices.Contains(e.prefixes, key) {
		e.prefixes = append(e.prefixes, key)
	}
}
