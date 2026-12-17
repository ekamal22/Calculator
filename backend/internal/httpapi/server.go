// Package httpapi is the HTTP layer: routing, middleware, strict JSON decoding,
// error mapping, static serving and one file per endpoint group. It translates
// between HTTP and the domain packages and holds no calculation logic.
package httpapi

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// Options configures NewHandler.
type Options struct {
	// Logger receives access logs and unexpected errors. Nil discards them.
	Logger *slog.Logger
	// StaticDir, when set, is served at every non-API path.
	StaticDir string
	// Features are the endpoint groups to register, in order. Health is always
	// registered and need not be listed.
	Features []Feature
}

// NewHandler builds the complete handler: middleware, the /api/v1 router and
// optional static serving.
func NewHandler(opts Options) http.Handler {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	router := NewRouter(logger)
	Health{}.Register(router)
	for _, f := range opts.Features {
		f.Register(router)
	}

	var static http.Handler
	if opts.StaticDir != "" {
		static = staticHandler(opts.StaticDir)
	}

	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/"):
			router.ServeHTTP(w, r)
		case static != nil:
			static.ServeHTTP(w, r)
		default:
			writeError(w, apperr.New(apperr.KindNotFound, apperr.CodeNotFound, "Not found"))
		}
	})
	return withMiddleware(root, logger)
}

// NewServer returns an http.Server with the service's timeouts.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
