package projection

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/geography"
)

var identifier = regexp.MustCompile("^[a-z0-9-]{1,64}$")

// The 1 MiB health check reads 20 countries. Even with 6x JSON escaping,
// this leaves room for metadata and two parents per country.
const maxCountryDisplayBytes = 8192

// Build validates all evidence, including superseded and future observations.
// Only direct observations available by Date contribute to the public view.
// Labels and aliases are release-wide, in input order. Point and external
// identifier data remain in the release input only.
func Build(version string, input Input) (*catalogue.Catalogue, error) {
	if strings.TrimSpace(version) == "" || strings.TrimSpace(input.System) == "" || !validDate(input.Date) {
		return nil, errors.New("release requires a version, system and valid date")
	}
	records, err := input.records()
	if err != nil {
		return nil, err
	}
	observations, err := input.corrected(records)
	if err != nil {
		return nil, err
	}
	var claims []catalogue.Claim
	for _, o := range observations {
		if o.Evidence.Basis != "direct" || o.Evidence.Observed > input.Date {
			continue
		}
		r := records[o.Subject]
		r.Sources = append(r.Sources, o.Evidence.Source)
		for _, name := range o.Names {
			r.Names = append(r.Names, catalogue.Name{Text: name.Text, Lang: strings.ToLower(name.Language), Role: name.Role})
		}
		claims = appendClaims(claims, o, input.System)
	}
	rows := make([]catalogue.Record, 0, len(records))
	for _, p := range input.Places {
		r := records[p.ID]
		i := slices.IndexFunc(r.Names, func(n catalogue.Name) bool { return n.Role == "label" })
		if i < 0 {
			return nil, fmt.Errorf("place %q has no direct label by %s", p.ID, input.Date)
		}
		label := r.Names[i]
		if p.Role == geography.Country && p.Status != "retired" && len(label.Text)+len(label.Lang)+len(p.ISO) > maxCountryDisplayBytes {
			return nil, fmt.Errorf("country %q display exceeds %d bytes", p.ID, maxCountryDisplayBytes)
		}
		rows = append(rows, *r)
	}
	return catalogue.NewRelease(version, input.Date, rows, claims), nil
}

func validDate(s string) bool {
	d, err := time.Parse(time.DateOnly, s)
	return err == nil && d.Year() > 0
}

func (in Input) records() (map[string]*catalogue.Record, error) {
	records := make(map[string]*catalogue.Record, len(in.Places))
	identities := make([]geography.Place, 0, len(in.Places))
	hasCountry := false
	for _, p := range in.Places {
		if !identifier.MatchString(p.ID) {
			return nil, fmt.Errorf("invalid place ID %q", p.ID)
		}
		switch p.Role {
		case geography.Country, geography.Municipality, geography.Settlement, geography.District:
		default:
			return nil, fmt.Errorf("unsupported role %q for %q", p.Role, p.ID)
		}
		if p.Status != "" && p.Status != "active" && p.Status != "retired" {
			return nil, fmt.Errorf("invalid status for %q", p.ID)
		}
		if p.Role == geography.Country && p.Status != "retired" {
			hasCountry = true
		}
		identities = append(identities, geography.Place{ID: p.ID, Role: p.Role})
		records[p.ID] = &catalogue.Record{ID: p.ID, Role: string(p.Role), Status: p.Status,
			ISO: p.ISO, CountryID: p.CountryID, History: p.History, Successors: p.Successors}
	}
	if !hasCountry {
		return nil, errors.New("missing active country")
	}
	all := slices.Clip(in.Observations)
	for _, change := range in.Corrections {
		all = append(all, change.Replacement)
	}
	if _, err := geography.New(identities, all); err != nil {
		return nil, err
	}
	for _, p := range in.Places {
		if err := p.validateLinks(records); err != nil {
			return nil, err
		}
	}
	return records, nil
}

func (p Place) validateLinks(records map[string]*catalogue.Record) error {
	if p.CountryID != "" {
		country := records[p.CountryID]
		if country == nil || country.Role != "country" || p.ID == p.CountryID {
			return fmt.Errorf("invalid country for %q", p.ID)
		}
	}
	seen := map[string]bool{}
	for _, id := range p.Successors {
		if id == p.ID || records[id] == nil || seen[id] {
			return fmt.Errorf("invalid successor %q for %q", id, p.ID)
		}
		seen[id] = true
	}
	return nil
}

func (in Input) corrected(records map[string]*catalogue.Record) ([]geography.Observation, error) {
	out := slices.Clone(in.Observations)
	for i, o := range in.Observations {
		if err := in.validateLevels(o, records); err != nil {
			return nil, fmt.Errorf("observation %d: %w", i, err)
		}
	}
	seen := map[int]bool{}
	for i, c := range in.Corrections {
		if c.Index == nil {
			return nil, fmt.Errorf("correction %d: missing index", i)
		}
		index := *c.Index
		if index < 0 || index >= len(out) || seen[index] {
			return nil, fmt.Errorf("correction %d: invalid or repeated index %d", i, index)
		}
		seen[index] = true
		original := in.Observations[index]
		if original.Subject != c.Replacement.Subject {
			return nil, fmt.Errorf("correction %d changes subject", i)
		}
		if !validDate(c.Recorded) || c.Recorded < original.Evidence.Observed || c.Recorded < c.Replacement.Evidence.Observed {
			return nil, fmt.Errorf("correction %d: invalid recording date", i)
		}
		if err := in.validateLevels(c.Replacement, records); err != nil {
			return nil, fmt.Errorf("correction %d: %w", i, err)
		}
		if c.Recorded <= in.Date {
			out[index] = c.Replacement
		}
	}
	return out, nil
}

func (in Input) validateLevels(o geography.Observation, records map[string]*catalogue.Record) error {
	for _, r := range o.Relationships {
		if r.Kind != "membership" || r.System != in.System {
			continue
		}
		if (r.Level != "municipality" && r.Level != "country") || records[r.Target].Role != r.Level {
			return fmt.Errorf("unsupported or mismatched level %q for %q", r.Level, r.Target)
		}
	}
	return nil
}

func appendClaims(claims []catalogue.Claim, o geography.Observation, system string) []catalogue.Claim {
	e := o.Evidence
	for _, r := range o.Relationships {
		if r.Kind == "membership" && r.System == system {
			claims = append(claims, catalogue.Claim{Child: o.Subject, Parent: r.Target, Level: r.Level,
				Kind: e.Support, Source: e.Source, Observed: e.Observed, From: e.From, Until: e.Until})
		}
	}
	return claims
}
