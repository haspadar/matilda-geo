package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/haspadar/matilda-geo/internal/german/snapshot"
	"github.com/haspadar/matilda-geo/internal/importer"
	"github.com/haspadar/matilda-geo/internal/release"
)

func selected(flags *flag.FlagSet, name string) bool {
	found := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

func combine(flags *flag.FlagSet, dir, national, out string, output, status io.Writer) error {
	if flags.NArg() != 0 || flags.NFlag() != 3 || dir == "" || national == "" || out == "" {
		return errors.New("combined offline import requires only -csc DIR -snapshot DIR -out FILE")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	raw, report, err := buildCombined(root, national)
	if err = errors.Join(err, root.Close()); err != nil {
		return err
	}
	const warning = "Offline only: %d bytes (release limit %d). Not approved for installation.\n"
	if _, err := fmt.Fprintf(status, warning, len(raw), release.MaxInputBytes); err != nil {
		return err
	}
	if err := saveExclusive(out, raw); err != nil {
		return err
	}
	if err := json.NewEncoder(output).Encode(report); err != nil {
		return fmt.Errorf("saved %s but failed to write report: %w", out, err)
	}
	return nil
}

func buildCombined(root *os.Root, national string) ([]byte, importer.CombinedReport, error) {
	base, err := snapshot.BuildDistribution(national)
	if err != nil {
		return nil, importer.CombinedReport{}, err
	}
	return importer.Combine(base, root.FS(), os.DirFS("."))
}
