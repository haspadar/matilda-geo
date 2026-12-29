package catalogue

import (
	"cmp"
	"slices"
)

type Parent struct {
	ID    string `json:"id"`
	Level string `json:"level"`
}

type graph struct {
	parents  map[string][]Parent
	children map[string][]string
	gaps     map[string][]string
}

func (c *Catalogue) on(date string) graph {
	g := graph{map[string][]Parent{}, map[string][]string{}, map[string][]string{}}
	for key, claims := range c.evidence {
		m := key.resolve(claims, date, c.referenceDate)
		if m.Status == "confirmed" {
			g.parents[key.child] = append(g.parents[key.child], Parent{m.ParentID, key.level})
			g.children[m.ParentID] = append(g.children[m.ParentID], key.child)
			continue
		}
		if m.Status == "conflict" {
			claims = m.Claims
		}
		for _, claim := range claims {
			if (claim.Until == "" || date < claim.Until) && date >= claim.From {
				g.gaps[claim.Parent] = append(g.gaps[claim.Parent], key.child)
			}
		}
	}
	for _, parents := range g.parents {
		slices.SortFunc(parents, func(a, b Parent) int {
			return cmp.Or(cmp.Compare(a.ID, b.ID), cmp.Compare(a.Level, b.Level))
		})
	}
	return g
}

// A breadth-first walk expands every parent within the depth limit once.
// Keep every traversed edge, including those reaching an already known ID.
type scope struct {
	parents map[string][]Parent
	gaps    map[string]bool
}

func (g graph) expand(root string, depth int) map[string]bool {
	expanded := map[string]bool{}
	frontier := []string{root}
	for level := 0; len(frontier) > 0 && (depth == 0 || level < depth); level++ {
		var next []string
		for _, id := range frontier {
			if !expanded[id] {
				expanded[id] = true
				next = append(next, g.children[id]...)
			}
		}
		frontier = next
	}
	return expanded
}

func (g graph) walk(root string, depth int) (scope, error) {
	s := scope{map[string][]Parent{}, map[string]bool{}}
	expanded := g.expand(root, depth)
	for id := range expanded {
		for _, child := range g.gaps[id] {
			s.gaps[child] = true
		}
		for _, child := range g.children[id] {
			s.parents[child] = nil
		}
	}
	for child := range s.parents {
		for _, p := range g.parents[child] {
			if expanded[p.ID] {
				s.parents[child] = append(s.parents[child], p)
			}
		}
	}
	path, done := map[string]bool{}, map[string]bool{}
	for child := range s.parents {
		if s.cyclic(child, path, done) {
			return scope{}, ErrCycle
		}
	}
	return s, nil
}

func (s scope) cyclic(id string, path, done map[string]bool) bool {
	if path[id] {
		return true
	}
	if done[id] {
		return false
	}
	path[id] = true
	for _, p := range s.parents[id] {
		if s.cyclic(p.ID, path, done) {
			return true
		}
	}
	delete(path, id)
	done[id] = true
	return false
}

func (c *Catalogue) descendants(q Query, g graph) (Result, error) {
	s, err := g.walk(q.ID, q.Depth)
	if err != nil {
		return Result{}, err
	}
	result := Result{Items: []Place{}, Incomplete: len(s.gaps) > 0}
	for _, id := range c.ids {
		if parents, ok := s.parents[id]; ok {
			item := c.summary(id, q.Lang, g)
			item.Parents = parents
			result.Items = append(result.Items, item)
		}
	}
	return result, nil
}
