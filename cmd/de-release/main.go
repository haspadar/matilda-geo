// Command de-release prepares a reviewed German catalogue without selecting it.
package main

import (
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/release"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader, output io.Writer) error {
	flags := flag.NewFlagSet("de-release", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var counts german.Expected
	flags.Func("register", "distinct GV100AD observations", decimalCount(&counts.Register))
	flags.Func("geonames", "distinct GeoNames observations", decimalCount(&counts.GeoNames))
	reviewPath := flags.String("review", "", "review JSON file")
	out := flags.String("out", "", "new candidate file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *reviewPath == "" || *out == "" {
		return errors.New("expected -register N -geonames N -review FILE -out FILE and CSV on stdin")
	}
	comparison, err := german.Compare(input, counts)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(*reviewPath)
	if err != nil {
		return err
	}
	var review german.Review
	if err := json.Unmarshal(data, &review, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("decode review: %w", err)
	}
	candidate, report, err := german.BuildCandidate(comparison, review)
	if err = errors.Join(err, json.MarshalWrite(output, report)); err != nil {
		return err
	}
	manifest, err := json.Marshal(candidate)
	if err != nil {
		return err
	}
	return save(*out, manifest)
}

// Link a complete file exclusively, even when two builds race for one path.
func save(path string, manifest []byte) (err error) {
	if len(manifest) > release.MaxInputBytes {
		return fmt.Errorf("candidate exceeds %d bytes", release.MaxInputBytes)
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".de-release-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Remove(file.Name())) }()
	_, err = file.Write(manifest)
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Link(file.Name(), path)
}

// Parse counts in decimal like de-import, including zero-padded input.
func decimalCount(dst *int) func(string) error {
	return func(value string) error {
		n, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		*dst = n
		return nil
	}
}
