package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

type Reader interface {
	Read(catalogue.Query) (catalogue.Result, error)
}

type handler struct {
	routes  []endpoint
	reader  Reader
	digest  [sha256.Size]byte
	cursors cursors
}

var tokenFormat = regexp.MustCompile(`^[a-zA-Z0-9]{32,128}$`)

func New(reader Reader, token string) (http.Handler, error) {
	if !tokenFormat.MatchString(token) {
		return nil, errors.New("invalid bearer token configuration")
	}
	if reader == nil {
		return nil, errors.New("missing catalogue reader")
	}
	return &handler{routes: routes(), reader: reader, digest: sha256.Sum256([]byte(token)), cursors: newCursors()}, nil
}

func (h *handler) authenticated(headers []string) bool {
	if len(headers) != 1 {
		return false
	}
	scheme, token, ok := strings.Cut(headers[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	digest := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(digest[:], h.digest[:]) == 1
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	v2 := r.URL.Path == "/v2" || strings.HasPrefix(r.URL.Path, "/v2/")
	out := responseWriter{w: w, v2: v2}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if !h.authenticated(r.Header.Values("Authorization")) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		out.failure(http.StatusUnauthorized, "unauthorized")
		return
	}
	req, err := h.parseRequest(r.Method, r.URL)
	if err != nil {
		out.readError(err)
		return
	}
	response, err := h.read(req, v2)
	if err != nil {
		out.readError(err)
		return
	}
	out.send(http.StatusOK, response)
}

type page struct {
	Version       string            `json:"version"`
	ReferenceDate string            `json:"reference_date"`
	Items         []catalogue.Place `json:"items"`
	Complete      bool              `json:"complete"`
	Incomplete    bool              `json:"coverage_incomplete"`
	NextCursor    *string           `json:"next_cursor"`
}

type detail struct {
	Version       string           `json:"version"`
	ReferenceDate string           `json:"reference_date"`
	Data          catalogue.Detail `json:"data"`
}

func (h *handler) read(req request, v2 bool) (any, error) {
	offset := 0
	if req.cursor != "" {
		start, err := h.cursors.decode(req.cursor, req.binding)
		if err != nil {
			return nil, err
		}
		offset = start
	}
	result, err := h.reader.Read(req.query)
	if err != nil {
		return nil, err
	}
	if req.query.Operation == "place" || req.query.Operation == "membership" {
		if result.Detail == nil {
			return nil, errors.New("missing catalogue detail")
		}
		return detail{Version: catalogue.Version, ReferenceDate: catalogue.ReferenceDate, Data: result.Detail}, nil
	}
	if offset < 0 || (offset != 0 && offset >= len(result.Items)) {
		return nil, errInvalidCursor
	}
	end := offset + min(req.limit, len(result.Items)-offset)
	response := page{
		Version: catalogue.Version, ReferenceDate: catalogue.ReferenceDate,
		Items: result.Items[offset:end], Complete: end == len(result.Items), Incomplete: result.Incomplete,
	}
	if response.Items == nil {
		response.Items = []catalogue.Place{}
	}
	if !response.Complete {
		response.NextCursor = new(h.cursors.encode(req.binding, end))
	} else if !v2 {
		response.NextCursor = new(string)
	}
	return response, nil
}
