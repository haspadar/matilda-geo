package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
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
	return &handler{reader: reader, digest: sha256.Sum256([]byte(token)), cursors: newCursors()}, nil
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
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if !h.authenticated(r.Header.Values("Authorization")) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		failure(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		failure(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	req, err := parseRequest(r.URL)
	if err != nil {
		readError(w, err)
		return
	}
	response, err := h.read(req)
	if err != nil {
		readError(w, err)
		return
	}
	send(w, http.StatusOK, response)
}

type page struct {
	Version       string            `json:"version"`
	ReferenceDate string            `json:"reference_date"`
	Items         []catalogue.Place `json:"items"`
	Complete      bool              `json:"complete"`
	Incomplete    bool              `json:"coverage_incomplete"`
	NextCursor    string            `json:"next_cursor"`
}

type detail struct {
	Version       string           `json:"version"`
	ReferenceDate string           `json:"reference_date"`
	Data          catalogue.Detail `json:"data"`
}

func (h *handler) read(req request) (any, error) {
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
		response.NextCursor = h.cursors.encode(req.binding, end)
	}
	return response, nil
}

func readError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNotFound):
		failure(w, http.StatusNotFound, "not_found")
	case errors.Is(err, catalogue.ErrUnknown):
		failure(w, http.StatusNotFound, "unknown_place")
	case errors.Is(err, catalogue.ErrInvalid):
		failure(w, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, catalogue.ErrCycle):
		failure(w, http.StatusConflict, "hierarchy_cycle")
	case errors.Is(err, errVersion):
		failure(w, http.StatusGone, "version_unavailable")
	case errors.Is(err, errExpired):
		failure(w, http.StatusGone, "expired_cursor")
	case errors.Is(err, errInvalidCursor):
		failure(w, http.StatusBadRequest, "invalid_cursor")
	default:
		failure(w, http.StatusServiceUnavailable, "temporary_failure")
	}
}

func failure(w http.ResponseWriter, status int, code string) {
	send(w, status, map[string]string{"error": code})
}

func send(w http.ResponseWriter, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		status = http.StatusServiceUnavailable
		data = []byte(`{"error":"temporary_failure"}`)
	}
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		// A second response cannot be sent once the headers have been committed.
		return
	}
}
