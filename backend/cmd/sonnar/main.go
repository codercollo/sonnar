package main

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"time"

	"github.com/codercollo/sonnar/backend/internal/auth"
	"github.com/codercollo/sonnar/backend/internal/config"
	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/handler"
	"github.com/codercollo/sonnar/backend/internal/payhero"
	"github.com/codercollo/sonnar/backend/internal/service"
	"github.com/codercollo/sonnar/backend/internal/store"
	"github.com/codercollo/sonnar/backend/migrations"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	subcmd := os.Args[1]
	switch subcmd {
	case "api":
		runAPI()
	case "migrate":
		runMigrate()
	case "seed":
		runSeed()
	case "worker":
		// Stubbed for M2+ (worker runner and schedules).
		fmt.Fprintln(os.Stderr, "worker subcommand is stubbed for M2+")
		os.Exit(1)
	default:
		usage()
		os.Exit(2)
	}
}

func runAPI() {
	cfg, err := config.Load(version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db error: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	authSvc := auth.NewService(pool)
	authHandler := handler.NewAuthHandler(authSvc)

	invStore := store.NewInventoryStore(pool)
	invSvc := service.NewInventoryService(invStore)
	sitesHandler := handler.NewSitesHandler(invSvc)

	salesStore := store.NewSalesStore(pool)
	salesSvc := service.NewSalesService(salesStore)
	salesHandler := handler.NewSalesHandler(salesSvc)

	billingStore := store.NewBillingStore(pool)
	// Swap these env reads for typed config.Load fields once added to internal/config.
	baseURL := os.Getenv("PAYHERO_BASE_URL")
	if baseURL == "" {
		baseURL = "https://backend.payhero.co.ke"
	}
	phClient := payhero.NewClient(payhero.Config{
		BaseURL:    baseURL,
		BasicToken: os.Getenv("PAYHERO_AUTH_TOKEN"),
		Timeout:    10 * time.Second,
	})

	var channelID int64
	_, _ = fmt.Sscanf(os.Getenv("PAYHERO_CHANNEL_ID"), "%d", &channelID)
	midCap := int64(35_000)
	largeCap := int64(50_000)
	policy := domain.LadderPolicy{
		RateKES:       200,
		SmallFloorKES: 5_000,
		MidFloorKES:   7_500,
		MidCapKES:     &midCap,
		LargeFloorKES: 40_000,
		LargeCapKES:   &largeCap,
	}
	billingSvc := service.NewBillingService(
		billingStore,
		phClient,
		channelID,
		os.Getenv("PAYHERO_CALLBACK_URL"),
		policy,
	)
	billingHandler := handler.NewBillingHandler(billingSvc)

	opsHandler := handler.NewOpsHandler(cfg.Env, cfg.Version, pool.Pool.Ping)
	r := handler.NewRouter(pool, opsHandler, authHandler, sitesHandler, salesHandler, billingHandler, authSvc)

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      r,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
			os.Exit(1)
		}
	}
}

func runMigrate() {
	dir := "up"
	if len(os.Args) >= 3 {
		dir = os.Args[2]
	}
	cfg, err := config.Load(version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db error: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	pattern := "*.up.sql"
	reverse := false
	if dir == "down" {
		pattern = "*.down.sql"
		reverse = true
	}
	files, err := fs.Glob(migrations.FS, pattern)
	if err != nil {
		fmt.Fprintf(os.Stderr, "glob migrations: %v\n", err)
		os.Exit(1)
	}
	sort.Strings(files)
	if reverse {
		for i, j := 0, len(files)-1; i < j; i, j = i+1, j-1 {
			files[i], files[j] = files[j], files[i]
		}
	}
	for _, f := range files {
		b, err := migrations.FS.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", f, err)
			os.Exit(1)
		}
		if _, err := pool.Pool.Exec(ctx, string(b)); err != nil {
			fmt.Fprintf(os.Stderr, "exec %s: %v\n", f, err)
			os.Exit(1)
		}
	}
}

func runSeed() {
	cfg, err := config.Load(version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db error: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	res, err := db.SeedMockData(ctx, pool)
	if err != nil {
		fmt.Fprintf(os.Stderr, "seed error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("seeded org_a=%s org_b=%s\n", res.OrgA, res.OrgB)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: sonnar <api|worker|migrate|seed>")
}
