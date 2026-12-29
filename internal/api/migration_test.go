package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/sample"
)

type migrationClient struct {
	endpoint http.Handler
	saved    []string
	list     pendingList
}

type pendingList struct {
	version, cursor string
	ids             []string
}

type release struct {
	Version string `json:"version"`
	Date    string `json:"reference_date"`
}

type migrationDetail[T any] struct {
	release
	Data T `json:"data"`
}

func TestCatalogueMigration(t *testing.T) {
	germany, err := sample.Germany()
	if err != nil {
		t.Fatal(err)
	}
	current := newHandler(t, germany)

	t.Run("saved references", func(t *testing.T) {
		checkSavedReferences(t, current)
	})

	t.Run("restart interrupted list", func(t *testing.T) {
		client := migrationClient{endpoint: earlierCatalogue(t)}
		first := client.card(t, "p009")
		client.saved = append(client.saved, first.Data.ID)
		client.list.version = first.Version
		if client.next(t) || !slices.Equal(client.list.ids, []string{"p004"}) || client.list.cursor == "" {
			t.Fatalf("expected partial earlier list: %+v", client.list)
		}

		client.endpoint = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("cursor") != "trial-next" || r.URL.Query().Get("version") != first.Version {
				t.Fatalf("lost pinned continuation: %s", r.URL)
			}
			current.ServeHTTP(w, r)
		})
		failed := client.listRequest(t)
		client.endpoint = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/search" && r.URL.Query().Get("version") != "de-demo-1" {
				t.Fatalf("restarted search must pin de-demo-1: %s", r.URL)
			}
			current.ServeHTTP(w, r)
		})
		checkError(t, failed, http.StatusGone, "version_unavailable")
		client.list = pendingList{}
		if !slices.Equal(client.saved, []string{"p009"}) {
			t.Fatalf("lost references: %v", client.saved)
		}
		client.list.version = client.card(t, client.saved[0]).Version
		checkRestart(t, &client)
	})

	t.Run("fictional rename", func(t *testing.T) {
		client := migrationClient{endpoint: fictionalCatalogue(t, "trial-2025", "2025-06-01", "Old Vale")}
		first := client.card(t, "fictional")
		checkCard(t, first.Data, "fictional", "settlement", "Old Vale", "active")
		client.saved = append(client.saved, first.Data.ID)
		client.endpoint = fictionalCatalogue(t, "trial-2026", "2026-12-03", "New Vale")
		second := client.card(t, client.saved[0])
		checkCard(t, second.Data, first.Data.ID, "settlement", "New Vale", "active")
		if first.Version == second.Version {
			t.Fatal("rename did not switch versions")
		}
	})
}

func checkSavedReferences(t *testing.T, current http.Handler) {
	client := migrationClient{endpoint: earlierCatalogue(t)}
	expected := []struct {
		id, role, label, laterStatus string
		successors                   []string
	}{
		{"p009", "settlement", "Linda (Mechelroda)", "active", nil},
		{"p005", "municipality", "Mechelroda", "retired", []string{"p004"}},
		{"p006", "settlement", "Mechelroda", "active", nil},
		{"p004", "municipality", "Mellingen", "active", nil},
	}
	for _, want := range expected {
		before := client.card(t, want.id)
		checkCard(t, before.Data, want.id, want.role, want.label, "active")
		if before.release != (release{"trial-2025", "2025-06-01"}) || len(before.Data.Successors) != 0 {
			t.Fatalf("earlier card: %+v", before)
		}
		if want.id == "p009" {
			checkMunicipality(t, before.Data, "p005")
		}
		client.saved = append(client.saved, before.Data.ID)
	}

	client.endpoint = current
	if len(client.saved) != len(expected) {
		t.Fatalf("saved references: %v", client.saved)
	}
	for i, want := range expected {
		id := client.saved[i]
		after := client.card(t, id)
		checkCard(t, after.Data, id, want.role, want.label, want.laterStatus)
		if after.release != (release{"de-demo-1", "2026-12-03"}) || !slices.Equal(after.Data.Successors, want.successors) {
			t.Fatalf("later card: %+v", after)
		}
		if id == "p009" {
			checkMunicipality(t, after.Data, "p004")
			checkTransfer(t, client.endpoint, id)
		}
	}

	checkError(t, request(t, client.endpoint, "GET", "/v1/places/unknown", bearer), 404, "unknown_place")
}

func checkTransfer(t *testing.T, endpoint http.Handler, id string) {
	t.Helper()
	for _, want := range []struct{ date, parent string }{
		{"2025-12-31", "p005"}, {"2026-01-01", "p004"},
	} {
		path := "/v1/places/" + id + "/membership?level=municipality&date=" + want.date
		var result migrationDetail[catalogue.Membership]
		readMigrationResponse(t, request(t, endpoint, "GET", path, bearer), &result)
		m := result.Data
		if result.release != (release{"de-demo-1", "2026-12-03"}) || m.ID != id || m.Level != "municipality" ||
			m.Date != want.date || m.Status != "confirmed" || m.ParentID != want.parent {
			t.Fatalf("membership on %s: %+v", want.date, result)
		}
	}
}

