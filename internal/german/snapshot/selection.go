package snapshot

import (
	"bytes"
	"fmt"

	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/importer"
	"github.com/haspadar/matilda-geo/internal/projection"
)

const lateCutoff = "2026-12-03"

// Row numbers are valid only for the two digest-checked projections.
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

func (pair pilotPair) importSelection(data []byte, groups []german.Group) (projection.Input, error) {
	register := make(map[string]importer.Observation)
	var burg importer.Observation
	for _, g := range groups {
		for _, r := range g.Register {
			register[r.Locator] = importer.Observation{Source: "gv100ad", Code: g.Code, Record: r}
		}
		if g.Code == "09171113" && len(g.GeoNames) == 1 {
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
		return projection.Input{}, err
	}
	want := 14
	if review.Date == lateCutoff {
		want = 11
	}
	if len(report.Confirmed) != want || len(report.Missing) != pair.counts.Register+pair.counts.GeoNames-want ||
		len(report.Ambiguous)+len(report.Candidate)+len(report.Collisions)+len(report.AmbiguousCodes) != 0 || len(in.Places) != want+1 {
		return projection.Input{}, fmt.Errorf("unexpected selection: %d confirmed, %d missing, %d places",
			len(report.Confirmed), len(report.Missing), len(in.Places))
	}
	applyEvents(&in)
	return in, nil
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
