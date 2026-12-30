// Package catalogue reads an immutable version of geographic reference data.
package catalogue

import (
	"errors"
	"regexp"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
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
)

type Catalogue struct {
	version, referenceDate, attribution string
	current                             []entry
}

func (c *Catalogue) Attribution() string   { return c.attribution }
func (c *Catalogue) Version() string       { return c.version }
func (c *Catalogue) ReferenceDate() string { return c.referenceDate }

// Fold normalizes a spelling for prefix search and duplicate detection.
func Fold(s string) string {
	canonical := norm.NFC.String(strings.TrimSpace(s))
	return norm.NFC.String(cases.Fold().String(canonical))
}
