package catalogue

func (c *Catalogue) validateSearch(q Query) error {
	if fold(q.Q) == "" {
		return ErrInvalid
	}
	switch q.Role {
	case "", "country", "municipality", "settlement":
	default:
		return ErrInvalid
	}
	if q.Country != "" {
		if err := c.checkID(q.Country); err != nil {
			return err
		}
		if c.records[q.Country].Role != "country" {
			return ErrInvalid
		}
	}
	if q.Ancestor != "" {
		if err := c.checkID(q.Ancestor); err != nil {
			return err
		}
		if c.records[q.Ancestor].Role == "settlement" {
			return ErrInvalid
		}
	}
	return nil
}

// Include potential descendants of an uncertain branch in the coverage
// assessment, without ever promoting those paths to confirmed membership.
func (g graph) searchScopes(q Query) ([]scope, error) {
	var scopes []scope
	for _, root := range []string{q.Country, q.Ancestor} {
		if root == "" {
			continue
		}
		s, err := g.walk(root, 0)
		if err != nil {
			return nil, err
		}
		for id := range s.gaps {
			g.markBranch(id, s.gaps)
		}
		scopes = append(scopes, s)
	}
	return scopes, nil
}

func (g graph) markBranch(id string, gaps map[string]bool) {
	for _, edges := range []map[string][]string{g.children, g.gaps} {
		for _, child := range edges[id] {
			if !gaps[child] {
				gaps[child] = true
				g.markBranch(child, gaps)
			}
		}
	}
}

func inScope(id string, scopes []scope) (included, gap bool) {
	uncertain := false
	for _, s := range scopes {
		if len(s.parents[id]) > 0 {
			continue
		}
		if !s.gaps[id] {
			return false, false
		}
		uncertain = true
	}
	return !uncertain, uncertain
}

func (c *Catalogue) search(q Query, g graph) (Result, error) {
	scopes, err := g.searchScopes(q)
	if err != nil {
		return Result{}, err
	}
	prefix := fold(q.Q)
	var ranked [noMatch][]Place
	result := Result{Items: []Place{}}
	for _, id := range c.ids {
		r := c.records[id]
		if r.Status != "active" || (q.Role != "" && q.Role != r.Role) {
			continue
		}
		matches, rank := match(r.Names, prefix)
		if rank == noMatch {
			continue
		}
		included, gap := inScope(id, scopes)
		result.Incomplete = result.Incomplete || gap
		if included {
			item := c.summary(id, q.Lang, g)
			item.Matches = matches
			ranked[rank] = append(ranked[rank], item)
		}
	}
	for _, group := range ranked {
		result.Items = append(result.Items, group...)
	}
	return result, nil
}
