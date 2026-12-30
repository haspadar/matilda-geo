package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/haspadar/matilda-geo/internal/api"
	"github.com/haspadar/matilda-geo/internal/catalogue"
)

func liveHandler(t *testing.T, current func() *catalogue.Catalogue) http.Handler {
	t.Helper()
	h, err := api.NewLive(current, token)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func countries(t *testing.T, version string, rows ...catalogue.Location) *catalogue.Catalogue {
	t.Helper()
	data, err := catalogue.NewLocations(version, "2026-01-01", version+" register", rows)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSnapshotSelection(t *testing.T) {
	if _, err := api.NewLive(nil, token); err == nil {
		t.Fatal("missing snapshot source accepted")
	}
	if _, err := api.NewLive(func() *catalogue.Catalogue { return nil }, ""); err == nil {
		t.Fatal("missing bearer token accepted")
	}
	calls := 0
	h := liveHandler(t, func() *catalogue.Catalogue {
		calls++
		if calls == 1 {
			return countries(t, "first", catalogue.Location{ID: "de", Name: "Germany", ISO: "DE", Type: "country"})
		}
		return nil
	})
	const path = "/v1/locations/de"
	checkProblem(t, request(t, h, "GET", path), 401, "unauthorized")
	if calls != 0 {
		t.Fatal("selected snapshot without authentication")
	}
	w := request(t, h, "GET", path+"?version=first", bearer)
	var result struct {
		Version string
		Data    catalogue.Location
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || calls != 1 || result.Version != "first" || result.Data.ID != "de" ||
		w.Header().Get("Catalogue-Attribution") != "first register" {
		t.Fatalf("reads %d, response %s, headers %v", calls, w.Body, w.Header())
	}
	checkProblem(t, request(t, h, "GET", path, bearer), 503, "temporary_failure")
}

func TestSwitchBetweenPages(t *testing.T) {
	de := catalogue.Location{ID: "de", Name: "Germany", ISO: "DE", Type: "country"}
	fr := catalogue.Location{ID: "fr", Name: "France", ISO: "FR", Type: "country"}
	active := countries(t, "first", fr, de)
	current := func() *catalogue.Catalogue { return active }
	h := liveHandler(t, current)
	const path = "/v1/countries?limit=1"
	first := getPage(t, h, path)
	const pinned = path + "&version=first"
	pinnedCursor := getPage(t, h, pinned).Cursor
	if first.Cursor == "" || pinnedCursor == "" || len(first.Items) != 1 || first.Items[0].ID != "de" {
		t.Fatalf("first: %+v", first)
	}
	next := path + "&cursor=" + first.Cursor
	last := getPage(t, h, next)
	if len(last.Items) != 1 || last.Items[0].ID != "fr" || last.Cursor != "" {
		t.Fatalf("last: %+v", last)
	}
	active = countries(t, "second", fr)
	for _, target := range []string{pinned, pinned + "&cursor=" + pinnedCursor, next} {
		w := request(t, h, "GET", target, bearer)
		checkProblem(t, w, 410, "version_unavailable")
		if w.Header().Values("Catalogue-Attribution") != nil {
			t.Fatal("credits sent for an unavailable release")
		}
	}
	checkProblem(t, request(t, liveHandler(t, current), "GET", next, bearer), 400, "invalid_cursor")
	checkFreshPage(t, request(t, h, "GET", path+"&version=second", bearer))
}

func checkFreshPage(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	var fresh page
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &fresh) != nil || fresh.Version != "second" ||
		len(fresh.Items) != 1 || fresh.Items[0].ID != "fr" || w.Header().Get("Catalogue-Attribution") != "second register" {
		t.Fatalf("fresh page: %s, headers: %v", w.Body, w.Header())
	}
}

func TestAnonymousDemoReads(t *testing.T) {
	h, err := api.NewDemo()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, id, name string }{
		{"/v1/countries?lang=en", "p001", "Germany"},
		{"/v1/locations?q=munich&type=settlement&lang=ru", "p003", "Мюнхен"},
	} {
		w := request(t, h, "GET", tc.path)
		var got page
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Version != catalogue.Version ||
			len(got.Items) != 1 || got.Items[0].ID != tc.id || got.Items[0].Name != tc.name {
			t.Fatalf("unexpected sample: %s", w.Body)
		}
	}
	checkProblem(t, request(t, h, "POST", "/v1/countries"), 405, "method_not_allowed")
	for _, target := range []string{"/v1/countries?lang=a1", "/v1/countries?lang=Ko", "/v1/locations?country_id=DE", "/v1/locations/ID"} {
		checkProblem(t, request(t, h, "GET", target), 400, "invalid_request")
	}
}
