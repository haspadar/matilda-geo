package api_test

import (
	"encoding/json"
	"errors"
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
	queries []catalogue.Query
	result  catalogue.Result
	err     error
}

func (r *reader) Read(query catalogue.Query) (catalogue.Result, error) {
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
	if strings.HasPrefix(req.URL.Path, "/v2/") && w.Code >= 400 {
		media = "application/problem+json"
	}
	if w.Header().Get("Content-Type") != media || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("headers: %v", w.Header())
	}
	return w
}

func checkError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body map[string]string
	if w.Code != status || json.Unmarshal(w.Body.Bytes(), &body) != nil || len(body) != 1 || body["error"] != code {
		t.Fatalf("want %d %q, got %d %s", status, code, w.Code, w.Body)
	}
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
		checkError(t, w, 401, "unauthorized")
		if w.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Fatal("missing challenge")
		}
	}
	w := request(t, h, "HEAD", "/v1/countries", bearer)
	checkError(t, w, 405, "method_not_allowed")
	if w.Header().Get("Allow") != "GET" {
		t.Fatal("missing Allow")
	}
	for _, path := range []string{"/v1/places/p001/other", "/countries", "/v3/countries",
		"/v1/places/p001/export", "/places/p001/export", "/v3/places/p001/export"} {
		checkError(t, request(t, h, "GET", path, bearer), 404, "not_found")
	}
	if len(r.queries) != 0 {
		t.Fatal("unexpected catalogue read")
	}
}

func TestV2Dispatch(t *testing.T) {
	r := &reader{}
	h := newHandler(t, r)
	const path = "/v2/countries?limit=0"
	w := request(t, h, "POST", path)
	checkProblem(t, w, 401, "unauthorized")
	if w.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Fatal("missing challenge")
	}
	w = request(t, h, "POST", path, bearer)
	checkProblem(t, w, 405, "method_not_allowed")
	if w.Header().Get("Allow") != "GET" {
		t.Fatal("missing Allow")
	}
	checkProblem(t, request(t, h, "GET", "/v2/unknown", bearer), 404, "not_found")
	checkProblem(t, request(t, h, "GET", path, bearer), 400, "invalid_request")
	checkProblem(t, request(t, h, "GET", "/v2/countries?limit=101", bearer), 400, "invalid_request")
	if len(r.queries) != 0 {
		t.Fatal("unexpected catalogue read")
	}
}

func TestReadRoutes(t *testing.T) {
	for _, tc := range []struct {
		path   string
		query  catalogue.Query
		detail bool
	}{
		{"/countries?version=" + catalogue.Version + "&limit=100", catalogue.Query{Operation: "countries"}, false},
		{"/places/p005?lang=EN", catalogue.Query{Operation: "place", ID: "p005", Lang: "en"}, true},
		{"/places/p009/membership?level=country&date=2026-01-01",
			catalogue.Query{Operation: "membership", ID: "p009", Level: "country", Date: "2026-01-01"}, true},
		{"/places/p001/descendants?date=2026-01-01&depth=1",
			catalogue.Query{Operation: "descendants", ID: "p001", Date: "2026-01-01", Depth: 1}, false},
		{"/search?q=M%C3%BC&lang=ru&country=p001&role=settlement&ancestor=p002&date=2026-01-01",
			catalogue.Query{Operation: "search", Q: "Mü", Lang: "ru", Country: "p001",
				Role: "settlement", Ancestor: "p002", Date: "2026-01-01"}, false},
	} {
		t.Run(tc.query.Operation, func(t *testing.T) {
			r := &reader{}
			if tc.query.Operation == "membership" {
				r.result.Detail = catalogue.Membership{ID: tc.query.ID}
			} else if tc.detail {
				r.result.Detail = catalogue.Card{Place: catalogue.Place{ID: tc.query.ID}}
			}
			w := request(t, newHandler(t, r), "GET", "/v1"+tc.path, "bearer "+token)
			if len(r.queries) != 1 || r.queries[0] != tc.query {
				t.Fatalf("requests: %+v", r.queries)
			}
			checkEnvelope(t, w, tc.detail, tc.query.ID)
		})
	}
}

