package csc

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

type changes struct {
	Add      []addition  `json:"add"`
	Override []amendment `json:"override"`
	Exclude  []string    `json:"exclude"`
}

type addition struct {
	Aliases      []string          `json:"aliases"`
	Native       string            `json:"native"`
	Translations map[string]string `json:"translations"`
	Latitude     *float64          `json:"latitude"`
	Longitude    *float64          `json:"longitude"`
	Population   *int              `json:"population"`
	Timezone     string            `json:"timezone"`
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Type         string            `json:"type"`
	TypeLocal    string            `json:"type_local"`
	ParentID     jsontext.Value    `json:"parent_id"`
	CountryCode  string            `json:"country_code"`
}

type amendment struct {
	ID           string            `json:"id"`
	Name         *string           `json:"name"`
	Aliases      []string          `json:"aliases"`
	Translations map[string]string `json:"translations"`
	Latitude     *float64          `json:"latitude"`
	Longitude    *float64          `json:"longitude"`
}

// Merge applies a local change file without modifying the source snapshot.
// The projection validates the resulting hierarchy before publication.
func Merge(rows []catalogue.Location, raw []byte) ([]catalogue.Location, error) {
	if raw == nil {
		return rows, nil
	}
	var edits changes
	if err := json.Unmarshal(raw, &edits, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("decode additions: %w", err)
	}
	if err := rejectNull(raw); err != nil {
		return nil, err
	}
	out := make([]catalogue.Location, len(rows), len(rows)+len(edits.Add))
	copy(out, rows)
	index := make(map[string]int, cap(out))
	for i, row := range out {
		if _, exists := index[row.ID]; row.ID == "" || exists {
			return nil, fmt.Errorf("empty or duplicate source ID %q", row.ID)
		}
		index[row.ID] = i
	}
	for _, add := range edits.Add {
		if _, exists := index[add.ID]; exists {
			return nil, fmt.Errorf("duplicate addition ID %q", add.ID)
		}
		row, err := add.location()
		if err != nil {
			return nil, err
		}
		index[row.ID] = len(out)
		out = append(out, row)
	}
	if err := inheritStates(out, index, len(rows)); err != nil {
		return nil, err
	}
	if err := edits.apply(out, index); err != nil {
		return nil, err
	}
	if err := checkSiblings(out, len(rows)); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(out, func(row catalogue.Location) bool { return row.ID == "" }), nil
}

// JSON null otherwise silently clears values or acts like an omitted field.
func rejectNull(raw []byte) error {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	for {
		token, err := dec.ReadToken()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if token.Kind() == 'n' {
			return fmt.Errorf("unexpected null at %s", dec.StackPointer())
		}
	}
}

func (add addition) location() (catalogue.Location, error) {
	if (add.Latitude == nil) != (add.Longitude == nil) || len(add.CountryCode) != 2 ||
		!strings.HasPrefix(add.ID, "local-") || add.ID == "local-" ||
		add.CountryCode != strings.ToUpper(add.CountryCode) || strings.TrimSpace(add.Name) == "" || strings.TrimSpace(add.Type) == "" {
		return catalogue.Location{}, fmt.Errorf("invalid local addition %q", add.ID)
	}
	var parent string
	switch add.ParentID.Kind() {
	case '"':
		if err := json.Unmarshal(add.ParentID, &parent); err != nil {
			return catalogue.Location{}, err
		}
	case '0':
		n, err := strconv.Atoi(string(add.ParentID))
		if err != nil || n <= 0 {
			return catalogue.Location{}, fmt.Errorf("invalid parent_id for %q", add.ID)
		}
		parent = "csc-" + strconv.Itoa(n)
	default:
		return catalogue.Location{}, fmt.Errorf("missing or invalid parent_id for %q", add.ID)
	}
	return catalogue.Location{
		ID: add.ID, Name: add.Name, Type: add.Type, TypeLocal: add.TypeLocal,
		Aliases: add.Aliases, Native: add.Native, Translations: add.Translations,
		Latitude: add.Latitude, Longitude: add.Longitude, Population: add.Population, Timezone: add.Timezone,
		CountryID: strings.ToLower(add.CountryCode), ParentID: parent,
	}, nil
}

