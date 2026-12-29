package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCheckCatalogue(t *testing.T) {
	const selected = "selected"
	token := strings.Repeat("test", 8)
	valid := fmt.Sprintf(`{"version":%q,"items":[{"id":"p001"}]}`, selected)
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		healthy bool
	}{
		{"ready", 200, valid, true},
		{"unavailable", 503, valid, false},
		{"redirect", 302, valid, false},
		{"unexpected version", 200, `{"version":"old","items":[{"id":"p001"}]}`, false},
		{"empty page", 200, fmt.Sprintf(`{"version":%q,"items":[]}`, selected), false},
		{"truncated transfer", 200, valid, false},
		{"missing country", 200, fmt.Sprintf(`{"version":%q,"items":[null]}`, selected), false},
		{"invalid suffix", 200, valid + token, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			port := serveProbe(t, token, tc.name, tc.status, tc.body)
			err := (options{port: port}).checkCatalogue(t.Context(), token, selected)
			if (err == nil) != tc.healthy || (err != nil && strings.Contains(err.Error(), token)) {
				t.Fatal("incorrect health result or disclosed credentials")
			}
		})
	}
}

func TestCheckCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := (options{}).checkCatalogue(ctx, strings.Repeat("x", 32), "selected"); !errors.Is(err, context.Canceled) {
		t.Fatal("probe did not propagate cancellation")
	}
}

func TestCheckRequiresToken(t *testing.T) {
	if err := (options{}).checkSelected(t.Context(), ""); err == nil || !strings.Contains(err.Error(), "missing bearer token") {
		t.Fatal("expected a configuration error before connecting")
	}
}

func serveProbe(t *testing.T, token, name string, status int, body string) int {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.RequestURI != "/v1/countries" || r.Header.Get("Authorization") != "Bearer "+token {
			t.Error("unexpected request or credentials")
		}
		if name == "truncated transfer" {
			w.Header().Set("Content-Length", "1000")
		}
		if status == http.StatusFound {
			w.Header().Set("Location", "/redirected")
		}
		w.WriteHeader(status)
		if _, err := io.WriteString(w, body); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	addr, ok := server.Listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatal("expected a TCP listener")
	}
	return addr.Port
}

func TestDemoProbe(t *testing.T) {
	opts, err := parseOptions([]string{"-demo", "-check", "-port=9090"}, storeEnv(""))
	if err != nil || !opts.check {
		t.Fatalf("expected a demo probe: %v", err)
	}
	req, err := opts.checkRequest(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodGet || req.URL.String() != "http://127.0.0.1:9090/v1/countries" || req.Header.Values("Authorization") != nil {
		t.Fatal("expected an anonymous loopback request")
	}
}
