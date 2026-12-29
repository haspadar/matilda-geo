package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

type responseWriter struct {
	w  http.ResponseWriter
	v2 bool
}

func (out responseWriter) readError(err error) {
	switch {
	case errors.Is(err, errMethod):
		out.w.Header().Set("Allow", http.MethodGet)
		out.failure(http.StatusMethodNotAllowed, "method_not_allowed")
	case errors.Is(err, errNotFound):
		out.failure(http.StatusNotFound, "not_found")
	case errors.Is(err, catalogue.ErrUnknown):
		out.failure(http.StatusNotFound, "unknown_place")
	case errors.Is(err, catalogue.ErrInvalid):
		out.failure(http.StatusBadRequest, "invalid_request")
	case errors.Is(err, catalogue.ErrCycle):
		out.failure(http.StatusConflict, "hierarchy_cycle")
	case errors.Is(err, errVersion):
		out.failure(http.StatusGone, "version_unavailable")
	case errors.Is(err, errExpired):
		out.failure(http.StatusGone, "expired_cursor")
	case errors.Is(err, errInvalidCursor):
		out.failure(http.StatusBadRequest, "invalid_cursor")
	default:
		out.failure(http.StatusServiceUnavailable, "temporary_failure")
	}
}

type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Code   string `json:"code"`
}

func (out responseWriter) failure(status int, code string) {
	var body any = map[string]string{"error": code}
	if out.v2 {
		out.w.Header().Set("Content-Type", "application/problem+json")
		body = problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Code: code}
	}
	out.send(status, body)
}

func (out responseWriter) send(status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		status = http.StatusServiceUnavailable
		if out.v2 {
			out.w.Header().Set("Content-Type", "application/problem+json")
			data = []byte(`{"type":"about:blank","title":"Service Unavailable","status":503,"code":"temporary_failure"}`)
		} else {
			data = []byte(`{"error":"temporary_failure"}`)
		}
	}
	out.w.WriteHeader(status)
	if _, err := out.w.Write(data); err != nil {
		// A second response cannot be sent once the headers have been committed.
		return
	}
}
