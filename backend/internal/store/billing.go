package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type BillingStore struct {
	pool *db.Pool
}

func NewBillingStore(pool *db.Pool) *BillingStore {
	return &BillingStore{pool: pool}
}

func (s *BillingStore) GetSubscription(ctx context.Context, orgID uuid.UUID) (domain.Subscription, error) {
	var sub domain.Subscription
	err := s.pool.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT org_id, status, trial_ends_at, updated_at
			FROM subscriptions
			WHERE org_id = $1
		`, orgID).Scan(&sub.OrgID, &sub.Status, &sub.TrialEndsAt, &sub.UpdatedAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Subscription{}, domain.ErrNotFound
	}
	return sub, err
}

func (s *BillingStore) CreateInvoiceWithLines(
	ctx context.Context,
	inv domain.Invoice,
	lines []domain.InvoiceLine,
) (domain.Invoice, error) {
	var created domain.Invoice
	err := s.pool.WithTenantTx(ctx, inv.OrgID, func(ctx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO invoices (
				org_id, period_month, tier, rate_kes, floor_kes, cap_kes,
				face_count, amount_kes, status, due_date
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			RETURNING id, org_id, period_month, tier, rate_kes, floor_kes, cap_kes,
				face_count, amount_kes, status, due_date, created_at, paid_at
		`, inv.OrgID, inv.PeriodMonth, inv.Tier, inv.RateKES, inv.FloorKES, inv.CapKES,
			inv.FaceCount, inv.AmountKES, inv.Status, inv.DueDate,
		).Scan(
			&created.ID, &created.OrgID, &created.PeriodMonth, &created.Tier,
			&created.RateKES, &created.FloorKES, &created.CapKES, &created.FaceCount,
			&created.AmountKES, &created.Status, &created.DueDate, &created.CreatedAt, &created.PaidAt,
		)
		if err != nil {
			return err
		}

		for _, line := range lines {
			if _, err := tx.Exec(ctx, `
				INSERT INTO invoice_lines (
					org_id, invoice_id, face_id, face_code, active_days, had_booking, had_proof
				)
				VALUES ($1,$2,$3,$4,$5,$6,$7)
			`, inv.OrgID, created.ID, line.FaceID, line.FaceCode, line.ActiveDays, line.HadBooking, line.HadProof); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Invoice{}, domain.ErrConflict
		}
		return domain.Invoice{}, err
	}
	return created, nil
}

func (s *BillingStore) GetInvoice(ctx context.Context, orgID, invoiceID uuid.UUID) (domain.Invoice, error) {
	var inv domain.Invoice
	err := s.pool.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT id, org_id, period_month, tier, rate_kes, floor_kes, cap_kes,
				face_count, amount_kes, status, due_date, created_at, paid_at
			FROM invoices
			WHERE org_id = $1 AND id = $2
		`, orgID, invoiceID).Scan(
			&inv.ID, &inv.OrgID, &inv.PeriodMonth, &inv.Tier,
			&inv.RateKES, &inv.FloorKES, &inv.CapKES, &inv.FaceCount,
			&inv.AmountKES, &inv.Status, &inv.DueDate, &inv.CreatedAt, &inv.PaidAt,
		)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Invoice{}, domain.ErrNotFound
	}
	return inv, err
}

func (s *BillingStore) ListInvoiceLines(ctx context.Context, orgID, invoiceID uuid.UUID) ([]domain.InvoiceLine, error) {
	var lines []domain.InvoiceLine
	err := s.pool.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT org_id, invoice_id, face_id, face_code, active_days, had_booking, had_proof
			FROM invoice_lines
			WHERE org_id = $1 AND invoice_id = $2
			ORDER BY face_code ASC
		`, orgID, invoiceID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var l domain.InvoiceLine
			if err := rows.Scan(&l.OrgID, &l.InvoiceID, &l.FaceID, &l.FaceCode, &l.ActiveDays, &l.HadBooking, &l.HadProof); err != nil {
				return err
			}
			lines = append(lines, l)
		}
		return rows.Err()
	})
	return lines, err
}

