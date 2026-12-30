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
	handler       http.Handler
	version, date string
}

type pilotResponse struct {
	Version string
	Data    catalogue.Location
	Items   []catalogue.Location
	Cursor  json.RawMessage `json:"next_cursor"`
}

func (s *pilotStore) checkHTTP(t *testing.T, in projection.Input) pilotRelease {
	t.Helper()
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	version := s.publish(t, raw)
	s.reloadBetweenPages(t, in.Date)
	client := pilotClient{s.handler, version, in.Date}
	if in.Date == lateCutoff {
		client.checkVillage(t, kiliansrodaSearch)
	} else {
		s.pending = client.startSearches(t)
	}
	client.checkSnapshot(t)
	return pilotRelease{version, in.Date}
}

func (c pilotClient) checkSnapshot(t *testing.T) {
	t.Helper()
	c.checkCards(t)
	c.checkLists(t)
	c.checkBerlin(t)
}

func (c pilotClient) request(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1"+path, nil)
	req.Header.Set("Authorization", "Bearer "+pilotToken)
	res := httptest.NewRecorder()
	c.handler.ServeHTTP(res, req)
	return res
}

func (c pilotClient) get(t *testing.T, path string) pilotResponse {
	t.Helper()
	res := c.request(t, path)
	var got pilotResponse
	if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &got) != nil || got.Version != c.version {
		t.Fatalf("%s returned %d %s, want release %s", path, res.Code, res.Body, c.version)
	}
	return got
}

func (c pilotClient) checkCards(t *testing.T) {
	t.Helper()
	burgkirchen := "Burgkirchen a.d.Alz"
	if c.date == lateCutoff {
		burgkirchen = "Burgkirchen an der Alz"
	}
	for _, tc := range []struct{ id, role, text, requested string }{
		{"de", "country", "Federal Republic of Germany", "en"},
		{"berlin", "municipality", "Berlin, Stadt", ""},
		{"b1", "municipality", "Bergen", ""},
		{"b2", "municipality", "Bergen", ""},
		{"b3", "municipality", "Bergen", ""},
		{"b4", "municipality", "Bergen", ""},
		{"kiliansroda-village", "settlement", "Kiliansroda", "de"},
		{"mechelroda-village", "settlement", "Mechelroda", "de"},
		{"munich", "municipality", "München, Landeshauptstadt", ""},
		{"city", "settlement", "Мюнхен", "ru"},
		{"linda", "settlement", "Linda (Mechelroda)", "en"},
		{"koettendorf", "settlement", "Köttendorf", "de"},
		{"mellingen", "municipality", "Mellingen", ""},
		{"burgkirchen", "municipality", burgkirchen, ""},
		{"hanau", "municipality", "Hanau, Brüder-Grimm-Stadt", ""},
		{"jahnatal", "municipality", "Jahnatal", ""},
		{"obergeckler", "municipality", "Obergeckler", ""},
	} {
		path := "/locations/" + tc.id
		if tc.requested != "" {
			path += "?lang=" + tc.requested
		}
		card := c.get(t, path).Data
		if card.ID != tc.id || card.Type != tc.role || card.Name != tc.text {
			t.Errorf("got %+v, want %+v", card, tc)
		}
	}
	retired := []string{"niedergeckler"}
	if c.date == lateCutoff {
		retired = append(retired, "mechelroda", "kiliansroda")
	}
	for _, id := range retired {
		if res := c.request(t, "/locations/"+id); res.Code != http.StatusNotFound {
			t.Errorf("retired municipality %s returned %d", id, res.Code)
		}
	}
}

func (c pilotClient) checkLists(t *testing.T) {
	t.Helper()
	municipalities := []string{"b1", "b2", "b3", "b4", "berlin", "burgkirchen", "hanau", "jahnatal"}
	var villages []string
	if c.date == lateCutoff {
		villages = []string{"kiliansroda-village", "koettendorf", "linda", "mechelroda-village"}
	} else {
		municipalities = append(municipalities, "kiliansroda", "mechelroda")
	}
	municipalities = append(municipalities, "mellingen", "munich", "obergeckler")
	c.pages(t, "/locations?parent_id=de&type=municipality", 100, municipalities)
	c.pages(t, "/locations?q=bergen", 1, []string{"b1", "b2", "b3", "b4"})
	c.pages(t, "/locations?parent_id=mellingen", 100, villages)
}

func (c pilotClient) pages(t *testing.T, path string, limit int, want []string) {
	t.Helper()
	base := fmt.Sprintf("%s&limit=%d&version=%s", path, limit, c.version)
	next := base
	for {
		n := min(limit, len(want))
		_, cursor := c.checkPage(t, next, want[:n], n == len(want))
		if cursor == "" {
			return
		}
		next = base + cursor
		want = want[n:]
	}
}

func (c pilotClient) checkPage(t *testing.T, path string, want []string, last bool) ([]catalogue.Location, string) {
	t.Helper()
	page := c.get(t, path)
	if page.Items == nil || len(page.Items) != len(want) {
		t.Fatalf("%s: unexpected page %+v, want %v", path, page, want)
	}
	ids := make([]string, len(page.Items))
	for i, item := range page.Items {
		ids[i] = item.ID
	}
	if !slices.Equal(ids, want) {
		t.Fatalf("%s: got IDs %v, want %v", path, ids, want)
	}
	if last {
		if string(page.Cursor) != "null" {
			t.Errorf("%s: final cursor %s, want null", path, page.Cursor)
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
	got := c.get(t, "/locations?parent_id=berlin")
	var districts []string
	if c.date == lateCutoff {
		districts = []string{
			"Spandau", "Reinickendorf", "Pankow", "Neukölln", "Mitte", "Lichtenberg",
			"Steglitz-Zehlendorf", "Charlottenburg-Wilmersdorf", "Friedrichshain-Kreuzberg",
			"Marzahn-Hellersdorf", "Tempelhof-Schöneberg", "Treptow-Köpenick",
		}
	}
	if got.Items == nil || len(got.Items) != len(districts) || string(got.Cursor) != "null" {
		t.Fatalf("want %d Berlin districts, got %+v", len(districts), got)
	}
	for i, district := range got.Items {
		id := fmt.Sprintf("d%02d", i+1)
		if district.ID != id || district.Type != "district" || district.Name != "Bezirk "+districts[i] ||
			district.ParentID != "berlin" || district.CountryID != "de" {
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
