package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/middleware"
	"github.com/google/uuid"
)

type AuthService interface {
	Register(ctx context.Context, req RegisterInput) (RegisterResult, error)
	Activate(ctx context.Context, rawToken string) error
	Login(ctx context.Context, email, password string) (SessionResult, error)
	Logout(ctx context.Context, tokenHash []byte) error
	Me(ctx context.Context, orgID, userID uuid.UUID) (domain.User, error)
}

type RegisterInput struct {
	OrgName      string
	BillingEmail string
	UserName     string
	Email        string
	Password     string
}

type RegisterResult struct {
	OrgID     uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
}

type SessionResult struct {
	Token     string
	OrgID     uuid.UUID
	UserID    uuid.UUID
	Role      domain.Role
	ExpiresAt time.Time
}

type AuthHandler struct {
	svc AuthService
}

func NewAuthHandler(svc AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		OrgName      string `json:"org_name"`
		BillingEmail string `json:"billing_email"`
		Name         string `json:"name"`
		Email        string `json:"email"`
		Password     string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}

	orgName := strings.TrimSpace(body.OrgName)
	billingEmail := strings.ToLower(strings.TrimSpace(body.BillingEmail))
	name := strings.TrimSpace(body.Name)
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if orgName == "" || billingEmail == "" || name == "" || email == "" || len(body.Password) < 8 {
		MapDomainError(w, domain.ErrValidation)
		return
	}

	res, err := h.svc.Register(r.Context(), RegisterInput{
		OrgName:      orgName,
		BillingEmail: billingEmail,
		UserName:     name,
		Email:        email,
		Password:     body.Password,
	})
	if err != nil {
		MapDomainError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]any{
		"org_id":                res.OrgID,
		"user_id":               res.UserID,
		"activation_expires_at": res.ExpiresAt.UTC(),
	})
}

func (h *AuthHandler) Activate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	raw := strings.TrimSpace(body.Token)
	if raw == "" {
		MapDomainError(w, domain.ErrValidation)
		return
	}

	if err := h.svc.Activate(r.Context(), raw); err != nil {
		MapDomainError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"status": "activated"})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if email == "" || body.Password == "" {
		MapDomainError(w, domain.ErrValidation)
		return
	}

	res, err := h.svc.Login(r.Context(), email, body.Password)
	if err != nil {
		MapDomainError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"token":      res.Token,
		"expires_at": res.ExpiresAt.UTC(),
		"org_id":     res.OrgID,
		"user_id":    res.UserID,
		"role":       res.Role,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	raw := bearerToken(r)
	if raw == "" {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	if err := h.svc.Logout(r.Context(), middleware.HashToken(raw)); err != nil {
		MapDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	orgID, okOrg := domain.OrgIDFromContext(r.Context())
	userID, okUser := domain.UserIDFromContext(r.Context())
	if !okOrg || !okUser {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}

	user, err := h.svc.Me(r.Context(), orgID, userID)
	if err != nil {
		MapDomainError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"id":           user.ID,
		"org_id":       user.OrgID,
		"email":        user.Email,
		"name":         user.Name,
		"role":         user.Role,
		"activated_at": user.ActivatedAt,
		"created_at":   user.CreatedAt.UTC(),
	})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func bearerToken(r *http.Request) string {
	authz := r.Header.Get("Authorization")
	if !strings.HasPrefix(authz, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
}
