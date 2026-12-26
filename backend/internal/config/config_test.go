package config

import (
	"strings"
	"testing"
)

func TestLoad_DoesNotInjectDefaultJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	cfg := Load()
	if cfg.JWTSecret == DefaultJWTSecret {
		t.Fatalf("Load must not fall back to the hardcoded default JWT secret")
	}
}

func TestResolveJWTSecret_ProductionRejectsEmptySecret(t *testing.T) {
	cfg := &Config{Env: "production", JWTSecret: ""}
	if _, _, err := ResolveJWTSecret(cfg); err == nil {
		t.Fatal("expected error for empty JWT secret in production")
	}
}

func TestResolveJWTSecret_ProductionRejectsDefaultSecret(t *testing.T) {
	cfg := &Config{Env: "production", JWTSecret: DefaultJWTSecret}
	_, _, err := ResolveJWTSecret(cfg)
	if err == nil {
		t.Fatal("expected error for default JWT secret in production")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("error should mention JWT_SECRET, got: %v", err)
	}
}

func TestResolveJWTSecret_ProductionRejectsShortSecret(t *testing.T) {
	cfg := &Config{Env: "production", JWTSecret: "too-short-secret"}
	if _, _, err := ResolveJWTSecret(cfg); err == nil {
		t.Fatal("expected error for short JWT secret in production")
	}
}

func TestResolveJWTSecret_ProductionAcceptsCustomSecret(t *testing.T) {
	strong := "a-strong-custom-secret-at-least-32-chars"
	cfg := &Config{Env: "production", JWTSecret: strong}
	secret, warning, err := ResolveJWTSecret(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if secret != strong {
		t.Fatalf("expected configured secret, got %q", secret)
	}
	if warning != "" {
		t.Fatalf("expected no warning, got %q", warning)
	}
}

func TestResolveJWTSecret_DevelopmentGeneratesRandomSecretWhenMissing(t *testing.T) {
	cfg := &Config{Env: "development", JWTSecret: ""}
	secret1, warning, err := ResolveJWTSecret(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(secret1) < 32 {
		t.Fatalf("expected a long random secret, got length %d", len(secret1))
	}
	if warning == "" {
		t.Fatal("expected a warning when generating a random dev secret")
	}
	secret2, _, err := ResolveJWTSecret(&Config{Env: "development", JWTSecret: ""})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if secret1 == secret2 {
		t.Fatal("generated secrets should differ between calls")
	}
}

func TestResolveJWTSecret_DevelopmentRejectsDefaultAndGenerates(t *testing.T) {
	cfg := &Config{Env: "development", JWTSecret: DefaultJWTSecret}
	secret, warning, err := ResolveJWTSecret(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if secret == DefaultJWTSecret {
		t.Fatal("development must not use the hardcoded default secret")
	}
	if warning == "" {
		t.Fatal("expected a warning")
	}
}
