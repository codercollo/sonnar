package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type SalesStore struct {
	db *db.Pool
}

func NewSalesStore(database *db.Pool) *SalesStore {
	return &SalesStore{db: database}
}

func isExclusionViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23P01"
}

func (s *SalesStore) CreateClient(ctx context.Context, c domain.Client) (domain.Client, error) {
	var out domain.Client
	err := s.db.WithTenantTx(ctx, c.OrgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			INSERT INTO clients (org_id, name, phone, email)
			VALUES ($1, $2, $3, $4)
			RETURNING id, org_id, name, phone, email
		`, c.OrgID, c.Name, c.Phone, c.Email).Scan(
			&out.ID, &out.OrgID, &out.Name, &out.Phone, &out.Email,
		)
	})
	if err != nil {
		return domain.Client{}, fmt.Errorf("create client: %w", err)
	}
	return out, nil
}

func (s *SalesStore) ListClients(ctx context.Context, orgID uuid.UUID) ([]domain.Client, error) {
	out := []domain.Client{}
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, org_id, name, phone, email
			FROM clients
			ORDER BY name ASC
		`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c domain.Client
			if err := rows.Scan(&c.ID, &c.OrgID, &c.Name, &c.Phone, &c.Email); err != nil {
				return err
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list clients: %w", err)
	}
	return out, nil
}

func (s *SalesStore) CreateProposal(ctx context.Context, p domain.Proposal) (domain.Proposal, error) {
	var out domain.Proposal
	err := s.db.WithTenantTx(ctx, p.OrgID, func(ctx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO proposals (org_id, client_id, slug, period, created_by)
			VALUES ($1, $2, $3, daterange($4::date, $5::date, '[)'), $6)
			RETURNING id, org_id, client_id, slug, lower(period), upper(period), created_by, created_at, revoked_at
		`, p.OrgID, p.ClientID, p.Slug, p.PeriodStart, p.PeriodEnd, p.CreatedBy).Scan(
			&out.ID, &out.OrgID, &out.ClientID, &out.Slug,
			&out.PeriodStart, &out.PeriodEnd, &out.CreatedBy, &out.CreatedAt, &out.RevokedAt,
		)
		if err != nil {
			return err
		}

		out.Items = make([]domain.ProposalItem, 0, len(p.Items))
		for _, item := range p.Items {
			var saved domain.ProposalItem
			err := tx.QueryRow(ctx, `
				INSERT INTO proposal_items (org_id, proposal_id, face_id, media_kes, production_kes, other_kes, snapshot)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				RETURNING org_id, proposal_id, face_id, media_kes, production_kes, other_kes, snapshot
			`, p.OrgID, out.ID, item.FaceID, item.MediaKES, item.ProductionKES, item.OtherKES, item.Snapshot).Scan(
				&saved.OrgID, &saved.ProposalID, &saved.FaceID,
				&saved.MediaKES, &saved.ProductionKES, &saved.OtherKES, &saved.Snapshot,
			)
			if err != nil {
				return err
			}
			out.Items = append(out.Items, saved)
		}
		return nil
	})
	if err != nil {
		return domain.Proposal{}, fmt.Errorf("create proposal: %w", err)
	}
	return out, nil
}

func (s *SalesStore) CreateBooking(ctx context.Context, b domain.Booking) (domain.Booking, error) {
	var out domain.Booking
	err := s.db.WithTenantTx(ctx, b.OrgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			INSERT INTO bookings (
				org_id, face_id, client_id, proposal_id, status,
				period, hold_expires_at, amount_kes, created_by
			)
			VALUES (
				$1, $2, $3, $4, $5,
				daterange($6::date, $7::date, '[)'), $8, $9, $10
			)
			RETURNING id, org_id, face_id, client_id, proposal_id, status,
			          lower(period), upper(period), hold_expires_at, amount_kes,
			          created_by, version, created_at
		`,
			b.OrgID, b.FaceID, b.ClientID, b.ProposalID, b.Status,
			b.PeriodStart, b.PeriodEnd, b.HoldExpiresAt, b.AmountKES, b.CreatedBy,
		).Scan(
			&out.ID, &out.OrgID, &out.FaceID, &out.ClientID, &out.ProposalID, &out.Status,
			&out.PeriodStart, &out.PeriodEnd, &out.HoldExpiresAt, &out.AmountKES,
			&out.CreatedBy, &out.Version, &out.CreatedAt,
		)
	})
	if err != nil {
		if isExclusionViolation(err) {
			return domain.Booking{}, domain.ErrBookingConflict
		}
		return domain.Booking{}, fmt.Errorf("create booking: %w", err)
	}
	return out, nil
}

