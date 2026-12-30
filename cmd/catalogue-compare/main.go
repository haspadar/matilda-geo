// Command catalogue-compare compares source observations offline.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/haspadar/matilda-geo/internal/csc"
	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/names"
	"github.com/haspadar/matilda-geo/internal/sample/namesdata"
	"github.com/haspadar/matilda-geo/internal/settlements"
	"github.com/haspadar/matilda-geo/internal/settlements/data"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader, output io.Writer) error {
	const usage = "usage: catalogue-compare <names|settlements|municipalities|csc> [options]"
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "csc":
		return compareCSC(args[1:], output)
	case "names":
		return compareNames(args[1:], output)
	case "settlements":
		return compareSettlements(args[1:], output)
	case "municipalities":
		return compareMunicipalities(args[1:], input, output)
	default:
		return errors.New(usage)
	}
}

func compareMunicipalities(args []string, input io.Reader, output io.Writer) error {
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

func compareNames(args []string, output io.Writer) error {
	if len(args) != 2 || args[0] != "-lang" {
		return errors.New("usage: catalogue-compare names -lang <two-letter language code>")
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

//go:embed expanded.json
var expanded []byte

func compareSettlements(args []string, output io.Writer) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "-expanded") {
		return errors.New("usage: catalogue-compare settlements [-expanded]")
	}
	var input []settlements.Snapshot
	if err := json.Unmarshal(data.Sample(), &input); err != nil {
		return fmt.Errorf("sample.json: %w", err)
	}
	reports, err := settlementReports(input, len(args) == 1)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(reports)
}

func settlementReports(input []settlements.Snapshot, expand bool) ([]settlements.Report, error) {
	if !expand {
		return settlements.Compare(input)
	}
	var extra []settlements.Snapshot
	if err := json.Unmarshal(expanded, &extra); err != nil {
		return nil, fmt.Errorf("expanded.json: %w", err)
	}
	return settlements.CompareExpanded(input, extra)
}

func compareCSC(args []string, output io.Writer) error {
	if len(args) != 2 || args[0] != "-input" || args[1] == "" {
		return errors.New("usage: catalogue-compare csc -input <directory>")
	}
	root, err := os.OpenRoot(args[1])
	if err != nil {
		return err
	}
	report, err := csc.Compare(root.FS(), os.DirFS("."))
	closeErr := root.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return json.NewEncoder(output).Encode(report)
}