func checkCard(t *testing.T, card catalogue.Card, id, role, label, status string) {
	t.Helper()
	if card.ID != id || card.Role != role || card.Display.Text != label || card.Status != status {
		t.Fatalf("want %s %s %s %s, got %+v", id, role, label, status, card)
	}
}

func checkMunicipality(t *testing.T, card catalogue.Card, id string) {
	t.Helper()
	var municipalities []string
	for _, parent := range card.Parents {
		if parent.Level == "municipality" {
			municipalities = append(municipalities, parent.ID)
		}
	}
	if !slices.Equal(municipalities, []string{id}) {
		t.Fatalf("want municipality %s for %s, got %+v", id, card.ID, card.Parents)
	}
}

func (c *migrationClient) card(t *testing.T, id string) migrationDetail[catalogue.Card] {
	t.Helper()
	var result migrationDetail[catalogue.Card]
	readMigrationResponse(t, request(t, c.endpoint, "GET", "/v1/places/"+id, bearer), &result)
	return result
}

func readMigrationResponse(t *testing.T, w *httptest.ResponseRecorder, result any) {
	t.Helper()
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), result) != nil {
		t.Fatalf("read: %d %s", w.Code, w.Body)
	}
}

func (c *migrationClient) listRequest(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	path := "/v1/search?q=me&limit=1&version=" + url.QueryEscape(c.list.version)
	if c.list.cursor != "" {
		path += "&cursor=" + url.QueryEscape(c.list.cursor)
	}
	return request(t, c.endpoint, "GET", path, bearer)
}

func (c *migrationClient) next(t *testing.T) bool {
	t.Helper()
	var result struct {
		release
		page
	}
	readMigrationResponse(t, c.listRequest(t), &result)
	if result.Version != c.list.version || len(result.Items) != 1 || result.Complete != (result.Cursor == "") {
		t.Fatalf("unexpected page: %+v", result)
	}
	c.list.ids = append(c.list.ids, result.Items[0].ID)
	c.list.cursor = result.Cursor
	return result.Complete
}

func checkRestart(t *testing.T, client *migrationClient) {
	t.Helper()
	clean := getPage(t, client.endpoint, "/v1/search?q=me&version=de-demo-1")
	if !clean.Complete || len(clean.Items) < 2 {
		t.Fatalf("expected multiple results: %+v", clean)
	}
	for i := range clean.Items {
		if client.next(t) != (i == len(clean.Items)-1) {
			t.Fatalf("unexpected completion at page %d", i+1)
		}
	}
	var ids []string
	for _, item := range clean.Items {
		ids = append(ids, item.ID)
	}
	if client.list.version != "de-demo-1" || !slices.Equal(client.list.ids, ids) {
		t.Fatalf("restarted list: %+v, want %v", client.list, ids)
	}
}

// The earlier fixture serves only the observations used by this trial.
func earlierCatalogue(t *testing.T) http.Handler {
	t.Helper()
	return fixtureCatalogue(t, release{"trial-2025", "2025-06-01"}, []catalogue.Place{
		{ID: "p009", Role: "settlement", Display: catalogue.Display{Text: "Linda (Mechelroda)", Lang: "de"},
			Parents: []catalogue.Parent{{ID: "p005", Level: "municipality"}}},
		{ID: "p005", Role: "municipality", Display: catalogue.Display{Text: "Mechelroda", Lang: "de"}},
		{ID: "p006", Role: "settlement", Display: catalogue.Display{Text: "Mechelroda", Lang: "de"}},
		{ID: "p004", Role: "municipality", Display: catalogue.Display{Text: "Mellingen", Lang: "de"}},
	})
}

func fictionalCatalogue(t *testing.T, version, date, label string) http.Handler {
	t.Helper()
	return fixtureCatalogue(t, release{version, date}, []catalogue.Place{
		{ID: "fictional", Role: "settlement", Display: catalogue.Display{Text: label, Lang: "en"}},
	})
}

func fixtureCatalogue(t *testing.T, snapshot release, places []catalogue.Place) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != "GET" || r.Header.Get("Authorization") != bearer {
			t.Fatal("invalid fixture request")
		}
		for _, p := range places {
			if r.URL.Path == "/v1/places/"+p.ID {
				card := catalogue.Card{Place: p, Status: "active"}
				if err := json.NewEncoder(w).Encode(migrationDetail[catalogue.Card]{snapshot, card}); err != nil {
					t.Fatal(err)
				}
				return
			}
			if p.ID == "p004" && r.URL.RequestURI() == "/v1/search?q=me&limit=1&version="+snapshot.Version {
				first := struct {
					release
					page
				}{snapshot, page{Items: []catalogue.Place{p}, Cursor: "trial-next"}}
				if err := json.NewEncoder(w).Encode(first); err != nil {
					t.Fatal(err)
				}
				return
			}
		}
		t.Fatalf("unrecorded fixture request: %s", r.URL)
	})
}