func checkEnvelope(t *testing.T, w *httptest.ResponseRecorder, detail bool, id string) {
	t.Helper()
	var body map[string]json.RawMessage
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil ||
		string(body["version"]) != `"de-demo-1"` || string(body["reference_date"]) != `"2026-12-03"` {
		t.Fatalf("response: %d %s", w.Code, w.Body)
	}
	if detail {
		var data struct {
			ID string `json:"id"`
		}
		if len(body) != 3 || json.Unmarshal(body["data"], &data) != nil || data.ID != id {
			t.Fatalf("detail: %s", w.Body)
		}
		return
	}
	if len(body) != 6 || string(body["items"]) != "[]" || string(body["complete"]) != "true" ||
		string(body["coverage_incomplete"]) != "false" || string(body["next_cursor"]) != `""` {
		t.Fatalf("empty page: %s", w.Body)
	}
}

func TestRejectedParameters(t *testing.T) {
	r := &reader{}
	h := newHandler(t, r)
	for _, path := range []string{
		"search?q=%zz", "search?q=%FF", "search?q=%E3%80%80", "search?q=x&q=y", "search?q=x&country=",
		"search?q=x;lang=de", "search?q=x&extra=y", "search?q=" + strings.Repeat("a", 4095),
		"search?cursor=x&q=" + strings.Repeat("b", 4600), "countries?lang=é", "countries?lang=a1",
		"countries?limit=0", "countries?limit=101", "countries?limit=%2B1", "countries?limit=1.5",
		"places/p001?limit=2", "places/p001%2fmembership", "places/p001/descendants?depth=-1",
		"places/p001/descendants?depth=0", "places/p001/descendants?depth=9223372036854775808",
	} {
		w := request(t, h, "GET", "/v1/"+path, bearer)
		checkError(t, w, 400, "invalid_request")
	}
	checkError(t, request(t, h, "GET", "/v1/countries?version=old", bearer), 410, "version_unavailable")
	longCursor := "?cursor=" + strings.Repeat("x", 513)
	checkProblem(t, request(t, h, "GET", "/v2/places/p004/export"+longCursor, bearer), 400, "invalid_request")
	checkProblem(t, request(t, h, "GET", "/v2/places/p004"+longCursor, bearer), 400, "invalid_cursor")
	for _, cursor := range []string{"bad", "1.2.x", strings.Repeat("x", 513)} {
		checkError(t, request(t, h, "GET", "/v1/countries?cursor="+cursor, bearer), 400, "invalid_cursor")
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
		{catalogue.ErrUnknown, 404, "unknown_place"},
		{catalogue.ErrInvalid, 400, "invalid_request"},
		{catalogue.ErrCycle, 409, "hierarchy_cycle"},
		{errors.New(token), 503, "temporary_failure"},
		{nil, 503, "temporary_failure"},
	} {
		r := &reader{err: tc.err}
		checkError(t, request(t, newHandler(t, r), "GET", "/v1/places/p001", bearer), tc.status, tc.code)
	}
}

type page struct {
	Items      []catalogue.Place `json:"items"`
	Complete   bool              `json:"complete"`
	Incomplete bool              `json:"coverage_incomplete"`
	Cursor     string            `json:"next_cursor"`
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
	r := &reader{result: catalogue.Result{Items: []catalogue.Place{{ID: "a"}, {ID: "b"}}, Incomplete: true}}
	h := newHandler(t, r)
	first := getPage(t, h, "/v1/search?q=m&limit=1")
	if first.Complete || !first.Incomplete || first.Cursor == "" || len(first.Items) != 1 || first.Items[0].ID != "a" {
		t.Fatalf("first: %+v", first)
	}
	for _, path := range []string{
		"search?q=k&limit=1", "search?q=m&limit=2", "search?q=m&limit=1&lang=en", "countries?limit=1",
		"search?q=m&limit=1&country=p001", "search?q=m&limit=1&ancestor=p002",
		"search?q=m&limit=1&role=settlement", "search?q=m&limit=1&date=2026-01-01",
	} {
		checkError(t, request(t, h, "GET", "/v1/"+path+"&cursor="+first.Cursor, bearer), 400, "invalid_cursor")
	}
	const next = "/v1/search?limit=1&q=m&cursor="
	checkError(t, request(t, newHandler(t, r), "GET", next+first.Cursor, bearer), 400, "invalid_cursor")
	checkError(t, request(t, h, "GET", next+"2"+first.Cursor[1:], bearer), 400, "invalid_cursor")
	if len(r.queries) != 1 {
		t.Fatal("cursor rejected after reading catalogue")
	}
	r.err = errors.New("catalogue temporarily unavailable")
	checkError(t, request(t, h, "GET", next+first.Cursor, bearer), 503, "temporary_failure")
	r.err = nil
	for range 2 {
		last := getPage(t, h, next+first.Cursor)
		if !last.Complete || !last.Incomplete || last.Cursor != "" || len(last.Items) != 1 || last.Items[0].ID != "b" {
			t.Fatalf("final after retry: %+v", last)
		}
	}
}

