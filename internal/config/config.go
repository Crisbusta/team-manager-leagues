// Package config loads the service configuration from the environment.
//
// Secrets (JWT_SECRET, DATABASE_URL) can also come from a file named by the
// same variable with a _FILE suffix, which is how Docker secrets are mounted.
// With APP_ENV=production the service refuses to start on a missing or weak
// secret instead of falling back to a development default.
package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	devJWTSecret      = "dev-secret-change-me"
	minJWTSecretBytes = 32
)

// Config holds runtime configuration loaded from environment.
type Config struct {
	Production  bool
	Port        string
	DatabaseURL string
	// JWTSecret verifies the access tokens the auth service signs.
	JWTSecret string
}

// Load reads the configuration and validates it for the current APP_ENV.
func Load() (Config, error) {
	dbURL, err := secret("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}
	jwtSecret, err := secret("JWT_SECRET")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Production:  os.Getenv("APP_ENV") == "production",
		Port:        getenv("PORT", "8080"),
		DatabaseURL: dbURL,
		JWTSecret:   jwtSecret,
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if !c.Production {
		if c.JWTSecret == "" {
			c.JWTSecret = devJWTSecret
			log.Println("warning: using the development JWT secret; set JWT_SECRET outside development")
		}
		return nil
	}
	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required in production"))
	}
	if c.JWTSecret == devJWTSecret || len(c.JWTSecret) < minJWTSecretBytes {
		errs = append(errs, fmt.Errorf("JWT_SECRET must be at least %d bytes and not the development value", minJWTSecretBytes))
	}
	return errors.Join(errs...)
}

// secret returns the value of key, or the contents of the file named by
// key_FILE. Setting both is an error, so a stale variable never wins silently.
func secret(key string) (string, error) {
	value := os.Getenv(key)
	path := os.Getenv(key + "_FILE")
	switch {
	case path == "":
		return value, nil
	case value != "":
		return "", fmt.Errorf("set %s or %s_FILE, not both", key, key)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s_FILE: %w", key, err)
	}
	return strings.TrimSpace(string(b)), nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
