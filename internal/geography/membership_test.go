package geography_test

import (
	"slices"
	"testing"

	geo "github.com/haspadar/matilda-geo/internal/geography"
)

const (
	day    = "2026-01-01"
	before = "2025-12-31"
	after  = "2026-01-02"
)

func places() []geo.Place {
	return []geo.Place{
		{ID: "linda", Role: geo.Settlement},
		{ID: "old", Role: geo.Municipality},
		{ID: "new", Role: geo.Municipality},
	}
}

func observation(target string) geo.Observation {
	return geo.Observation{
		Subject:       "linda",
		Evidence:      geo.Evidence{Source: "register", Revision: "v1", Record: target, Observed: day, Basis: "direct", Support: "snapshot"},
		Relationships: []geo.Relationship{{Kind: "membership", Target: target, System: "civil", Level: "local"}},
	}
}

func build(t *testing.T, identities []geo.Place, observations ...geo.Observation) *geo.Model {
	t.Helper()
	m, err := geo.New(identities, observations)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func resolve(t *testing.T, m *geo.Model, scope geo.Scope, date, cutoff string) geo.Membership {
	t.Helper()
	got, err := m.Resolve(scope, date, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func local() geo.Scope { return geo.Scope{Subject: "linda", System: "civil", Level: "local"} }

func TestTransfer(t *testing.T) {
	old, next := observation("old"), observation("new")
	old.Evidence.Support, old.Evidence.From, old.Evidence.Until = "interval", "2024-01-01", day
	next.Evidence.Support, next.Evidence.From, next.Evidence.Observed = "interval", day, after
	m := build(t, places(), old, next)
	for _, tc := range []struct{ date, cutoff, parent string }{
		{before, day, "old"},
		{day, day, ""},
		{day, after, "new"},
		{after, after, "new"},
		{"2026-01-03", after, ""},
	} {
		got := resolve(t, m, local(), tc.date, tc.cutoff)
		if tc.parent == "" {
			if got.Status != "insufficient_evidence" || got.Parent != "" || len(got.Claims) != 0 {
				t.Errorf("%v: %+v", tc, got)
			}
		} else if got.Status != "confirmed" || got.Parent != tc.parent || len(got.Claims) != 1 {
			t.Errorf("%v: %+v", tc, got)
		}
	}
}

func TestSnapshotGapAndUnknownStart(t *testing.T) {
	first, last := observation("new"), observation("new")
	first.Evidence.Observed = before
	last.Evidence.Observed = after
	m := build(t, places(), first, last)
	for _, date := range []string{before, day, after} {
		got := resolve(t, m, local(), date, after)
		if (date == day && got.Status != "insufficient_evidence") || (date != day && got.Parent != "new") {
			t.Errorf("%s: %+v", date, got)
		}
	}
	last.Evidence.Support = "interval"
	m = build(t, places(), last)
	if got := resolve(t, m, local(), day, after); got.Status != "insufficient_evidence" {
		t.Errorf("backdated interval: %+v", got)
	}
	got := resolve(t, m, local(), "2026-01-03", "2026-01-03")
	if got.Parent != "new" || len(got.Claims) != 1 || got.Claims[0].Evidence != last.Evidence {
		t.Errorf("unknown dates lost: %+v", got)
	}
}

func TestIndirectEvidence(t *testing.T) {
	source, successor, inferred, candidate := observation("old"), observation("new"), observation("new"), observation("old")
	source.Relationships[0].Kind = "source_parent"
	successor.Subject = "old"
	successor.Relationships[0].Kind = "succession"
	inferred.Evidence.Basis = "inferred"
	candidate.Evidence.Basis = "candidate"
	m := build(t, places(), source, successor, inferred, candidate)
	for _, subject := range []string{"linda", "old"} {
		scope := local()
		scope.Subject = subject
		if got := resolve(t, m, scope, day, day); got.Status != "insufficient_evidence" || len(got.Claims) != 0 {
			t.Errorf("%s: %+v", subject, got)
		}
	}
}

func TestMembershipScope(t *testing.T) {
	identities := append(places(), geo.Place{ID: "outer", Role: geo.Region}, geo.Place{ID: "inner", Role: geo.Region})
	a, b, c, d := observation("inner"), observation("outer"), observation("new"), observation("old")
	b.Relationships[0].Level = "regional"
	c.Relationships[0].System = "special"
	d.Subject = "new"
	m := build(t, identities, a, b, c, d)
	for _, o := range []geo.Observation{a, b, c, d} {
		r := o.Relationships[0]
		scope := geo.Scope{Subject: o.Subject, System: r.System, Level: r.Level}
		got := resolve(t, m, scope, day, day)
		if got.Parent != r.Target || got.Status != "confirmed" {
			t.Errorf("%+v: %+v", scope, got)
		}
	}
}

func TestConflictingEvidence(t *testing.T) {
	a, b, c := observation("new"), observation("new"), observation("old")
	b.Evidence.Revision = "v2"
	c.Evidence.Observed = after
	c.Evidence.Support, c.Evidence.From = "interval", day
	want := []geo.Claim{{Parent: "new", Evidence: a.Evidence}, {Parent: "new", Evidence: b.Evidence}, {Parent: "old", Evidence: c.Evidence}}
	for _, input := range [][]geo.Observation{{c, b, a}, {a, b, c}} {
		m := build(t, places(), input...)
		early := resolve(t, m, local(), day, day)
		if early.Status != "confirmed" || early.Parent != "new" || !slices.Equal(early.Claims, want[:2]) {
			t.Errorf("early: %+v", early)
		}
		later := resolve(t, m, local(), day, after)
		if later.Status != "conflict" || later.Parent != "" || !slices.Equal(later.Claims, want) {
			t.Errorf("later: %+v", later)
		}
	}
}

func TestInvalidRead(t *testing.T) {
	m := build(t, places())
	for _, tc := range []struct {
		scope        geo.Scope
		date, cutoff string
	}{
		{geo.Scope{Subject: "missing", System: "civil", Level: "local"}, day, day},
		{geo.Scope{Subject: "linda", Level: "local"}, day, day},
		{geo.Scope{Subject: "linda", System: "civil"}, day, day},
		{local(), "2025-02-29", day},
		{local(), day, ""},
	} {
		if _, err := m.Resolve(tc.scope, tc.date, tc.cutoff); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
}
