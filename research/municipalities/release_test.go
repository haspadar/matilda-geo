package main

import (
	"bytes"
	"testing"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/importer"
	"github.com/haspadar/matilda-geo/internal/projection"
)

const lateCutoff = "2026-12-03"

func TestPilotHTTP(t *testing.T) {
	store := newPilotStore(t)
	var first pilotRelease
	withPilotSeed(t, func(t *testing.T, in projection.Input, _ []german.Group) {
		published := store.checkHTTP(t, in)
		if in.Date == lateCutoff {
			store.checkRecovery(t, first, published)
		} else {
			first = published
		}
	})
}

func withPilotSeed(t *testing.T, check func(*testing.T, projection.Input, []german.Group)) {
	t.Helper()
	var earlier projection.Input
	qualifyPilot(t, func(t *testing.T, pair pilotPair, data []byte, groups []german.Group) {
		in := pair.importSelection(t, data, groups)
		checkPilotCodes(t, in)
		// Inclusion in the national GV100AD register establishes membership
		// on its territorial date, independently of the CountryID field.
		for i, o := range in.Observations {
			if o.Evidence.Source == "gv100ad" {
				in.Observations[i].Relationships = []geography.Relationship{
					{Kind: "membership", Target: "de", System: in.System, Level: "country"},
				}
			}
		}
		addLocalNames(t, &in)
		if in.Date == lateCutoff {
			carryHistory(&in, earlier)
			checkSpellings(t, in)
			addBerlin(&in)
			addMemberships(t, &in)
		} else {
			earlier = in
		}
		check(t, in, groups)
	})
}

// The file digest and checkGroups pin the full payload before any assignment.
// Row numbers below address only those two files. See GERMANY.md for the
// independent change records and the reasons for retaining or retiring IDs.
type assignment struct {
	id, earlyRow, lateRow, reason string
}

func reviewedRows() []assignment {
	return []assignment{
		{"berlin", "12620", "12591", "Berlin municipality, ADM4 6547539"},
		{"munich", "8624", "8615", "Bavarian municipality, ADM4 6559171, distinct from PPLA 2867714"},
		{"mellingen", "15671", "15640", "Receiving municipality in 16/2026/0001-R, ADM4 6550263"},
		{"b1", "4828", "4820", "Bergen in Rhineland-Palatinate, ADM4 6553572"},
		{"b2", "9469", "9460", "Bergen in Upper Bavaria, ADM4 6556395"},
		{"b3", "11326", "11297", "Bergen in Middle Franconia, ADM4 6556927"},
		{"b4", "14335", "14307", "Bergen in Vogtland, ADM4 6548528"},
		{"hanau", "3806", "3605", "Code replacement in 06/2026/0013-R despite stale ADM4 code"},
		{"jahnatal", "14275", "14247", "Register municipality 14522275, excluding former GeoNames record 6548755"},
		{"obergeckler", "5888", "6021", "Receiving municipality in 07/2025/0004-R, continuing ADM4 6554480"},
		{"niedergeckler", "5881", "", "Incorporated into Obergeckler in 07/2025/0004-R"},
		{"mechelroda", "15670", "", "Dissolved in 16/2026/0001-R, distinct from the settlement"},
		{"kiliansroda", "15664", "", "Dissolved in 16/2026/0001-R, distinct from the settlement"},
	}
}

func (pair pilotPair) importSelection(t *testing.T, data []byte, groups []german.Group) projection.Input {
	t.Helper()
	register := make(map[string]importer.Observation)
	var burg importer.Observation
	for _, g := range groups {
		for _, r := range g.Register {
			register[r.Locator] = importer.Observation{Source: "gv100ad", Code: g.Code, Record: r}
		}
		if g.Code == "09171113" {
			burg = importer.Observation{Source: "geonames", Code: g.Code, Record: g.GeoNames[0]}
		}
	}
	review := importer.Review{Date: pair.geoNamesDate, System: "civil", Country: importer.Country{
		ID: "de", ISO: "DE", Name: "Federal Republic of Germany", Language: "en", Source: "geonames",
		Revision: burg.Revision, Observed: pair.geoNamesDate, Locator: "2921044",
	}}
	confirm := func(o importer.Observation, id, reason string) {
		review.Decisions = append(review.Decisions, importer.Decision{Record: o, Status: "confirmed",
			Candidates: []importer.Match{{ID: id, Reason: reason}}})
	}
	confirm(burg, "burgkirchen", "Continuing ADM4 6559172 and unchanged GV100AD municipality despite revised spelling")
	for _, a := range reviewedRows() {
		row := a.earlyRow
		if review.Date == lateCutoff {
			row = a.lateRow
		}
		if row != "" {
			confirm(register[row], a.id, a.reason)
		}
	}
	counts := map[string]int{"gv100ad": pair.counts.Register, "geonames": pair.counts.GeoNames}
	in, report, err := importer.Build(german.Profile(), bytes.NewReader(data), counts, review)
	if err != nil {
		t.Fatal(err)
	}
	want := 14
	if review.Date == lateCutoff {
		want = 11
	}
	if len(report.Confirmed) != want || len(report.Missing) != pair.counts.Register+pair.counts.GeoNames-want ||
		len(report.Ambiguous)+len(report.Candidate)+len(report.Collisions)+len(report.AmbiguousCodes) != 0 || len(in.Places) != want+1 {
		t.Fatalf("unexpected selection: %d confirmed, %d missing, %d places", len(report.Confirmed), len(report.Missing), len(in.Places))
	}
	t.Logf("%s: %d confirmed, %d unassigned", review.Date, want, len(report.Missing))
	applyEvents(&in)
	return in
}

