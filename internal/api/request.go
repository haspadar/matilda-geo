package api

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

var (
	errNotFound = errors.New("unknown endpoint")
	errVersion  = errors.New("version unavailable")
	language    = regexp.MustCompile(`^[A-Za-z]{2}$`)
)

type request struct {
	query   catalogue.Query
	limit   int
	cursor  string
	binding string
}

func route(path string) (string, string, []string) {
	switch path {
	case "/v1/countries":
		return "countries", "", []string{"limit", "cursor"}
	case "/v1/search":
		return "search", "", []string{"q", "role", "country", "ancestor", "date", "limit", "cursor"}
	}
	places, ok := strings.CutPrefix(path, "/v1/places/")
	if !ok {
		return "", "", nil
	}
	id, action, nested := strings.Cut(places, "/")
	switch {
	case !nested:
		return "place", id, nil
	case action == "membership":
		return "membership", id, []string{"level", "date"}
	case action == "descendants":
		return "descendants", id, []string{"depth", "date", "limit", "cursor"}
	default:
		return "", "", nil
	}
}

func parseRequest(u *url.URL) (request, error) {
	operation, id, fields := route(u.Path)
	if operation == "" {
		return request{}, errNotFound
	}
	if !utf8.ValidString(u.Path) || strings.Contains(strings.ToLower(u.RawPath), "%2f") {
		return request{}, catalogue.ErrInvalid
	}
	values, err := parameters(u.RawQuery, fields)
	if err != nil {
		return request{}, err
	}
	query := catalogue.Query{
		Operation: operation, ID: id, Lang: strings.ToLower(values.Get("lang")), Date: values.Get("date"),
		Level: values.Get("level"), Q: values.Get("q"), Role: values.Get("role"), Country: values.Get("country"),
		Ancestor: values.Get("ancestor"),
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
	return request{query: query, limit: limit, cursor: cursor, binding: u.Path + "?" + values.Encode()}, nil
}

func parameters(raw string, fields []string) (url.Values, error) {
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
	if len(values.Get("cursor")) > 512 {
		return nil, errInvalidCursor
	}
	if !validFields(values, fields) {
		return nil, catalogue.ErrInvalid
	}
	if values.Has("lang") && !language.MatchString(values.Get("lang")) {
		return nil, catalogue.ErrInvalid
	}
	if values.Has("version") && values.Get("version") != catalogue.Version {
		return nil, errVersion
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
