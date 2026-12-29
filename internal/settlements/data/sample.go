// Package data provides the pinned German settlement observations.
package data

import _ "embed"

//go:embed sample.json
var sample string

// Sample returns a private copy of both dated snapshots.
func Sample() []byte {
	return []byte(sample)
}
