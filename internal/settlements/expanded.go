package settlements

import (
	"fmt"
	"slices"
)

// CompareExpanded pairs each cutoff with exactly one supplement from the same GeoNames release.
func CompareExpanded(base, supplements []Snapshot) ([]Report, error) {
	base, err := normalizeSnapshots(base)
	if err != nil {
		return nil, fmt.Errorf("base snapshots: %w", err)
	}
	supplements, err = normalizeSnapshots(supplements)
	if err != nil {
		return nil, fmt.Errorf("supplemental snapshots: %w", err)
	}
	if len(base) == 0 || len(base) != len(supplements) {
		return nil, fmt.Errorf("unpaired snapshots: %d base, %d supplemental", len(base), len(supplements))
	}
	combined := make([]Snapshot, 0, len(base))
	for i, snapshot := range base {
		extra := supplements[i]
		if snapshot.Date != extra.Date || snapshot.Date == "" || snapshot.Digest == "" || snapshot.Digest != extra.Digest {
			return nil, fmt.Errorf("no matching supplement for date %q and digest %q", snapshot.Date, snapshot.Digest)
		}
		snapshot.Places = slices.Concat(snapshot.Places, extra.Places)
		snapshot.Items = slices.Concat(snapshot.Items, extra.Items)
		snapshot.Directory = slices.Concat(snapshot.Directory, extra.Directory)
		combined = append(combined, snapshot)
	}
	return Compare(combined)
}
