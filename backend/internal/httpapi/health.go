package httpapi

import "net/http"

// Health is the liveness endpoint. It never touches a third party, so service
// health does not depend on any provider. It is part of the core and always
// registered.
type Health struct{}

type healthResponse struct {
	Status string `json:"status"`
}

// Register implements Feature.
func (Health) Register(r *Router) {
	r.Handle(http.MethodGet, "/health", func(w http.ResponseWriter, _ *http.Request) error {
		writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
		return nil
	})
}
