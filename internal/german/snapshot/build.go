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

// Build returns a validated candidate without publishing or activating it.
func Build(dir string) ([]byte, error) {
	var earlier projection.Input
	for _, pair := range pairs() {
		in, groups, err := pair.selection(dir)
		if err != nil {
			return nil, err
		}
		if err := enrich(&in, earlier); err != nil {
			return nil, err
		}
		if in.Date == lateCutoff {
			addRegister(&in, groups)
			if err := addPopulated(&in, dir); err != nil {
				return nil, err
			}
			return candidate(in)
		}
		earlier = in
	}
	return nil, fmt.Errorf("missing selection for %s", lateCutoff)
}

func enrich(in *projection.Input, earlier projection.Input) error {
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
		return addMemberships(in)
	}
	return nil
}

func candidate(in projection.Input) ([]byte, error) {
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
	const expected = "r1-5a400609e27480cefa4d09df49a42357223f75d7f36427639cf583c49825bc44"
	if version != expected {
		return nil, fmt.Errorf("national release = %s, want %s", version, expected)
	}
	return raw, nil
}
