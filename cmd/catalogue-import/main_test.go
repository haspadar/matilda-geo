package main

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/importer"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/release"
)

const (
	configPath = "testdata/DE.json"
	reviewPath = "testdata/review.json"
	samplePath = "testdata/sample.csv"
)

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func args(config, out string) []string {
	return []string{"-country", "DE", "-config", config, "-out", out}
}

func fixture(t *testing.T, csv, review string) string {
	t.Helper()
	dir := t.TempDir()
	cfg := configFile{Country: "DE", Input: "observations.csv", Review: "review.json", Counts: map[string]int{"gv100ad": 3, "geonames": 4}}
	data, err := json.Marshal(cfg, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{cfg.Input: csv, cfg.Review: review, "config.json": string(data)} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "config.json")
}

func TestRepeatBuild(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	csv := read(t, samplePath)
	rows := strings.Split(strings.TrimSpace(csv), "\n")
	if len(rows) != 8 {
		t.Fatal("expected seven observations")
	}
	slices.Reverse(rows[1:])
	retry := strings.Join(append(rows, rows[1]), "\n")
	var first, second bytes.Buffer
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if err := run(args(configPath, a), &first, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run(args(fixture(t, retry, read(t, reviewPath)), b), &second, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) || read(t, a) != read(t, b) {
		t.Fatal("retry changed report or manifest")
	}
	checkSample(t, first.Bytes(), []byte(read(t, a)))
	version, err := release.Publish(dir, a)
	if err != nil {
		t.Fatal(err)
	}
	if err := release.Activate(dir, version); err != nil {
		t.Fatal(err)
	}
	checkRejectedBuilds(t, dir, csv, version)
}

func checkRejectedBuilds(t *testing.T, dir, csv, version string) {
	t.Helper()
	conflict := strings.Replace(csv, "8615,09162000", "8615,09162001", 1)
	last := strings.LastIndex(strings.TrimSpace(csv), "\n")
	for _, tc := range []struct{ name, input string }{
		{"truncated", csv[:last]},
		{"malformed", csv + "bad"},
		{"collision", csv + strings.SplitN(conflict, "\n", 2)[1]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			path := filepath.Join(dir, "candidate")
			buildErr := run(args(fixture(t, tc.input, read(t, reviewPath)), path), &out, io.Discard)
			if buildErr == nil {
				t.Fatal("accepted invalid input")
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected file: %v", err)
			}
			if tc.name == "collision" {
				checkCollision(t, out.Bytes(), buildErr)
			} else if out.Len() != 0 {
				t.Fatal("incomplete comparison produced a report")
			}
			active, err := release.Load(dir)
			if err != nil || active.Version() != version {
				t.Fatalf("changed selection: %v", err)
			}
		})
	}
}

func TestStrictReviewFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	out := filepath.Join(dir, "candidate")

	csv, review := read(t, samplePath), read(t, reviewPath)
	for _, data := range []string{
		strings.Replace(review, "{", `{"extra":1,`, 1),
		strings.Replace(review, "{", `{"date":"2020-01-01",`, 1),
		review + "{}",
	} {
		err := run(args(fixture(t, csv, data), out), io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "decode review") {
			t.Fatalf("expected decoding error, got %v", err)
		}
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected file: %v", err)
	}
}

func TestExistingOutput(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	err := run(args(configPath, path), io.Discard, io.Discard)
	if !errors.Is(err, os.ErrExist) || read(t, path) != "existing" {
		t.Fatalf("overwrote destination: %v", err)
	}
}

func checkSample(t *testing.T, data, candidate []byte) {
	t.Helper()
	var report importer.ReviewReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Confirmed) != 2 || len(report.Ambiguous) != 1 || len(report.Candidate) != 1 || len(report.Missing) != 3 ||
		len(report.Ambiguous[0].Candidates) != 2 || report.Ambiguous[0].Candidates[0].Reason == "" {
		t.Fatalf("report: %+v", report)
	}
	var manifest projection.Input
	if err := json.Unmarshal(candidate, &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Places) != 2 || len(manifest.Observations) != 3 || manifest.Places[1].ID != "p002" ||
		manifest.Observations[1].Subject != "p002" || manifest.Observations[2].Subject != "p002" {
		t.Fatalf("unexpected municipality assignments: %+v", manifest)
	}
}