func applyEvents(in *projection.Input) {
	for i, p := range in.Places {
		switch p.ID {
		case "niedergeckler":
			in.Places[i].Status = "retired"
			in.Places[i].Successors = []string{"obergeckler"}
			in.Places[i].History = []string{"Incorporated on 2025-01-01 (Destatis 07/2025/0004-R)"}
		case "obergeckler":
			in.Places[i].History = []string{"AGS 07232096 replaced by 07232503 on 2025-01-01 (Destatis 07/2025/0004-R)"}
		case "hanau":
			if in.Date == lateCutoff {
				in.Places[i].History = []string{"AGS 06435014 replaced by 06415000 on 2026-01-01 (Destatis 06/2026/0013-R)"}
			}
		}
	}
}

func carryHistory(in *projection.Input, earlier projection.Input) {
	for _, p := range earlier.Places {
		switch p.ID {
		case "mechelroda", "kiliansroda":
			p.Status = "retired"
			p.Successors = []string{"mellingen"}
			p.History = []string{"Dissolved on 2026-01-01 (Destatis 16/2026/0001-R)"}
		case "niedergeckler":
		default:
			continue
		}
		in.Places = append(in.Places, p)
	}
	// Keep older spellings and codes behind the current observations.
	for _, o := range earlier.Observations {
		if len(o.ExternalIDs) > 0 {
			in.Observations = append(in.Observations, o)
		}
	}
}

// HTTP omits AGS, so check the identity-to-code mapping before publication.
// In particular, swapping two same-named Bergen rows must fail the trial.
func checkPilotCodes(t *testing.T, in projection.Input) {
	t.Helper()
	want := map[string]string{
		"b1": "07134006", "b2": "09189113", "b3": "09577115", "b4": "14523050",
		"munich": "09162000", "berlin": "11000000", "hanau": "06435014", "jahnatal": "14522275",
		"obergeckler": "07232096", "niedergeckler": "07232089", "burgkirchen": "09171113",
		"mellingen": "16071056", "mechelroda": "16071055", "kiliansroda": "16071038",
	}
	if in.Date == lateCutoff {
		want["hanau"] = "06415000"
		want["obergeckler"] = "07232503"
		delete(want, "niedergeckler")
		delete(want, "mechelroda")
		delete(want, "kiliansroda")
	}
	for _, o := range in.Observations {
		if o.Subject == "de" {
			continue
		}
		code, ok := want[o.Subject]
		if !ok || len(o.ExternalIDs) != 1 || o.ExternalIDs[0].Namespace != "AGS" || o.ExternalIDs[0].Value != code {
			t.Fatalf("%s: unexpected AGS %+v, want %s", o.Subject, o.ExternalIDs, code)
		}
		delete(want, o.Subject)
	}
	if len(want) != 0 {
		t.Fatalf("missing assignments: %v", want)
	}
}

func checkSpellings(t *testing.T, in projection.Input) {
	t.Helper()
	want := map[string]string{"2025-03-23": "Burgkirchen a.d.Alz", lateCutoff: "Burgkirchen an der Alz"}
	for _, o := range in.Observations {
		if o.Subject != "burgkirchen" {
			continue
		}
		e := o.Evidence
		name, ok := want[e.Observed]
		if !ok || e.Source != "geonames" || e.Record != "6559172" || len(o.Names) != 1 || o.Names[0].Text != name {
			t.Fatalf("unexpected Burgkirchen observation: %+v", o)
		}
		delete(want, e.Observed)
	}
	if len(want) != 0 {
		t.Fatalf("missing Burgkirchen observations: %v", want)
	}
}
