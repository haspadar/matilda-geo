package settlements

import (
	"fmt"
	"math"
	"slices"
)

type Report struct {
	Date    string   `json:"date"`
	Digest  string   `json:"digest"`
	Results []Result `json:"results"`
}

type Result struct {
	Item           Item    `json:"item"`
	Directory      *Entry  `json:"directory"`
	Administrative []Place `json:"administrative"`
	Deprecated     []Place `json:"deprecated"`
	Matches        []Match `json:"matches"`
}

type Match struct {
	Place          Place   `json:"place"`
	Reason         string  `json:"reason"`
	Distance       float64 `json:"distance_m"`
	CodeComparison string  `json:"code_comparison"`
}

// Compare keeps each cutoff independent and rejects conflicting retries.
func Compare(input []Snapshot) ([]Report, error) {
	snapshots := make([]Snapshot, 0, len(input))
	for _, s := range input {
		normalized, err := normalize(s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.Date, err)
		}
		snapshots = append(snapshots, normalized)
	}
	snapshots, err := unique(snapshots, func(s Snapshot) string { return s.Date }, equalSnapshot)
	if err != nil {
		return nil, err
	}
	reports := make([]Report, 0, len(snapshots))
	for _, s := range snapshots {
		report := Report{Date: s.Date, Digest: s.Digest, Results: []Result{}}
		for _, item := range s.Items {
			result, err := s.compare(item)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", s.Date, item.ID, err)
			}
			report.Results = append(report.Results, result)
		}
		reports = append(reports, report)
	}
	return reports, nil
}

func (s Snapshot) compare(item Item) (Result, error) {
	result := Result{Item: item, Administrative: []Place{}, Deprecated: []Place{}, Matches: []Match{}}
	for _, entry := range s.Directory {
		if entry.Item == item.ID {
			result.Directory = &entry
		}
	}
	ranks := make(map[string]string)
	for _, link := range item.Links {
		switch link.Rank {
		case "preferred", "normal", "deprecated":
			ranks[link.ID] = link.Rank
		default:
			return Result{}, fmt.Errorf("unknown rank %q for %s", link.Rank, link.ID)
		}
	}
	for _, place := range s.Places {
		rank := ranks[place.ID]
		delete(ranks, place.ID)
		if rank == "deprecated" {
			result.Deprecated = append(result.Deprecated, place)
		} else if rank != "" && place.Class != "P" {
			result.Administrative = append(result.Administrative, place)
		}
		if place.Class == "P" {
			result.consider(place, rank == "normal" || rank == "preferred")
		}
	}
	for id := range ranks {
		return Result{}, fmt.Errorf("missing linked place %s", id)
	}
	return result, nil
}

func (r *Result) consider(place Place, direct bool) {
	distance := distanceMetres(r.Item, place)
	reason := "direct"
	if !direct {
		if distance > 1000 || !slices.Contains(r.Item.Names, place.Name) {
			return
		}
		reason = "candidate"
	}
	r.Matches = append(r.Matches, Match{
		Place: place, Reason: reason, Distance: distance, CodeComparison: compareCodes(r.Directory, place.Code, direct),
	})
}

func compareCodes(entry *Entry, code string, direct bool) string {
	if entry == nil || entry.Code == "" || code == "" {
		return "unavailable"
	}
	comparison := "same"
	if code != entry.Code {
		comparison = "different"
	}
	if !direct {
		return "conditional_" + comparison
	}
	return comparison
}

func distanceMetres(item Item, place Place) float64 {
	const radians = math.Pi / 180
	const radius = 6371000
	lat := math.Sin((place.Lat - item.Lat) * radians / 2)
	lon := math.Sin((place.Lon - item.Lon) * radians / 2)
	a := lat*lat + math.Cos(item.Lat*radians)*math.Cos(place.Lat*radians)*lon*lon
	return 2 * radius * math.Asin(math.Sqrt(min(1, a)))
}
