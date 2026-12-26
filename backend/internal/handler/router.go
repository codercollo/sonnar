package handler

import (
	"net/http"

	"github.com/codercollo/sonnar/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func NewRouter(ops *OpsHandler, auth *AuthHandler, sessions middleware.SessionLookup) http.Handler {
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

	onAuthErr := func(w http.ResponseWriter, _ *http.Request, err error) {
		MapDomainError(w, err)
	}

	// Canonical healthcheck only (C-03). No root /healthcheck alias.
	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/healthcheck", ops.Healthcheck)

		api.Route("/auth", func(ar chi.Router) {
			ar.Post("/register", auth.Register)
			ar.Post("/activate", auth.Activate)
			ar.Post("/login", auth.Login)

			ar.Group(func(pr chi.Router) {
				pr.Use(middleware.RequireAuth(sessions, onAuthErr))
				pr.Post("/logout", auth.Logout)
				pr.Get("/me", auth.Me)
			})
		})
	})

	return r
}
