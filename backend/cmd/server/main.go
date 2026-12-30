// Command server runs the calculator API.
//
// PORT sets the port (default 8080). STATIC_DIR, if set, is a directory with
// the built frontend to serve next to the API.
package main

import (
	"cmp"
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"calculator/internal/api"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Getenv); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run serves until ctx is cancelled or the server fails.
func run(ctx context.Context, getenv func(string) string) error {
	server := newServer(getenv)
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return err
	}
	slog.Info("listening", "addr", server.Addr)
	return serve(ctx, server, listener)
}

func newServer(getenv func(string) string) *http.Server {
	return &http.Server{
		Addr:         ":" + cmp.Or(getenv("PORT"), "8080"),
		Handler:      api.NewHandler(getenv("STATIC_DIR")),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}
}

// serve lets requests in progress finish after ctx is cancelled.
func serve(ctx context.Context, server *http.Server, listener net.Listener) error {
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
