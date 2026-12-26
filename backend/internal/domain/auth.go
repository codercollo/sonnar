package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleDirector   Role = "director"
	RoleSales      Role = "sales"
	RoleOperations Role = "operations"
	RoleFieldCrew  Role = "field_crew"
)

func (r Role) Valid() bool {
	switch r {
	case RoleDirector, RoleSales, RoleOperations, RoleFieldCrew:
		return true
	default:
		return false
	}
}

type TokenPurpose string

const (
	TokenActivation    TokenPurpose = "activation"
	TokenPasswordReset TokenPurpose = "password_reset"
)

type User struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	Email       string
	Name        string
	Role        Role
	ActivatedAt *time.Time
	DisabledAt  *time.Time
	CreatedAt   time.Time
}

type Session struct {
	Hash      []byte
	OrgID     uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
	CreatedAt time.Time
}

var (
	ErrInvalidCredentials = errors.New("invalid_credentials")
	ErrAccountInactive    = errors.New("account_inactive")
	ErrAccountDisabled    = errors.New("account_disabled")
	ErrTokenInvalid       = errors.New("invalid_or_expired_token")
)

type ctxKey string

const (
	ctxOrgID  ctxKey = "org_id"
	ctxUserID ctxKey = "user_id"
	ctxRole   ctxKey = "role"
)

func WithAuthContext(ctx context.Context, orgID, userID uuid.UUID, role Role) context.Context {
	ctx = context.WithValue(ctx, ctxOrgID, orgID)
	ctx = context.WithValue(ctx, ctxUserID, userID)
	return context.WithValue(ctx, ctxRole, role)
}

func OrgIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	v, ok := ctx.Value(ctxOrgID).(uuid.UUID)
	return v, ok
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	v, ok := ctx.Value(ctxUserID).(uuid.UUID)
	return v, ok
}

func RoleFromContext(ctx context.Context) (Role, bool) {
	v, ok := ctx.Value(ctxRole).(Role)
	return v, ok
}
