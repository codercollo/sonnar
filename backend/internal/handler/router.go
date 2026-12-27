package handler

import (
	"net/http"

	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func NewRouter(
	pool *db.Pool,
	ops *OpsHandler,
	auth *AuthHandler,
	sites *SitesHandler,
	sales *SalesHandler,
	sessions middleware.SessionLookup,
) http.Handler {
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

		api.Route("/sites", func(sr chi.Router) {
			sr.Use(middleware.RequireAuth(sessions, onAuthErr))

			sr.With(middleware.RequirePermission("sites:read", onAuthErr)).Get("/", sites.ListSites)
			sr.With(middleware.RequirePermission("sites:write", onAuthErr)).Post("/", sites.CreateSite)
			sr.With(middleware.RequirePermission("sites:read", onAuthErr)).Get("/{id}", sites.GetSite)
			sr.With(middleware.RequirePermission("sites:write", onAuthErr)).Patch("/{id}", sites.UpdateSite)
			sr.With(middleware.RequirePermission("sites:write", onAuthErr)).Delete("/{id}", sites.DeleteSite)
			sr.With(middleware.RequirePermission("sites:read", onAuthErr)).Get("/{id}/faces", sites.ListFaces)
			sr.With(middleware.RequirePermission("sites:write", onAuthErr)).Post("/{id}/faces", sites.CreateFace)
		})

		api.Route("/faces", func(fr chi.Router) {
			fr.Use(middleware.RequireAuth(sessions, onAuthErr))
			fr.With(middleware.RequirePermission("sites:write", onAuthErr)).Patch("/{id}", sites.UpdateFace)
		})

		api.Route("/clients", func(cr chi.Router) {
			cr.Use(middleware.RequireAuth(sessions, onAuthErr))
			cr.With(middleware.RequirePermission("bookings:read", onAuthErr)).Get("/", sales.ListClients)
			cr.With(middleware.RequirePermission("bookings:write", onAuthErr)).Post("/", sales.CreateClient)
		})

		api.Route("/bookings", func(br chi.Router) {
			br.Use(middleware.RequireAuth(sessions, onAuthErr))
			br.With(middleware.RequirePermission("bookings:read", onAuthErr)).Get("/", sales.ListBookings)
			br.With(middleware.RequirePermission("bookings:write", onAuthErr)).Post("/", sales.CreateBooking)
			br.With(middleware.RequirePermission("bookings:write", onAuthErr)).Post("/{id}/confirm", sales.ConfirmBooking)
			br.With(middleware.RequirePermission("bookings:write", onAuthErr)).Post("/{id}/cancel", sales.CancelBooking)
			br.With(middleware.RequirePermission("proofs:write", onAuthErr)).Post("/{id}/proofs", sales.SubmitProof)
		})

		api.Route("/proposals", func(pr chi.Router) {
			pr.Use(middleware.RequireAuth(sessions, onAuthErr))
			pr.With(middleware.RequirePermission("bookings:read", onAuthErr)).Get("/", sales.ListProposals)
			pr.With(middleware.RequirePermission("proposals:write", onAuthErr)).Post("/", sales.CreateProposal)
			pr.With(middleware.RequirePermission("proposals:write", onAuthErr)).Delete("/{id}", sales.RevokeProposal)
		})
		api.Get("/shared/{slug}", sales.GetSharedProposal)

		api.Route("/proofs", func(pr chi.Router) {
			pr.Use(middleware.RequireAuth(sessions, onAuthErr))
			pr.With(middleware.RequirePermission("proofs:approve", onAuthErr)).Get("/", sales.ListProofs)
			pr.With(middleware.RequirePermission("proofs:approve", onAuthErr)).Patch("/{id}", sales.ReviewProof)
		})

		api.With(
			middleware.RequireAuth(sessions, onAuthErr),
			middleware.RequirePermission("proofs:write", onAuthErr),
		).Post("/uploads", sales.CreateUploadURL)

		api.With(
			middleware.RequireAuth(sessions, onAuthErr),
			middleware.RequirePermission("bookings:read", onAuthErr),
		).Get("/faces/{id}/availability", sales.Availability)
	})

	return r
}
