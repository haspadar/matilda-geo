package release_test

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/release"
)

func writeInput(t testing.TB, dir string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, "input.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func publish(t testing.TB, dir string, data []byte) string {
	t.Helper()
	version, err := release.Publish(dir, writeInput(t, dir, data))
	if err != nil {
		t.Fatal(err)
	}
	return version
}

func activate(t testing.TB, dir, version string) {
	t.Helper()
	if err := release.Activate(dir, version); err != nil {
		t.Fatal(err)
	}
}

func checkActive(t *testing.T, dir, version, label string) {
	t.Helper()
	c, err := release.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	result, err := c.Browse(catalogue.Filter{ID: "csc-1", Limit: 1})
	if err != nil || c.Version() != version || len(result.Items) != 1 || result.Items[0].ID != "csc-1" || result.Items[0].Name != label {
		t.Fatalf("release %q: %+v, %v", c.Version(), result, err)
	}
}

func TestReleaseHistory(t *testing.T) {
	dir := t.TempDir()
	original := fixture(t)
	first := publish(t, dir, original)
	if _, err := release.Load(dir); err == nil {
		t.Fatal("publication selected a release")
	}
	activate(t, dir, first)
	if version, err := release.VerifySelected(dir); err != nil || version != first {
		t.Fatalf("verified %q, want %q: %v", version, first, err)
	}
	if publish(t, dir, original) != first {
		t.Fatal("identical inputs changed identity")
	}
	updated := bytes.Replace(original, []byte("South"), []byte("North"), 1)
	second := publish(t, dir, updated)
	checkActive(t, dir, first, "South")
	activate(t, dir, second)
	checkActive(t, dir, second, "North")
	activate(t, dir, first)
	checkActive(t, dir, first, "South")
}

func compressManifest(t testing.TB, data []byte) []byte {
	t.Helper()
	var compressed bytes.Buffer
	w := gzip.NewWriter(&compressed)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Bytes()
}

func TestRejectLegacyRelease(t *testing.T) {
	dir := t.TempDir()
	first := publish(t, dir, fixture(t))
	activate(t, dir, first)
	legacy := []byte(`{"Date":"2026-01-01","System":"civil",
		"Places":[{"ID":"c","Role":"country","ISO":"DE"}],
		"Observations":[{"Subject":"c","Names":[{"Text":"Germany","Role":"label","Language":"en"}],
		"Evidence":{"Source":"register","Revision":"1","Record":"01",
		"Observed":"2026-01-01","Basis":"direct","Support":"snapshot"}}]}`)
	if _, err := release.Publish(dir, writeInput(t, dir, legacy)); err == nil {
		t.Error("published legacy input")
	}

	// Simulate an intact artifact left by a previous binary.
	id := fmt.Sprintf("r1-%x", sha256.Sum256(legacy))
	if err := os.WriteFile(filepath.Join(dir, id+".json.gz"), compressManifest(t, legacy), 0600); err != nil {
		t.Fatal(err)
	}
	if err := release.Activate(dir, id); err == nil {
		t.Fatal("selected legacy release")
	}
	checkActive(t, dir, first, "South")
}

func TestRejectInvalidInput(t *testing.T) {
	dir := t.TempDir()
	original := fixture(t)
	first := publish(t, dir, original)
	activate(t, dir, first)
	for _, input := range []string{
		"{}", "{", string(original) + "{}",
		strings.Replace(string(original), `"Date":`, `"Other":true,"Date":`, 1),
		strings.Replace(string(original), `"Date":`, `"Places":[],"Date":`, 1),
		strings.Replace(string(original), `"Date":`, `"Date":"2025-01-01","Date":`, 1),
	} {
		if _, err := release.Publish(dir, writeInput(t, dir, []byte(input))); err == nil {
			t.Fatalf("published invalid input %s", input)
		}
	}
	for _, id := range []string{"../active", "", "r1-" + strings.Repeat("a", 64)} {
		if err := release.Activate(dir, id); err == nil {
			t.Fatal("invalid selection accepted")
		}
	}
	checkActive(t, dir, first, "South")
}

func TestCorruptRelease(t *testing.T) {
	dir := t.TempDir()
	original := fixture(t)
	first := publish(t, dir, original)
	activate(t, dir, first)
	other := bytes.Replace(original, []byte("South"), []byte("North"), 1)
	second := publish(t, dir, other)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	path := second + ".json.gz"
	good, err := root.ReadFile(first + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	valid, err := root.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	badCRC := bytes.Clone(valid)
	badCRC[len(badCRC)-8] ^= 1
	for _, bad := range [][]byte{good, valid[:len(valid)-1], []byte("broken"), badCRC,
		bytes.Join([][]byte{valid, good}, nil), bytes.Join([][]byte{valid, {0}}, nil)} {
		if err = root.WriteFile(path, bad, 0600); err != nil {
			t.Fatal(err)
		}
		if err = release.Activate(dir, second); err == nil {
			t.Fatal("selected corrupt release")
		}
		if _, err = release.Publish(dir, writeInput(t, dir, other)); err == nil {
			t.Fatal("overwrote corrupt file")
		}
		checkActive(t, dir, first, "South")
	}
	if err = os.WriteFile(filepath.Join(dir, "active"), []byte(second), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = release.Load(dir); err == nil {
		t.Fatal("startup silently fell back")
	}
	if _, err = release.VerifySelected(dir); err == nil {
		t.Fatal("verified a release with trailing compressed data")
	}
}

func TestInputFileBounds(t *testing.T) {
	dir := t.TempDir()
	input := writeInput(t, dir, fixture(t))
	link := filepath.Join(dir, "link")
	if err := os.Symlink("input.json", link); err != nil {
		t.Fatal(err)
	}
	if _, err := release.Publish(dir, link); err == nil {
		t.Fatal("followed input symlink")
	}
	if err := os.Truncate(input, (128<<20)+1); err != nil {
		t.Fatal(err)
	}
	if _, err := release.Publish(dir, input); err == nil || !strings.Contains(err.Error(), "bounded regular file") {
		t.Fatalf("expected size rejection before decoding, got %v", err)
	}
}

func TestOversizedArtifact(t *testing.T) {
	dir := t.TempDir()
	id := "r1-" + strings.Repeat("a", 64)
	path := filepath.Join(dir, id+".json.gz")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, (129<<20)+1); err != nil {
		t.Fatal(err)
	}
	if err := release.Activate(dir, id); err == nil || !strings.Contains(err.Error(), "bounded regular file") {
		t.Fatalf("expected size rejection before gzip decoding, got %v", err)
	}
}

func TestVerifySelectedRejectsLinkedSelector(t *testing.T) {
	dir := t.TempDir()
	id := publish(t, dir, fixture(t))
	if err := os.Symlink(writeInput(t, dir, []byte(id)), filepath.Join(dir, "active")); err != nil {
		t.Fatal(err)
	}
	if _, err := release.VerifySelected(dir); err == nil {
		t.Fatal("followed selector symlink")
	}
}
