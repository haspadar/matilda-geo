// Command de-names selects localized labels for the German sample.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/haspadar/matilda-geo/internal/names"
	"github.com/haspadar/matilda-geo/internal/sample/namesdata"
)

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
	input, err := namesdata.Load()
	if err != nil {
		return err
	}
	reports, err := names.Select(input, "de", args[1])
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(reports)
}
