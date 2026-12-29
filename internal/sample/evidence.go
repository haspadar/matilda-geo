package sample

import (
	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/names"
)

const (
	firstDirectory      = "2025-06-01"
	transfer            = "2026-01-01"
	directory           = "https://weimarerland.de/datei/anzeigen/id/"
	before              = directory + "44406%2C31/adressverzeichnis_der_gemeinden_und_st_dten_stand_01.06.2025.pdf#page=7"
	after               = directory + "50499%2C31/adressverzeichnis_der_gemeinden_und_st_dten_stand_01.01.2026.pdf#page=7"
	lindaTransfer       = "https://www.vgem-mellingen.de/verzeichnis/visitenkarte.php?mandat=267814"
	kiliansrodaTransfer = "https://www.vgem-mellingen.de/verzeichnis/visitenkarte.php?mandat=270227"
	bavaria             = "https://www.bayernportal.de/dokumente/behoerde/88887100385?localize=false"
)

func claims(reports map[string]names.Report) []catalogue.Claim {
	return []catalogue.Claim{
		// The sample includes municipalities at these specific observations.
		inGermany(mellingen, firstDirectory, before),
		formerMunicipality(formerMechelroda, lindaTransfer),
		formerMunicipality(formerKiliansroda, kiliansrodaTransfer),
		inGermany(mellingen, transfer, after),
		inGermany(mellingen, cutoff, revision(reports["Q684601"])),
		inGermany(munichCity, cutoff, revision(reports["Q1726"])),
		// The shared Munich item alone cannot confirm municipal membership.
		{Child: munich, Parent: munichCity, Level: "municipality", Kind: "inference",
			Observed: cutoff, Source: revision(reports["Q1726"])},
		{Child: koettendorf, Parent: mellingen, Level: "municipality", Kind: "snapshot",
			Observed: firstDirectory, Source: before},
		{Child: koettendorf, Parent: mellingen, Level: "municipality", Kind: "snapshot",
			Observed: transfer, Source: after},
		{Child: linda, Parent: formerMechelroda, Level: "municipality", Kind: "interval",
			Observed: firstDirectory, Until: transfer, Source: before + " + " + lindaTransfer},
		{Child: linda, Parent: mechelroda, Level: "municipality", Kind: "source_parent",
			Observed: cutoff, Source: revision(reports["Q1825828"])},
		inMellingen(linda, lindaTransfer),
		inMellingen(mechelroda, lindaTransfer),
		inMellingen(kiliansroda, kiliansrodaTransfer),
	}
}

func inGermany(id, date, source string) catalogue.Claim {
	return catalogue.Claim{
		Child: id, Parent: germany, Level: "country", Kind: "snapshot",
		Observed: date, Source: source,
	}
}

func inMellingen(id, evidence string) catalogue.Claim {
	return catalogue.Claim{
		Child: id, Parent: mellingen, Level: "municipality", Kind: "interval",
		Observed: transfer, From: transfer, Source: after + " + " + evidence,
	}
}

func formerMunicipality(id, dissolution string) catalogue.Claim {
	claim := inGermany(id, firstDirectory, before+" + "+dissolution)
	claim.Until = transfer
	return claim
}
