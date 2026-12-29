package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestPortSelection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		env   map[string]string
		args  []string
		port  int
		check bool
	}{
		{"local default", nil, nil, 8080, false},
		{"empty", map[string]string{"MATILDA_GEO_PORT": ""}, nil, 0, false},
		{"service", map[string]string{"MATILDA_GEO_PORT": "1"}, nil, 1, false},
		{"probe", map[string]string{"MATILDA_GEO_PORT": "65535"}, []string{"-check"}, 65535, true},
		{"explicit override", map[string]string{"MATILDA_GEO_PORT": "9000"}, []string{"-port", "8081"}, 8081, false},
		{"zero", map[string]string{"MATILDA_GEO_PORT": "0"}, nil, 0, false},
		{"overflow", map[string]string{"MATILDA_GEO_PORT": "65536"}, []string{"-check"}, 0, false},
		{"malformed", map[string]string{"MATILDA_GEO_PORT": "80/tcp"}, nil, 0, false},
		{"invalid override", map[string]string{"MATILDA_GEO_PORT": "9000"}, []string{"-port=0"}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			port, check, err := parseOptions(tc.args, func(key string) (string, bool) {
				value, ok := tc.env[key]
				return value, ok
			})
			if (err != nil) != (tc.port == 0) || port != tc.port || check != tc.check {
				t.Fatalf("got port %d, check %t, error %v", port, check, err)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	if _, _, err := parseOptions([]string{"-help"}, func(string) (string, bool) { return "", false }); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected help, got %v", err)
	}
}

type watchedListener struct {
	net.Listener
	closed chan struct{}
}

func (l watchedListener) Close() error {
	err := l.Listener.Close()
	close(l.closed)
	return err
}

func TestShutdownDrainsActiveRead(t *testing.T) {
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listener := watchedListener{socket, make(chan struct{})}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			return
		case <-release:
			if _, err := io.WriteString(w, "finished"); err != nil {
				t.Error(err)
			}
		}
	})
	done := make(chan error, 1)
	go func() { done <- serve(ctx, listener, handler) }()
	result := make(chan string, 1)
	go func() { result <- fetch("http://" + listener.Addr().String()) }()
	await(t, started)
	stop()
	await(t, listener.closed)
	select {
	case err := <-done:
		t.Fatalf("server exited before handler finished: %v", err)
	default:
	}
	select {
	case release <- struct{}{}:
	case body := <-result:
		t.Fatalf("read interrupted: %s", body)
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not resume")
	}
	if got := <-result; got != "finished" {
		t.Fatalf("response: %q", got)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("server did not stop")
	}
}

func await(t *testing.T, event <-chan struct{}) {
	t.Helper()
	select {
	case <-event:
	case <-time.After(3 * time.Second):
		t.Fatal("server event timed out")
	}
}

func fetch(url string) string {
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(url)
	if err != nil {
		return err.Error()
	}
	body, err := io.ReadAll(response.Body)
	if closeErr := response.Body.Close(); closeErr != nil {
		return closeErr.Error()
	}
	if err != nil {
		return err.Error()
	}
	return string(body)
}
