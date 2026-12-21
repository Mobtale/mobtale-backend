package config

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func TestLoadReadsThePayoutProfileKey(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	key := bytes.Repeat([]byte{9}, 32)
	t.Setenv("MOBTALE_PAYOUT_PROFILE_KEY", base64.StdEncoding.EncodeToString(key))
	t.Setenv("MOBTALE_PAYOUT_PROFILE_KEY_VERSION", "2")
	cfg, err := Load()
	if err != nil || !bytes.Equal(cfg.PayoutProfiles.Key, key) || cfg.PayoutProfiles.KeyVersion != 2 {
		t.Fatalf("payout profiles %+v, %v", cfg.PayoutProfiles.KeyVersion, err)
	}
}

func TestLoadLeavesPayoutProfilesOffWithoutAKey(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	unsetEnv(t, "MOBTALE_PAYOUT_PROFILE_KEY", "MOBTALE_PAYOUT_PROFILE_KEY_VERSION")
	cfg, err := Load()
	if err != nil || cfg.PayoutProfiles.Key != nil || cfg.PayoutProfiles.KeyVersion != 1 {
		t.Fatalf("payout profiles version %d, key set %t, %v", cfg.PayoutProfiles.KeyVersion, cfg.PayoutProfiles.Key != nil, err)
	}
}

func TestLoadRejectsABadPayoutProfileKey(t *testing.T) {
	for _, tc := range []struct{ key, version string }{
		{"not base64!", "1"},
		{base64.StdEncoding.EncodeToString(make([]byte, 16)), "1"},
		{base64.StdEncoding.EncodeToString(make([]byte, 32)), "40000"},
	} {
		t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
		t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
		t.Setenv("MOBTALE_PAYOUT_PROFILE_KEY", tc.key)
		t.Setenv("MOBTALE_PAYOUT_PROFILE_KEY_VERSION", tc.version)
		if _, err := Load(); !errors.Is(err, ErrPayoutProfileKey) {
			t.Errorf("key of %d characters, version %s: %v", len(tc.key), tc.version, err)
		}
	}
}
