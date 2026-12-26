package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/google/uuid"
)

type SessionLookup interface {
	LookupActiveSession(ctx context.Context, tokenHash []byte, now time.Time) (orgID, userID uuid.UUID, role domain.Role, activated, disabled bool, err error)
}

func HashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	out := make([]byte, len(sum))
	copy(out, sum[:])
	return out
}

func RequireAuth(lookup SessionLookup, onError func(w http.ResponseWriter, r *http.Request, err error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authz := r.Header.Get("Authorization")
			if !strings.HasPrefix(authz, "Bearer ") {
				onError(w, r, domain.ErrUnauthorized)
				return
			}
			raw := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
			if raw == "" {
				onError(w, r, domain.ErrUnauthorized)
				return
			}
			// Optional hex check if you encode raw tokens as hex/base64url.
			_ = hex.ErrLength

			orgID, userID, role, activated, disabled, err := lookup.LookupActiveSession(r.Context(), HashToken(raw), time.Now().UTC())
			if err != nil {
				onError(w, r, domain.ErrUnauthorized)
				return
			}
			if disabled {
				onError(w, r, domain.ErrAccountDisabled)
				return
			}
			if !activated {
				onError(w, r, domain.ErrAccountInactive)
				return
			}
			ctx := domain.WithAuthContext(r.Context(), orgID, userID, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(roles ...domain.Role) func(http.Handler) http.Handler {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := domain.RoleFromContext(r.Context())
			if !ok {
				http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
				return
			}
			if _, ok := allowed[role]; !ok {
				http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequirePermission(perm string, onErr func(http.ResponseWriter, *http.Request, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := domain.RoleFromContext(r.Context())
			if !ok {
				onErr(w, r, domain.ErrUnauthorized)
				return
			}
			if !hasPermission(role, perm) {
				onErr(w, r, domain.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func hasPermission(role domain.Role, perm string) bool {
	switch role {
	case domain.RoleDirector:
		return true
	case domain.RoleOperations:
		return perm == "sites:read" || perm == "sites:write" || perm == "proofs:approve"
	case domain.RoleSales:
		return perm == "sites:read" || perm == "bookings:read" || perm == "bookings:write" || perm == "proposals:write"
	case domain.RoleFieldCrew:
		return perm == "sites:read" || perm == "proofs:write"
	default:
		return false
	}
}
