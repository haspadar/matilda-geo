package main

import (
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

func TestReleaseCommandsAndReload(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	if err := os.Mkdir(store, 0o700); err != nil {
		t.Fatal(err)
	}
	const first = "../../internal/release/testdata/first.json"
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
	assertVersion(t, h, token, v1)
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
	v2 := command(t, store, "-publish", second.Name())
	if v1 == v2 {
		t.Fatal("correction did not produce a new version")
	}
	command(t, store, "-activate", v2)
	assertVersion(t, h, token, v1)
	if err = live.load(); err != nil {
		t.Fatal(err)
	}
	assertVersion(t, h, token, v2)
	if err = os.Rename(store, filepath.Join(dir, "offline")); err != nil {
		t.Fatal(err)
	}
	if err = live.load(); err == nil {
		t.Fatal("reloaded an unavailable store")
	}
	assertVersion(t, h, token, v2)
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

func assertVersion(t *testing.T, h http.Handler, token, version string) {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/v1/countries", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var page struct{ Version string }
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || w.Code != http.StatusOK || page.Version != version {
		t.Fatalf("expected release %q, got HTTP %d: %s", version, w.Code, w.Body)
	}
}

func TestCheckSelected(t *testing.T) {
	dir := t.TempDir()
	version := command(t, dir, "-publish", "../../internal/release/testdata/first.json")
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
