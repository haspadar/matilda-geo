package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/csc"
)

func TestCSCImportModes(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-country", "DE"}, "flag provided but not defined: -country"},
		{[]string{"-additions", ""}, "empty additions path"},
		{[]string{"extra"}, "expected -csc"},
	} {
		args := []string{"-csc", "input", "-out", "output"}
		err := run(append(args, tc.args...), io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("arguments %q: %v", tc.args, err)
		}
	}
}

func TestInvalidAdditionsPath(t *testing.T) {
	err := run([]string{"-additions", filepath.Join(t.TempDir(), "missing")}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("missing file: %v", err)
	}
}

func TestCSCImportRejectsMissingInputs(t *testing.T) {
	t.Chdir("../..")
	dir := t.TempDir()
	var report bytes.Buffer
	args := []string{"-csc", dir, "-out", filepath.Join(dir, "candidate")}
	if err := run(args, &report, io.Discard); err == nil || !strings.Contains(err.Error(), "countries.json") || report.Len() != 0 {
		t.Fatalf("missing CSC source: %v, %q", err, report.String())
	}
}

func TestCSCReportFailureAfterSave(t *testing.T) {
	out := filepath.Join(t.TempDir(), "candidate.json")
	_, writer := io.Pipe()
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	report := csc.Summary{}
	data := []byte("complete candidate")
	err := saveCSC(out, data, report, writer)
	if !errors.Is(err, io.ErrClosedPipe) || !strings.Contains(err.Error(), "saved "+out) {
		t.Fatalf("missing saved path: %v", err)
	}
	if err := saveCSC(out, nil, report, io.Discard); !errors.Is(err, os.ErrExist) {
		t.Fatalf("retry: %v", err)
	}
	if read(t, out) != string(data) {
		t.Fatal("candidate changed after report failure")
	}
}

func TestBundledAmsterdamDistricts(t *testing.T) {
	source := []catalogue.Location{
		{ID: "csc-77340", CountryID: "nl", StateID: "csc-state-2612", Name: "Amsterdam", Type: "city"},
		{ID: "csc-77341", CountryID: "nl", StateID: "csc-state-2612", Name: "Amsterdam-Zuidoost", Type: "section", ParentID: "csc-77340"},
	}
	rows, err := csc.Merge(source, defaultChanges)
	if err != nil || len(rows) != 9 {
		t.Fatalf("Amsterdam: %d rows, %v", len(rows), err)
	}
	if len(rows[1].Aliases) != 1 || rows[1].Aliases[0] != "Zuidoost" {
		t.Fatal(rows[1])
	}
	want := map[string]string{"csc-77341": "Amsterdam-Zuidoost",
		"local-amsterdam-centrum":    "Centrum",
		"local-amsterdam-oost":       "Oost",
		"local-amsterdam-noord":      "Noord",
		"local-amsterdam-west":       "West",
		"local-amsterdam-zuid":       "Zuid",
		"local-amsterdam-nieuw-west": "Nieuw-West",
		"local-amsterdam-westpoort":  "Westpoort"}
	for _, row := range rows[1:] {
		if want[row.ID] != row.Name {
			t.Fatalf("unexpected district %s %s", row.ID, row.Name)
		}
		delete(want, row.ID)
		if row.ParentID != source[0].ID || row.StateID != source[0].StateID || row.Type != "section" {
			t.Fatal(row)
		}
	}
}
