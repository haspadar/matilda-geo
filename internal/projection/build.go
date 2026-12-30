package projection

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

var printableASCII = regexp.MustCompile(`^[ -~]+$`)

// Build validates the pinned CSC snapshot before exposing it to readers.
func Build(version string, input Input) (*catalogue.Catalogue, error) {
	if strings.TrimSpace(version) == "" {
		return nil, errors.New("missing release version")
	}
	if input.System != "csc" || input.Date != "2026-12-28" {
		return nil, errors.New("expected the CSC snapshot dated 2026-12-28")
	}
	// The attribution must round-trip through an HTTP header.
	if a := input.Attribution; len(a) > 2048 || strings.TrimSpace(a) != a || !printableASCII.MatchString(a) {
		return nil, errors.New("invalid release attribution")
	}
	c, err := catalogue.NewLocations(version, input.Date, input.Attribution, input.Locations)
	if err != nil {
		return nil, err
	}
	if err := checkCountryPage(c); err != nil {
		return nil, err
	}
	return c, nil
}

// The health probe reads the default page with a 1 MiB cap. Use the same
// JSON escaping as the API and reserve 1 KiB for version, cursor and keys.
func checkCountryPage(c *catalogue.Catalogue) error {
	page, err := c.Browse(catalogue.Filter{Type: "country", Limit: 20})
	if err != nil {
		return err
	}
	data, err := json.Marshal(page.Items)
	if err != nil {
		return fmt.Errorf("encode country page: %w", err)
	}
	if len(data) > (1<<20)-1024 {
		return errors.New("first country page exceeds health probe budget")
	}
	return nil
}
