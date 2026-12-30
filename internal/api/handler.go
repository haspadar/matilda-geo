package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/sample"
)

type Reader interface {
	Browse(catalogue.Filter) (catalogue.Page, error)
}

type snapshot struct {
	reader               Reader
	version, attribution string
}

type handler struct {
	routes  []endpoint
	current func() snapshot
	demo    bool
	digest  [sha256.Size]byte
	cursors cursors
}

var tokenFormat = regexp.MustCompile(`^[a-zA-Z0-9]{32,128}$`)

// NewDemo serves anonymous reads exclusively from the embedded German sample.
func NewDemo() (http.Handler, error) {
	data, err := sample.Germany()
	if err != nil {
		return nil, err
	}
	fixed := catalogueSnapshot(data)
	return &handler{
		routes: routes(), current: func() snapshot { return fixed }, demo: true, cursors: newCursors(),
	}, nil
}

func catalogueSnapshot(data *catalogue.Catalogue) snapshot {
	return snapshot{data, data.Version(), data.Attribution()}
}

func New(reader Reader, token string) (http.Handler, error) {
	if reader == nil {
		return nil, errors.New("missing catalogue reader")
	}
	if data, ok := reader.(*catalogue.Catalogue); ok {
		if data == nil {
			return nil, errors.New("missing catalogue reader")
		}
		return NewLive(func() *catalogue.Catalogue { return data }, token)
	}
	return newHandler(func() snapshot { return snapshot{reader, catalogue.Version, ""} }, token)
}

// NewLive selects one immutable release per authenticated request.
func NewLive(current func() *catalogue.Catalogue, token string) (http.Handler, error) {
	if current == nil {
		return nil, errors.New("missing catalogue source")
	}
	return newHandler(func() snapshot {
		data := current()
		if data == nil {
			return snapshot{}
		}
		return catalogueSnapshot(data)
	}, token)
}

func newHandler(current func() snapshot, token string) (http.Handler, error) {
	if !tokenFormat.MatchString(token) {
		return nil, errors.New("invalid bearer token configuration")
	}
	return &handler{routes: routes(), current: current, digest: sha256.Sum256([]byte(token)), cursors: newCursors()}, nil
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
	out := responseWriter{w: w}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if !h.demo && !h.authenticated(r.Header.Values("Authorization")) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		out.failure(http.StatusUnauthorized, "unauthorized")
		return
	}
	req, err := h.parseRequest(r.Method, r.URL)
	if err != nil {
		out.readError(err)
		return
	}
	data := h.current()
	response, err := h.read(req, data)
	if err != nil {
		out.readError(err)
		return
	}
	if data.attribution != "" {
		w.Header().Set("Catalogue-Attribution", data.attribution)
	}
	out.send(http.StatusOK, response)
}

type page struct {
	Version    string               `json:"version"`
	Items      []catalogue.Location `json:"items"`
	NextCursor *string              `json:"next_cursor"`
}

type detail struct {
	Version string             `json:"version"`
	Data    catalogue.Location `json:"data"`
}

func (h *handler) read(req request, data snapshot) (any, error) {
	if data.reader == nil {
		return nil, errors.New("no active catalogue")
	}
	offset, err := h.cursors.start(req, data.version)
	if err != nil {
		return nil, err
	}
	req.filter.Offset = offset
	result, err := data.reader.Browse(req.filter)
	if err != nil {
		return nil, err
	}
	if req.filter.ID != "" {
		if len(result.Items) != 1 {
			return nil, errors.New("missing catalogue detail")
		}
		return detail{Version: data.version, Data: result.Items[0]}, nil
	}
	if offset != 0 && len(result.Items) == 0 {
		return nil, errInvalidCursor
	}
	if result.Items == nil {
		result.Items = []catalogue.Location{}
	}
	response := page{Version: data.version, Items: result.Items}
	if result.More {
		response.NextCursor = new(h.cursors.encode(req.binding, data.version, offset+len(result.Items)))
	}
	return response, nil
}
