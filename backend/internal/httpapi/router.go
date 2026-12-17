package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// BasePath is the versioned prefix of every API route.
const BasePath = "/api/v1"

// HandlerFunc handles one request. Returning an error sends it in the error
// envelope, so handlers never write error responses themselves.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Feature is an endpoint group. Each feature lives in its own file, defines the
// small interfaces it needs from domain packages and registers its routes.
type Feature interface {
	Register(r *Router)
}

// Starter is optionally implemented by a feature that has work to do once the
// server is listening, such as warming a cache. The server calls Start once, in
// its own goroutine, with a context that ends at shutdown. A failure is the
// feature's to log; it never stops the server.
type Starter interface {
	Start(ctx context.Context)
}

// Router dispatches /api/v1 routes. Unlike the standard ServeMux it answers a
// wrong method or an unknown path with the JSON error envelope, and it maps
// handler errors to responses in one place.
type Router struct {
	routes map[string]map[string]HandlerFunc // path -> method -> handler
	logger *slog.Logger
}

// NewRouter returns an empty router. A nil logger discards log output.
func NewRouter(logger *slog.Logger) *Router {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Router{routes: make(map[string]map[string]HandlerFunc), logger: logger}
}

// Handle registers a handler for a method and a path relative to BasePath,
// for example Handle(http.MethodPost, "/evaluate", h). A GET route also
// answers HEAD.
func (rt *Router) Handle(method, path string, h HandlerFunc) {
	full := BasePath + path
	if rt.routes[full] == nil {
		rt.routes[full] = make(map[string]HandlerFunc)
	}
	rt.routes[full][method] = h
}

// ServeHTTP implements http.Handler.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	methods, found := rt.routes[r.URL.Path]
	if !found {
		writeError(w, apperr.New(apperr.KindNotFound, apperr.CodeNotFound, "No such endpoint"))
		return
	}
	method := r.Method
	h, ok := methods[method]
	if !ok && method == http.MethodHead {
		h, ok = methods[http.MethodGet]
	}
	if !ok {
		w.Header().Set("Allow", allowHeader(methods))
		writeError(w, apperr.New(apperr.KindMethodNotAllowed, apperr.CodeMethodNotAllowed,
			"Method not allowed; use "+allowHeader(methods)))
		return
	}
	if err := h(w, r); err != nil {
		if e, isApp := apperr.As(err); !isApp || e.Kind == apperr.KindInternal {
			rt.logger.Error("request failed", "error", err, "request_id", requestID(r))
		}
		writeError(w, err)
	}
}

func allowHeader(methods map[string]HandlerFunc) string {
	names := make([]string, 0, len(methods)+1)
	for m := range methods {
		names = append(names, m)
		if m == http.MethodGet {
			names = append(names, http.MethodHead)
		}
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}
