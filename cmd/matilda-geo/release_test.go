package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/haspadar/matilda-geo/internal/api"
	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/release"
)

func TestEmbeddedDefault(t *testing.T) {
	var live liveCatalogue
	if err := live.load(); err != nil {
		t.Fatal(err)
	}
	if got := live.current.Load().Version(); got != catalogue.Version {
		t.Fatalf("unexpected sample version %q", got)
	}
}

const first = "../../internal/release/testdata/first.json"

func TestReleaseCommandsAndReload(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	if err := os.Mkdir(store, 0o700); err != nil {
		t.Fatal(err)
	}
	v1 := command(t, store, "-publish", first)
	live := &liveCatalogue{store: store}
	if err := (options{store: store}).execute("", nil); err == nil || !strings.Contains(err.Error(), "load catalogue") {
		t.Fatalf("expected a startup failure without a selection, got %v", err)
	}
	command(t, store, "-activate", v1)
	if err := live.load(); err != nil {
		t.Fatal(err)
	}
	token := strings.Repeat("x", 32)
	h, err := api.NewLive(live.current.Load, token)
	if err != nil {
		t.Fatal(err)
	}
	assertLocation(t, h, token, v1, "South")
	v2 := publishCorrection(t, dir, store)
	if v1 == v2 {
		t.Fatal("correction did not produce a new version")
	}
	command(t, store, "-activate", v2)
	assertLocation(t, h, token, v1, "South")
	if err = live.load(); err != nil {
		t.Fatal(err)
	}
	assertLocation(t, h, token, v2, "North")
	selectLegacyRelease(t, store)
	if err = live.load(); err == nil {
		t.Fatal("reloaded a legacy catalogue")
	}
	assertLocation(t, h, token, v2, "North")
	if err = os.Rename(store, filepath.Join(dir, "offline")); err != nil {
		t.Fatal(err)
	}
	if err = live.load(); err == nil {
		t.Fatal("reloaded an unavailable store")
	}
	assertLocation(t, h, token, v2, "North")
}

func publishCorrection(t *testing.T, dir, store string) string {
	t.Helper()
	input, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.CreateTemp(dir, "*.json")
	if err != nil {
		t.Fatal(err)
	}
	_, err = second.WriteString(strings.ReplaceAll(string(input), "South", "North"))
	if err = errors.Join(err, second.Close()); err != nil {
		t.Fatal(err)
	}
	return command(t, store, "-publish", second.Name())
}

// Simulate another binary selecting an intact release in the old format.
func selectLegacyRelease(t *testing.T, store string) {
	t.Helper()
	raw, err := os.ReadFile("../../internal/release/testdata/legacy.json")
	if err != nil {
		t.Fatal(err)
	}
	id := fmt.Sprintf("r1-%x", sha256.Sum256(raw))
	root, err := os.OpenRoot(store)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	f, err := root.Create(id + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	w := gzip.NewWriter(f)
	_, err = w.Write(raw)
	if err = errors.Join(err, w.Close(), f.Close()); err != nil {
		t.Fatal(err)
	}
	if err = root.WriteFile("active", []byte(id), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := release.VerifySelected(store); err != nil || got != id {
		t.Fatalf("invalid legacy selection %q: %v", got, err)
	}
}

func command(t *testing.T, dir, flag, value string) string {
	t.Helper()
	opts, err := parseOptions([]string{flag, value}, storeEnv(dir))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err = opts.execute("", &out); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(out.String(), "\n")
}

func assertLocation(t *testing.T, h http.Handler, token, version, name string) {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/v1/locations/csc-1", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var result struct {
		Version string
		Data    catalogue.Location
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != http.StatusOK ||
		result.Version != version || result.Data.Name != name {
		t.Fatalf("expected %q in release %q, got HTTP %d: %s", name, version, w.Code, w.Body)
	}
}

func TestCheckSelected(t *testing.T) {
	dir := t.TempDir()
	version := command(t, dir, "-publish", first)
	command(t, dir, "-activate", version)
	token := strings.Repeat("x", 32)
	body := fmt.Sprintf(`{"version":%q,"items":[{"id":"de"}]}`, version)
	opts := options{store: dir, check: true, port: serveProbe(t, token, "", http.StatusOK, body)}
	if err := opts.execute(token, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, version+".json.gz")); err != nil {
		t.Fatal(err)
	}
	if err := opts.execute(token, nil); err == nil {
		t.Fatal("accepted a missing artifact despite a matching live version")
	}
}
