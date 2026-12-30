package api_test

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/haspadar/matilda-geo/internal/api"
	"github.com/haspadar/matilda-geo/internal/catalogue"
)

var token = strings.Repeat("test", 8)
var bearer = "Bearer " + token

type reader struct {
	queries []catalogue.Filter
	result  catalogue.Page
	err     error
}

func (r *reader) Browse(query catalogue.Filter) (catalogue.Page, error) {
	r.queries = append(r.queries, query)
	return r.result, r.err
}

func newHandler(t *testing.T, r api.Reader) http.Handler {
	t.Helper()
	h, err := api.New(r, token)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func request(t *testing.T, h http.Handler, method, path string, auth ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for _, header := range auth {
		req.Header.Add("Authorization", header)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	media := "application/json"
	if w.Code >= 400 {
		media = "application/problem+json"
	}
	if w.Header().Get("Content-Type") != media || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("headers: %v", w.Header())
	}
	return w
}

func checkProblem(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body map[string]any
	if w.Code != status || json.Unmarshal(w.Body.Bytes(), &body) != nil || len(body) != 4 ||
		body["type"] != "about:blank" || body["title"] != http.StatusText(status) ||
		body["status"] != float64(status) || body["code"] != code {
		t.Fatalf("want problem %d %q, got %d %s", status, code, w.Code, w.Body)
	}
}

func TestTokenConfiguration(t *testing.T) {
	for _, value := range []string{"", token[1:], token + "!", token + "\n", strings.Repeat("a", 129)} {
		if _, err := api.New(&reader{}, value); err == nil || (value != "" && strings.Contains(err.Error(), value)) {
			t.Fatalf("unexpected validation result for %d bytes", len(value))
		}
	}
	if _, err := api.New(&reader{}, strings.Repeat("a", 128)); err != nil {
		t.Fatal(err)
	}
	for _, missing := range []api.Reader{nil, (*catalogue.Catalogue)(nil)} {
		if _, err := api.New(missing, token); err == nil {
			t.Fatal("missing reader accepted")
		}
	}
}

func TestAccessBeforeDispatch(t *testing.T) {
	r := &reader{}
	h := newHandler(t, r)
	for _, auth := range [][]string{nil, {token}, {"Basic " + token}, {bearer + "x"}, {bearer, bearer}} {
		w := request(t, h, "POST", "/unknown", auth...)
		checkProblem(t, w, 401, "unauthorized")
		if w.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Fatal("missing challenge")
		}
	}
	w := request(t, h, "HEAD", "/v1/countries", bearer)
	checkProblem(t, w, 405, "method_not_allowed")
	if w.Header().Get("Allow") != "GET" {
		t.Fatal("missing Allow")
	}
	for _, path := range []string{"/countries", "/locations", "/locations/a", "/v2/countries", "/v2/locations", "/v2/locations/a",
		"/v1/search", "/v1/places/de", "/v2/places/de/export", "/v1/locations/", "/v1/locations/a/membership"} {
		checkProblem(t, request(t, h, "GET", path, bearer), 404, "not_found")
	}
	if len(r.queries) != 0 {
		t.Fatal("unexpected catalogue read")
	}
}

func TestReadRoutes(t *testing.T) {
	for _, tc := range []struct {
		path   string
		filter catalogue.Filter
	}{
		{"/countries?version=" + catalogue.Version + "&limit=100", catalogue.Filter{Type: "country", Limit: 100}},
		{"/locations/csc-state-3009?lang=EN", catalogue.Filter{ID: "csc-state-3009", Lang: "EN", Limit: 1}},
		{"/locations?q=M%C3%BC&lang=ru&country_id=de&state_id=by&parent_id=m&type=city",
			catalogue.Filter{Q: "Mü", Lang: "ru", CountryID: "de", StateID: "by", ParentID: "m", Type: "city", Limit: 20}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			r := &reader{}
			if tc.filter.ID != "" {
				r.result.Items = []catalogue.Location{{ID: tc.filter.ID}}
			}
			w := request(t, newHandler(t, r), "GET", "/v1"+tc.path, "bearer "+token)
			if w.Code != 200 || len(r.queries) != 1 || r.queries[0] != tc.filter {
				t.Fatalf("status %d requests: %+v", w.Code, r.queries)
			}
		})
	}
}

func TestRejectedParameters(t *testing.T) {
	r := &reader{}
	h := newHandler(t, r)
	for _, path := range []string{
		"locations?q=%zz", "locations?q=%FF", "locations?q=%E3%80%80", "locations?q=x&q=y", "locations?country_id=",
		"locations?q=x;lang=de", "locations?date=2025-01-01", "locations?q=" + strings.Repeat("a", 4095),
		"locations?cursor=x&q=" + strings.Repeat("b", 4600), "countries?type=city", "countries?limit=0",
		"countries?limit=101", "countries?limit=%2B1", "countries?limit=1.5", "locations/de?limit=2",
		"locations/de?cursor=x", "locations/de?date=2026-01-01", "locations/%FF", "locations?version=",
	} {
		checkProblem(t, request(t, h, "GET", "/v1/"+path, bearer), 400, "invalid_request")
	}
	checkProblem(t, request(t, h, "GET", "/v1/countries?version=old", bearer), 410, "version_unavailable")
	for _, cursor := range []string{"bad", "1.2.x", strings.Repeat("x", 513)} {
		checkProblem(t, request(t, h, "GET", "/v1/countries?cursor="+cursor, bearer), 400, "invalid_cursor")
	}
	if len(r.queries) != 0 {
		t.Fatalf("unexpected reads: %v", r.queries)
	}
}

