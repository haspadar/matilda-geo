package german

import (
	"errors"
	"fmt"
	"strings"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
)

// BuildCandidate takes a successful Compare result. The report remains
// available for inspection on failure, but the input is returned only on success.
func BuildCandidate(comparison Report, review Review) (projection.Input, ReviewReport, error) {
	var empty projection.Input
	report := ReviewReport{Collisions: comparison.Collisions}
	index, err := review.index()
	if err != nil {
		return empty, report, err
	}
	for _, g := range comparison.Groups {
		if review.Country.overlaps(register, g.Register) || review.Country.overlaps(geonames, g.GeoNames) {
			return empty, report, errors.New("country label reuses a municipality observation")
		}
		if g.Status == "ambiguous" {
			report.AmbiguousCodes = append(report.AmbiguousCodes, g)
		}
		report.classify(g.Register, register, g.Code, index)
		report.classify(g.GeoNames, geonames, g.Code, index)
	}
	if len(report.Collisions) != 0 {
		return empty, report, errors.New("conflicting observation locators")
	}
	for i, d := range review.Decisions {
		if _, stale := index[d.Record]; stale {
			return empty, report, fmt.Errorf("decision %d: no exact observation for %s locator %s", i, d.Record.Source, d.Record.Locator)
		}
	}
	if len(report.Confirmed) == 0 {
		return empty, report, errors.New("no confirmed municipality observations")
	}
	in, err := review.manifest(report.Confirmed)
	if err != nil {
		return empty, report, err
	}
	if _, err := projection.Build("candidate", in); err != nil {
		return empty, report, fmt.Errorf("validate candidate: %w", err)
	}
	return in, report, nil
}

func (r Review) manifest(confirmed []Decision) (projection.Input, error) {
	c := r.Country
	if c.ISO != "DE" || strings.TrimSpace(c.Language) == "" {
		return projection.Input{}, errors.New("country requires ISO DE and a label language")
	}
	in := projection.Input{
		Date: r.Date, System: r.System,
		Places: []projection.Place{{ID: c.ID, Role: geography.Country, ISO: c.ISO}},
		Observations: []geography.Observation{{
			Subject:  c.ID,
			Evidence: snapshotEvidence(c.Source, c.Revision, c.Observed, c.Locator),
			Names:    []geography.Name{{Text: c.Name, Language: c.Language, Role: "label"}},
		}},
	}
	type assignment struct{ source, id string }
	codes := make(map[assignment]string)
	seen := make(map[string]bool)
	for _, d := range confirmed {
		id, o := d.Candidates[0].ID, d.Record
		if o.Observed > r.Date {
			return projection.Input{}, fmt.Errorf("observation %s/%s is after the cutoff", o.Source, o.Locator)
		}
		key := assignment{o.Source, id}
		if code, exists := codes[key]; exists && code != o.Code {
			return projection.Input{}, fmt.Errorf("conflicting %s codes for municipality %q", o.Source, id)
		}
		codes[key] = o.Code
		if !seen[id] {
			in.Places = append(in.Places, projection.Place{ID: id, Role: geography.Municipality, CountryID: c.ID})
			seen[id] = true
		}
		in.Observations = append(in.Observations, geography.Observation{
			Subject:     id,
			Evidence:    snapshotEvidence(o.Source, o.Revision, o.Observed, o.Locator),
			Names:       []geography.Name{{Text: o.Name, Role: "label"}},
			ExternalIDs: []geography.ExternalID{{Namespace: "AGS", Value: o.Code, Status: "confirmed"}},
		})
	}
	return in, nil
}

func snapshotEvidence(source, revision, observed, locator string) geography.Evidence {
	return geography.Evidence{Source: source, Revision: revision, Observed: observed, Record: locator, Basis: "direct", Support: "snapshot"}
}

func (c Country) overlaps(source string, records []Record) bool {
	if c.Source != source {
		return false
	}
	for _, o := range records {
		if c.Revision == o.Revision && c.Observed == o.Observed && c.Locator == o.Locator {
			return true
		}
	}
	return false
}
