package projection

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/geography"
)

var printableASCII = regexp.MustCompile(`^[ -~]*$`)
var identifier = regexp.MustCompile("^[a-z0-9-]{1,64}$")

// Preserve the installed release format's bound on the first country label.
const maxCountryDisplayBytes = 8192

// Build accepts one current CSC snapshot or a legacy German release.
func Build(version string, input Input) (*catalogue.Catalogue, error) {
	c, err := input.build(version)
	if err != nil {
		return nil, err
	}
	if err := checkCountryPage(c); err != nil {
		return nil, err
	}
	return c, nil
}

// The health probe reads the default page with a 1 MiB cap. Use the same
// JSON escaping as the API and reserve 1 KiB for version, cursor and keys.
func checkCountryPage(c *catalogue.Catalogue) error {
	page, err := c.Browse(catalogue.Filter{Type: "country", Limit: 20})
	if err != nil {
		return err
	}
	data, err := json.Marshal(page.Items)
	if err != nil {
		return fmt.Errorf("encode country page: %w", err)
	}
	if len(data) > (1<<20)-1024 {
		return errors.New("first country page exceeds health probe budget")
	}
	return nil
}

func (input Input) build(version string) (*catalogue.Catalogue, error) {
	if strings.TrimSpace(version) == "" || strings.TrimSpace(input.System) == "" || !validDate(input.Date) {
		return nil, errors.New("release requires a version, system and valid date")
	}
	// The attribution must round-trip through an HTTP header.
	if a := input.Attribution; len(a) > 2048 || strings.TrimSpace(a) != a || !printableASCII.MatchString(a) {
		return nil, errors.New("invalid release attribution")
	}
	if input.System == "csc" || len(input.Locations) != 0 {
		if input.System != "csc" || input.Date != "2026-12-28" || input.Attribution == "" {
			return nil, errors.New("expected the attributed CSC snapshot dated 2026-12-28")
		}
		if len(input.Places) != 0 || len(input.Observations) != 0 || len(input.Corrections) != 0 {
			return nil, errors.New("CSC locations cannot include legacy evidence")
		}
		return catalogue.NewLocations(version, input.Date, input.Attribution, input.Locations)
	}
	return input.buildLegacy(version)
}

// Validate all evidence, but project only direct observations by the cutoff.
func (input Input) buildLegacy(version string) (*catalogue.Catalogue, error) {
	records, err := input.records()
	if err != nil {
		return nil, err
	}
	corrections, err := input.correctionsByIndex(records)
	if err != nil {
		return nil, err
	}
	claims := make(catalogue.ClaimIndex)
	for i, o := range input.Observations {
		if replacement := corrections[i]; replacement != nil {
			o = *replacement
		}
		if o.Evidence.Basis != "direct" || o.Evidence.Observed > input.Date {
			continue
		}
		r := records[o.Subject]
		for _, name := range o.Names {
			r.Names = append(r.Names, catalogue.Name{Text: name.Text, Lang: strings.ToLower(name.Language), Role: name.Role})
		}
		addClaims(claims, o, input.System)
	}
	if err := input.validateLabels(records); err != nil {
		return nil, err
	}
	c := catalogue.NewOwnedRelease(version, input.Date, input.Attribution, records, claims)
	if err := c.ValidateLegacyHierarchy(); err != nil {
		return nil, err
	}
	return c, nil
}

func (in Input) validateLabels(records map[string]*catalogue.Record) error {
	for _, p := range in.Places {
		r := records[p.ID]
		i := slices.IndexFunc(r.Names, func(n catalogue.Name) bool { return n.Role == "label" })
		if i < 0 {
			return fmt.Errorf("place %q has no direct label by %s", p.ID, in.Date)
		}
		label := r.Names[i]
		if p.Role == geography.Country && p.Status != "retired" && len(label.Text)+len(label.Lang)+len(p.ISO) > maxCountryDisplayBytes {
			return fmt.Errorf("country %q display exceeds %d bytes", p.ID, maxCountryDisplayBytes)
		}
	}
	return nil
}

func validDate(s string) bool {
	d, err := time.Parse(time.DateOnly, s)
	return err == nil && d.Year() > 0
}

func (in Input) records() (map[string]*catalogue.Record, error) {
	records := make(map[string]*catalogue.Record, len(in.Places))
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
		if records[p.ID] != nil {
			return nil, fmt.Errorf("duplicate place ID %q", p.ID)
		}
		records[p.ID] = &catalogue.Record{ID: p.ID, Role: string(p.Role), Status: p.Status,
			ISO: p.ISO, CountryID: p.CountryID}
	}
	if !hasCountry {
		return nil, errors.New("missing active country")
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

func (in Input) correctionsByIndex(records map[string]*catalogue.Record) (map[int]*geography.Observation, error) {
	for i, o := range in.Observations {
		if err := in.validateObservation(o, records); err != nil {
			return nil, fmt.Errorf("observation %d: %w", i, err)
		}
	}
	replacements := make(map[int]*geography.Observation, len(in.Corrections))
	for i := range in.Corrections {
		c := &in.Corrections[i]
		if c.Index == nil {
			return nil, fmt.Errorf("correction %d: missing index", i)
		}
		index := *c.Index
		_, seen := replacements[index]
		if index < 0 || index >= len(in.Observations) || seen {
			return nil, fmt.Errorf("correction %d: invalid or repeated index %d", i, index)
		}
		original := in.Observations[index]
		if original.Subject != c.Replacement.Subject {
			return nil, fmt.Errorf("correction %d changes subject", i)
		}
		if !validDate(c.Recorded) || c.Recorded < original.Evidence.Observed || c.Recorded < c.Replacement.Evidence.Observed {
			return nil, fmt.Errorf("correction %d: invalid recording date", i)
		}
		if err := in.validateObservation(c.Replacement, records); err != nil {
			return nil, fmt.Errorf("correction %d: %w", i, err)
		}
		replacements[index] = nil // Future corrections also reserve their index.
		if c.Recorded <= in.Date {
			replacements[index] = &c.Replacement
		}
	}
	return replacements, nil
}

func (in Input) validateObservation(o geography.Observation, records map[string]*catalogue.Record) error {
	if err := o.Validate(func(id string) bool { return records[id] != nil }); err != nil {
		return fmt.Errorf("for %q: %w", o.Subject, err)
	}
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

func addClaims(claims catalogue.ClaimIndex, o geography.Observation, system string) {
	e := o.Evidence
	for _, r := range o.Relationships {
		if r.Kind == "membership" && r.System == system {
			claims.Add(catalogue.Claim{Child: o.Subject, Parent: r.Target, Level: r.Level,
				Kind: e.Support, Source: e.Source, Observed: e.Observed, From: e.From, Until: e.Until})
		}
	}
}