func (s *SalesStore) ListBookings(ctx context.Context, orgID uuid.UUID) ([]domain.Booking, error) {
	out := []domain.Booking{}
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, org_id, face_id, client_id, proposal_id, status,
			       lower(period), upper(period), hold_expires_at, amount_kes,
			       created_by, version, created_at
			FROM bookings
			ORDER BY created_at DESC
		`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var b domain.Booking
			if err := rows.Scan(
				&b.ID, &b.OrgID, &b.FaceID, &b.ClientID, &b.ProposalID, &b.Status,
				&b.PeriodStart, &b.PeriodEnd, &b.HoldExpiresAt, &b.AmountKES,
				&b.CreatedBy, &b.Version, &b.CreatedAt,
			); err != nil {
				return err
			}
			out = append(out, b)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}
	return out, nil
}

func (s *SalesStore) TransitionBooking(
	ctx context.Context,
	orgID, bookingID uuid.UUID,
	expectedVersion int,
	nextStatus domain.BookingStatus,
) (domain.Booking, error) {
	var out domain.Booking
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE bookings
			SET status = $3,
			    version = version + 1,
			    hold_expires_at = CASE WHEN $3 = 'held' THEN hold_expires_at ELSE NULL END
			WHERE id = $1 AND version = $2
			RETURNING id, org_id, face_id, client_id, proposal_id, status,
			          lower(period), upper(period), hold_expires_at, amount_kes,
			          created_by, version, created_at
		`, bookingID, expectedVersion, nextStatus).Scan(
			&out.ID, &out.OrgID, &out.FaceID, &out.ClientID, &out.ProposalID, &out.Status,
			&out.PeriodStart, &out.PeriodEnd, &out.HoldExpiresAt, &out.AmountKES,
			&out.CreatedBy, &out.Version, &out.CreatedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrConflict
		}
		return err
	})
	if err != nil {
		if isExclusionViolation(err) {
			return domain.Booking{}, domain.ErrBookingConflict
		}
		return domain.Booking{}, fmt.Errorf("transition booking: %w", err)
	}
	return out, nil
}

func (s *SalesStore) ListAvailability(
	ctx context.Context,
	orgID, faceID uuid.UUID,
	from, to time.Time,
) ([]domain.Booking, error) {
	out := []domain.Booking{}
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, org_id, face_id, client_id, proposal_id, status,
			       lower(period), upper(period), hold_expires_at, amount_kes,
			       created_by, version, created_at
			FROM bookings
			WHERE face_id = $1
			  AND status IN ('held', 'confirmed')
			  AND period && daterange($2::date, $3::date, '[)')
			ORDER BY lower(period) ASC
		`, faceID, from, to)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var b domain.Booking
			if err := rows.Scan(
				&b.ID, &b.OrgID, &b.FaceID, &b.ClientID, &b.ProposalID, &b.Status,
				&b.PeriodStart, &b.PeriodEnd, &b.HoldExpiresAt, &b.AmountKES,
				&b.CreatedBy, &b.Version, &b.CreatedAt,
			); err != nil {
				return err
			}
			out = append(out, b)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list availability: %w", err)
	}
	return out, nil
}

func (s *SalesStore) CreateProof(ctx context.Context, p domain.Proof) (domain.Proof, error) {
	var out domain.Proof
	err := s.db.WithTenantTx(ctx, p.OrgID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO proofs (
				org_id, booking_id, face_id, client_uuid, object_key,
				captured_at, position, accuracy_m, distance_m, flagged,
				status, submitted_by
			)
			VALUES (
				$1, $2, $3, $4, $5,
				$6, ST_SetSRID(ST_MakePoint($7, $8), 4326)::geography,
				$9, $10, $11, 'pending', $12
			)
			ON CONFLICT (org_id, client_uuid) DO NOTHING
		`,
			p.OrgID, p.BookingID, p.FaceID, p.ClientUUID, p.ObjectKey,
			p.CapturedAt, p.Longitude, p.Latitude,
			p.AccuracyM, p.DistanceM, p.Flagged, p.SubmittedBy,
		)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT id, org_id, booking_id, face_id, client_uuid, object_key,
			       captured_at, uploaded_at,
			       ST_Y(position::geometry), ST_X(position::geometry),
			       accuracy_m, distance_m, flagged, status,
			       submitted_by, reviewed_by, reviewed_at, version
			FROM proofs
			WHERE client_uuid = $1
		`, p.ClientUUID).Scan(
			&out.ID, &out.OrgID, &out.BookingID, &out.FaceID, &out.ClientUUID, &out.ObjectKey,
			&out.CapturedAt, &out.UploadedAt, &out.Latitude, &out.Longitude,
			&out.AccuracyM, &out.DistanceM, &out.Flagged, &out.Status,
			&out.SubmittedBy, &out.ReviewedBy, &out.ReviewedAt, &out.Version,
		)
	})
	if err != nil {
		return domain.Proof{}, fmt.Errorf("create proof: %w", err)
	}
	return out, nil
}

func (s *SalesStore) ListProposals(ctx context.Context, orgID uuid.UUID) ([]domain.Proposal, error) {
	out := []domain.Proposal{}
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, org_id, client_id, slug, lower(period), upper(period), created_by, created_at, revoked_at
			FROM proposals
			WHERE org_id = $1
			ORDER BY created_at DESC`, orgID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p domain.Proposal
			if err := rows.Scan(&p.ID, &p.OrgID, &p.ClientID, &p.Slug, &p.PeriodStart, &p.PeriodEnd, &p.CreatedBy, &p.CreatedAt, &p.RevokedAt); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list proposals: %w", err)
	}
	return out, nil
}

