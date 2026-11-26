package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvTableDriven(t *testing.T) {
	_ = os.Unsetenv("CONFIG_PATH")
	_ = os.Unsetenv("PAYMENT_PROVIDER")
	_ = os.Unsetenv("STRIPE_SECRET_KEY")
	_ = os.Unsetenv("FRONTEND_BASE_URL")

	tests := []struct {
		name      string
		env       string
		wantDB    string
		wantURI   string
		wantError bool
	}{
		{name: "development", env: "development", wantDB: "ecommerce", wantURI: "mongodb://localhost:27017"},
		{name: "docker profile", env: "development.docker", wantDB: "ecommerce", wantURI: "mongodb://mongo:27017"},
		{name: "missing env file", env: "does-not-exist", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := LoadEnv(tt.env)
			if tt.wantError {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadEnv() error = %v", err)
			}
			if cfg.MongoDatabase != tt.wantDB {
				t.Errorf("MongoDatabase = %q; want %q", cfg.MongoDatabase, tt.wantDB)
			}
			if cfg.MongoURI != tt.wantURI {
				t.Errorf("MongoURI = %q; want %q", cfg.MongoURI, tt.wantURI)
			}
			if cfg.PaymentProvider != "fake" {
				t.Errorf("PaymentProvider = %q; want fake", cfg.PaymentProvider)
			}
		})
	}
}

func TestLoadReadsAppEnv(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env == "" || cfg.MongoDatabase == "" {
		t.Fatal("expected development config")
	}
}

func TestLoadEnvBranches(t *testing.T) {
	clearEnv := func() {
		t.Setenv("CONFIG_PATH", "")
		t.Setenv("APP_ENV", "")
		t.Setenv("PAYMENT_PROVIDER", "")
		t.Setenv("STRIPE_SECRET_KEY", "")
		t.Setenv("STRIPE_WEBHOOK_SECRET", "")
		t.Setenv("STRIPE_PUBLISHABLE_KEY", "")
		t.Setenv("FRONTEND_BASE_URL", "")
	}
	clearEnv()
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	base := `
app:
  env: ""
  http_addr: ""
  frontend_base_url: ""
  public_base_url: ""
mongodb:
  uri: "mongodb://localhost:27017"
  database: ""
auth:
  jwt_secret: "dev-only-change-me-please-32chars"
  token_ttl: ""
  firebase_project_id: ""
payment:
  provider: ""
  reservation_ttl: ""
  stripe_secret_key: ""
  stripe_webhook_secret: ""
  stripe_publishable_key: ""
`
	t.Setenv("CONFIG_PATH", write("base.yml", base))
	t.Setenv("PAYMENT_PROVIDER", "stripe")
	t.Setenv("STRIPE_SECRET_KEY", "sk_test_local")
	t.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_local")
	t.Setenv("STRIPE_PUBLISHABLE_KEY", "pk_test_local")
	t.Setenv("FRONTEND_BASE_URL", "http://localhost:5174/")
	cfg, err := LoadEnv("ignored")
	if err != nil || cfg.PaymentProvider != "stripe" || cfg.FrontendBaseURL != "http://localhost:5174" {
		t.Fatalf("overrides = %+v, %v", cfg, err)
	}

	cases := []struct {
		name string
		body string
		env  string
	}{
		{name: "bad yaml", body: ":\n"},
		{name: "bad token ttl", body: stringsReplaceTTL(base, "token_ttl: nope")},
		{name: "bad reservation", body: stringsReplaceTTL(base, "reservation_ttl: nope")},
		{name: "stripe without secret", body: "payment:\n  provider: stripe\n", env: "stripe-empty"},
		{name: "unknown provider", body: base, env: "nope"},
		{name: "missing mongo", body: "mongodb:\n  uri: \"\"\nauth:\n  jwt_secret: \"dev-only-change-me-please-32chars\"\n"},
		{name: "short jwt", body: "mongodb:\n  uri: \"mongodb://localhost:27017\"\nauth:\n  jwt_secret: \"short\"\n"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv()
			t.Setenv("CONFIG_PATH", write(tt.name+".yml", tt.body))
			if tt.env != "" && tt.env != "stripe-empty" {
				t.Setenv("PAYMENT_PROVIDER", tt.env)
			}
			if _, err := LoadEnv("development"); err == nil {
				t.Fatal("expected error")
			}
		})
	}

	clearEnv()
	t.Setenv("CONFIG_PATH", filepath.Join(dir, "missing.yml"))
	if _, err := LoadEnv("development"); err == nil {
		t.Fatal("expected missing file")
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(wd, "..", "..", "..")
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	disk := filepath.Join("internal", "environment", "config", "zzcover.yml")
	if err := os.WriteFile(disk, []byte(base), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(disk) })
	clearEnv()
	if _, err := LoadEnv("zzcover"); err != nil {
		t.Fatal(err)
	}
}

func stringsReplaceTTL(body, replacement string) string {
	if replacement == "token_ttl: nope" {
		return replaceOnce(body, "token_ttl: \"\"", "token_ttl: nope")
	}
	return replaceOnce(body, "reservation_ttl: \"\"", "reservation_ttl: nope")
}

func replaceOnce(body, old, next string) string {
	i := indexOf(body, old)
	if i < 0 {
		return body
	}
	return body[:i] + next + body[i+len(old):]
}

func indexOf(s, part string) int {
	for i := 0; i+len(part) <= len(s); i++ {
		if s[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}
