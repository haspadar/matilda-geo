// Command de-settlements compares the bundled German settlement observations.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/haspadar/matilda-geo/internal/settlements"
)

//go:embed sample.json
var sample []byte

//go:embed expanded.json
var expanded []byte

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, output io.Writer) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "-expanded") {
		return errors.New("usage: de-settlements [-expanded]")
	}
	var input []settlements.Snapshot
	if err := json.Unmarshal(sample, &input); err != nil {
		return fmt.Errorf("sample.json: %w", err)
	}
	reports, err := compare(input, len(args) == 1)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(reports)
}

func compare(input []settlements.Snapshot, expand bool) ([]settlements.Report, error) {
	if !expand {
		return settlements.Compare(input)
	}
	var extra []settlements.Snapshot
	if err := json.Unmarshal(expanded, &extra); err != nil {
		return nil, fmt.Errorf("expanded.json: %w", err)
	}
	return settlements.CompareExpanded(input, extra)
}
