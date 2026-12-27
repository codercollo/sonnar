package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env                  string
	Version              string
	HTTPAddr             string
	DatabaseURL          string
	DBMaxConns           int32
	TrialDays            int
	BillingRateKES       int64
	BillingSmallFloorKES int64
	BillingSmallCapKES   *int64
	BillingMidFloorKES   int64
	BillingMidCapKES     *int64
	BillingLargeFloorKES int64
	BillingLargeCapKES   *int64
	PayHeroBaseURL       string
	PayHeroAuthToken     string
	PayHeroChannelID     int64
	PayHeroCallbackURL   string
}

func Load(version string) (Config, error) {
	rawEnv := getEnv("APP_ENV", "dev")
	env, err := normalizeEnv(rawEnv)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Env:                  env,
		Version:              version,
		HTTPAddr:             getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		DBMaxConns:           16,
		TrialDays:            30,
		BillingRateKES:       200,
		BillingSmallFloorKES: 5000,
		BillingMidFloorKES:   7500,
		BillingMidCapKES:     int64Ptr(35000),
		BillingLargeFloorKES: 40000,
		BillingLargeCapKES:   int64Ptr(50000),
		PayHeroBaseURL:       getEnv("PAYHERO_BASE_URL", "https://backend.payhero.co.ke"),
		PayHeroAuthToken:     strings.TrimSpace(os.Getenv("PAYHERO_AUTH_TOKEN")),
		PayHeroCallbackURL:   strings.TrimSpace(os.Getenv("PAYHERO_CALLBACK_URL")),
	}

	if v := os.Getenv("DB_MAX_CONNS"); v != "" {
		n, e := strconv.ParseInt(v, 10, 32)
		if e != nil || n <= 0 {
			return Config{}, errors.New("invalid DB_MAX_CONNS")
		}
		cfg.DBMaxConns = int32(n)
	}
	if v := os.Getenv("TRIAL_DAYS"); v != "" {
		cfg.TrialDays, err = strconv.Atoi(v)
		if err != nil || cfg.TrialDays < 0 {
			return Config{}, errors.New("invalid TRIAL_DAYS")
		}
	}
	if v := os.Getenv("BILLING_RATE_KES"); v != "" {
		cfg.BillingRateKES, err = strconv.ParseInt(v, 10, 64)
		if err != nil || cfg.BillingRateKES <= 0 {
			return Config{}, errors.New("invalid BILLING_RATE_KES")
		}
	}
	if v := strings.TrimSpace(os.Getenv("PAYHERO_CHANNEL_ID")); v != "" {
		ch, e := strconv.ParseInt(v, 10, 64)
		if e != nil || ch <= 0 {
			return Config{}, errors.New("invalid PAYHERO_CHANNEL_ID")
		}
		cfg.PayHeroChannelID = ch
	}

	cfg.BillingSmallFloorKES, err = parseFloor("BILLING_SMALL_FLOOR_KES", cfg.BillingSmallFloorKES)
	if err != nil {
		return Config{}, err
	}
	cfg.BillingSmallCapKES, err = parseOptionalCap("BILLING_SMALL_CAP_KES", cfg.BillingSmallCapKES)
	if err != nil {
		return Config{}, err
	}

	cfg.BillingMidFloorKES, err = parseFloor("BILLING_MID_FLOOR_KES", cfg.BillingMidFloorKES)
	if err != nil {
		return Config{}, err
	}
	cfg.BillingMidCapKES, err = parseOptionalCap("BILLING_MID_CAP_KES", cfg.BillingMidCapKES)
	if err != nil {
		return Config{}, err
	}

	cfg.BillingLargeFloorKES, err = parseFloor("BILLING_LARGE_FLOOR_KES", cfg.BillingLargeFloorKES)
	if err != nil {
		return Config{}, err
	}
	cfg.BillingLargeCapKES, err = parseOptionalCap("BILLING_LARGE_CAP_KES", cfg.BillingLargeCapKES)
	if err != nil {
		return Config{}, err
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if err := validateTier("small", cfg.BillingSmallFloorKES, cfg.BillingSmallCapKES); err != nil {
		return Config{}, err
	}
	if err := validateTier("mid", cfg.BillingMidFloorKES, cfg.BillingMidCapKES); err != nil {
		return Config{}, err
	}
	if err := validateTier("large", cfg.BillingLargeFloorKES, cfg.BillingLargeCapKES); err != nil {
		return Config{}, err
	}
	if cfg.Env == "prod" {
		if strings.Contains(strings.ToLower(cfg.PayHeroBaseURL), "mock") {
			return Config{}, errors.New("prod cannot use mock PayHero URL")
		}
		if cfg.PayHeroAuthToken == "" || cfg.PayHeroChannelID == 0 || cfg.PayHeroCallbackURL == "" {
			return Config{}, errors.New("PAYHERO_AUTH_TOKEN, PAYHERO_CHANNEL_ID, and PAYHERO_CALLBACK_URL are required in prod")
		}
	}
	return cfg, nil
}

func normalizeEnv(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "dev", "development":
		return "dev", nil
	case "staging":
		return "staging", nil
	case "prod", "production":
		return "prod", nil
	default:
		return "", fmt.Errorf("invalid APP_ENV %q (expected dev, staging, or prod)", raw)
	}
}

func validateTier(name string, floor int64, capVal *int64) error {
	if floor < 0 {
		return fmt.Errorf("%s floor must be non-negative", name)
	}
	if capVal != nil && floor > *capVal {
		return fmt.Errorf("%s floor (%d) exceeds cap (%d)", name, floor, *capVal)
	}
	return nil
}

func parseFloor(key string, def int64) (int64, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return n, nil
}

func parseOptionalCap(key string, def *int64) (*int64, error) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def, nil
	}
	v = strings.TrimSpace(v)
	if v == "" || strings.EqualFold(v, "none") {
		return nil, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return nil, fmt.Errorf("invalid %s", key)
	}
	return &n, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func int64Ptr(v int64) *int64 { return &v }
