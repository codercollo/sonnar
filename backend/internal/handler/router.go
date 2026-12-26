package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(ops *OpsHandler) http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					WriteError(w, http.StatusInternalServerError, "internal_error", "unexpected error", nil)
				}
			}()
			next.ServeHTTP(w, req)
		})
	})

	// Canonical healthcheck only (C-03). No root /healthcheck alias.
	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/healthcheck", ops.Healthcheck)
	})
	return r
}
