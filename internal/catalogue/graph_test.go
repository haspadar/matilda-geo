package catalogue_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

func edge(child, parent, level string) catalogue.Claim {
	return catalogue.Claim{Child: child, Parent: parent, Level: level, Kind: "snapshot", Source: parent, Observed: catalogue.ReferenceDate}
}

func records() []catalogue.Record {
	return []catalogue.Record{
		record("de", "country", "DE"), record("m", "municipality", "Oak"), record("n", "municipality", "Pine"),
		record("x", "settlement", "Oak"), record("y", "settlement", "Oakfield"),
	}
}

func TestDepthPreservesOnlyTraversedParents(t *testing.T) {
	claims := []catalogue.Claim{
		edge("x", "m", "municipality"), edge("x", "de", "country"), edge("m", "de", "country"),
		edge("y", "m", "municipality"), edge("y", "n", "municipality"),
	}
	c := catalogue.New(records(), claims)
	q := catalogue.Query{Operation: "descendants", ID: "de", Date: catalogue.ReferenceDate, Depth: 1}
	shallow := read(t, c, q)
	checkIDs(t, shallow, "m", "x")
	if shallow.Incomplete || !slices.Equal(shallow.Items[1].Parents, []catalogue.Parent{{ID: "de", Level: "country"}}) {
		t.Fatal(shallow)
	}
	q.Depth = 0
	all := read(t, c, q)
	checkIDs(t, all, "m", "x")
	parents := []catalogue.Parent{{ID: "de", Level: "country"}, {ID: "m", Level: "municipality"}}
	if !all.Incomplete || !slices.Equal(all.Items[1].Parents, parents) {
		t.Fatal(all)
	}
	membership := read(t, c, catalogue.Query{Operation: "membership", ID: "y", Level: "municipality", Date: q.Date})
	m, ok := membership.Detail.(catalogue.Membership)
	if !ok || m.Status != "conflict" || m.ParentID != "" || !slices.Equal(m.Claims, claims[3:]) {
		t.Fatal(m)
	}
}

func TestCycleBelowRootFailsTraversals(t *testing.T) {
	c := catalogue.New(records(), []catalogue.Claim{
		edge("m", "de", "country"), edge("m", "n", "municipality"), edge("n", "m", "municipality"),
	})
	checkIDs(t, read(t, c, catalogue.Query{Operation: "export", ID: "de", Scope: "node"}), "de")
	checkIDs(t, read(t, c, catalogue.Query{Operation: "export", ID: "x", Scope: "subtree"}), "x")
	for _, q := range []catalogue.Query{
		{Operation: "descendants", ID: "de", Date: catalogue.ReferenceDate}, {Operation: "search", Q: "oak", Country: "de"},
		{Operation: "export", ID: "de", Scope: "subtree", Role: "district"},
	} {
		got, err := c.Read(q)
		if !errors.Is(err, catalogue.ErrCycle) || got.Items != nil {
			t.Errorf("%+v: %+v %v", q, got, err)
		}
	}
}

func TestSearchIntersectsConfirmedPathsOnDate(t *testing.T) {
	earlier := edge("m", "de", "country")
	earlier.Observed = "2025-01-01"
	inference := edge("y", "m", "municipality")
	inference.Kind = "inference"
	c := catalogue.New(records(), []catalogue.Claim{
		edge("m", "de", "country"), earlier, edge("x", "m", "municipality"), inference,
	})
	q := catalogue.Query{Operation: "search", Q: "Oak", Country: "de", Ancestor: "m", Role: "settlement"}
	result := read(t, c, q)
	checkIDs(t, result, "x")
	if !result.Incomplete || !slices.Equal(result.Items[0].Parents, []catalogue.Parent{{ID: "m", Level: "municipality"}}) {
		t.Fatal(result)
	}
	q.Ancestor = "n"
	result = read(t, c, q)
	checkIDs(t, result)
	if result.Incomplete {
		t.Fatal("unrelated gaps in m affected n")
	}
	q.Ancestor = "m"
	q.Date = "2026-01-01"
	result = read(t, c, q)
	checkIDs(t, result)
	if !result.Incomplete {
		t.Fatal(result)
	}
	q.Country = ""
	q.Ancestor = ""
	result = read(t, c, q)
	checkIDs(t, result, "x", "y")
	if result.Incomplete || len(result.Items[0].Parents) != 0 {
		t.Fatal(result)
	}
}

func TestIntervalProofDoesNotExtrapolate(t *testing.T) {
	claim := edge("x", "m", "municipality")
	claim.Kind = "interval"
	claim.Observed = "2026-05-01"
	c := catalogue.New(records(), []catalogue.Claim{claim})
	for _, date := range []string{"2026-04-30", "2026-12-04"} {
		q := catalogue.Query{Operation: "membership", ID: "x", Level: "municipality", Date: date}
		m, ok := read(t, c, q).Detail.(catalogue.Membership)
		if !ok || m.Status != "insufficient_evidence" || len(m.Claims) != 0 || !slices.Equal(m.OtherClaims, []catalogue.Claim{claim}) {
			t.Fatal(m)
		}
	}
}

func TestReleaseDateBoundsMembershipAndDefaultGraph(t *testing.T) {
	const cutoff = "2027-01-01"
	claim := edge("x", "m", "municipality")
	claim.Kind, claim.Observed = "interval", cutoff
	c := catalogue.NewRelease("winter", cutoff, records(), []catalogue.Claim{claim})
	result := read(t, c, catalogue.Query{Operation: "search", Q: "Oak", Ancestor: "m"})
	checkIDs(t, result, "x")
	for _, tc := range []struct{ date, status string }{
		{cutoff, "confirmed"}, {"2027-01-02", "insufficient_evidence"},
	} {
		q := catalogue.Query{Operation: "membership", ID: "x", Level: "municipality", Date: tc.date}
		m, ok := read(t, c, q).Detail.(catalogue.Membership)
		if !ok || m.Status != tc.status {
			t.Fatalf("membership on %s: %+v", tc.date, m)
		}
	}
}

func TestCountryParentsFollowDateAndRemainPrivate(t *testing.T) {
	c := catalogue.New(records(), []catalogue.Claim{edge("de", "m", "municipality")})
	q := catalogue.Query{Operation: "countries"}
	for range 2 {
		got := read(t, c, q)
		checkIDs(t, got, "de")
		if !slices.Equal(got.Items[0].Parents, []catalogue.Parent{{ID: "m", Level: "municipality"}}) {
			t.Fatal(got)
		}
		got.Items[0].Parents[0].ID = "changed"
	}
	q.Date = "2025-01-01"
	got := read(t, c, q)
	checkIDs(t, got, "de")
	if len(got.Items[0].Parents) != 0 {
		t.Fatal(got)
	}
}
