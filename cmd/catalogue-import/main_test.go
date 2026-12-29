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

	"github.com/haspadar/matilda-geo/internal/german"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/release"
)

const (
	reviewPath = "testdata/review.json"
	samplePath = "../../research/municipalities/testdata/sample.csv"
)

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func args(out string) []string {
	return []string{"-register", "3", "-geonames", "4", "-out", out, "-review", reviewPath}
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
	if err := run(args(a), strings.NewReader(csv), &first); err != nil {
		t.Fatal(err)
	}
	if err := run(args(b), strings.NewReader(retry), &second); err != nil {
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
			buildErr := run(args(path), strings.NewReader(tc.input), &out)
			if buildErr == nil {
				t.Fatal("accepted invalid input")
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected file: %v", err)
			}
			if tc.name == "collision" {
				checkCollision(t, out.Bytes(), buildErr)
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
	path := filepath.Join(dir, "review")
	csv, review := read(t, samplePath), read(t, reviewPath)
	for _, data := range []string{
		strings.Replace(review, "{", `{"extra":1,`, 1),
		strings.Replace(review, "{", `{"date":"2020-01-01",`, 1),
		review + "{}",
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		err := run(append(args(out), "-review", path), strings.NewReader(csv), io.Discard)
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
	err := run(args(path), strings.NewReader(read(t, samplePath)), io.Discard)
	if !errors.Is(err, os.ErrExist) || read(t, path) != "existing" {
		t.Fatalf("overwrote destination: %v", err)
	}
}

func checkSample(t *testing.T, data, candidate []byte) {
	t.Helper()
	var report german.ReviewReport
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
	csv := read(t, samplePath)
	for _, flags := range [][]string{
		{"-register", "3", "-geonames", "4", "-out", path},
		append(args(path), "-register", "0x03"),
		append(args(path), "-review", filepath.Join(dir, "absent")),
		args(filepath.Join(dir, "absent", "file")),
	} {
		if err := run(flags, strings.NewReader(csv), io.Discard); err == nil {
			t.Fatalf("accepted %v", flags)
		}
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected file: %v", err)
	}
}

func checkCollision(t *testing.T, data []byte, buildErr error) {
	t.Helper()
	var report german.ReviewReport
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
