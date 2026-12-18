package app

import (
	"os"
	"path/filepath"
	"testing"
)

func pilotEnv(t *testing.T, env map[string]string) {
	t.Helper()
	envFile := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(envFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MOBTALE_ENV_FILE", envFile)
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://nobody@127.0.0.1:1/none")
	t.Setenv("MOBTALE_LOG_LEVEL", "error")
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestRunPilotRefusesProduction(t *testing.T) {
	pilotEnv(t, map[string]string{"MOBTALE_ENV": "production", "MOBTALE_ADMIN_TOKEN": "token"})
	if code := RunPilot(); code != 1 {
		t.Fatalf("exit code %d in production, want 1", code)
	}
}

func TestRunPilotNeedsTheAdminToken(t *testing.T) {
	pilotEnv(t, map[string]string{"MOBTALE_ENV": "dev", "MOBTALE_ADMIN_TOKEN": ""})
	if code := RunPilot(); code != 1 {
		t.Fatalf("exit code %d with no admin token, want 1", code)
	}
}

func TestRunPilotFailsWhenTheAPIIsNotThere(t *testing.T) {
	pilotEnv(t, map[string]string{
		"MOBTALE_ENV": "dev", "MOBTALE_ADMIN_TOKEN": "token",
		"MOBTALE_PILOT_BASE_URL": "http://127.0.0.1:1", "MOBTALE_PILOT_WEBHOOK_LISTEN_ADDR": "127.0.0.1:0",
		"MOBTALE_PILOT_REQUEST_TIMEOUT": "1s",
	})
	if code := RunPilot(); code != 1 {
		t.Fatalf("exit code %d with no API, want 1", code)
	}
}
