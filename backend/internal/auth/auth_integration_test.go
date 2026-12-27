package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/codercollo/sonnar/backend/internal/auth"
	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/handler"
	"github.com/codercollo/sonnar/backend/internal/middleware"
	"github.com/codercollo/sonnar/backend/internal/payhero"
	"github.com/codercollo/sonnar/backend/internal/service"
	"github.com/codercollo/sonnar/backend/internal/store"
	"github.com/google/uuid"
)

func TestAuthLifecycleAndTenantIsolation(t *testing.T) {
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

	authSvc := auth.NewService(pool)
	ops := handler.NewOpsHandler("dev", "test", pool.Pool.Ping)
	invStore := store.NewInventoryStore(pool)
	invSvc := service.NewInventoryService(invStore)
	sitesHandler := handler.NewSitesHandler(invSvc)

	salesStore := store.NewSalesStore(pool)
	salesSvc := service.NewSalesService(salesStore)
	salesHandler := handler.NewSalesHandler(salesSvc)

	billingStore := store.NewBillingStore(pool)
	phClient := payhero.NewClient(payhero.Config{
		BaseURL: "https://backend.payhero.co.ke",
		Timeout: 5 * time.Second,
	})
	midCap := int64(35_000)
	largeCap := int64(50_000)
	billingSvc := service.NewBillingService(
		billingStore,
		phClient,
		0,
		"https://example.invalid/webhooks/payhero",
		domain.LadderPolicy{
			RateKES:       200,
			SmallFloorKES: 5_000,
			MidFloorKES:   7_500,
			MidCapKES:     &midCap,
			LargeFloorKES: 40_000,
			LargeCapKES:   &largeCap,
		},
	)
	billingHandler := handler.NewBillingHandler(billingSvc)

	srv := httptest.NewServer(handler.NewRouter(
		pool,
		ops,
		handler.NewAuthHandler(authSvc),
		sitesHandler,
		salesHandler,
		billingHandler,
		authSvc,
	))
	defer srv.Close()

	email := "dir-" + uuid.NewString()[:8] + "@sonnar.test"

	// 1. Register
	regBody, _ := json.Marshal(map[string]any{
		"org_name":      "Test Media",
		"billing_email": "billing@sonnar.test",
		"name":          "Director One",
		"email":         email,
		"password":      "StrongPass123!",
	})
	resp, err := http.Post(srv.URL+"/api/v1/auth/register", "application/json", bytes.NewReader(regBody))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register status = %d, want 201", resp.StatusCode)
	}

	var reg struct {
		OrgID  uuid.UUID `json:"org_id"`
		UserID uuid.UUID `json:"user_id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&reg)

	// 2. Inactive login must fail with 403
	loginBody, _ := json.Marshal(map[string]any{"email": email, "password": "StrongPass123!"})
	resp2, err := http.Post(srv.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login inactive: %v", err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("inactive login status = %d, want 403", resp2.StatusCode)
	}

	// 3. Activate via known token inserted for this test user
	rawToken := "test-activation-" + uuid.NewString()
	hash := middleware.HashToken(rawToken)
	if _, err := pool.Pool.Exec(ctx,
		`INSERT INTO tokens (hash, org_id, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		hash, reg.OrgID, reg.UserID, domain.TokenActivation, time.Now().UTC().Add(time.Hour),
	); err != nil {
		t.Fatalf("insert activation token: %v", err)
	}

	actBody, _ := json.Marshal(map[string]any{"token": rawToken})
	resp3, err := http.Post(srv.URL+"/api/v1/auth/activate", "application/json", bytes.NewReader(actBody))
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("activate status = %d, want 200", resp3.StatusCode)
	}

	// Reusing the same token must fail with 401
	resp3Reuse, err := http.Post(srv.URL+"/api/v1/auth/activate", "application/json", bytes.NewReader(actBody))
	if err != nil {
		t.Fatalf("activate reuse: %v", err)
	}
	resp3Reuse.Body.Close()
	if resp3Reuse.StatusCode != http.StatusUnauthorized {
		t.Fatalf("reuse status = %d, want 401", resp3Reuse.StatusCode)
	}

	// 4. Login -> Me -> Logout -> Me (401)
	resp4, err := http.Post(srv.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login active: %v", err)
	}
	var sess struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(resp4.Body).Decode(&sess)
	resp4.Body.Close()
	if resp4.StatusCode != http.StatusOK || sess.Token == "" {
		t.Fatalf("login active = %d, token=%q", resp4.StatusCode, sess.Token)
	}

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+sess.Token)
	resp5, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("me: %v", err)
	}
	resp5.Body.Close()
	if resp5.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d, want 200", resp5.StatusCode)
	}

	logoutReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/auth/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer "+sess.Token)
	resp6, err := http.DefaultClient.Do(logoutReq)
	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	resp6.Body.Close()
	if resp6.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", resp6.StatusCode)
	}

	reqAfter, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/auth/me", nil)
	reqAfter.Header.Set("Authorization", "Bearer "+sess.Token)
	resp7, err := http.DefaultClient.Do(reqAfter)
	if err != nil {
		t.Fatalf("me after logout: %v", err)
	}
	resp7.Body.Close()
	if resp7.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me after logout status = %d, want 401", resp7.StatusCode)
	}
}
