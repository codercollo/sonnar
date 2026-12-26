package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env            string
	Version        string
	HTTPAddr       string
	DatabaseURL    string
	DBMaxConns     int32
	TrialDays      int
	BillingRateKES int64
	SmallFloorKES  int64
	SmallCapKES    *int64
	MidFloorKES    int64
	MidCapKES      *int64
	LargeFloorKES  int64
	LargeCapKES    *int64
	PayHeroBaseURL string
}

func Load(version string) (Config, error) {
	rawEnv := getEnv("APP_ENV", "dev")
	env, err := normalizeEnv(rawEnv)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Env:            env,
		Version:        version,
		HTTPAddr:       getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		DBMaxConns:     16,
		TrialDays:      30,
		BillingRateKES: 200,
		SmallFloorKES:  5000,
		MidFloorKES:    7500,
		LargeFloorKES:  7500,
		PayHeroBaseURL: getEnv("PAYHERO_BASE_URL", "https://backend.payhero.co.ke"),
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

	cfg.SmallFloorKES, err = parseFloor("BILLING_SMALL_FLOOR_KES", cfg.SmallFloorKES)
	if err != nil {
		return Config{}, err
	}
	cfg.SmallCapKES, err = parseOptionalCap("BILLING_SMALL_CAP_KES", int64Ptr(35000))
	if err != nil {
		return Config{}, err
	}

	cfg.MidFloorKES, err = parseFloor("BILLING_MID_FLOOR_KES", cfg.MidFloorKES)
	if err != nil {
		return Config{}, err
	}
	cfg.MidCapKES, err = parseOptionalCap("BILLING_MID_CAP_KES", int64Ptr(35000))
	if err != nil {
		return Config{}, err
	}

	cfg.LargeFloorKES, err = parseFloor("BILLING_LARGE_FLOOR_KES", cfg.LargeFloorKES)
	if err != nil {
		return Config{}, err
	}
	cfg.LargeCapKES, err = parseOptionalCap("BILLING_LARGE_CAP_KES", nil)
	if err != nil {
		return Config{}, err
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if err := validateTier("small", cfg.SmallFloorKES, cfg.SmallCapKES); err != nil {
		return Config{}, err
	}
	if err := validateTier("mid", cfg.MidFloorKES, cfg.MidCapKES); err != nil {
		return Config{}, err
	}
	if err := validateTier("large", cfg.LargeFloorKES, cfg.LargeCapKES); err != nil {
		return Config{}, err
	}
	if cfg.Env == "prod" && strings.Contains(strings.ToLower(cfg.PayHeroBaseURL), "mock") {
		return Config{}, errors.New("prod cannot use mock PayHero URL")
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