func (s *SalesStore) RevokeProposal(ctx context.Context, orgID, proposalID uuid.UUID) error {
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `
			UPDATE proposals
			SET revoked_at = now()
			WHERE org_id = $1 AND id = $2 AND revoked_at IS NULL`, orgID, proposalID)
		if err != nil {
			return err
		}
		if ct.RowsAffected() == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("revoke proposal: %w", err)
	}
	return nil
}

func (s *SalesStore) ReviewProof(ctx context.Context, orgID, proofID uuid.UUID, version int, reviewerID uuid.UUID, status domain.ProofStatus) (domain.Proof, error) {
	var p domain.Proof
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE proofs
			SET status = $5, reviewed_by = $4, reviewed_at = now(), version = version + 1
			WHERE org_id = $1 AND id = $2 AND version = $3 AND status = 'pending'
			RETURNING id, org_id, booking_id, face_id, client_uuid, object_key, captured_at, uploaded_at,
			          ST_Y(position::geometry), ST_X(position::geometry), accuracy_m, distance_m,
			          flagged, status, submitted_by, reviewed_by, reviewed_at, version`,
			orgID, proofID, version, reviewerID, status,
		).Scan(
			&p.ID, &p.OrgID, &p.BookingID, &p.FaceID, &p.ClientUUID, &p.ObjectKey, &p.CapturedAt, &p.UploadedAt,
			&p.Latitude, &p.Longitude, &p.AccuracyM, &p.DistanceM,
			&p.Flagged, &p.Status, &p.SubmittedBy, &p.ReviewedBy, &p.ReviewedAt, &p.Version,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrConflict
		}
		return err
	})
	if err != nil {
		return domain.Proof{}, fmt.Errorf("review proof: %w", err)
	}
	return p, nil
}

func (s *SalesStore) GetSharedProposalBySlug(ctx context.Context, slug string) (domain.Proposal, error) {
	var orgID uuid.UUID
	var revokedAt *time.Time
	err := s.db.Pool.QueryRow(ctx, `
		SELECT org_id, revoked_at
		FROM proposals
		WHERE slug = $1
	`, slug).Scan(&orgID, &revokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Proposal{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Proposal{}, fmt.Errorf("lookup shared proposal org: %w", err)
	}
	if revokedAt != nil {
		return domain.Proposal{}, domain.ErrNotFound
	}

	var out domain.Proposal
	err = s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			SELECT id, org_id, client_id, slug, lower(period), upper(period), created_by, created_at, revoked_at
			FROM proposals
			WHERE slug = $1 AND revoked_at IS NULL
		`, slug).Scan(
			&out.ID, &out.OrgID, &out.ClientID, &out.Slug,
			&out.PeriodStart, &out.PeriodEnd, &out.CreatedBy, &out.CreatedAt, &out.RevokedAt,
		)
		if err != nil {
			return err
		}

		rows, err := tx.Query(ctx, `
			SELECT org_id, proposal_id, face_id, media_kes, production_kes, other_kes, snapshot
			FROM proposal_items
			WHERE proposal_id = $1
		`, out.ID)
		if err != nil {
			return err
		}
		defer rows.Close()

		out.Items = make([]domain.ProposalItem, 0)
		for rows.Next() {
			var item domain.ProposalItem
			if err := rows.Scan(
				&item.OrgID, &item.ProposalID, &item.FaceID,
				&item.MediaKES, &item.ProductionKES, &item.OtherKES, &item.Snapshot,
			); err != nil {
				return err
			}
			out.Items = append(out.Items, item)
		}
		return rows.Err()
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Proposal{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Proposal{}, fmt.Errorf("get shared proposal: %w", err)
	}
	return out, nil
}

func (s *SalesStore) ListProofs(ctx context.Context, orgID uuid.UUID, status domain.ProofStatus) ([]domain.Proof, error) {
	out := []domain.Proof{}
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		query := `
			SELECT id, org_id, booking_id, face_id, client_uuid, object_key,
			       captured_at, uploaded_at,
			       ST_Y(position::geometry), ST_X(position::geometry),
			       accuracy_m, distance_m, flagged, status,
			       submitted_by, reviewed_by, reviewed_at, version
			FROM proofs
		`
		var rows pgx.Rows
		var err error
		if status != "" {
			query += ` WHERE status = $1 ORDER BY captured_at DESC`
			rows, err = tx.Query(ctx, query, status)
		} else {
			query += ` ORDER BY captured_at DESC`
			rows, err = tx.Query(ctx, query)
		}
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var p domain.Proof
			if err := rows.Scan(
				&p.ID, &p.OrgID, &p.BookingID, &p.FaceID, &p.ClientUUID, &p.ObjectKey,
				&p.CapturedAt, &p.UploadedAt, &p.Latitude, &p.Longitude,
				&p.AccuracyM, &p.DistanceM, &p.Flagged, &p.Status,
				&p.SubmittedBy, &p.ReviewedBy, &p.ReviewedAt, &p.Version,
			); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list proofs: %w", err)
	}
	return out, nil
}
