package geography

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

type Relationship struct {
	Kind          string // membership, source_parent or succession
	Target        string
	System, Level string
}

func (m *Model) validateRelationship(subject string, r Relationship) error {
	if _, ok := m.places[r.Target]; !ok || subject == r.Target {
		return fmt.Errorf("invalid relationship target %q", r.Target)
	}
	switch r.Kind {
	case "membership":
		if blank(r.System) || blank(r.Level) {
			return errors.New("missing administrative system or level")
		}
	case "source_parent", "succession":
	default:
		return fmt.Errorf("unknown relationship %q", r.Kind)
	}
	return nil
}

type Scope struct {
	Subject, System, Level string
}

type Membership struct {
	Status string // confirmed, conflict or insufficient_evidence
	Parent string // Set only for a confirmed result.
	Claims []Claim
}

type Claim struct {
	Parent   string
	Evidence Evidence
}

// Resolve returns all direct support for the requested scope on date,
// using only observations available by cutoff. Both dates use YYYY-MM-DD.
func (m *Model) Resolve(scope Scope, date, cutoff string) (Membership, error) {
	if _, ok := m.places[scope.Subject]; !ok || blank(scope.System) || blank(scope.Level) {
		return Membership{}, errors.New("invalid membership scope")
	}
	if !validDate(date) || !validDate(cutoff) {
		return Membership{}, errors.New("invalid effective date or cutoff")
	}
	result := Membership{Status: "insufficient_evidence"}
	for _, o := range m.observations[scope.Subject] {
		if !o.Evidence.supports(date, cutoff) {
			continue
		}
		for _, r := range o.Relationships {
			if r.Kind == "membership" && r.System == scope.System && r.Level == scope.Level {
				result.Claims = append(result.Claims, Claim{Parent: r.Target, Evidence: o.Evidence})
			}
		}
	}
	if len(result.Claims) == 0 {
		return result, nil
	}
	slices.SortFunc(result.Claims, compareClaims)
	first := result.Claims[0].Parent
	if first != result.Claims[len(result.Claims)-1].Parent {
		result.Status = "conflict"
	} else {
		result.Status = "confirmed"
		result.Parent = first
	}
	return result, nil
}

// All matching claims have the same scope and direct basis.
func compareClaims(a, b Claim) int {
	x, y := a.Evidence, b.Evidence
	return cmp.Or(cmp.Compare(a.Parent, b.Parent), cmp.Compare(x.Source, y.Source),
		cmp.Compare(x.Revision, y.Revision), cmp.Compare(x.Record, y.Record), cmp.Compare(x.Observed, y.Observed),
		cmp.Compare(x.Support, y.Support), cmp.Compare(x.From, y.From), cmp.Compare(x.Until, y.Until))
}
