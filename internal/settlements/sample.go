// Package settlements compares dated German settlement observations.
package settlements

import (
	"cmp"
	"fmt"
	"slices"
)

type Snapshot struct {
	Date      string  `json:"date"`
	Digest    string  `json:"digest"`
	Places    []Place `json:"places"`
	Items     []Item  `json:"items"`
	Directory []Entry `json:"directory"`
}

type Place struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Class string  `json:"class"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Code  string  `json:"code"`
}

type Item struct {
	ID       string   `json:"id"`
	Revision string   `json:"revision"`
	Label    string   `json:"label"`
	Names    []string `json:"names"`
	Lat      float64  `json:"lat"`
	Lon      float64  `json:"lon"`
	Parent   string   `json:"parent"`
	Links    []Link   `json:"links"`
}

type Link struct {
	ID   string `json:"id"`
	Rank string `json:"rank"`
}

type Entry struct {
	Item         string `json:"item"`
	Date         string `json:"date"`
	Source       string `json:"source"`
	Municipality string `json:"municipality"`
	Code         string `json:"code"`
	Effective    string `json:"effective"`
	Evidence     string `json:"evidence"`
	Scope        string `json:"scope,omitempty"`
	Revision     string `json:"revision,omitempty"`
}

// normalizeSnapshots returns one snapshot per date, sorted by date.
func normalizeSnapshots(input []Snapshot) ([]Snapshot, error) {
	snapshots := make([]Snapshot, 0, len(input))
	for _, s := range input {
		normalized, err := normalize(s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.Date, err)
		}
		snapshots = append(snapshots, normalized)
	}
	return unique(snapshots, func(s Snapshot) string { return s.Date }, equalSnapshot)
}

func normalize(s Snapshot) (Snapshot, error) {
	var err error
	s.Places, err = unique(s.Places, func(p Place) string { return p.ID }, equal[Place])
	if err != nil {
		return Snapshot{}, fmt.Errorf("places: %w", err)
	}
	s.Directory, err = unique(s.Directory, func(d Entry) string { return d.Item }, equal[Entry])
	if err != nil {
		return Snapshot{}, fmt.Errorf("directory: %w", err)
	}
	s.Items = slices.Clone(s.Items)
	for i := range s.Items {
		item := &s.Items[i]
		names := slices.Clone(item.Names)
		slices.Sort(names)
		item.Names = slices.Compact(names)
		item.Links, err = unique(item.Links, func(l Link) string { return l.ID }, equal[Link])
		if err != nil {
			return Snapshot{}, fmt.Errorf("%s links: %w", item.ID, err)
		}
	}
	s.Items, err = unique(s.Items, func(i Item) string { return i.ID }, equalItem)
	if err != nil {
		return Snapshot{}, fmt.Errorf("items: %w", err)
	}
	return s, nil
}

func equalItem(a, b Item) bool {
	return a.ID == b.ID && a.Revision == b.Revision && a.Label == b.Label && a.Lat == b.Lat && a.Lon == b.Lon &&
		a.Parent == b.Parent && slices.Equal(a.Names, b.Names) && slices.Equal(a.Links, b.Links)
}

func equalSnapshot(a, b Snapshot) bool {
	return a.Digest == b.Digest && slices.Equal(a.Places, b.Places) && slices.Equal(a.Directory, b.Directory) &&
		slices.EqualFunc(a.Items, b.Items, equalItem)
}

func unique[T any](rows []T, key func(T) string, equal func(T, T) bool) ([]T, error) {
	sorted := append([]T{}, rows...)
	slices.SortFunc(sorted, func(a, b T) int { return cmp.Compare(key(a), key(b)) })
	out := sorted[:0]
	for _, row := range sorted {
		if len(out) == 0 || key(out[len(out)-1]) != key(row) {
			out = append(out, row)
			continue
		}
		if !equal(out[len(out)-1], row) {
			return nil, fmt.Errorf("conflicting records for %s", key(row))
		}
	}
	return out, nil
}

func equal[T comparable](a, b T) bool { return a == b }
