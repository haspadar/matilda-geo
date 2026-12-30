// Package catalogue reads an immutable version of geographic reference data.
package catalogue

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	Version       = "de-demo-1"
	ReferenceDate = "2026-12-03"
)

var (
	ErrUnknown = errors.New("unknown place")
	ErrInvalid = errors.New("invalid request")
	ErrCycle   = errors.New("administrative cycle")
	identifier = regexp.MustCompile("^[a-z0-9-]{1,64}$")
	language   = regexp.MustCompile("^[a-zA-Z]{2}$")
)

type Record struct {
	ID, Role, ISO, Status, CountryID string
	Names                            []Name
	Sources, History, Successors     []string
}

type Catalogue struct {
	version, referenceDate, attribution string
	records                             map[string]*Record
	ids                                 []string
	names                               nameIndex
	evidence                            ClaimIndex
	snapshot                            graph
}

// New copies the embedded records. The first label is the canonical one.
func New(records []Record, claims []Claim) *Catalogue {
	return NewRelease(Version, ReferenceDate, records, claims)
}

func (c *Catalogue) Attribution() string   { return c.attribution }
func (c *Catalogue) Version() string       { return c.version }
func (c *Catalogue) ReferenceDate() string { return c.referenceDate }

// NewRelease copies the records and claims of a validated release.
func NewRelease(version, date string, records []Record, claims []Claim) *Catalogue {
	owned := make(map[string]*Record, len(records))
	for _, record := range records {
		record.Names = slices.Clone(record.Names)
		record.Sources = slices.Clone(record.Sources)
		record.History = slices.Clone(record.History)
		record.Successors = slices.Clone(record.Successors)
		owned[record.ID] = &record
	}
	index := make(ClaimIndex, len(claims))
	for _, claim := range claims {
		index.Add(claim)
	}
	return NewOwnedRelease(version, date, "", owned, index)
}

// NewOwnedRelease takes exclusive ownership of validated records and their
// evidence, including all nested slices. Callers must stop using them.
func NewOwnedRelease(version, date, attribution string, records map[string]*Record, evidence ClaimIndex) *Catalogue {
	c := &Catalogue{
		version: version, referenceDate: date, attribution: attribution,
		records: records, evidence: evidence,
		ids: make([]string, 0, len(records)),
	}
	c.snapshot = c.on(date)
	c.prepareSharedReads()
	c.names = c.indexNames()
	return c
}

// Districts are leaves. Keep their resolved links in the export snapshot
// only, so historical reads cannot see even a gap caused by a district.
func (c *Catalogue) prepareSharedReads() {
	for key := range c.evidence {
		if c.isDistrict(key.child) {
			delete(c.evidence, key)
		}
	}
	for id, record := range c.records {
		if record.Status == "" {
			record.Status = "active"
		}
		if record.Role == "district" {
			continue
		}
		c.ids = append(c.ids, id)
		if len(record.Successors) > 0 {
			record.Successors = slices.DeleteFunc(record.Successors, c.isDistrict)
		}
	}
	slices.Sort(c.ids)
}

func (c *Catalogue) isDistrict(id string) bool {
	r := c.records[id]
	return r != nil && r.Role == "district"
}

type Query struct {
	Operation, ID, Lang, Date, Level, Q, Role, Country, Ancestor, Scope string
	Depth                                                               int
}

// Detail limits single-record responses to the two catalogue read models.
type Detail interface{ catalogueDetail() }

func (Card) catalogueDetail()       {}
func (Membership) catalogueDetail() {}

type Result struct {
	Items      []Place
	Incomplete bool
	Detail     Detail
}

type Place struct {
	ID        string   `json:"id"`
	Role      string   `json:"role"`
	ISO       string   `json:"iso,omitempty"`
	Display   Display  `json:"display"`
	CountryID string   `json:"country_id,omitempty"`
	Parents   []Parent `json:"parents,omitempty"`
	Matches   []Name   `json:"matches,omitempty"`
}

type Card struct {
	Place
	Status     string   `json:"status"`
	History    []string `json:"history"`
	Sources    []string `json:"sources"`
	Successors []string `json:"successors"`
}

func (c *Catalogue) Read(q Query) (Result, error) {
	if err := c.validate(q); err != nil {
		return Result{}, err
	}
	if q.Date == "" {
		q.Date = c.referenceDate
	}
	q.Lang = strings.ToLower(q.Lang)
	if q.Operation == "export" {
		return c.export(q)
	}
	if q.Operation == "membership" {
		key := relationship{q.ID, q.Level}
		return Result{Detail: key.resolve(c.evidence[key], q.Date, c.referenceDate)}, nil
	}
	graph := c.snapshot
	if q.Operation != "countries" || q.Date != c.referenceDate {
		graph = c.on(q.Date)
	}
	switch q.Operation {
	case "place":
		r := c.records[q.ID]
		return Result{Detail: Card{
			Place: c.summary(q.ID, q.Lang, graph), Status: r.Status,
			History: append([]string{}, r.History...), Sources: append([]string{}, r.Sources...),
			Successors: append([]string{}, r.Successors...),
		}}, nil
	case "search":
		return c.search(q, graph)
	case "descendants":
		return c.descendants(q, graph)
	default:
		result := Result{Items: []Place{}}
		for _, id := range c.ids {
			if r := c.records[id]; r.Role == "country" && r.Status == "active" {
				item := c.summary(id, q.Lang, graph)
				item.Parents = slices.Clone(item.Parents)
				result.Items = append(result.Items, item)
			}
		}
		return result, nil
	}
}

func (c *Catalogue) summary(id, lang string, g graph) Place {
	r := c.records[id]
	return Place{ID: id, Role: r.Role, ISO: r.ISO, Display: display(r.Names, lang),
		Parents: g.parents[id], CountryID: r.CountryID}
}

func (q Query) validDate() bool {
	if q.Date == "" {
		return q.Operation != "membership" && q.Operation != "descendants"
	}
	_, err := time.Parse(time.DateOnly, q.Date)
	return err == nil && !strings.HasPrefix(q.Date, "0000")
}

func (c *Catalogue) validate(q Query) error {
	if !q.validDate() || (q.Lang != "" && !language.MatchString(q.Lang)) {
		return ErrInvalid
	}
	switch q.Operation {
	case "export":
		return c.validateExport(q)
	case "countries":
		return nil
	case "membership":
		if q.Level != "municipality" && q.Level != "country" {
			return ErrInvalid
		}
	case "descendants":
		if q.Depth < 0 {
			return ErrInvalid
		}
	case "place":
	case "search":
		return c.validateSearch(q)
	default:
		return ErrInvalid
	}
	return c.checkID(q.ID)
}

func (c *Catalogue) checkID(id string) error {
	if c.isDistrict(id) {
		return ErrUnknown
	}
	return c.checkReleaseID(id)
}

func (c *Catalogue) checkReleaseID(id string) error {
	if !identifier.MatchString(id) {
		return ErrInvalid
	}
	if _, ok := c.records[id]; !ok {
		return ErrUnknown
	}
	return nil
}