func TestCommandFailures(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "candidate")
	for _, flags := range [][]string{
		{"-config", configPath, "-out", path},
		{"-country", "FR", "-config", configPath, "-out", path},
		{"-country", "DE", "-out", path},
		{"-country", "DE", "-config", configPath},
		{"-country", "DE", "-sample", "-out", path},
		{"-country", "DE", "-sample", "-config", configPath},
		{"-country", "DE", "-snapshot", dir},
		{"-country", "DE", "-distribution", "-sample"},
		{"-country", "DE", "-distribution", "-config", configPath, "-out", path},
		{"-country", "DE", "-sample", "-snapshot", dir},
		{"-country", "DE", "-config", configPath, "-snapshot", dir, "-out", path},
		{"-country", "DE", "-snapshot", "", "-config", configPath, "-out", path},
		{"-country", "DE", "-snapshot", dir, "-out", path},
		args(filepath.Join(dir, "absent"), path),
		args(configPath, filepath.Join(dir, "absent", "file")),
	} {
		if err := run(flags, io.Discard, io.Discard); err == nil {
			t.Fatalf("accepted %v", flags)
		}
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected file: %v", err)
	}
}

func checkCollision(t *testing.T, data []byte, buildErr error) {
	t.Helper()
	var report importer.ReviewReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buildErr.Error(), "conflicting observation locators") ||
		len(report.Collisions) != 1 || len(report.Collisions[0].Variants) != 2 ||
		len(report.Confirmed) != 1 || report.Confirmed[0].Record.Locator != "6559171" ||
		len(report.Candidate) != 1 || len(report.Ambiguous) != 1 || len(report.Missing) != 3 {
		t.Fatalf("collision report: %s (%v)", data, buildErr)
	}
}

func TestSnapshotConfig(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, from, to string }{
		{"country", `"DE"`, `"FR"`},
		{"unknown field", `"input"`, `"csv"`},
		{"duplicate count", `"gv100ad":3`, `"gv100ad":1,"gv100ad":3`},
		{"missing source", `"geonames":4,`, ""},
		{"unexpected source", `"geonames":4`, `"geonames":4,"extra":1`},
		{"invalid count", `"geonames":4`, `"geonames":-4`},
		{"absent input", "observations.csv", "absent.csv"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := fixture(t, read(t, samplePath), read(t, reviewPath))
			original := read(t, config)
			changed := strings.Replace(original, tc.from, tc.to, 1)
			if changed == original {
				t.Fatal("invalid fixture substitution")
			}
			if err := os.WriteFile(config, []byte(changed), 0600); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "candidate")
			if err := run(args(config, path), io.Discard, io.Discard); err == nil {
				t.Fatal("accepted invalid snapshot configuration")
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected file: %v", err)
			}
		})
	}
}

func TestReviewCountry(t *testing.T) {
	t.Parallel()
	review := strings.Replace(read(t, reviewPath), `"DE"`, `"FR"`, 1)
	config := fixture(t, read(t, samplePath), review)
	path := filepath.Join(t.TempDir(), "candidate")
	if err := run(args(config, path), io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "review country") {
		t.Fatalf("country validation: %v", err)
	}
}

func TestReportFailure(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "candidate")
	_, report := io.Pipe()
	if err := report.Close(); err != nil {
		t.Fatal(err)
	}
	if err := run(args(configPath, path), report, io.Discard); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("report: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected candidate: %v", err)
	}
}

func TestBundledSample(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := os.Symlink(filepath.Join(root, "cmd"), "cmd"); err != nil {
		t.Fatal(err)
	}
	var first []byte
	for range 2 {
		var report, status bytes.Buffer
		if err := run([]string{"-country", "DE", "-sample"}, &report, &status); err != nil {
			t.Fatal(err)
		}
		_, path, ok := strings.Cut(strings.TrimSpace(status.String()), "Candidate: ")
		if !ok || !strings.Contains(status.String(), "fictional") || !strings.HasPrefix(path, ".reports/") {
			t.Fatalf("unidentified sample or missing path: %s", status.String())
		}
		data := []byte(read(t, path))
		checkSample(t, report.Bytes(), data)
		if first != nil && !bytes.Equal(first, data) {
			t.Fatal("sample output changed")
		}
		first = data
	}
}
