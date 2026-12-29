package catalogue

import (
	"maps"
	"slices"
)

func (c *Catalogue) validateExport(q Query) error {
	if q.Date != "" || q.Depth != 0 {
		return ErrInvalid
	}
	switch q.Scope {
	case "", "node", "subtree", "descendants":
	default:
		return ErrInvalid
	}
	switch q.Role {
	case "", "country", "municipality", "settlement", "district":
	default:
		return ErrInvalid
	}
	return c.checkReleaseID(q.ID)
}

func (c *Catalogue) export(q Query) (Result, error) {
	ids := []string{q.ID}
	result := Result{Items: []Place{}}
	if q.Scope == "subtree" || q.Scope == "descendants" {
		branch, err := c.snapshot.walk(q.ID, 0)
		if err != nil {
			return Result{}, err
		}
		result.Incomplete = len(branch.gaps) > 0
		if q.Scope == "subtree" {
			branch.parents[q.ID] = nil
		}
		ids = slices.Sorted(maps.Keys(branch.parents))
	}
	for _, id := range ids {
		subtreeRoot := q.Scope == "subtree" && id == q.ID
		if !subtreeRoot && q.Role != "" && q.Role != c.records[id].Role {
			continue
		}
		item := c.summary(id, q.Lang, c.snapshot)
		item.Parents = slices.Clone(item.Parents)
		result.Items = append(result.Items, item)
	}
	return result, nil
}
