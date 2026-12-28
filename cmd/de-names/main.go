// Command de-names selects localized labels for the German sample.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/haspadar/matilda-geo/internal/names"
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
	if len(args) != 2 || args[0] != "-lang" {
		return errors.New("usage: de-names -lang <two-letter language code>")
	}
	var input []names.Observation
	if err := json.Unmarshal(sample, &input); err != nil {
		return fmt.Errorf("sample.json: %w", err)
	}
	reports, err := names.Select(input, "de", args[1])
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(reports)
}
