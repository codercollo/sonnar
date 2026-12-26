package service_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/service"
	"github.com/codercollo/sonnar/backend/internal/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestSalesBookingOverlapTenantIsolationAndProofIdempotency(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, dsn, 8)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer pool.Close()

	salesStore := store.NewSalesStore(pool)
	salesSvc := service.NewSalesService(salesStore)

	tag := uuid.NewString()[:8]
	var orgA, orgB, userA, faceA uuid.UUID

	err = pool.Pool.QueryRow(ctx, `
		INSERT INTO organizations (name, billing_email)
		VALUES ($1, $2)
		RETURNING id
	`, "Sonnar Org A "+tag, "a-"+tag+"@sonnar.test").Scan(&orgA)
	if err != nil {
		t.Fatalf("insert orgA: %v", err)
	}

	err = pool.Pool.QueryRow(ctx, `
		INSERT INTO organizations (name, billing_email)
		VALUES ($1, $2)
		RETURNING id
	`, "Sonnar Org B "+tag, "b-"+tag+"@sonnar.test").Scan(&orgB)
	if err != nil {
		t.Fatalf("insert orgB: %v", err)
	}

	err = pool.Pool.QueryRow(ctx, `
		INSERT INTO users (org_id, email, name, password_hash, role, activated_at)
		VALUES ($1, $2, 'Ops User', 'hash', 'operations', now())
		RETURNING id
	`, orgA, "ops-"+tag+"@sonnar.test").Scan(&userA)
	if err != nil {
		t.Fatalf("insert userA: %v", err)
	}

	err = pool.WithTenantTx(ctx, orgA, func(ctx context.Context, tx pgx.Tx) error {
		var siteID uuid.UUID
		if err := tx.QueryRow(ctx, `
			INSERT INTO sites (org_id, name, location)
			VALUES ($1, 'Uhuru Hwy Site', ST_SetSRID(ST_MakePoint(36.8219, -1.2921), 4326)::geography)
			RETURNING id
		`, orgA).Scan(&siteID); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			INSERT INTO faces (org_id, site_id, code, type, facing, width_m, height_m, rate_kes)
			VALUES ($1, $2, 'F-01', 'billboard', 'North', 12, 6, 250000)
			RETURNING id
		`, orgA, siteID).Scan(&faceA)
	})
	if err != nil {
		t.Fatalf("seed site/face: %v", err)
	}

	clientA, err := salesSvc.CreateClient(ctx, domain.Client{
		OrgID: orgA,
		Name:  "Safaricom Media",
	})
	if err != nil {
		t.Fatalf("create clientA: %v", err)
	}

	start := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	mid := time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 2, 15, 0, 0, 0, 0, time.UTC)
	adjEnd := time.Date(2027, 2, 28, 0, 0, 0, 0, time.UTC)

	// 1. Create initial held booking [2027-02-01, 2027-02-15)
	bookingA, err := salesSvc.CreateBooking(ctx, domain.Booking{
		OrgID:       orgA,
		FaceID:      faceA,
		ClientID:    clientA.ID,
		Status:      domain.BookingStatusHeld,
		PeriodStart: start,
		PeriodEnd:   end,
		AmountKES:   250000,
		CreatedBy:   userA,
	})
	if err != nil {
		t.Fatalf("create bookingA: %v", err)
	}

	// 2. Overlapping booking [2027-02-10, 2027-02-20) must fail with ErrBookingConflict (23P01)
	_, err = salesSvc.CreateBooking(ctx, domain.Booking{
		OrgID:       orgA,
		FaceID:      faceA,
		ClientID:    clientA.ID,
		Status:      domain.BookingStatusConfirmed,
		PeriodStart: mid,
		PeriodEnd:   adjEnd,
		AmountKES:   300000,
		CreatedBy:   userA,
	})
	if !errors.Is(err, domain.ErrBookingConflict) {
		t.Fatalf("overlap err = %v, want domain.ErrBookingConflict", err)
	}

	// 3. Adjacent non-overlapping booking [2027-02-15, 2027-02-28) must succeed
	_, err = salesSvc.CreateBooking(ctx, domain.Booking{
		OrgID:       orgA,
		FaceID:      faceA,
		ClientID:    clientA.ID,
		Status:      domain.BookingStatusConfirmed,
		PeriodStart: end,
		PeriodEnd:   adjEnd,
		AmountKES:   350000,
		CreatedBy:   userA,
	})
	if err != nil {
		t.Fatalf("adjacent booking: %v", err)
	}

	// 4. Cross-tenant RLS isolation: orgB must see 0 clients and 0 bookings
	clientsB, err := salesSvc.ListClients(ctx, orgB)
	if err != nil {
		t.Fatalf("list clientsB: %v", err)
	}
	if len(clientsB) != 0 {
		t.Fatalf("orgB clients len = %d, want 0", len(clientsB))
	}

	bookingsB, err := salesSvc.ListBookings(ctx, orgB)
	if err != nil {
		t.Fatalf("list bookingsB: %v", err)
	}
	if len(bookingsB) != 0 {
		t.Fatalf("orgB bookings len = %d, want 0", len(bookingsB))
	}

	// 5. Proof submission idempotency on (org_id, client_uuid)
	clientUUID := uuid.New()
	proofInput := domain.Proof{
		OrgID:       orgA,
		BookingID:   bookingA.ID,
		FaceID:      faceA,
		ClientUUID:  clientUUID,
		ObjectKey:   "proofs/org-a/" + clientUUID.String() + ".jpg",
		CapturedAt:  time.Now().UTC(),
		Latitude:    -1.2921,
		Longitude:   36.8219,
		AccuracyM:   8.5,
		DistanceM:   4.2,
		Flagged:     false,
		SubmittedBy: userA,
	}
	p1, err := salesSvc.SubmitProof(ctx, proofInput)
	if err != nil {
		t.Fatalf("submit proof 1: %v", err)
	}
	p2, err := salesSvc.SubmitProof(ctx, proofInput)
	if err != nil {
		t.Fatalf("submit proof 2: %v", err)
	}
	if p1.ID != p2.ID {
		t.Fatalf("proof idempotency mismatch: %s != %s", p1.ID, p2.ID)
	}
}
