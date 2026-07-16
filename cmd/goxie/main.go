package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"goxie/internal/balancer"
	"goxie/internal/middleware"
	"goxie/internal/proxy"
)

func main() {
	listen := flag.String("listen", ":8080", "address for the proxy to listen on")
	upstreams := flag.String("upstreams", "http://localhost:8081", "comma-separated list of upstream URLs")
	flag.Parse()

	rr, err := balancer.NewRoundRobin(strings.Split(*upstreams, ","))
	if err != nil {
		slog.Error("invalid upstreams", "err", err)
		os.Exit(1)
	}

	// Logging wraps Authorization so rejected (401) requests show up in the
	// access log too.
	handler := middleware.Logging(middleware.Authorization(proxy.New(rr)))

	// An explicit http.Server (instead of http.ListenAndServe) so we can set
	// timeouts against slow clients and shut down gracefully.
	server := &http.Server{
		Addr:              *listen,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// ctx is cancelled on Ctrl+C / SIGINT.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()

	slog.Info("goxie listening", "addr", *listen, "upstreams", *upstreams)

	select {
	case err := <-errCh:
		slog.Error("server failed", "err", err)
		os.Exit(1)
	case <-ctx.Done():
	}

	// Graceful shutdown: stop accepting new connections, let in-flight
	// requests finish, but give up after 10 seconds.
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "err", err)
	}
}
