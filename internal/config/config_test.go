package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const strongSecret = "0123456789abcdef0123456789abcdef-strong"

// clearEnv blanks every variable Load reads, so the host environment never
// leaks into a test.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"APP_ENV", "PORT", "DATABASE_URL", "DATABASE_URL_FILE", "JWT_SECRET", "JWT_SECRET_FILE"} {
		t.Setenv(k, "")
	}
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSecretsAreReadFromFiles(t *testing.T) {
	clearEnv(t)
	t.Setenv("JWT_SECRET_FILE", writeFile(t, strongSecret+"\n"))
	t.Setenv("DATABASE_URL_FILE", writeFile(t, "postgres://app@db/x\n"))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTSecret != strongSecret || cfg.DatabaseURL != "postgres://app@db/x" {
		t.Fatalf("secrets not read from files (trailing newline must be trimmed): %+v", cfg)
	}
}

func TestSettingAValueAndItsFileIsAnError(t *testing.T) {
	clearEnv(t)
	t.Setenv("JWT_SECRET", strongSecret)
	t.Setenv("JWT_SECRET_FILE", writeFile(t, strongSecret))

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Fatalf("want a 'not both' error, got %v", err)
	}
}

func TestDevelopmentFallsBackToTheDevSecret(t *testing.T) {
	clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Production || cfg.JWTSecret != devJWTSecret || cfg.Port != "8080" {
		t.Fatalf("unexpected development config: %+v", cfg)
	}
}

func TestProductionRefusesWeakOrMissingSettings(t *testing.T) {
	cases := map[string]map[string]string{
		"no database url":  {"JWT_SECRET": strongSecret},
		"dev jwt secret":   {"JWT_SECRET": devJWTSecret, "DATABASE_URL": "postgres://db"},
		"short jwt secret": {"JWT_SECRET": "short", "DATABASE_URL": "postgres://db"},
		"no jwt secret":    {"DATABASE_URL": "postgres://db"},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("APP_ENV", "production")
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil {
				t.Fatal("want production to refuse this configuration")
			}
		})
	}
}

func TestProductionAcceptsStrongSettings(t *testing.T) {
	clearEnv(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", strongSecret)
	t.Setenv("DATABASE_URL", "postgres://db")

	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}
