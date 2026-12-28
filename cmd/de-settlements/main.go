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

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, output io.Writer) error {
	if len(args) != 0 {
		return errors.New("de-settlements takes no arguments")
	}
	var input []settlements.Snapshot
	if err := json.Unmarshal(sample, &input); err != nil {
		return fmt.Errorf("sample.json: %w", err)
	}
	reports, err := settlements.Compare(input)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(reports)
}
