package projection_test

import (
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
)

const day = "2024-02-29"

func observation(id, label string) geography.Observation {
	return geography.Observation{
		Subject: id,
		Evidence: geography.Evidence{Source: "registry", Revision: "1", Record: id,
			Observed: day, Basis: "direct", Support: "snapshot"},
		Names: []geography.Name{{Text: label, Role: "label"}},
	}
}

func sample() projection.Input {
	return projection.Input{
		Date: day, System: "civil",
		Places: []projection.Place{
			{ID: "a", Role: geography.Country, ISO: "AA"},
			{ID: "b", Role: geography.Settlement, CountryID: "a"},
		},
		Observations: []geography.Observation{observation("a", "Alpha"), observation("b", "Beta")},
	}
}

func read(t *testing.T, input projection.Input, q catalogue.Query) catalogue.Result {
	t.Helper()
	c, err := projection.Build("v", input)
	if err != nil {
		t.Fatal(err)
	}
	result, err := c.Read(q)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestCorrectionCutoff(t *testing.T) {
	in := sample()
	const tomorrow = "2024-03-01"
	replacement := observation("b", "Bay")
	replacement.Names[0].Language = "en"
	replacement.Evidence.Source = "audit"
	in.Corrections = []projection.Correction{{Index: new(1), Recorded: tomorrow, Replacement: replacement}}
	q := catalogue.Query{Operation: "place", ID: "b"}
	for _, tc := range []struct{ cutoff, text, lang, source string }{
		{tomorrow, "Bay", "en", "audit"},
		{day, "Beta", "", "registry"},
	} {
		in.Date = tc.cutoff
		card, ok := read(t, in, q).Detail.(catalogue.Card)
		if !ok || card.Display.Text != tc.text || card.Display.Lang != tc.lang || !slices.Equal(card.Sources, []string{tc.source}) {
			t.Errorf("on %s got %+v", tc.cutoff, card)
		}
	}
}

func TestDirectMembership(t *testing.T) {
	in := sample()
	in.Places = append(in.Places, projection.Place{ID: "c", Role: geography.Country})
	in.Observations = append(in.Observations, observation("c", "Cedar"))
	edge := geography.Relationship{Kind: "membership", System: in.System, Level: "country", Target: "a"}
	in.Observations[1].Relationships = []geography.Relationship{edge,
		{Kind: "source_parent", Target: "c"}, {Kind: "succession", Target: "c"},
		{Kind: "membership", System: "other", Level: "country", Target: "c"}}
	edge.Target = "c"
	other := observation("b", "Hidden")
	other.Relationships = []geography.Relationship{edge}
	other.Evidence.Basis = "candidate"
	in.Observations = append(in.Observations, other)
	other.Evidence.Basis = "direct"
	other.Evidence.Observed = "2024-03-01"
	other.Evidence.Support, other.Evidence.From = "interval", day
	in.Observations = append(in.Observations, other)
	q := catalogue.Query{Operation: "membership", ID: "b", Date: day, Level: "country"}
	m, ok := read(t, in, q).Detail.(catalogue.Membership)
	if !ok || m.ParentID != "a" || len(m.Claims) != 1 || len(m.OtherClaims) != 0 {
		t.Fatalf("unexpected evidence: %+v", m)
	}
	if result := read(t, in, catalogue.Query{Operation: "search", Q: "Hidden"}); len(result.Items) != 0 {
		t.Fatalf("premature name: %+v", result)
	}
	in.Date = other.Evidence.Observed
	m, ok = read(t, in, q).Detail.(catalogue.Membership)
	if !ok || m.Status != "conflict" || len(m.Claims) != 2 || m.Claims[1].From != day {
		t.Fatalf("lost conflict: %+v", m)
	}
}

func TestAttributionLimit(t *testing.T) {
	in := sample()
	in.Attribution = strings.Repeat("~", 2048)
	c, err := projection.Build("v", in)
	if err != nil {
		t.Fatal(err)
	}
	if c.Attribution() != in.Attribution {
		t.Fatal("attribution changed")
	}
}

func TestInvalidRelease(t *testing.T) {
	type input = projection.Input
	for name, change := range map[string]func(*input){
		"oversized attribution": func(in *input) { in.Attribution = strings.Repeat("x", 2049) },
		"header injection":      func(in *input) { in.Attribution = "Source\r\nX-Test: value" },
		"control character":     func(in *input) { in.Attribution = "a\tb" },
		"non-ASCII attribution": func(in *input) { in.Attribution = "©" },
		"padded attribution":    func(in *input) { in.Attribution = " Source" },
		"invalid date":          func(in *input) { in.Date = "2023-02-29" },
		"blank system":          func(in *input) { in.System = " " },
		"invalid ID":            func(in *input) { in.Places[0].ID = "A"; in.Observations[0].Subject = "A"; in.Places[1].CountryID = "A" },
		"duplicate ID":          func(in *input) { in.Places = append(in.Places, in.Places[1]) },
		"unsupported role":      func(in *input) { in.Places[1].Role = geography.Region },
		"invalid status":        func(in *input) { in.Places[1].Status = "pending" },
		"no active country":     func(in *input) { in.Places[0].Status = "retired" },
		"wrong country role":    func(in *input) { in.Places[0].CountryID = "b" },
		"unknown successor":     func(in *input) { in.Places[1].Successors = []string{"c"} },
		"only alias":            func(in *input) { in.Observations[1].Names[0].Role = "alias" },
		"superseded evidence": func(in *input) {
			in.Observations[1].Evidence.Source = ""
			in.Corrections = []projection.Correction{{Index: new(1), Recorded: day, Replacement: observation("b", "Bay")}}
		},
		"future target": func(in *input) {
			future := observation("b", "Bay")
			future.Evidence.Observed = "2024-03-01"
			future.Relationships = []geography.Relationship{{Kind: "source_parent", Target: "unknown"}}
			in.Observations = append(in.Observations, future)
		},
		"level mismatch": func(in *input) {
			in.Observations[1].Relationships = []geography.Relationship{
				{Kind: "membership", System: in.System, Level: "municipality", Target: "a"},
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			in := sample()
			change(&in)
			reject(t, in)
		})
	}
}

func TestInvalidCorrection(t *testing.T) {
	change := projection.Correction{Index: new(1), Recorded: "2024-03-01", Replacement: observation("b", "Bay")}
	badLevel := observation("b", "Port")
	badLevel.Relationships = []geography.Relationship{{Kind: "membership", Target: "a", System: "civil", Level: "region"}}
	badSource := observation("b", "Dock")
	badSource.Evidence.Source = ""
	for name, corrections := range map[string][]projection.Correction{
		"repeated":        {change, change},
		"out of range":    {{Index: new(2), Recorded: day, Replacement: change.Replacement}},
		"changed subject": {{Index: new(0), Recorded: day, Replacement: change.Replacement}},
		"too early":       {{Index: new(1), Recorded: "2024-02-28", Replacement: change.Replacement}},
		"future level":    {{Index: new(1), Recorded: change.Recorded, Replacement: badLevel}},
		"future source":   {{Index: new(1), Recorded: change.Recorded, Replacement: badSource}},
	} {
		t.Run(name, func(t *testing.T) {
			in := sample()
			in.Corrections = corrections
			reject(t, in)
		})
	}
}

func reject(t *testing.T, in projection.Input) {
	t.Helper()
	if c, err := projection.Build("v", in); c != nil || err == nil {
		t.Fatalf("invalid release returned %v, %v", c, err)
	}
}

func TestRetirementKeepsReferences(t *testing.T) {
	in := sample()
	in.Places[1].Status = "retired"
	in.Places[1].History = []string{"Merged"}
	in.Places[1].Successors = []string{"c"}
	in.Places = append(in.Places, projection.Place{ID: "c", Role: geography.Settlement})
	in.Observations = append(in.Observations, observation("c", "Bay"))
	c, err := projection.Build("v", in)
	if err != nil {
		t.Fatal(err)
	}
	in.Places[1].History[0], in.Places[1].Successors[0] = "changed", "a"
	result, err := c.Read(catalogue.Query{Operation: "place", ID: "b"})
	if err != nil {
		t.Fatal(err)
	}
	card, ok := result.Detail.(catalogue.Card)
	if !ok || card.Status != "retired" || card.CountryID != "a" || !slices.Equal(card.History, []string{"Merged"}) ||
		!slices.Equal(card.Successors, []string{"c"}) || len(card.Parents) != 0 {
		t.Fatalf("unexpected retirement: %+v", card)
	}
}

func TestCorrectionRequiresExplicitIndex(t *testing.T) {
	for name, raw := range map[string]string{
		"omitted": `{}`,
		"null":    `{"Index":null}`,
		"zero":    `{"Index":0}`,
	} {
		t.Run(name, func(t *testing.T) {
			var correction projection.Correction
			if err := json.Unmarshal([]byte(raw), &correction); err != nil {
				t.Fatal(err)
			}
			correction.Recorded = day
			correction.Replacement = observation("a", "Atlas")
			in := sample()
			in.Corrections = []projection.Correction{correction}
			if name != "zero" {
				reject(t, in)
				return
			}
			result := read(t, in, catalogue.Query{Operation: "countries"})
			if len(result.Items) != 1 || result.Items[0].Display.Text != "Atlas" {
				t.Fatalf("first observation was not corrected: %+v", result)
			}
		})
	}
}

func TestLanguageCase(t *testing.T) {
	in := sample()
	in.Observations[0].Names = append(in.Observations[0].Names, geography.Name{Text: "Alfa", Language: "EN", Role: "label"})
	result := read(t, in, catalogue.Query{Operation: "countries", Lang: "en"})
	want := catalogue.Display{Text: "Alfa", Lang: "en", RequestedLang: "en"}
	if len(result.Items) != 1 || result.Items[0].Display != want || in.Observations[0].Names[1].Language != "EN" {
		t.Fatalf("unexpected display or mutated input: %+v, %+v", result, in.Observations[0].Names)
	}
}

func TestCountryDisplayLimit(t *testing.T) {
	in := sample()
	label := strings.Repeat("Ü", 4094)
	in.Observations[0].Names = []geography.Name{
		{Text: "Alias", Role: "alias"},
		{Text: label, Language: "de", Role: "label"},
	}
	result := read(t, in, catalogue.Query{Operation: "countries"})
	if len(result.Items) != 1 || result.Items[0].Display.Text != label {
		t.Fatal("expected an 8192-byte display including language and ISO")
	}
	in.Observations[0].Names[1].Text += "x"
	if c, err := projection.Build("v", in); c != nil || err == nil {
		t.Fatal("accepted an 8193-byte country display")
	}
}

func TestDistrictIsALeaf(t *testing.T) {
	in := sample()
	in.Places[1].Role = geography.Municipality
	in.Places = append(in.Places, projection.Place{ID: "d", Role: geography.District})
	district := observation("d", "East")
	district.Relationships = []geography.Relationship{{Kind: "membership", System: in.System, Level: "municipality", Target: "b"}}
	in.Observations = append(in.Observations, district)
	got := read(t, in, catalogue.Query{Operation: "export", ID: "b", Scope: "descendants"})
	if len(got.Items) != 1 || got.Items[0].ID != "d" || got.Items[0].Role != "district" {
		t.Fatal(got)
	}
	in.Observations[1].Relationships = []geography.Relationship{{Kind: "membership", System: in.System, Level: "district", Target: "d"}}
	reject(t, in)
}
