package api_test

import (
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
			return catalogue.NewRelease("first", "2024-01-01", []catalogue.Record{{ID: "a"}}, nil)
		}
		return nil
	})
	checkProblem(t, request(t, h, "GET", "/v2/places/a"), 401, "unauthorized")
	if calls != 0 {
		t.Fatal("selected snapshot without authentication")
	}
	var result migrationDetail[catalogue.Card]
	readMigrationResponse(t, request(t, h, "GET", "/v2/places/a?version=first", bearer), &result)
	if calls != 1 || result.release != (release{"first", "2024-01-01"}) || result.Data.ID != "a" {
		t.Fatalf("snapshot reads: %d, response: %+v", calls, result)
	}
	checkProblem(t, request(t, h, "GET", "/v2/places/a", bearer), 503, "temporary_failure")
}

func TestSwitchBetweenPages(t *testing.T) {
	for _, tc := range []struct {
		prefix string
		check  func(*testing.T, *httptest.ResponseRecorder, int, string)
	}{
		{"/v1", checkError}, {"/v2", checkProblem},
	} {
		t.Run(tc.prefix, func(t *testing.T) {
			records := []catalogue.Record{{ID: "a", Role: "country"}, {ID: "b", Role: "country"}}
			active := catalogue.NewRelease("first", "2024-01-01", records, nil)
			current := func() *catalogue.Catalogue { return active }
			h := liveHandler(t, current)
			path := tc.prefix + "/countries?limit=1"
			cursor := getPage(t, h, path).Cursor
			pinned := path + "&version=first"
			pinnedCursor := getPage(t, h, pinned).Cursor
			if cursor == "" || pinnedCursor == "" {
				t.Fatal("missing continuation")
			}
			active = catalogue.NewRelease("second", "2025-01-01", records[1:], nil)
			next := path + "&cursor=" + cursor
			for _, target := range []string{pinned, pinned + "&cursor=" + pinnedCursor, next} {
				tc.check(t, request(t, h, "GET", target, bearer), 410, "version_unavailable")
			}
			forged := []byte(next)
			forged[len(forged)-2] ^= 1
			tc.check(t, request(t, h, "GET", string(forged), bearer), 400, "invalid_cursor")
			tc.check(t, request(t, liveHandler(t, current), "GET", next, bearer), 400, "invalid_cursor")
			var result struct {
				release
				page
			}
			readMigrationResponse(t, request(t, h, "GET", path+"&version=second", bearer), &result)
			if result.release != (release{"second", "2025-01-01"}) || len(result.Items) != 1 || result.Items[0].ID != "b" {
				t.Fatalf("fresh page: %+v", result)
			}
		})
	}
}

func TestExportReleaseSwitch(t *testing.T) {
	district := func(name string) map[string]*catalogue.Record {
		return map[string]*catalogue.Record{"a": {ID: "a", Role: "district", Names: []catalogue.Name{{Text: name, Role: "label"}}}}
	}
	active := catalogue.NewOwnedRelease("first", "2024-01-01", "Oak register", district("Oak"), nil)
	h := liveHandler(t, func() *catalogue.Catalogue { return active })
	const path = "/v2/places/a/export"
	var before, after struct {
		release
		Items       []catalogue.Place
		Attribution string
	}
	first := request(t, h, "GET", path, bearer)
	readMigrationResponse(t, first, &before)
	active = catalogue.NewOwnedRelease("second", "2025-01-01", "Pine register", district("Pine"), nil)
	stale := request(t, h, "GET", path+"?version="+before.Version, bearer)
	checkProblem(t, stale, 410, "version_unavailable")
	if stale.Header().Values("Catalogue-Attribution") != nil {
		t.Fatal("credits sent for an unavailable release")
	}
	second := request(t, h, "GET", path, bearer)
	readMigrationResponse(t, second, &after)
	if before.Attribution != "Oak register" || after.Attribution != "Pine register" ||
		first.Header().Get("Catalogue-Attribution") != before.Attribution ||
		second.Header().Get("Catalogue-Attribution") != after.Attribution {
		t.Fatalf("unexpected attribution: %v, %v", before, after)
	}
	if before.release != (release{"first", "2024-01-01"}) || after.release != (release{"second", "2025-01-01"}) ||
		len(before.Items) != 1 || len(after.Items) != 1 || before.Items[0].Display.Text != "Oak" || after.Items[0].Display.Text != "Pine" {
		t.Fatalf("unexpected releases: %v, %v", before, after)
	}
}

func TestAnonymousDemoReads(t *testing.T) {
	h, err := api.NewDemo()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, id string
	}{
		{"/v1/countries", "p001"},
		{"/v2/search?q=munich&role=settlement", "p003"},
		{"/v2/places/p002/export", "p002"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var got struct {
				release
				page
			}
			readMigrationResponse(t, request(t, h, "GET", tc.path), &got)
			if got.release != (release{catalogue.Version, catalogue.ReferenceDate}) || len(got.Items) != 1 || got.Items[0].ID != tc.id {
				t.Fatalf("unexpected sample: %+v", got)
			}
		})
	}
	checkProblem(t, request(t, h, "POST", "/v2/countries"), 405, "method_not_allowed")
}