func TestFailedReads(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{catalogue.ErrUnknown, 404, "unknown_location"},
		{catalogue.ErrInvalid, 400, "invalid_request"},
		{errors.New(token), 503, "temporary_failure"},
		{nil, 503, "temporary_failure"},
	} {
		r := &reader{err: tc.err}
		checkProblem(t, request(t, newHandler(t, r), "GET", "/v1/locations/de", bearer), tc.status, tc.code)
	}
}

type page struct {
	Version string
	Items   []catalogue.Location
	Cursor  string `json:"next_cursor"`
}

func getPage(t *testing.T, h http.Handler, path string) page {
	t.Helper()
	w := request(t, h, "GET", path, bearer)
	var p page
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &p) != nil {
		t.Fatalf("page: %d %s", w.Code, w.Body)
	}
	return p
}

func TestContinuation(t *testing.T) {
	r := &reader{result: catalogue.Page{Items: []catalogue.Location{{ID: "a"}}, More: true}}
	h := newHandler(t, r)
	first := getPage(t, h, "/v1/locations?limit=1")
	if first.Cursor == "" || len(first.Items) != 1 || first.Items[0].ID != "a" {
		t.Fatalf("first: %+v", first)
	}
	for _, path := range []string{
		"locations?limit=1&q=m", "locations?limit=2", "locations?limit=1&lang=en", "countries?limit=1",
		"locations?limit=1&country_id=de", "locations?limit=1&state_id=by", "locations?limit=1&parent_id=m",
		"locations?limit=1&type=city", "locations?limit=1&version=" + catalogue.Version,
	} {
		checkProblem(t, request(t, h, "GET", "/v1/"+path+"&cursor="+first.Cursor, bearer), 400, "invalid_cursor")
	}
	const next = "/v1/locations?cursor="
	target := next + first.Cursor + "&limit=1"
	checkProblem(t, request(t, h, "GET", target, bearer+"x"), 401, "unauthorized")
	checkProblem(t, request(t, h, "GET", next+"2"+first.Cursor[1:]+"&limit=1", bearer), 400, "invalid_cursor")
	if len(r.queries) != 1 {
		t.Fatal("rejected continuation reached catalogue")
	}
	r.err = errors.New(token)
	checkProblem(t, request(t, h, "GET", target, bearer), 503, "temporary_failure")
	r.err = nil
	r.result = catalogue.Page{Items: []catalogue.Location{{ID: "b"}}}
	for range 2 {
		last := getPage(t, h, target)
		if last.Cursor != "" || len(last.Items) != 1 || last.Items[0].ID != "b" || r.queries[len(r.queries)-1].Offset != 1 {
			t.Fatalf("last: %+v, reads: %+v", last, r.queries)
		}
	}
	r.result.Items = nil
	checkProblem(t, request(t, h, "GET", target, bearer), 400, "invalid_cursor")
}

func TestMaximumQueryCanContinue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &reader{result: catalogue.Page{Items: make([]catalogue.Location, 20), More: true}}
		h := newHandler(t, r)
		path := "/v1/locations?q=" + strings.Repeat("x", 4094)
		first := getPage(t, h, path)
		if len(first.Items) != 20 || first.Cursor == "" {
			t.Fatalf("first: %+v", first)
		}
		next := path + "&cursor=" + first.Cursor
		time.Sleep(15*time.Minute - time.Second)
		r.result = catalogue.Page{Items: []catalogue.Location{{ID: "last"}}}
		if last := getPage(t, h, next); last.Cursor != "" || len(last.Items) != 1 || len(r.queries) != 2 || r.queries[1].Offset != 20 {
			t.Fatalf("last: %+v", last)
		}
		time.Sleep(time.Second)
		checkProblem(t, request(t, h, "GET", next, bearer), 410, "expired_cursor")
	})
}

func TestEncodingFailure(t *testing.T) {
	r := &reader{result: catalogue.Page{Items: []catalogue.Location{{Latitude: new(math.NaN())}}}}
	checkProblem(t, request(t, newHandler(t, r), "GET", "/v1/locations/de", bearer), 503, "temporary_failure")
}

func TestEmptyPage(t *testing.T) {
	w := request(t, newHandler(t, &reader{}), "GET", "/v1/countries?limit=100", bearer)
	var body map[string]json.RawMessage
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil ||
		string(body["items"]) != "[]" || string(body["next_cursor"]) != "null" {
		t.Fatalf("empty page: %d %s", w.Code, w.Body)
	}
}
