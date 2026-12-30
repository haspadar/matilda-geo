package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/international"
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

func TestCombinedReportFailureAfterSave(t *testing.T) {
	out := filepath.Join(t.TempDir(), "candidate.json")
	_, writer := io.Pipe()
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	report := international.CombinedReport{}
	data := []byte("complete candidate")
	err := saveCombined(out, data, report, writer, io.Discard)
	if !errors.Is(err, io.ErrClosedPipe) || !strings.Contains(err.Error(), "saved "+out) {
		t.Fatalf("missing saved path: %v", err)
	}
	if err := saveCombined(out, nil, report, io.Discard, io.Discard); !errors.Is(err, os.ErrExist) {
		t.Fatalf("retry: %v", err)
	}
	if read(t, out) != string(data) {
		t.Fatal("candidate changed after report failure")
	}
}