// CreatePaymentAttemptIdempotent inserts or returns the existing attempt for (org_id, idempotency_key).
func (s *BillingStore) CreatePaymentAttemptIdempotent(
	ctx context.Context,
	attempt domain.PaymentAttempt,
) (domain.PaymentAttempt, bool, error) {
	var out domain.PaymentAttempt
	created := false
	err := s.pool.WithTenantTx(ctx, attempt.OrgID, func(ctx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO payment_attempts (
				org_id, invoice_id, idempotency_key, phone, amount_kes, status
			)
			VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (org_id, idempotency_key) DO NOTHING
			RETURNING id, org_id, invoice_id, idempotency_key, phone, amount_kes,
				status, provider_reference, created_at, resolved_at
		`, attempt.OrgID, attempt.InvoiceID, attempt.IdempotencyKey, attempt.Phone, attempt.AmountKES, attempt.Status,
		).Scan(
			&out.ID, &out.OrgID, &out.InvoiceID, &out.IdempotencyKey, &out.Phone,
			&out.AmountKES, &out.Status, &out.ProviderReference, &out.CreatedAt, &out.ResolvedAt,
		)
		if err == nil {
			created = true
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return domain.ErrConflict
			}
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT id, org_id, invoice_id, idempotency_key, phone, amount_kes,
				status, provider_reference, created_at, resolved_at
			FROM payment_attempts
			WHERE org_id = $1 AND idempotency_key = $2
		`, attempt.OrgID, attempt.IdempotencyKey).Scan(
			&out.ID, &out.OrgID, &out.InvoiceID, &out.IdempotencyKey, &out.Phone,
			&out.AmountKES, &out.Status, &out.ProviderReference, &out.CreatedAt, &out.ResolvedAt,
		)
	})
	return out, created, err
}

func (s *BillingStore) MarkAttemptQueued(
	ctx context.Context,
	orgID, attemptID uuid.UUID,
	providerRef string,
) error {
	return s.pool.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE payment_attempts
			SET status = $3, provider_reference = NULLIF($4, '')
			WHERE org_id = $1 AND id = $2 AND status = $5
		`, orgID, attemptID, domain.AttemptQueued, providerRef, domain.AttemptCreated)
		return err
	})
}

func (s *BillingStore) RecordPaymentEventAndSettle(
	ctx context.Context,
	bodyHash []byte,
	payload json.RawMessage,
	attemptID *uuid.UUID,
	succeeded bool,
	paidAt time.Time,
) error {
	// Uses pool.Pool directly because payment_events.org_id can be NULL for unknown external_reference.
	tx, err := s.pool.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var eventID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO payment_events (org_id, attempt_id, body_hash, payload)
		VALUES (
			(SELECT org_id FROM payment_attempts WHERE id = $1),
			$1, $2, $3
		)
		ON CONFLICT (body_hash) DO NOTHING
		RETURNING id
	`, attemptID, bodyHash, payload).Scan(&eventID)
	if errors.Is(err, pgx.ErrNoRows) {
		return tx.Commit(ctx) // duplicate webhook callback: no-op
	}
	if err != nil {
		return err
	}

	if attemptID != nil {
		var orgID, invoiceID uuid.UUID
		err = tx.QueryRow(ctx, `
			SELECT org_id, invoice_id FROM payment_attempts WHERE id = $1
		`, *attemptID).Scan(&orgID, &invoiceID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return tx.Commit(ctx)
			}
			return err
		}

		nextStatus := domain.AttemptFailed
		if succeeded {
			nextStatus = domain.AttemptSuccess
		}
		if _, err := tx.Exec(ctx, `
			UPDATE payment_attempts
			SET status = $3, resolved_at = $4
			WHERE id = $1 AND org_id = $2
		`, *attemptID, orgID, nextStatus, paidAt); err != nil {
			return err
		}
		if succeeded {
			if _, err := tx.Exec(ctx, `
				UPDATE invoices
				SET status = $3, paid_at = COALESCE(paid_at, $4)
				WHERE id = $1 AND org_id = $2 AND status = $5
			`, invoiceID, orgID, domain.InvoicePaid, paidAt, domain.InvoiceOpen); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				UPDATE subscriptions
				SET status = $2, updated_at = $3
				WHERE org_id = $1
			`, orgID, domain.SubscriptionActive, paidAt); err != nil {
				return err
			}
		}
	}

	return tx.Commit(ctx)
}
