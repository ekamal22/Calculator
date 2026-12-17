// Command server runs the calculator service: the REST API and, when
// STATIC_DIR is set, the built single-page app.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/config"
	"github.com/ekamal22/Calculator/backend/internal/httpapi"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

// run is main with its inputs injected so it can be tested. It returns the
// process exit code.
func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.SetOutput(stderr)
	healthcheck := fs.Bool("healthcheck", false, "probe the local health endpoint and exit 0 (healthy) or 1")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	cfg, err := config.Load(getenv)
	if err != nil {
		fmt.Fprintln(stderr, "configuration error:", err)
		return 2
	}

	if *healthcheck {
		return probe(ctx, cfg.Port, stderr)
	}

	logger := cfg.NewLogger(stderr)
	feats, err := features(featureEnv{Getenv: getenv, Logger: logger})
	if err != nil {
		fmt.Fprintln(stderr, "configuration error:", err)
		return 2
	}
	handler := httpapi.NewHandler(httpapi.Options{
		Logger:    logger,
		StaticDir: cfg.StaticDir,
		Features:  feats,
	})
	srv := httpapi.NewServer(net.JoinHostPort("", strconv.Itoa(cfg.Port)), handler)

	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		fmt.Fprintln(stderr, "cannot listen:", err)
		return 1
	}
	logger.Info("listening", "addr", listener.Addr().String(), "static", cfg.StaticDir != "")

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(listener) }()
	for _, f := range feats {
		if s, ok := f.(httpapi.Starter); ok {
			go s.Start(ctx)
		}
	}

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "error", err)
			return 1
		}
	case <-ctx.Done():
		logger.Info("shutting down", "grace", cfg.ShutdownTimeout.String())
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown incomplete", "error", err)
			return 1
		}
	}
	return 0
}

// probe performs the container health check: GET /api/v1/health on loopback.
func probe(ctx context.Context, port int, stderr io.Writer) int {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	url := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) + httpapi.BasePath + "/health"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintln(stderr, "unhealthy:", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(stderr, "unhealthy: status", resp.StatusCode)
		return 1
	}
	return 0
}
