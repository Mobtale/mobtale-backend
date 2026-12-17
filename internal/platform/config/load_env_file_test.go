package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadEnvFileSetsValues(t *testing.T) {
	unsetEnv(t, "MT_A", "MT_B", "MT_C", "MT_D", "MT_E")
	path := writeEnvFile(t, `
# comment
MT_A=plain
MT_B = "double quoted"
export MT_C='single quoted'
MT_D=has=equals
MT_E=
`)
	if err := loadEnvFile(path, true); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"MT_A": "plain", "MT_B": "double quoted", "MT_C": "single quoted", "MT_D": "has=equals", "MT_E": ""}
	for k, v := range want {
		if got, ok := os.LookupEnv(k); !ok || got != v {
			t.Errorf("%s = %q (set %v), want %q", k, got, ok, v)
		}
	}
}

func TestLoadEnvFileKeepsRealEnvironment(t *testing.T) {
	t.Setenv("MT_REAL", "from-environment")
	path := writeEnvFile(t, "MT_REAL=from-file\n")
	if err := loadEnvFile(path, true); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("MT_REAL"); got != "from-environment" {
		t.Fatalf("MT_REAL = %q, want the real environment to win", got)
	}
}

func TestLoadEnvFileMissing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.env")
	if err := loadEnvFile(missing, false); err != nil {
		t.Fatalf("optional missing file: %v", err)
	}
	if err := loadEnvFile(missing, true); err == nil {
		t.Fatal("required missing file: want an error")
	}
}

func TestLoadEnvFileRejectsBadLine(t *testing.T) {
	path := writeEnvFile(t, "MT_OK=1\nnot a setting\n")
	err := loadEnvFile(path, true)
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v, want it to name line 2", err)
	}
}
