package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/haspadar/matilda-geo/internal/csc"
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

//go:embed additions.json
var defaultChanges []byte

func buildCSC(flags *flag.FlagSet, dir, changes, out string, output, status io.Writer) error {
	count := 2
	custom := selected(flags, "additions")
	if custom {
		count++
	}
	if flags.NArg() != 0 || flags.NFlag() != count || dir == "" || out == "" || custom && changes == "" {
		return errors.New("CSC import requires -csc DIR -out FILE and optional -additions FILE")
	}
	data := defaultChanges
	if custom {
		raw, err := os.ReadFile(filepath.Clean(changes))
		if err != nil {
			return err
		}
		data = raw
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	raw, report, err := csc.Build(root.FS(), os.DirFS("."), data)
	if err = errors.Join(err, root.Close()); err != nil {
		return err
	}
	return saveCSC(out, raw, report, output, status)
}

func saveCSC(out string, raw []byte, report csc.Summary, output, status io.Writer) error {
	const warning = "Offline only: %d bytes (release limit %d). Not approved for installation.\n"
	if _, err := fmt.Fprintf(status, warning, len(raw), release.MaxInputBytes); err != nil {
		return err
	}
	if err := save(out, raw); err != nil {
		return err
	}
	if err := json.NewEncoder(output).Encode(report); err != nil {
		return fmt.Errorf("saved %s but failed to write report: %w", out, err)
	}
	return nil
}
