package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/payhero"
	"github.com/codercollo/sonnar/backend/internal/service"
	"github.com/codercollo/sonnar/backend/internal/store"
	"github.com/google/uuid"
)

func TestBillingIdempotencyAndWebhookReplay(t *testing.T) {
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

	var stkCalls int
	mockPH := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stkCalls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success":   true,
			"status":    "Queued",
			"reference": "ph_ref_001",
		})
	}))
	defer mockPH.Close()

	orgID := uuid.New()
	invID := uuid.New()
	period := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	// Seed org, subscription, and open invoice for the test run.
	if _, err := pool.Pool.Exec(ctx, `
		INSERT INTO organizations (id, name, billing_email)
		VALUES ($1, 'Smoke Test OOH', 'billing@smoke.example')
	`, orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	if _, err := pool.Pool.Exec(ctx, `
		INSERT INTO subscriptions (org_id, status, trial_ends_at)
		VALUES ($1, 'trial', now() + interval '30 days')
	`, orgID); err != nil {
		t.Fatalf("seed sub: %v", err)
	}
	if _, err := pool.Pool.Exec(ctx, `
		INSERT INTO invoices (id, org_id, period_month, tier, rate_kes, floor_kes, cap_kes, face_count, amount_kes, status, due_date)
		VALUES ($1, $2, $3, 'small', 200, 5000, NULL, 10, 5000, 'open', $4)
	`, invID, orgID, period, period.AddDate(0, 0, 14)); err != nil {
		t.Fatalf("seed invoice: %v", err)
	}

	billingStore := store.NewBillingStore(pool)
	phClient := payhero.NewClient(payhero.Config{
		BaseURL:    mockPH.URL,
		BasicToken: "dGVzdDp0ZXN0",
		Timeout:    5 * time.Second,
	})
	midCap := int64(35_000)
	largeCap := int64(50_000)
	svc := service.NewBillingService(
		billingStore,
		phClient,
		1,
		"https://example.invalid/api/v1/webhooks/payhero",
		domain.LadderPolicy{
			RateKES:       200,
			SmallFloorKES: 5_000,
			MidFloorKES:   7_500,
			MidCapKES:     &midCap,
			LargeFloorKES: 40_000,
			LargeCapKES:   &largeCap,
		},
	)

	// 1. First STK push creates + queues attempt.
	a1, err := svc.InitiateInvoicePayment(ctx, orgID, invID, "idem-1", "254700000000")
	if err != nil {
		t.Fatalf("initiate #1: %v", err)
	}
	if a1.Status != domain.AttemptQueued || stkCalls != 1 {
		t.Fatalf("got status=%s calls=%d, want queued & 1", a1.Status, stkCalls)
	}

	// 2. Replay with same Idempotency-Key returns same attempt without extra STK call.
	a2, err := svc.InitiateInvoicePayment(ctx, orgID, invID, "idem-1", "254700000000")
	if err != nil {
		t.Fatalf("initiate replay: %v", err)
	}
	if a2.ID != a1.ID || stkCalls != 1 {
		t.Fatalf("replay mismatch: got id=%s calls=%d", a2.ID, stkCalls)
	}

	// 3. Conflicting key while unresolved hits one_unresolved_attempt -> ErrConflict.
	if _, err := svc.InitiateInvoicePayment(ctx, orgID, invID, "idem-2", "254700000000"); err != domain.ErrConflict {
		t.Fatalf("expected ErrConflict, got %v", err)
	}

	// 4. Callback settles invoice & subscription; replay is a no-op.
	cbPayload, _ := json.Marshal(map[string]any{
		"status":             "success",
		"external_reference": a1.ID.String(),
	})
	if err := svc.HandlePayHeroCallback(ctx, cbPayload); err != nil {
		t.Fatalf("callback #1: %v", err)
	}
	if err := svc.HandlePayHeroCallback(ctx, cbPayload); err != nil {
		t.Fatalf("callback replay: %v", err)
	}

	var eventCount int
	if err := pool.Pool.QueryRow(ctx, `SELECT count(*) FROM payment_events WHERE attempt_id = $1`, a1.ID).Scan(&eventCount); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if eventCount != 1 {
		t.Fatalf("expected 1 payment_event after replay, got %d", eventCount)
	}

	inv, err := billingStore.GetInvoice(ctx, orgID, invID)
	if err != nil || inv.Status != domain.InvoicePaid || inv.PaidAt == nil {
		t.Fatalf("invoice not paid: %+v err=%v", inv, err)
	}
	sub, err := billingStore.GetSubscription(ctx, orgID)
	if err != nil || sub.Status != domain.SubscriptionActive {
		t.Fatalf("subscription not active: %+v err=%v", sub, err)
	}

	// 5. Unknown external_reference records payment_events with org_id IS NULL.
	unknownBody := []byte(`{"status":"success","external_reference":"00000000-0000-0000-0000-000000000000"}`)
	if err := svc.HandlePayHeroCallback(ctx, unknownBody); err != nil {
		t.Fatalf("unknown callback: %v", err)
	}
	var nullOrgEvents int
	if err := pool.Pool.QueryRow(ctx, `
		SELECT count(*) FROM payment_events
		WHERE body_hash = sha256($1::bytea) AND org_id IS NULL
	`, unknownBody).Scan(&nullOrgEvents); err != nil {
		t.Fatalf("count null org events: %v", err)
	}
	if nullOrgEvents != 1 {
		t.Fatalf("expected 1 null-org payment_event, got %d", nullOrgEvents)
	}

	_ = bytes.NewReader(cbPayload)
}
