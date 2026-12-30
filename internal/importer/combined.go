package importer

import (
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/haspadar/matilda-geo/internal/geography"
	"github.com/haspadar/matilda-geo/internal/projection"
)

type CandidateStats struct {
	CountriesWithoutSettlements []string `json:"countries_without_settlements"`
	Places                      int      `json:"places"`
	Bytes                       int      `json:"bytes"`
	SHA256                      string   `json:"sha256"`
}

// BuildCombined validates the whole offline projection without installing it.
func BuildCombined(in projection.Input, codes []string) ([]byte, CandidateStats, error) {
	report := CandidateStats{Places: len(in.Places)}
	var err error
	report.CountriesWithoutSettlements, err = checkCoverage(in.Places, codes)
	if err != nil {
		return nil, CandidateStats{}, err
	}
	if _, err := projection.Build("international-candidate", in); err != nil {
		return nil, CandidateStats{}, err
	}
	data, err := json.Marshal(in, json.OmitZeroStructFields(true))
	if err != nil {
		return nil, CandidateStats{}, err
	}
	report.Bytes = len(data)
	report.SHA256 = fmt.Sprintf("%x", sha256.Sum256(data))
	return data, report, nil
}

func checkCoverage(places []projection.Place, codes []string) ([]string, error) {
	pending := make(map[string]bool, len(codes))
	hasSettlement := make(map[string]bool)
	for _, code := range codes {
		pending[code] = true
	}
	for _, p := range places {
		if p.Status == "retired" {
			continue
		}
		switch p.Role {
		case geography.Country:
			if !pending[p.ISO] || p.ID != strings.ToLower(p.ISO) {
				return nil, fmt.Errorf("unexpected or repeated country %q (%s)", p.ISO, p.ID)
			}
			delete(pending, p.ISO)
		case geography.Settlement:
			hasSettlement[p.CountryID] = true
		}
	}
	if len(pending) > 0 {
		return nil, errors.New("incomplete international country coverage")
	}
	missing := []string{}
	for _, code := range codes {
		if !hasSettlement[strings.ToLower(code)] {
			missing = append(missing, code)
		}
	}
	slices.Sort(missing)
	return missing, nil
}
