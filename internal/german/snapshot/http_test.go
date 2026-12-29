package snapshot

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/projection"
	"github.com/haspadar/matilda-geo/internal/release"
)

const pilotToken = "testtesttesttesttesttesttesttest"

type pilotClient struct {
	handler               http.Handler
	version, date, prefix string
}

type pilotResponse struct {
	Version string
	Date    string `json:"reference_date"`
	Data    struct {
		catalogue.Card
		Date, Level string
		Claims      []catalogue.Claim
		OtherClaims []catalogue.Claim `json:"other_claims"`
		ParentID    string            `json:"parent_id"`
	}
	Root       string `json:"root_id"`
	Items      []catalogue.Place
	Complete   *bool
	Incomplete *bool           `json:"coverage_incomplete"`
	Cursor     json.RawMessage `json:"next_cursor"`
}

func (s *pilotStore) checkHTTP(t *testing.T, in projection.Input) pilotRelease {
	t.Helper()
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	version := s.publish(t, raw)
	s.reloadBetweenPages(t, in.Date)
	for _, prefix := range []string{"/v1", "/v2"} {
		client := pilotClient{s.handler, version, in.Date, prefix}
		if in.Date == lateCutoff {
			client.checkVillage(t, kiliansrodaSearch)
		} else {
			s.pending = append(s.pending, client.startSearches(t)...)
		}
		t.Run(in.Date+prefix, client.checkSnapshot)
	}
	return pilotRelease{version, in.Date}
}

func (c pilotClient) checkSnapshot(t *testing.T) {
	t.Helper()
	c.checkCards(t)
	c.checkMembership(t)
	c.checkLists(t)
	if c.prefix == "/v2" {
		c.checkBerlin(t)
	}
}

func (c pilotClient) request(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, c.prefix+path, nil)
	req.Header.Set("Authorization", "Bearer "+pilotToken)
	res := httptest.NewRecorder()
	c.handler.ServeHTTP(res, req)
	return res
}

func (c pilotClient) get(t *testing.T, path string) pilotResponse {
	t.Helper()
	res := c.request(t, path)
	var got pilotResponse
	if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &got) != nil ||
		got.Version != c.version || got.Date != c.date {
		t.Fatalf("%s returned %d %s, want release %s on %s", path, res.Code, res.Body, c.version, c.date)
	}
	return got
}

func (c pilotClient) checkSuccession(t *testing.T) {
	t.Helper()
	status := "active"
	var successors []string
	if c.date == lateCutoff {
		status = "retired"
		successors = []string{"mellingen"}
	}
	for _, tc := range []struct {
		id, status string
		successors []string
	}{
		{"mechelroda", status, successors},
		{"kiliansroda", status, successors},
		{"niedergeckler", "retired", []string{"obergeckler"}},
	} {
		card := c.get(t, "/places/"+tc.id).Data
		if card.ID != tc.id || card.Role != "municipality" || card.Status != tc.status || !slices.Equal(card.Successors, tc.successors) {
			t.Errorf("%s: got %+v, want %s municipality with successors %v", tc.id, card, tc.status, tc.successors)
		}
	}
}

func (c pilotClient) checkCards(t *testing.T) {
	t.Helper()
	c.checkSuccession(t)
	burgkirchen := "Burgkirchen a.d.Alz"
	if c.date == lateCutoff {
		burgkirchen = "Burgkirchen an der Alz"
	}
	for _, tc := range []struct{ id, role, text, lang, requested string }{
		{"de", "country", "Federal Republic of Germany", "en", "en"},
		{"berlin", "municipality", "Berlin, Stadt", "", ""},
		{"b1", "municipality", "Bergen", "", ""},
		{"b2", "municipality", "Bergen", "", ""},
		{"b3", "municipality", "Bergen", "", ""},
		{"b4", "municipality", "Bergen", "", ""},
		{"kiliansroda-village", "settlement", "Kiliansroda", "de", "de"},
		{"mechelroda-village", "settlement", "Mechelroda", "de", "de"},
		{"munich", "municipality", "München, Landeshauptstadt", "", ""},
		{"city", "settlement", "Мюнхен", "ru", "ru"},
		{"linda", "settlement", "Linda (Mechelroda)", "de", "en"},
		{"koettendorf", "settlement", "Köttendorf", "de", "de"},
		{"mellingen", "municipality", "Mellingen", "", ""},
		{"burgkirchen", "municipality", burgkirchen, "", ""},
		{"hanau", "municipality", "Hanau, Brüder-Grimm-Stadt", "", ""},
		{"jahnatal", "municipality", "Jahnatal", "", ""},
		{"obergeckler", "municipality", "Obergeckler", "", ""},
	} {
		path := "/places/" + tc.id
		if tc.requested != "" {
			path += "?lang=" + tc.requested
		}
		card := c.get(t, path).Data
		want := catalogue.Display{Text: tc.text, Lang: tc.lang, RequestedLang: tc.requested, Fallback: tc.lang != tc.requested}
		if card.ID != tc.id || card.Role != tc.role || card.Display != want || card.Status != "active" {
			t.Errorf("got %+v, want active %s %s with %+v", card, tc.role, tc.id, want)
		}
	}
}

