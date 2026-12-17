package config

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLoadReadsEnvFile(t *testing.T) {
	unsetEnv(t, "MOBTALE_DATABASE_URL", "MOBTALE_HTTP_READ_TIMEOUT", "MOBTALE_ADMIN_TOKEN", "MOBTALE_SDK_SESSION_TTL")
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, "MOBTALE_DATABASE_URL=postgres://from-file\nMOBTALE_HTTP_READ_TIMEOUT=30s\nMOBTALE_ADMIN_TOKEN=file-token\n"))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.URL != "postgres://from-file" || cfg.HTTP.ReadTimeout != 30*time.Second || cfg.Admin.Token != "file-token" {
		t.Fatalf("values from the env file were not used: %+v", cfg)
	}
	if cfg.HTTP.WriteTimeout != 15*time.Second || cfg.Session.TTL != 15*time.Minute {
		t.Fatalf("WriteTimeout = %v, Session.TTL = %v, want the defaults", cfg.HTTP.WriteTimeout, cfg.Session.TTL)
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_HTTP_READ_TIMEOUT", "15")
	t.Setenv("MOBTALE_DB_MAX_CONNS", "twenty")
	t.Setenv("MOBTALE_AUTO_MIGRATE", "yes please")

	_, err := Load()
	if err == nil {
		t.Fatal("want an error for bad values")
	}
	for _, key := range []string{"MOBTALE_HTTP_READ_TIMEOUT", "MOBTALE_DB_MAX_CONNS", "MOBTALE_AUTO_MIGRATE"} {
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