// Walk each chain once, including additions listed before their parents.
func inheritStates(rows []catalogue.Location, index map[string]int, firstLocal int) error {
	resolved := make(map[int]bool, len(rows)-firstLocal)
	var path []int
	for i := firstLocal; i < len(rows); i++ {
		path = path[:0]
		j := i
		for j >= firstLocal && !resolved[j] {
			if _, visited := resolved[j]; visited {
				return fmt.Errorf("cyclic parent for %q", rows[j].ID)
			}
			resolved[j] = false
			path = append(path, j)
			parent, ok := index[rows[j].ParentID]
			if !ok {
				return fmt.Errorf("unknown parent %q for %q", rows[j].ParentID, rows[j].ID)
			}
			j = parent
		}
		state := rows[j].StateID
		if rows[j].Type == "state" {
			state = rows[j].ID
		}
		for _, k := range path {
			rows[k].StateID = state
			resolved[k] = true
		}
	}
	return nil
}

func (edits changes) apply(out []catalogue.Location, index map[string]int) error {
	claim := func(id string) (*catalogue.Location, error) {
		i, ok := index[id]
		if !ok || strings.HasPrefix(id, "local-") {
			return nil, fmt.Errorf("unknown, repeated or ineligible change target %q", id)
		}
		delete(index, id)
		return &out[i], nil
	}
	for _, id := range edits.Exclude {
		row, err := claim(id)
		if err != nil {
			return err
		}
		if row.Type == "country" {
			return fmt.Errorf("cannot exclude country %q", id)
		}
		*row = catalogue.Location{}
	}
	for _, change := range edits.Override {
		row, err := claim(change.ID)
		if err != nil {
			return err
		}
		if err := change.apply(row); err != nil {
			return err
		}
	}
	return nil
}

func (change amendment) apply(row *catalogue.Location) error {
	if change.Name == nil && len(change.Aliases)+len(change.Translations) == 0 &&
		change.Latitude == nil && change.Longitude == nil {
		return fmt.Errorf("empty override for %q", change.ID)
	}
	if (change.Latitude == nil) != (change.Longitude == nil) {
		return fmt.Errorf("expected both coordinates for %q", change.ID)
	}
	if row.Type == "country" && (change.Name != nil || change.Latitude != nil) {
		return fmt.Errorf("only aliases and translations can change for country %q", change.ID)
	}
	if change.Name != nil {
		row.Name = *change.Name
	}
	if change.Latitude != nil {
		row.Latitude = change.Latitude
		row.Longitude = change.Longitude
	}
	if len(change.Aliases) > 0 {
		row.Aliases = slices.Clone(row.Aliases)
		for _, alias := range change.Aliases {
			if !slices.Contains(row.Aliases, alias) {
				row.Aliases = append(row.Aliases, alias)
			}
		}
	}
	if len(change.Translations) > 0 {
		translations := make(map[string]string, len(row.Translations)+len(change.Translations))
		maps.Copy(translations, row.Translations)
		maps.Copy(translations, change.Translations)
		row.Translations = translations
	}
	return nil
}

func checkSiblings(rows []catalogue.Location, firstLocal int) error {
	byParent := make(map[string]map[string]string)
	for _, row := range rows[firstLocal:] {
		names := byParent[row.ParentID]
		if names == nil {
			names = make(map[string]string)
			byParent[row.ParentID] = names
		}
		for _, name := range siblingNames(row) {
			key := catalogue.Fold(name)
			if other, ok := names[key]; ok && other != row.ID {
				return fmt.Errorf("conflicting siblings %q and %q", row.ID, other)
			}
			names[key] = row.ID
		}
	}
	for _, row := range rows[:firstLocal] {
		names := byParent[row.ParentID]
		if names == nil {
			continue
		}
		for _, name := range siblingNames(row) {
			if other, ok := names[catalogue.Fold(name)]; ok {
				return fmt.Errorf("conflicting siblings %q and %q", row.ID, other)
			}
		}
	}
	return nil
}

func siblingNames(row catalogue.Location) []string {
	names := append([]string{row.Name}, row.Aliases...)
	if row.Native != "" {
		names = append(names, row.Native)
	}
	return slices.AppendSeq(names, maps.Values(row.Translations))
}