func (c pilotClient) checkMembership(t *testing.T) {
	t.Helper()
	for _, tc := range []struct{ id, date, parent string }{
		{"linda", "2025-06-01", "mechelroda"},
		{"linda", "2025-12-31", "mechelroda"},
		{"linda", "2026-01-01", "mellingen"},
		{"koettendorf", "2025-06-01", "mellingen"},
		{"koettendorf", "2025-12-31", ""},
		{"koettendorf", "2026-01-01", "mellingen"},
	} {
		if c.date == "2025-03-23" {
			tc.parent = ""
		}
		status := "confirmed"
		if tc.parent == "" {
			status = "insufficient_evidence"
		}
		got := c.get(t, "/places/"+tc.id+"/membership?level=municipality&date="+tc.date).Data
		if c.date == "2025-03-23" && (got.Claims == nil || len(got.Claims)+len(got.OtherClaims) != 0) {
			t.Errorf("expected empty early evidence for %s, got %+v", tc.id, got)
		}
		if got.ID != tc.id || got.Level != "municipality" || got.Date != tc.date || got.Status != status || got.ParentID != tc.parent {
			t.Errorf("membership %+v, want %+v (%s)", got, tc, status)
		}
	}
}

func (c pilotClient) checkLists(t *testing.T) {
	t.Helper()
	date := c.date
	var villages []string
	if c.date == lateCutoff {
		date = "2026-01-01"
		villages = []string{"kiliansroda-village", "koettendorf", "linda", "mechelroda-village"}
	}
	for _, limit := range []int{1, 100} {
		c.pages(t, "/places/de/descendants?date=2024-12-31&depth=1", limit, false, []string{
			"b1", "b2", "b3", "b4", "berlin", "hanau", "jahnatal", "kiliansroda",
			"mechelroda", "mellingen", "munich", "niedergeckler", "obergeckler",
		})
		if c.date == lateCutoff {
			// Earlier observations still leave gaps for the three retired municipalities.
			c.pages(t, "/places/de/descendants?date=2026-11-30&depth=1", limit, true, []string{
				"b1", "b2", "b3", "b4", "berlin", "hanau", "jahnatal", "mellingen", "munich", "obergeckler",
			})
		}
		c.pages(t, "/search?q=bergen", limit, false, []string{"b1", "b2", "b3", "b4"})
		c.pages(t, "/search?q=absent", limit, false, nil)
		c.pages(t, "/places/mellingen/descendants?date="+date, limit, false, villages)
		c.pages(t, "/places/berlin/descendants?date="+c.date, limit, false, nil)
	}
}

func (c pilotClient) pages(t *testing.T, path string, limit int, incomplete bool, want []string) {
	t.Helper()
	base := fmt.Sprintf("%s&limit=%d&version=%s", path, limit, c.version)
	next := base
	for {
		n := min(limit, len(want))
		_, cursor := c.checkPage(t, next, incomplete, want[:n], n == len(want))
		if cursor == "" {
			return
		}
		next = base + cursor
		want = want[n:]
	}
}

func (c pilotClient) checkPage(t *testing.T, path string, incomplete bool, want []string, last bool) ([]catalogue.Place, string) {
	t.Helper()
	page := c.get(t, path)
	if page.Items == nil || len(page.Items) != len(want) || page.Complete == nil || *page.Complete != last ||
		page.Incomplete == nil || *page.Incomplete != incomplete {
		t.Fatalf("%s: unexpected page %+v, want %v, last=%t", path, page, want, last)
	}
	ids := make([]string, len(page.Items))
	for i, item := range page.Items {
		ids[i] = item.ID
	}
	if !slices.Equal(ids, want) {
		t.Fatalf("%s: got IDs %v, want %v", path, ids, want)
	}
	if last {
		end := "null"
		if c.prefix == "/v1" {
			end = `""`
		}
		if string(page.Cursor) != end {
			t.Errorf("%s: final cursor %s, want %s", path, page.Cursor, end)
		}
		return page.Items, ""
	}
	var cursor string
	if json.Unmarshal(page.Cursor, &cursor) != nil || cursor == "" {
		t.Fatalf("%s: invalid continuation %s", path, page.Cursor)
	}
	return page.Items, "&cursor=" + url.QueryEscape(cursor)
}

func (c pilotClient) checkBerlin(t *testing.T) {
	t.Helper()
	got := c.get(t, "/places/berlin/export?scope=subtree&role=district")
	var districts []string
	if c.date == lateCutoff {
		districts = []string{
			"Spandau", "Reinickendorf", "Pankow", "Neukölln", "Mitte", "Lichtenberg",
			"Steglitz-Zehlendorf", "Charlottenburg-Wilmersdorf", "Friedrichshain-Kreuzberg",
			"Marzahn-Hellersdorf", "Tempelhof-Schöneberg", "Treptow-Köpenick",
		}
	}
	count := 1 + len(districts)
	if got.Root != "berlin" || got.Incomplete == nil || *got.Incomplete || len(got.Items) != count ||
		got.Items[0].ID != "berlin" || got.Items[0].Role != "municipality" {
		t.Fatalf("want Berlin and %d districts, got %+v", count-1, got)
	}
	for i, district := range got.Items[1:] {
		id := fmt.Sprintf("d%02d", i+1)
		parent := catalogue.Parent{ID: "berlin", Level: "municipality"}
		if district.ID != id || district.Role != "district" || district.Display.Text != "Bezirk "+districts[i] ||
			!slices.Contains(district.Parents, parent) {
			t.Errorf("expected Berlin district %s, got %+v", id, district)
		}
	}
}

func (s *pilotStore) publish(t *testing.T, raw []byte) string {
	t.Helper()
	path := filepath.Join(s.dir, "candidate.json")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	version, err := release.Publish(s.dir, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := release.Activate(s.dir, version); err != nil {
		t.Fatal(err)
	}
	return version
}
