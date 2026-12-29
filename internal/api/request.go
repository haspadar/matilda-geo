package api

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

var (
	errMethod   = errors.New("unsupported method")
	errNotFound = errors.New("unknown endpoint")
	errVersion  = errors.New("version unavailable")
	language    = regexp.MustCompile(`^[A-Za-z]{2}$`)
)

type request struct {
	query   catalogue.Query
	limit   int
	version string
	cursor  string
	binding string
}

type endpoint struct {
	method, path, operation string
	fields                  []string
}

func routes() []endpoint {
	var all []endpoint
	for _, prefix := range []string{"/v1", "/v2"} {
		all = append(all,
			endpoint{http.MethodGet, prefix + "/countries", "countries", []string{"limit", "cursor"}},
			endpoint{http.MethodGet, prefix + "/search", "search", []string{"q", "role", "country", "ancestor", "date", "limit", "cursor"}},
			endpoint{http.MethodGet, prefix + "/places/{id}", "place", nil},
			endpoint{http.MethodGet, prefix + "/places/{id}/membership", "membership", []string{"level", "date"}},
			endpoint{http.MethodGet, prefix + "/places/{id}/descendants", "descendants", []string{"depth", "date", "limit", "cursor"}},
		)
	}
	return append(all, endpoint{http.MethodGet, "/v2/places/{id}/export", "export", []string{"scope", "role"}})
}

func (e endpoint) match(path string) (string, bool) {
	prefix, suffix, hasID := strings.Cut(e.path, "{id}")
	if !hasID {
		return "", path == e.path
	}
	rest, ok := strings.CutPrefix(path, prefix)
	if !ok {
		return "", false
	}
	id, ok := strings.CutSuffix(rest, suffix)
	return id, ok && !strings.Contains(id, "/")
}

func (h *handler) parseRequest(method string, u *url.URL) (request, error) {
	supported := false
	for _, route := range h.routes {
		if route.method != method {
			continue
		}
		supported = true
		if id, ok := route.match(u.Path); ok {
			return route.parse(u, id)
		}
	}
	if !supported {
		return request{}, errMethod
	}
	return request{}, errNotFound
}

func (e endpoint) parse(u *url.URL, id string) (request, error) {
	if !utf8.ValidString(u.Path) || strings.Contains(strings.ToLower(u.RawPath), "%2f") {
		return request{}, catalogue.ErrInvalid
	}
	values, err := e.parameters(u.RawQuery)
	if err != nil {
		return request{}, err
	}
	query := catalogue.Query{
		Operation: e.operation, ID: id, Lang: strings.ToLower(values.Get("lang")), Date: values.Get("date"),
		Level: values.Get("level"), Q: values.Get("q"), Role: values.Get("role"), Country: values.Get("country"),
		Ancestor: values.Get("ancestor"), Scope: values.Get("scope"),
	}
	if values.Has("depth") {
		query.Depth, err = positive(values.Get("depth"))
		if err != nil {
			return request{}, err
		}
	}
	limit := 20
	if values.Has("limit") {
		limit, err = positive(values.Get("limit"))
		if err != nil || limit > 100 {
			return request{}, catalogue.ErrInvalid
		}
	}
	cursor := values.Get("cursor")
	values.Del("cursor")
	return request{
		query: query, limit: limit, cursor: cursor, version: values.Get("version"),
		binding: u.Path + "?" + values.Encode(),
	}, nil
}

func (e endpoint) parameters(raw string) (url.Values, error) {
	if len(raw) > 4608 {
		return nil, catalogue.ErrInvalid
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return nil, catalogue.ErrInvalid
	}
	if !values.Has("cursor") && len(raw) > 4096 {
		return nil, catalogue.ErrInvalid
	}
	// Existing routes report oversized cursors before validating allowed fields.
	if e.operation != "export" && len(values.Get("cursor")) > 512 {
		return nil, errInvalidCursor
	}
	if !validFields(values, e.fields) {
		return nil, catalogue.ErrInvalid
	}
	if values.Has("lang") && !language.MatchString(values.Get("lang")) {
		return nil, catalogue.ErrInvalid
	}
	return values, nil
}

func validFields(values url.Values, fields []string) bool {
	for key, list := range values {
		if key != "version" && key != "lang" && !slices.Contains(fields, key) {
			return false
		}
		if len(list) != 1 || !utf8.ValidString(list[0]) || strings.TrimSpace(list[0]) == "" {
			return false
		}
	}
	return true
}

func positive(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || value[0] == '+' {
		return 0, catalogue.ErrInvalid
	}
	return n, nil
}
