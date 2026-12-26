package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strconv"
	"strings"
)

// DefaultJWTSecret is the legacy insecure fallback and must never be used.
const DefaultJWTSecret = "your-super-secret-key-change-in-production"

// ResolveJWTSecret validates the configured JWT secret. In production an empty,
// default, or short (<32 bytes) secret is rejected; in development a random secret is generated.
func ResolveJWTSecret(cfg *Config) (secret string, warning string, err error) {
	isDev := strings.EqualFold(cfg.Env, "development") || strings.EqualFold(cfg.Env, "test")
	configured := strings.TrimSpace(cfg.JWTSecret)
	if configured != "" && configured != DefaultJWTSecret {
		if !isDev && len(configured) < 32 {
			return "", "", errors.New("JWT_SECRET must be at least 32 characters in production")
		}
		return configured, "", nil
	}

	if !isDev {
		return "", "", errors.New("JWT_SECRET must be set to a strong unique value in production (do not use the default value)")
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	generated := hex.EncodeToString(buf)
	return generated, "JWT_SECRET is missing or insecure; generated a random ephemeral secret for this development server (tokens will be invalidated on restart)", nil
}

type Config struct {
	DatabaseURL string
	JWTSecret   string
	JWTExpiry   int // hours
	Port        string
	Env         string
	FrontendURL string
	UploadDir   string
	// Email configuration
	SMTPEnabled  bool
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	FromEmail    string
	FromName     string
}

func Load() *Config {
	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://app:password@localhost:5432/cong_alameda?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", ""),
		JWTExpiry:   getEnvInt("JWT_EXPIRY_HOURS", 24),
		Port:        getEnv("PORT", "8080"),
		Env:         getEnv("ENV", "development"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:4200"),
		UploadDir:   getEnv("UPLOADS_DIR", "./uploads"),
		// Email configuration
		SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     getEnv("SMTP_PORT", "587"),
		SMTPUsername: getEnv("SMTP_USERNAME", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		FromEmail:    getEnv("FROM_EMAIL", "noreply@congalameda.org"),
		FromName:     getEnv("FROM_NAME", "Congregación Alameda"),
		SMTPEnabled:  getEnvBool("SMTP_ENABLED", false),
	}
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
