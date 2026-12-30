package release_test

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/haspadar/matilda-geo/internal/release"
)

func paddedManifest(t *testing.T, dest io.Writer, size int) string {
	t.Helper()
	digest := sha256.New()
	out := io.MultiWriter(dest, digest)
	data := fixture(t)
	if _, err := out.Write(data); err != nil {
		t.Fatal(err)
	}
	block := bytes.Repeat([]byte(" "), 32<<10)
	for left := size - len(data); left > 0; left -= len(block) {
		if _, err := out.Write(block[:min(len(block), left)]); err != nil {
			t.Fatal(err)
		}
	}
	return fmt.Sprintf("r1-%x", digest.Sum(nil))
}

func TestPublishAtLimit(t *testing.T) {
	dir := t.TempDir()
	f, err := os.CreateTemp(dir, "source-*")
	if err != nil {
		t.Fatal(err)
	}
	want := paddedManifest(t, f, 128<<20)
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := release.Publish(dir, f.Name())
	if err != nil || got != want {
		t.Fatalf("published %q, want %q: %v", got, want, err)
	}
	activate(t, dir, got)
}

func TestOversizedExpansion(t *testing.T) {
	dir := t.TempDir()
	var compressed bytes.Buffer
	w, err := gzip.NewWriterLevel(&compressed, gzip.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	id := paddedManifest(t, w, (128<<20)+1)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id+".json.gz"), compressed.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "active"), []byte(id), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := release.Load(dir); err == nil {
		t.Fatal("loaded oversized manifest")
	}
	if _, err := release.VerifySelected(dir); err == nil {
		t.Fatal("verified oversized manifest")
	}
}
