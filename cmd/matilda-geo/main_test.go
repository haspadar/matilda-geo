package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"syscall"
	"testing"
	"time"
)

type watchedListener struct {
	net.Listener
	closed chan struct{}
}

func (l watchedListener) Close() error {
	err := l.Listener.Close()
	close(l.closed)
	return err
}

func TestFailedReloadAndShutdownPreserveActiveRead(t *testing.T) {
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
	reload := make(chan os.Signal, 1)
	attempted := make(chan struct{})
	load := func() error {
		close(attempted)
		return errors.New("unavailable selection")
	}
	go func() { done <- serve(ctx, listener, handler, reload, load) }()
	result := make(chan string, 1)
	go func() { result <- fetch("http://" + listener.Addr().String()) }()
	await(t, started)
	reload <- syscall.SIGHUP
	await(t, attempted)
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
