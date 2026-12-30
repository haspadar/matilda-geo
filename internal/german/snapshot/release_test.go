package snapshot

import (
	"testing"

	"github.com/haspadar/matilda-geo/internal/projection"
)

func TestPilotHTTP(t *testing.T) {
	dir := pilotDir(t)
	store := newPilotStore(t)
	var earlier projection.Input
	var first pilotRelease
	for _, pair := range pairs() {
		if !t.Run(pair.file, func(t *testing.T) {
			in, _, err := pair.selection(dir)
			if err != nil {
				t.Fatal(err)
			}
			checkPilotCodes(t, in)
			if err := enrich(&in, earlier, false); err != nil {
				t.Fatal(err)
			}
			published := store.checkHTTP(t, in)
			if in.Date == lateCutoff {
				checkSpellings(t, in)
				store.checkRecovery(t, first, published)
			} else {
				earlier, first = in, published
			}
		}) {
			return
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
