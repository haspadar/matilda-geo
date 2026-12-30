// Command catalogue-import builds an offline candidate from reviewed observations.
package main

import (
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/german/snapshot"
	"github.com/haspadar/matilda-geo/internal/importer"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type countryProfile struct {
	importer.Profile
	buildDistribution func(string) ([]byte, error)
	buildSnapshot     func(string) ([]byte, error)
}

func selectProfile(country string) (countryProfile, error) {
	for _, profile := range []countryProfile{
		{Profile: german.Profile(), buildSnapshot: snapshot.Build, buildDistribution: snapshot.BuildDistribution},
	} {
		if country == profile.ISO {
			return profile, nil
		}
	}
	return countryProfile{}, fmt.Errorf("unsupported country %q", country)
}

func run(args []string, output, status io.Writer) error {
	flags := flag.NewFlagSet("catalogue-import", flag.ContinueOnError)
	flags.SetOutput(status)
	source := flags.String("csc", "", "pinned CSC directory")
	additions := flags.String("additions", "", "use this local change file instead of the bundled additions")
	country := flags.String("country", "", "ISO country code")
	config := flags.String("config", "", "snapshot configuration file")
	dir := flags.String("snapshot", "", "directory of pinned source projections")
	out := flags.String("out", "", "new candidate file")
	distribution := flags.Bool("distribution", false, "build a reviewed distribution from -snapshot")
	sample := flags.Bool("sample", false, "use the bundled example from the repository root")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if selected(flags, "csc") {
		return buildCSC(flags, *source, *additions, *out, output, status)
	}
	if selected(flags, "additions") {
		return errors.New("-additions requires -csc")
	}
	if flags.NArg() != 0 || *country == "" {
		return errors.New("expected -country CODE and -sample, -config FILE -out FILE or -snapshot DIR -out FILE")
	}
	profile, err := selectProfile(*country)
	if err != nil {
		return err
	}
	if err := validateMode(flags, *sample, *dir, *config, *out); err != nil {
		return err
	}
	if *dir != "" {
		assemble := profile.buildSnapshot
		if *distribution {
			assemble = profile.buildDistribution
		}
		candidate, err := assemble(*dir)
		if err != nil {
			return err
		}
		return writeCandidate(*out, *country, candidate, status)
	}
	if *sample {
		*config = filepath.Join("cmd", "catalogue-import", "testdata", *country+".json")
		if _, err := fmt.Fprintf(status, "Using bundled %s sample with fictional review decisions\n", *country); err != nil {
			return err
		}
	}
	manifest, err := build(profile.Profile, *config, output)
	if err != nil {
		return err
	}
	return writeCandidate(*out, *country, manifest, status)
}

func validateMode(flags *flag.FlagSet, sample bool, dir, config, out string) error {
	provided := make(map[string]bool)
	flags.Visit(func(f *flag.Flag) { provided[f.Name] = true })
	switch {
	case provided["distribution"] && dir == "":
		return errors.New("-distribution requires -snapshot DIR")
	case sample:
		if provided["config"] || provided["out"] || provided["snapshot"] {
			return errors.New("cannot combine -sample with -config, -snapshot or -out")
		}
	case provided["snapshot"]:
		if provided["config"] || dir == "" || out == "" {
			return errors.New("use -snapshot DIR with -out FILE and no -config")
		}
	case config == "" || out == "":
		return errors.New("both -config and -out are required for a custom import")
	}
	return nil
}

func writeCandidate(out, country string, manifest []byte, status io.Writer) error {
	if out == "" {
		if err := os.MkdirAll(".reports", 0700); err != nil {
			return err
		}
		dir, err := os.MkdirTemp(".reports", "catalogue-"+country+"-")
		if err != nil {
			return err
		}
		out = filepath.Join(dir, "candidate.json")
	}
	if err := save(out, manifest); err != nil {
		return err
	}
	_, err := fmt.Fprintf(status, "Candidate: %s\n", out)
	return err
}

type configFile struct {
	Country string         `json:"country"`
	Input   string         `json:"input"`
	Review  string         `json:"review"`
	Counts  map[string]int `json:"counts"`
}

func build(profile importer.Profile, path string, output io.Writer) ([]byte, error) {
	var cfg configFile
	if err := decode(path, "config", &cfg); err != nil {
		return nil, err
	}
	if cfg.Country != profile.ISO || cfg.Input == "" || cfg.Review == "" {
		return nil, fmt.Errorf("config requires country %s and input and review paths", profile.ISO)
	}
	var review importer.Review
	if err := decode(resolve(path, cfg.Review), "review", &review); err != nil {
		return nil, err
	}
	if review.Country.ISO != profile.ISO {
		return nil, fmt.Errorf("review country must be %s", profile.ISO)
	}
	input, err := os.Open(filepath.Clean(resolve(path, cfg.Input)))
	if err != nil {
		return nil, err
	}
	candidate, report, err := importer.Build(profile, input, cfg.Counts, review)
	err = errors.Join(err, input.Close())
	if report.Available() {
		err = errors.Join(err, json.MarshalWrite(output, report))
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(candidate)
}

func resolve(config, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(filepath.Dir(config), path)
}

func decode(path, kind string, dst any) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dst, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("decode %s: %w", kind, err)
	}
	return nil
}
