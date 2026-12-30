// Command catalogue-import builds one current snapshot without activating it.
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
)

//go:embed additions.json
var defaultChanges []byte

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, output, status io.Writer) error {
	flags := flag.NewFlagSet("catalogue-import", flag.ContinueOnError)
	flags.SetOutput(status)
	dir := flags.String("csc", "", "directory containing the pinned CSC export")
	out := flags.String("out", "", "new catalogue file")
	data := defaultChanges
	flags.Func("additions", "replace the bundled local changes with a JSON file", func(name string) error {
		if name == "" {
			return errors.New("empty additions path")
		}
		raw, err := os.ReadFile(filepath.Clean(name))
		if err != nil {
			return err
		}
		data = raw
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *dir == "" || *out == "" {
		return errors.New("expected -csc DIR -out FILE and optional -additions FILE")
	}
	root, err := os.OpenRoot(*dir)
	if err != nil {
		return err
	}
	raw, report, err := csc.Build(root.FS(), os.DirFS("."), data)
	if err = errors.Join(err, root.Close()); err != nil {
		return err
	}
	return saveCSC(*out, raw, report, output)
}

func saveCSC(out string, raw []byte, report csc.Summary, output io.Writer) error {
	if err := save(out, raw); err != nil {
		return err
	}
	if err := json.NewEncoder(output).Encode(report); err != nil {
		return fmt.Errorf("saved %s but failed to write report: %w", out, err)
	}
	return nil
}
