// Command municipalities compares two projected municipal snapshots from stdin.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/haspadar/matilda-geo/internal/german"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader, output io.Writer) error {
	flags := flag.NewFlagSet("municipalities", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	register := flags.String("register", "", "distinct GV100AD observations")
	geonames := flags.String("geonames", "", "distinct GeoNames observations")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected arguments: read CSV from stdin")
	}
	n, err := strconv.Atoi(*register)
	if err != nil {
		return fmt.Errorf("-register: %w", err)
	}
	m, err := strconv.Atoi(*geonames)
	if err != nil {
		return fmt.Errorf("-geonames: %w", err)
	}
	report, err := german.Compare(input, german.Expected{Register: n, GeoNames: m})
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(report)
}
