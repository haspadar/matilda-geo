// Package namesdata shares the pinned Wikidata name observations.
package namesdata

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/haspadar/matilda-geo/internal/names"
)

//go:embed sample.json
var projection []byte

// Load returns a fresh copy of the observations at both cutoffs.
func Load() ([]names.Observation, error) {
	var observations []names.Observation
	if err := json.Unmarshal(projection, &observations); err != nil {
		return nil, fmt.Errorf("sample.json: %w", err)
	}
	return observations, nil
}
