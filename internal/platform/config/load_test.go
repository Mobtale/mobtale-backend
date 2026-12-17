package config

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLoadReadsEnvFile(t *testing.T) {
	unsetEnv(t, "MOBTALE_DATABASE_URL", "MOBTALE_HTTP_READ_TIMEOUT", "MOBTALE_ADMIN_TOKEN", "MOBTALE_SDK_SESSION_TTL", "MOBTALE_SDK_SESSION_PER_USER_LIMIT", "MOBTALE_SDK_MIN_VERSION", "MOBTALE_CREDIT_VALUE_PAISE")
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, "MOBTALE_DATABASE_URL=postgres://from-file\nMOBTALE_HTTP_READ_TIMEOUT=30s\nMOBTALE_ADMIN_TOKEN=file-token\n"))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.URL != "postgres://from-file" || cfg.HTTP.ReadTimeout != 30*time.Second || cfg.Admin.Token != "file-token" {
		t.Fatalf("values from the env file were not used: %+v", cfg)
	}
	if cfg.HTTP.WriteTimeout != 15*time.Second || cfg.Session.TTL != 15*time.Minute || cfg.Session.PerUserLimit != 10 {
		t.Fatalf("WriteTimeout = %v, Session = %+v, want the defaults", cfg.HTTP.WriteTimeout, cfg.Session)
	}
	if cfg.SDK.MinVersion.Major != 1 || cfg.SDK.MinVersion.Minor != 0 || cfg.SDK.MinVersion.Patch != 0 {
		t.Fatalf("SDK.MinVersion = %+v, want 1.0.0", cfg.SDK.MinVersion)
	}
	if cfg.Credits.ValuePaise != 100 {
		t.Fatalf("Credits.ValuePaise = %d, want 100 (1 credit = Rs 1)", cfg.Credits.ValuePaise)
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_HTTP_READ_TIMEOUT", "15")
	t.Setenv("MOBTALE_DB_MAX_CONNS", "twenty")
	t.Setenv("MOBTALE_AUTO_MIGRATE", "yes please")
	t.Setenv("MOBTALE_SDK_MIN_VERSION", "latest")

	_, err := Load()
	if err == nil {
		t.Fatal("want an error for bad values")
	}
	for _, key := range []string{"MOBTALE_HTTP_READ_TIMEOUT", "MOBTALE_DB_MAX_CONNS", "MOBTALE_AUTO_MIGRATE", "MOBTALE_SDK_MIN_VERSION"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error %q does not name %s", err, key)
		}
	}
}

func TestLoadNeedsDatabaseURL(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	unsetEnv(t, "MOBTALE_DATABASE_URL")
	if _, err := Load(); !errors.Is(err, ErrMissingDatabaseURL) {
		t.Fatalf("err = %v, want ErrMissingDatabaseURL", err)
	}
}

func TestLoadFailsWhenNamedEnvFileIsMissing(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", t.TempDir()+"/missing.env")
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	if _, err := Load(); err == nil {
		t.Fatal("want an error when MOBTALE_ENV_FILE points at a missing file")
	}
}
