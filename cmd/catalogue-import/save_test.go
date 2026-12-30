package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveConcurrentCandidates(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "candidate.json")
	candidates := []string{`{"country":"DE"}`, `{"country":"FR"}`}
	type result struct {
		content string
		err     error
	}
	start := make(chan struct{})
	results := make(chan result, len(candidates))
	for _, content := range candidates {
		go func() {
			<-start
			results <- result{content, save(path, []byte(content))}
		}()
	}
	close(start)
	var winner string
	var wins, conflicts int
	for range candidates {
		got := <-results
		switch {
		case got.err == nil:
			wins++
			winner = got.content
		case errors.Is(got.err, os.ErrExist):
			conflicts++
		default:
			t.Errorf("unexpected save error: %v", got.err)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatalf("got %d successful saves and %d conflicts", wins, conflicts)
	}
	if got := read(t, path); got != winner {
		t.Fatalf("saved %q, want winning candidate %q", got, winner)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("candidate permissions = %o, want 600", info.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "candidate.json" {
		t.Fatalf("unexpected files after concurrent saves: %v", entries)
	}
}

func TestSaveProtectsDanglingSymlink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "missing.json")
	path := filepath.Join(dir, "selection.json")
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	if err := save(path, []byte("replacement")); !errors.Is(err, os.ErrExist) {
		t.Fatalf("save through dangling symlink: %v", err)
	}
	if got, err := os.Readlink(path); err != nil || got != target {
		t.Fatalf("changed symlink: target %q, error %v", got, err)
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created dangling symlink target: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "selection.json" {
		t.Fatalf("unexpected files after rejected save: %v", entries)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