func TestMaximumQueryCanContinue(t *testing.T) {
	for _, tc := range []struct {
		version string
		check   func(*testing.T, *httptest.ResponseRecorder, int, string)
	}{
		{"v1", checkError},
		{"v2", checkProblem},
	} {
		t.Run(tc.version, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r := &reader{result: catalogue.Result{Items: make([]catalogue.Place, 21)}}
				h := newHandler(t, r)
				path := "/" + tc.version + "/search?q=" + strings.Repeat("x", 4094)
				first := getPage(t, h, path)
				if first.Complete || len(first.Items) != 20 || first.Cursor == "" {
					t.Fatalf("first: %+v", first)
				}
				next := path + "&cursor=" + first.Cursor
				time.Sleep(15*time.Minute - time.Second)
				if last := getPage(t, h, next); !last.Complete || len(last.Items) != 1 {
					t.Fatalf("final: %+v", last)
				}
				time.Sleep(time.Second)
				tc.check(t, request(t, h, "GET", next, bearer), 410, "expired_cursor")
				restarted := getPage(t, h, path)
				if restarted.Complete || len(restarted.Items) != 20 || restarted.Cursor == "" {
					t.Fatalf("restart after expiration: %+v", restarted)
				}
			})
		})
	}
}

type failingDetail struct{ catalogue.Card }

func (failingDetail) MarshalJSON() ([]byte, error) { return nil, errors.New(token) }

func TestEncodingFailure(t *testing.T) {
	r := &reader{result: catalogue.Result{Detail: failingDetail{}}}
	h := newHandler(t, r)
	checkError(t, request(t, h, "GET", "/v1/places/p001", bearer), 503, "temporary_failure")
	checkProblem(t, request(t, h, "GET", "/v2/places/p001", bearer), 503, "temporary_failure")
}

func TestV2Continuation(t *testing.T) {
	r := &reader{result: catalogue.Result{Items: []catalogue.Place{{ID: "a"}, {ID: "b"}}, Incomplete: true}}
	h := newHandler(t, r)
	const path = "/search?q=m&limit=1"
	first := getPage(t, h, "/v2"+path)
	if first.Complete || first.Cursor == "" || len(first.Items) != 1 || first.Items[0].ID != "a" {
		t.Fatalf("first: %+v", first)
	}
	legacy := getPage(t, h, "/v1"+path)
	const next = path + "&cursor="
	checkError(t, request(t, h, "GET", "/v1"+next+first.Cursor, bearer), 400, "invalid_cursor")
	checkProblem(t, request(t, h, "GET", "/v2"+next+legacy.Cursor, bearer), 400, "invalid_cursor")
	url := "/v2" + next + first.Cursor
	checkProblem(t, request(t, h, "GET", url, bearer+"x"), 401, "unauthorized")
	if len(r.queries) != 2 {
		t.Fatal("rejected continuation reached catalogue")
	}
	r.err = errors.New(token)
	checkProblem(t, request(t, h, "GET", url, bearer), 503, "temporary_failure")
	r.err = nil
	w := request(t, h, "GET", url, bearer)
	var last struct {
		page
		NextCursor json.RawMessage `json:"next_cursor"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &last) != nil || !last.Complete || !last.Incomplete ||
		string(last.NextCursor) != "null" || len(last.Items) != 1 || last.Items[0].ID != "b" {
		t.Fatalf("last: %d %s", w.Code, w.Body)
	}
	r.result.Items = r.result.Items[:1]
	checkProblem(t, request(t, h, "GET", url, bearer), 400, "invalid_cursor")
}

func TestV2EmptyPage(t *testing.T) {
	w := request(t, newHandler(t, &reader{}), "GET", "/v2/countries?limit=100", bearer)
	var body map[string]json.RawMessage
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil ||
		string(body["items"]) != "[]" || string(body["next_cursor"]) != "null" || string(body["complete"]) != "true" {
		t.Fatalf("empty page: %d %s", w.Code, w.Body)
	}
}
