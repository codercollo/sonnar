package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/handler"
	"github.com/codercollo/sonnar/backend/internal/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Service struct {
	db         *db.Pool
	argon      Argon2Params
	tokenTTL   time.Duration
	sessionTTL time.Duration
	now        func() time.Time
}

func NewService(database *db.Pool) *Service {
	return &Service{
		db:         database,
		argon:      DefaultArgon2Params,
		tokenTTL:   24 * time.Hour,
		sessionTTL: 7 * 24 * time.Hour,
		now:        func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Register(ctx context.Context, req handler.RegisterInput) (handler.RegisterResult, error) {
	pwHash, err := HashPassword(req.Password, s.argon)
	if err != nil {
		return handler.RegisterResult{}, err
	}

	rawToken, tokenHash, err := newOpaqueToken()
	if err != nil {
		return handler.RegisterResult{}, err
	}
	_ = rawToken // Returned/dispatched via outbox/mailer in M2+; kept out of API response.

	now := s.now()
	expiresAt := now.Add(s.tokenTTL)
	orgID := uuid.New()
	userID := uuid.New()

	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return handler.RegisterResult{}, fmt.Errorf("begin register tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx,
		`INSERT INTO organizations (id, name, billing_email, created_at) VALUES ($1, $2, $3, $4)`,
		orgID, req.OrgName, req.BillingEmail, now,
	); err != nil {
		return handler.RegisterResult{}, mapPGError(err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO users (id, org_id, email, name, password_hash, role, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		userID, orgID, strings.ToLower(req.Email), req.UserName, pwHash, domain.RoleDirector, now,
	); err != nil {
		return handler.RegisterResult{}, mapPGError(err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO tokens (hash, org_id, user_id, purpose, expires_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		tokenHash, orgID, userID, domain.TokenActivation, expiresAt,
	); err != nil {
		return handler.RegisterResult{}, mapPGError(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return handler.RegisterResult{}, fmt.Errorf("commit register tx: %w", err)
	}

	return handler.RegisterResult{
		OrgID:     orgID,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *Service) Activate(ctx context.Context, rawToken string) error {
	now := s.now()
	hash := middleware.HashToken(rawToken)

	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin activate tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var orgID, userID uuid.UUID
	err = tx.QueryRow(ctx,
		`UPDATE tokens
		 SET used_at = $1
		 WHERE hash = $2
		   AND purpose = $3
		   AND used_at IS NULL
		   AND expires_at > $1
		 RETURNING org_id, user_id`,
		now, hash, domain.TokenActivation,
	).Scan(&orgID, &userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrTokenInvalid
		}
		return fmt.Errorf("consume activation token: %w", err)
	}

	cmd, err := tx.Exec(ctx,
		`UPDATE users SET activated_at = $1 WHERE org_id = $2 AND id = $3`,
		now, orgID, userID,
	)
	if err != nil {
		return fmt.Errorf("activate user: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit activate tx: %w", err)
	}
	return nil
}

func (s *Service) Login(ctx context.Context, email, password string) (handler.SessionResult, error) {
	var (
		userID       uuid.UUID
		orgID        uuid.UUID
		role         domain.Role
		passwordHash string
		activatedAt  *time.Time
		disabledAt   *time.Time
	)

	err := s.db.Pool.QueryRow(ctx,
		`SELECT id, org_id, role, password_hash, activated_at, disabled_at
		 FROM users
		 WHERE email = $1`,
		strings.ToLower(strings.TrimSpace(email)),
	).Scan(&userID, &orgID, &role, &passwordHash, &activatedAt, &disabledAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return handler.SessionResult{}, domain.ErrInvalidCredentials
		}
		return handler.SessionResult{}, fmt.Errorf("lookup user: %w", err)
	}

	ok, err := VerifyPassword(password, passwordHash)
	if err != nil || !ok {
		return handler.SessionResult{}, domain.ErrInvalidCredentials
	}
	if disabledAt != nil {
		return handler.SessionResult{}, domain.ErrAccountDisabled
	}
	if activatedAt == nil {
		return handler.SessionResult{}, domain.ErrAccountInactive
	}

	rawToken, tokenHash, err := newOpaqueToken()
	if err != nil {
		return handler.SessionResult{}, err
	}

	now := s.now()
	expiresAt := now.Add(s.sessionTTL)

	if _, err := s.db.Pool.Exec(ctx,
		`INSERT INTO sessions (hash, org_id, user_id, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		tokenHash, orgID, userID, expiresAt, now,
	); err != nil {
		return handler.SessionResult{}, fmt.Errorf("insert session: %w", err)
	}

	return handler.SessionResult{
		Token:     rawToken,
		OrgID:     orgID,
		UserID:    userID,
		Role:      role,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *Service) Logout(ctx context.Context, tokenHash []byte) error {
	if _, err := s.db.Pool.Exec(ctx, `DELETE FROM sessions WHERE hash = $1`, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Service) Me(ctx context.Context, orgID, userID uuid.UUID) (domain.User, error) {
	var user domain.User
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT id, org_id, email, name, role, activated_at, disabled_at, created_at
			 FROM users
			 WHERE id = $1`,
			userID,
		).Scan(
			&user.ID,
			&user.OrgID,
			&user.Email,
			&user.Name,
			&user.Role,
			&user.ActivatedAt,
			&user.DisabledAt,
			&user.CreatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, fmt.Errorf("query current user: %w", err)
	}
	return user, nil
}

func (s *Service) LookupActiveSession(ctx context.Context, tokenHash []byte, now time.Time) (uuid.UUID, uuid.UUID, domain.Role, bool, bool, error) {
	var (
		orgID       uuid.UUID
		userID      uuid.UUID
		role        domain.Role
		activatedAt *time.Time
		disabledAt  *time.Time
	)

	err := s.db.Pool.QueryRow(ctx,
		`SELECT s.org_id, s.user_id, u.role, u.activated_at, u.disabled_at
		 FROM sessions s
		 JOIN users u ON u.org_id = s.org_id AND u.id = s.user_id
		 WHERE s.hash = $1 AND s.expires_at > $2`,
		tokenHash, now.UTC(),
	).Scan(&orgID, &userID, &role, &activatedAt, &disabledAt)
	if err != nil {
		return uuid.Nil, uuid.Nil, "", false, false, err
	}
	return orgID, userID, role, activatedAt != nil, disabledAt != nil, nil
}

func newOpaqueToken() (raw string, hash []byte, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, middleware.HashToken(raw), nil
}

func mapPGError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrConflict
	}
	return err
}
