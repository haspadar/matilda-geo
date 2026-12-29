package snapshot

import (
	"encoding/json"
	"maps"
	"net/http"
	"testing"

	"github.com/haspadar/matilda-geo/internal/api"
	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/release"
)

const kiliansrodaSearch = "/search?q=kiliansroda&limit=1"

type pilotStore struct {
	dir     string
	current *catalogue.Catalogue
	handler http.Handler
	pending []pilotContinuation
}

type pilotContinuation struct {
	client pilotClient
	path   string
}

func newPilotStore(t *testing.T) *pilotStore {
	t.Helper()
	s := &pilotStore{dir: t.TempDir()}
	handler, err := api.NewLive(func() *catalogue.Catalogue { return s.current }, pilotToken)
	if err != nil {
		t.Fatal(err)
	}
	s.handler = handler
	return s
}

func (s *pilotStore) reloadBetweenPages(t *testing.T, date string) {
	t.Helper()
	if date == lateCutoff && len(s.pending) != 4 {
		t.Fatal("expected pinned and implicit continuations for both API versions")
	}
	for _, next := range s.pending {
		next.client.checkVillage(t, next.path)
	}
	s.load(t)
	for _, next := range s.pending {
		next.checkUnavailable(t)
	}
}

func (s *pilotStore) load(t *testing.T) {
	t.Helper()
	data, err := release.Load(s.dir)
	if err != nil {
		t.Fatal(err)
	}
	s.current = data
}

func (c pilotClient) startSearches(t *testing.T) []pilotContinuation {
	t.Helper()
	var pending []pilotContinuation
	for _, path := range []string{kiliansrodaSearch, kiliansrodaSearch + "&version=" + c.version} {
		items, cursor := c.checkPage(t, path, false, []string{"kiliansroda"}, false)
		if items[0].Role != "municipality" {
			t.Fatalf("%s%s: expected a municipality, got %+v", c.prefix, path, items)
		}
		pending = append(pending, pilotContinuation{c, path + cursor})
	}
	return pending
}

func (c pilotClient) checkVillage(t *testing.T, path string) {
	t.Helper()
	items, _ := c.checkPage(t, path, false, []string{"kiliansroda-village"}, true)
	if items[0].Role != "settlement" {
		t.Fatalf("%s%s: expected a settlement, got %+v", c.prefix, path, items)
	}
}

func (next pilotContinuation) checkUnavailable(t *testing.T) {
	t.Helper()
	res := next.client.request(t, next.path)
	media := "application/json"
	want := map[string]any{"error": "version_unavailable"}
	if next.client.prefix == "/v2" {
		media = "application/problem+json"
		want = map[string]any{
			"type": "about:blank", "title": "Gone", "status": float64(http.StatusGone), "code": "version_unavailable",
		}
	}
	var got map[string]any
	if res.Code != http.StatusGone || res.Header().Get("Content-Type") != media ||
		json.Unmarshal(res.Body.Bytes(), &got) != nil || !maps.Equal(got, want) {
		t.Fatalf("%s%s: expected 410 %s %v, got %d %v %s", next.client.prefix, next.path, media, want, res.Code, res.Header(), res.Body)
	}
}
