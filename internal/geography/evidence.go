package geography

import (
	"errors"
	"time"
)

// Evidence dates use YYYY-MM-DD. Empty interval boundaries are unknown.
type Evidence struct {
	Source, Revision, Record string
	Observed                 string
	Basis                    string // direct, inferred or candidate
	Support                  string // snapshot or interval
	From, Until              string
}

func validDate(date string) bool {
	parsed, err := time.Parse(time.DateOnly, date)
	return err == nil && parsed.Year() > 0
}

func (e Evidence) validate() error {
	if blank(e.Source) || blank(e.Revision) || blank(e.Record) {
		return errors.New("missing source, revision or record locator")
	}
	if !validDate(e.Observed) {
		return errors.New("invalid observation date")
	}
	switch e.Basis {
	case "direct", "inferred", "candidate":
	default:
		return errors.New("unknown evidence basis")
	}
	return e.validateSupport()
}

func (e Evidence) validateSupport() error {
	switch e.Support {
	case "snapshot":
		if e.From != "" || e.Until != "" {
			return errors.New("snapshot cannot supply interval boundaries")
		}
	case "interval":
		if (e.From != "" && !validDate(e.From)) || (e.Until != "" && !validDate(e.Until)) {
			return errors.New("invalid interval date")
		}
		if e.Until != "" && e.From >= e.Until {
			return errors.New("empty or reversed interval")
		}
	default:
		return errors.New("unknown temporal support")
	}
	return nil
}

func (e Evidence) supports(date, cutoff string) bool {
	if e.Basis != "direct" || e.Observed > cutoff || date > cutoff {
		return false
	}
	if e.Support == "snapshot" {
		return date == e.Observed
	}
	start := e.From
	if start == "" {
		start = e.Observed
	}
	return start <= date && (e.Until == "" || date < e.Until)
}
