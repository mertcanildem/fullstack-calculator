package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}

// wait fails the test instead of hanging when nothing arrives.
func wait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("timed out")
		panic("unreachable")
	}
}

func TestNewServerDefaults(t *testing.T) {
	server := newServer(env(nil))
	if server.Addr != ":8080" {
		t.Errorf("got address %q, want :8080", server.Addr)
	}

	rec := httptest.NewRecorder()
	server.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("got status %d for / without STATIC_DIR, want 404", rec.Code)
	}
}

func TestNewServerOverrides(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("the app"), 0o600); err != nil {
		t.Fatal(err)
	}

	server := newServer(env(map[string]string{"PORT": "9999", "STATIC_DIR": dir}))
	if server.Addr != ":9999" {
		t.Errorf("got address %q, want :9999", server.Addr)
	}

	rec := httptest.NewRecorder()
	server.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Body.String() != "the app" {
		t.Errorf("got %q for /, want the file from STATIC_DIR", rec.Body)
	}
}

func TestRunFailsWhenItCannotListen(t *testing.T) {
	if err := run(context.Background(), env(map[string]string{"PORT": "not-a-port"})); err == nil {
		t.Error("got no error for an invalid port")
	}
}

func TestRunStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := run(ctx, env(map[string]string{"PORT": "0"})); err != nil {
		t.Errorf("got error %v after a normal stop", err)
	}
}

func TestServeReturnsServerFailure(t *testing.T) {
	listener := listen(t)
	listener.Close()
	if err := serve(context.Background(), newServer(env(nil)), listener); err == nil {
		t.Error("got no error for a closed listener")
	}
}

func TestServeFinishesRequestsInProgress(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		io.WriteString(w, "done")
	})}
	shuttingDown := make(chan struct{})
	server.RegisterOnShutdown(func() { close(shuttingDown) })

	listener := listen(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- serve(ctx, server, listener) }()

	body := make(chan string, 1)
	go func() {
		resp, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			body <- err.Error()
			return
		}
		defer resp.Body.Close()
		content, _ := io.ReadAll(resp.Body)
		body <- string(content)
	}()

	wait(t, started)
	cancel()
	wait(t, shuttingDown)
	close(release)

	if got := wait(t, body); got != "done" {
		t.Errorf("got response %q, want the request to finish", got)
	}
	if err := wait(t, stopped); err != nil {
		t.Errorf("got error %v after a graceful shutdown", err)
	}
}
