package settlements

import (
	"fmt"
	"slices"
)

// CompareExpanded pairs each cutoff with exactly one supplement from the same GeoNames release.
func CompareExpanded(base, supplements []Snapshot) ([]Report, error) {
	if len(base) == 0 || len(base) != len(supplements) {
		return nil, fmt.Errorf("unpaired snapshots: %d base, %d supplemental", len(base), len(supplements))
	}
	byDate := make(map[string]Snapshot, len(supplements))
	for _, extra := range supplements {
		if _, exists := byDate[extra.Date]; exists {
			return nil, fmt.Errorf("duplicate supplement for %s", extra.Date)
		}
		byDate[extra.Date] = extra
	}

	combined := make([]Snapshot, 0, len(base))
	for _, snapshot := range base {
		extra, ok := byDate[snapshot.Date]
		if !ok || snapshot.Date == "" || snapshot.Digest == "" || snapshot.Digest != extra.Digest {
			return nil, fmt.Errorf("no matching supplement for date %q and digest %q", snapshot.Date, snapshot.Digest)
		}
		delete(byDate, snapshot.Date)
		snapshot.Places = slices.Concat(snapshot.Places, extra.Places)
		snapshot.Items = slices.Concat(snapshot.Items, extra.Items)
		snapshot.Directory = slices.Concat(snapshot.Directory, extra.Directory)
		combined = append(combined, snapshot)
	}
	return Compare(combined)
}
