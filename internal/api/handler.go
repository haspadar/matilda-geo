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
	Read(catalogue.Query) (catalogue.Result, error)
}

type snapshot struct {
	reader                              Reader
	version, referenceDate, attribution string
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
	return snapshot{data, data.Version(), data.ReferenceDate(), data.Attribution()}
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
	return newHandler(func() snapshot { return snapshot{reader, catalogue.Version, catalogue.ReferenceDate, ""} }, token)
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
	v2 := r.URL.Path == "/v2" || strings.HasPrefix(r.URL.Path, "/v2/")
	out := responseWriter{w: w, v2: v2}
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
	response, err := h.read(req, v2, data)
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
	Version       string            `json:"version"`
	ReferenceDate string            `json:"reference_date"`
	Items         []catalogue.Place `json:"items"`
	Complete      bool              `json:"complete"`
	Incomplete    bool              `json:"coverage_incomplete"`
	NextCursor    *string           `json:"next_cursor"`
}

type placeExport struct {
	Attribution   string            `json:"attribution,omitempty"`
	Version       string            `json:"version"`
	ReferenceDate string            `json:"reference_date"`
	RootID        string            `json:"root_id"`
	Incomplete    bool              `json:"coverage_incomplete"`
	Items         []catalogue.Place `json:"items"`
}

type detail struct {
	Version       string           `json:"version"`
	ReferenceDate string           `json:"reference_date"`
	Data          catalogue.Detail `json:"data"`
}

func (h *handler) read(req request, v2 bool, data snapshot) (any, error) {
	if data.reader == nil {
		return nil, errors.New("no active catalogue")
	}
	offset, err := h.cursors.start(req, data.version)
	if err != nil {
		return nil, err
	}
	result, err := data.reader.Read(req.query)
	if err != nil {
		return nil, err
	}
	if req.query.Operation == "place" || req.query.Operation == "membership" {
		if result.Detail == nil {
			return nil, errors.New("missing catalogue detail")
		}
		return detail{Version: data.version, ReferenceDate: data.referenceDate, Data: result.Detail}, nil
	}
	if result.Items == nil {
		result.Items = []catalogue.Place{}
	}
	if req.query.Operation == "export" {
		return placeExport{
			Version: data.version, ReferenceDate: data.referenceDate, RootID: req.query.ID,
			Attribution: data.attribution, Incomplete: result.Incomplete, Items: result.Items,
		}, nil
	}
	return h.paginate(req, v2, data, result, offset)
}

func (h *handler) paginate(req request, v2 bool, data snapshot, result catalogue.Result, offset int) (page, error) {
	if offset < 0 || (offset != 0 && offset >= len(result.Items)) {
		return page{}, errInvalidCursor
	}
	end := offset + min(req.limit, len(result.Items)-offset)
	response := page{
		Version: data.version, ReferenceDate: data.referenceDate,
		Items: result.Items[offset:end], Complete: end == len(result.Items), Incomplete: result.Incomplete,
	}
	if !response.Complete {
		response.NextCursor = new(h.cursors.encode(req.binding, data.version, end))
	} else if !v2 {
		response.NextCursor = new(string)
	}
	return response, nil
}
