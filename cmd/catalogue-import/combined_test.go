package main

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestCombinedImportModes(t *testing.T) {
	for _, extra := range [][]string{{"-country", "DE"}, {"-config", "x"}, {"-sample=false"}, {"-distribution=false"}, {"extra"}} {
		args := []string{"-csc", "input", "-snapshot", "national", "-out", "output"}
		err := run(append(args, extra...), io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "combined offline import") {
			t.Errorf("mode %q: %v", extra, err)
		}
	}
}

func TestCombinedImportRejectsMissingInputs(t *testing.T) {
	dir := t.TempDir()
	var report bytes.Buffer
	args := []string{"-csc", dir, "-snapshot", dir, "-out", filepath.Join(dir, "candidate")}
	if err := run(args, &report, io.Discard); err == nil || !strings.Contains(err.Error(), "earlier.csv") || report.Len() != 0 {
		t.Fatalf("missing German projection: %v, %q", err, report.String())
	}
}
