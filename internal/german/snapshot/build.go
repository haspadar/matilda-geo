// Package snapshot builds the German catalogue from three pinned projections.
package snapshot

import (
	"crypto/sha256"
	"encoding/json/v2"
	"fmt"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/release"
)

const (
	comparisonID   = "r1-5a400609e27480cefa4d09df49a42357223f75d7f36427639cf583c49825bc44"
	distributionID = "r1-dde29ca38154bb6a850960de2bc23b7dbb351ce6325f4e86941b9c63a588df85"
	credits        = "GeoNames https://www.geonames.org/ (CC BY 4.0 https://creativecommons.org/licenses/by/4.0/), " +
		"converted to Parquet by do-me https://huggingface.co/datasets/do-me/Geonames. " +
		"Municipal register (GV100AD) and municipal changes (c) Statistisches Bundesamt (Destatis), 2025 and 2026, " +
		"on behalf of the Statistische Aemter des Bundes und der Laender. " +
		"Wikidata https://www.wikidata.org/wiki/Wikidata:Licensing (CC0 https://creativecommons.org/publicdomain/zero/1.0/). " +
		"Filtered, linked and adapted by Matilda Geo. Provided as is, without warranty of accuracy, timeliness or completeness."
)

// Build returns a validated candidate without publishing or activating it.
func Build(dir string) ([]byte, error) {
	return build(dir, false)
}

// BuildDistribution omits regional evidence without confirmed reuse terms.
func BuildDistribution(dir string) ([]byte, error) {
	return build(dir, true)
}

func build(dir string, distribution bool) ([]byte, error) {
	expected := comparisonID
	if distribution {
		expected = distributionID
	}
	var earlier projection.Input
	for _, pair := range pairs() {
		in, groups, err := pair.selection(dir)
		if err != nil {
			return nil, err
		}
		if err := enrich(&in, earlier, distribution); err != nil {
			return nil, err
		}
		if in.Date == lateCutoff {
			addRegister(&in, groups)
			if err := addPopulated(&in, dir); err != nil {
				return nil, err
			}
			return candidate(in, expected)
		}
		earlier = in
	}
	return nil, fmt.Errorf("missing selection for %s", lateCutoff)
}

func enrich(in *projection.Input, earlier projection.Input, distribution bool) error {
	// Inclusion in the national GV100AD register establishes membership
	// on its territorial date, independently of the CountryID field.
	for i, o := range in.Observations {
		if o.Evidence.Source == "gv100ad" {
			in.Observations[i].Relationships = []geography.Relationship{
				{Kind: "membership", Target: "de", System: in.System, Level: "country"},
			}
		}
	}
	if err := addLocalNames(in); err != nil {
		return err
	}
	if in.Date == lateCutoff {
		carryHistory(in, earlier)
		addBerlin(in)
		if distribution {
			in.Attribution = credits
			return nil
		}
		return addMemberships(in)
	}
	return nil
}

func candidate(in projection.Input, expected string) ([]byte, error) {
	raw, err := json.Marshal(in, json.OmitZeroStructFields(true))
	if err != nil {
		return nil, err
	}
	if len(raw) >= release.MaxInputBytes {
		return nil, fmt.Errorf("candidate too large: %d bytes", len(raw))
	}
	version := fmt.Sprintf("r1-%x", sha256.Sum256(raw))
	if _, err := projection.Build(version, in); err != nil {
		return nil, err
	}
	if version != expected {
		return nil, fmt.Errorf("national release = %s, want %s", version, expected)
	}
	return raw, nil
}
