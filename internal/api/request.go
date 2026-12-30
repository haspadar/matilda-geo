package api

import (
	"errors"
	"net/http"
	"net/url"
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
)

type request struct {
	filter  catalogue.Filter
	version string
	cursor  string
	binding string
}

type endpoint struct {
	method, path string
	fields       []string
}

func routes() []endpoint {
	return []endpoint{
		{http.MethodGet, "/v1/countries", []string{"limit", "cursor"}},
		{http.MethodGet, "/v1/locations", []string{"q", "country_id", "state_id", "parent_id", "type", "limit", "cursor"}},
		{http.MethodGet, "/v1/locations/{id}", nil},
	}
}

func (e endpoint) match(path string) (string, bool) {
	prefix, hasID := strings.CutSuffix(e.path, "{id}")
	if !hasID {
		return "", path == e.path
	}
	id, ok := strings.CutPrefix(path, prefix)
	return id, ok && id != "" && !strings.Contains(id, "/")
}

func (h *handler) parseRequest(method string, u *url.URL) (request, error) {
	for _, route := range h.routes {
		if id, ok := route.match(u.Path); ok {
			if route.method != method {
				return request{}, errMethod
			}
			return route.parse(u, id)
		}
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
	filter := catalogue.Filter{
		ID: id, Lang: values.Get("lang"), Q: values.Get("q"),
		Type: values.Get("type"), CountryID: values.Get("country_id"), StateID: values.Get("state_id"), ParentID: values.Get("parent_id"),
		Limit: 20,
	}
	if e.path == "/v1/countries" {
		filter.Type = "country"
	}
	if id != "" {
		filter.Limit = 1
	}
	if values.Has("limit") {
		filter.Limit, err = strconv.Atoi(values.Get("limit"))
		if err != nil || filter.Limit < 1 || filter.Limit > 100 || strings.HasPrefix(values.Get("limit"), "+") {
			return request{}, catalogue.ErrInvalid
		}
	}
	cursor := values.Get("cursor")
	values.Del("cursor")
	return request{
		filter: filter, cursor: cursor, version: values.Get("version"),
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
	if !validFields(values, e.fields) {
		return nil, catalogue.ErrInvalid
	}
	if len(values.Get("cursor")) > 512 {
		return nil, errInvalidCursor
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
