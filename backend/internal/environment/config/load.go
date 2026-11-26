package config

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

//go:embed *.yml
var files embed.FS

type Config struct {
	Env                  string
	HTTPAddr             string
	FrontendBaseURL      string
	PublicBaseURL        string
	MongoURI             string
	MongoDatabase        string
	JWTSecret            string
	TokenTTL             time.Duration
	FirebaseProjectID    string
	PaymentProvider      string
	ReservationTTL       time.Duration
	StripeSecretKey      string
	StripeWebhookSecret  string
	StripePublishableKey string
	SourcePath           string
}

type fileConfig struct {
	App struct {
		Env             string `yaml:"env"`
		HTTPAddr        string `yaml:"http_addr"`
		FrontendBaseURL string `yaml:"frontend_base_url"`
		PublicBaseURL   string `yaml:"public_base_url"`
	} `yaml:"app"`
	MongoDB struct {
		URI      string `yaml:"uri"`
		Database string `yaml:"database"`
	} `yaml:"mongodb"`
	Auth struct {
		JWTSecret         string `yaml:"jwt_secret"`
		TokenTTL          string `yaml:"token_ttl"`
		FirebaseProjectID string `yaml:"firebase_project_id"`
	} `yaml:"auth"`
	Payment struct {
		Provider             string `yaml:"provider"`
		ReservationTTL       string `yaml:"reservation_ttl"`
		StripeSecretKey      string `yaml:"stripe_secret_key"`
		StripeWebhookSecret  string `yaml:"stripe_webhook_secret"`
		StripePublishableKey string `yaml:"stripe_publishable_key"`
	} `yaml:"payment"`
}

func Load() (Config, error) {
	envName := os.Getenv("APP_ENV")
	if envName == "" {
		envName = "development"
	}
	return LoadEnv(envName)
}

func LoadEnv(envName string) (Config, error) {
	raw, source, err := readYAML(envName)
	if err != nil {
		return Config{}, err
	}

	var fc fileConfig
	if err := yaml.Unmarshal(raw, &fc); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", source, err)
	}

	tokenTTL, err := time.ParseDuration(defaultString(fc.Auth.TokenTTL, "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid auth.token_ttl: %w", err)
	}
	reservationTTL, err := time.ParseDuration(defaultString(fc.Payment.ReservationTTL, "30m"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid payment.reservation_ttl: %w", err)
	}

	provider := defaultString(fc.Payment.Provider, "fake")
	if v := strings.TrimSpace(os.Getenv("PAYMENT_PROVIDER")); v != "" {
		provider = v
	}
	secret := fc.Payment.StripeSecretKey
	if v := strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY")); v != "" {
		secret = v
	}
	webhook := fc.Payment.StripeWebhookSecret
	if v := strings.TrimSpace(os.Getenv("STRIPE_WEBHOOK_SECRET")); v != "" {
		webhook = v
	}
	publishable := fc.Payment.StripePublishableKey
	if v := strings.TrimSpace(os.Getenv("STRIPE_PUBLISHABLE_KEY")); v != "" {
		publishable = v
	}
	frontend := defaultString(fc.App.FrontendBaseURL, "http://localhost:5173")
	if v := strings.TrimSpace(os.Getenv("FRONTEND_BASE_URL")); v != "" {
		frontend = strings.TrimRight(v, "/")
	}
	switch provider {
	case "fake":
	case "stripe":
		if secret == "" {
			return Config{}, fmt.Errorf("STRIPE_SECRET_KEY is required when the payment provider is stripe")
		}
	default:
		return Config{}, fmt.Errorf("unsupported payment provider %q", provider)
	}

	cfg := Config{
		Env:                  defaultString(fc.App.Env, envName),
		HTTPAddr:             defaultString(fc.App.HTTPAddr, ":8080"),
		FrontendBaseURL:      frontend,
		PublicBaseURL:        defaultString(fc.App.PublicBaseURL, "http://localhost:8080"),
		MongoURI:             fc.MongoDB.URI,
		MongoDatabase:        defaultString(fc.MongoDB.Database, "ecommerce"),
		JWTSecret:            fc.Auth.JWTSecret,
		TokenTTL:             tokenTTL,
		FirebaseProjectID:    fc.Auth.FirebaseProjectID,
		PaymentProvider:      provider,
		ReservationTTL:       reservationTTL,
		StripeSecretKey:      secret,
		StripeWebhookSecret:  webhook,
		StripePublishableKey: publishable,
		SourcePath:           source,
	}

	if cfg.MongoURI == "" {
		return Config{}, fmt.Errorf("mongodb.uri is required in %s", source)
	}
	if cfg.JWTSecret == "" || len(cfg.JWTSecret) < 16 {
		return Config{}, fmt.Errorf("auth.jwt_secret must be at least 16 characters")
	}
	return cfg, nil
}

func readYAML(envName string) ([]byte, string, error) {
	if path := os.Getenv("CONFIG_PATH"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, path, fmt.Errorf("read CONFIG_PATH %s: %w", path, err)
		}
		return raw, path, nil
	}

	name := envName + ".yml"
	if raw, err := files.ReadFile(name); err == nil {
		return raw, "embed:" + name, nil
	}

	candidates := []string{
		filepath.Join("internal", "environment", "config", name),
		filepath.Join("environment", "config", name),
	}
	for _, path := range candidates {
		raw, err := os.ReadFile(path)
		if err == nil {
			return raw, path, nil
		}
	}
	return nil, name, fmt.Errorf("environment file not found for APP_ENV=%s", envName)
}

func defaultString(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
