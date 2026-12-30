// Package geography records dated facts about stable geographic identities.
package geography

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

type Role string

const (
	Country      Role = "country"
	Territory    Role = "territory"
	Region       Role = "region"
	Settlement   Role = "settlement"
	Municipality Role = "municipality"
	District     Role = "district"
)

type Place struct {
	ID   string
	Role Role
}

// An Observation groups only facts with the same provenance and dates.
// A subject can have any number of independent observations.
type Observation struct {
	Subject        string
	Evidence       Evidence
	Names          []Name
	ExternalIDs    []ExternalID
	Point          *Point
	Relationships  []Relationship
	Population     *int `json:",omitempty"`
	PopulationYear *int `json:",omitempty"`
}

type Name struct {
	Text     string
	Language string // Empty when unknown.
	Role     string // label or alias
}

type ExternalID struct {
	Namespace string
	Value     string
	Status    string // candidate or confirmed
}

// Point is a WGS84 pair in degrees. A nil Observation.Point means no location.
type Point struct {
	Latitude, Longitude *float64
	Purpose             string
	AccuracyMetres      *float64
}

type Model struct {
	places       map[string]Place
	observations map[string][]Observation
}

func New(places []Place, observations []Observation) (*Model, error) {
	m := &Model{places: make(map[string]Place), observations: make(map[string][]Observation)}
	for _, p := range places {
		if blank(p.ID) {
			return nil, errors.New("missing place ID")
		}
		if _, exists := m.places[p.ID]; exists {
			return nil, fmt.Errorf("duplicate place ID %q", p.ID)
		}
		switch p.Role {
		case Country, Territory, Region, Settlement, Municipality, District:
			m.places[p.ID] = p
		default:
			return nil, fmt.Errorf("unknown role %q for %q", p.Role, p.ID)
		}
	}
	hasPlace := func(id string) bool {
		_, ok := m.places[id]
		return ok
	}
	for i, o := range observations {
		if err := o.Validate(hasPlace); err != nil {
			return nil, fmt.Errorf("observation %d for %q: %w", i, o.Subject, err)
		}
		m.observations[o.Subject] = append(m.observations[o.Subject], o.clone())
	}
	return m, nil
}

// Place returns the identity and a copy of all its observations, including
// unresolved links and claims outside any particular release.
func (m *Model) Place(id string) (Place, []Observation, bool) {
	p, ok := m.places[id]
	observations := slices.Clone(m.observations[id])
	for i, o := range observations {
		observations[i] = o.clone()
	}
	return p, observations, ok
}

func (o Observation) clone() Observation {
	o.Names = slices.Clone(o.Names)
	o.ExternalIDs = slices.Clone(o.ExternalIDs)
	o.Relationships = slices.Clone(o.Relationships)
	if o.Population != nil {
		o.Population = new(*o.Population)
	}
	if o.PopulationYear != nil {
		o.PopulationYear = new(*o.PopulationYear)
	}
	if o.Point != nil {
		p := *o.Point
		p.Latitude, p.Longitude = new(*p.Latitude), new(*p.Longitude)
		if p.AccuracyMetres != nil {
			p.AccuracyMetres = new(*p.AccuracyMetres)
		}
		o.Point = &p
	}
	return o
}

// Validate checks the observation against known place IDs without retaining it.
func (o Observation) Validate(hasPlace func(string) bool) error {
	if !hasPlace(o.Subject) {
		return errors.New("unknown subject")
	}
	if err := o.Evidence.validate(); err != nil {
		return err
	}
	if err := o.validatePopulation(); err != nil {
		return err
	}
	for _, n := range o.Names {
		if !n.valid() {
			return errors.New("invalid name, language or name role")
		}
	}
	for _, id := range o.ExternalIDs {
		if !id.valid() {
			return errors.New("invalid external identifier or match status")
		}
	}
	for _, r := range o.Relationships {
		if err := r.validate(o.Subject, hasPlace); err != nil {
			return err
		}
	}
	if o.Point != nil {
		return o.Point.validate()
	}
	return nil
}

func (n Name) valid() bool {
	return !blank(n.Text) && (n.Language == "" || !blank(n.Language)) && (n.Role == "label" || n.Role == "alias")
}

func (id ExternalID) valid() bool {
	return !blank(id.Namespace) && !blank(id.Value) && (id.Status == "candidate" || id.Status == "confirmed")
}

func (p Point) validate() error {
	if p.Latitude == nil || p.Longitude == nil || blank(p.Purpose) {
		return errors.New("point requires both coordinates and a purpose")
	}
	if !(math.Abs(*p.Latitude) <= 90 && math.Abs(*p.Longitude) <= 180) {
		return errors.New("invalid WGS84 coordinates")
	}
	if a := p.AccuracyMetres; a != nil && !(*a >= 0 && *a <= math.MaxFloat64) {
		return errors.New("invalid horizontal accuracy")
	}
	return nil
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func (o Observation) validatePopulation() error {
	if o.Population != nil && *o.Population < 0 {
		return errors.New("negative population")
	}
	if y := o.PopulationYear; y != nil && (o.Population == nil || *y < 1 || *y > 9999) {
		return errors.New("invalid or unassociated population year")
	}
	return nil
}
