package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/internal/services"
	"cong-alameda-backend/pkg/jwt"
)

func TestLogin_RateLimitsRepeatedFailedAttemptsWithoutLockingSuccess(t *testing.T) {
	userID := uuid.New()
	fail := false
	userSvc := &mockRecoveryUserService{
		loginFunc: func(_ context.Context, email, _ string) (*services.LoginResult, error) {
			if fail {
				return nil, services.ErrInvalidCredentials
			}
			return &services.LoginResult{
				Token: "token",
				User:  &models.User{ID: userID, Email: email, Rol: models.RolVisitante, Activo: true},
			}, nil
		},
	}
	handler := NewAuthHandler(userSvc, jwt.NewJWTManager("test-secret", 1), &mockRecoveryEmailService{}, services.NewRateLimiter(time.Minute))
	app := fiber.New()
	app.Post("/login", handler.Login)

	doLogin := func() int {
		body, _ := json.Marshal(map[string]string{"email": "user@example.com", "password": "password123"})
		req := httptest.NewRequest(fiber.MethodPost, "/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		return resp.StatusCode
	}

	// Successful logins must not lock out the account.
	if status := doLogin(); status != fiber.StatusOK {
		t.Fatalf("first login expected 200, got %d", status)
	}
	if status := doLogin(); status != fiber.StatusOK {
		t.Fatalf("second successful login expected 200, got %d", status)
	}

	// Repeated failed logins eventually trigger 429.
	fail = true
	for i := 0; i < loginMaxAttempts; i++ {
		if status := doLogin(); status != fiber.StatusUnauthorized {
			t.Fatalf("failed attempt %d expected 401, got %d", i+1, status)
		}
	}
	if status := doLogin(); status != fiber.StatusTooManyRequests {
		t.Fatalf("attempt after threshold expected 429, got %d", status)
	}
}

func TestLogin_InactiveUserReturnsUniform401(t *testing.T) {
	userSvc := &mockRecoveryUserService{
		loginFunc: func(_ context.Context, _, _ string) (*services.LoginResult, error) {
			return nil, services.ErrUserInactive
		},
	}
	handler := NewAuthHandler(userSvc, jwt.NewJWTManager("test-secret", 1), &mockRecoveryEmailService{}, services.NewRateLimiter(time.Minute))
	app := fiber.New()
	app.Post("/login", handler.Login)

	body, _ := json.Marshal(map[string]string{"email": "inactive@example.com", "password": "password123"})
	req := httptest.NewRequest(fiber.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected uniform 401 for inactive user, got %d", resp.StatusCode)
	}
}

func TestLogin_PendingApprovalReturns403(t *testing.T) {
	userSvc := &mockRecoveryUserService{
		loginFunc: func(_ context.Context, _, _ string) (*services.LoginResult, error) {
			return nil, services.ErrPendingApproval
		},
	}
	handler := NewAuthHandler(userSvc, jwt.NewJWTManager("test-secret", 1), &mockRecoveryEmailService{}, services.NewRateLimiter(time.Minute))
	app := fiber.New()
	app.Post("/login", handler.Login)

	body, _ := json.Marshal(map[string]string{"email": "pending@example.com", "password": "password123"})
	req := httptest.NewRequest(fiber.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("expected 403 for pending user, got %d", resp.StatusCode)
	}
}

func TestLogin_WeakPasswordStillRequiresNonEmpty(t *testing.T) {
	userSvc := &mockRecoveryUserService{}
	handler := NewAuthHandler(userSvc, jwt.NewJWTManager("test-secret", 1), &mockRecoveryEmailService{}, services.NewRateLimiter(time.Minute))
	app := fiber.New()
	app.Post("/login", handler.Login)

	body, _ := json.Marshal(map[string]string{"email": "", "password": ""})
	req := httptest.NewRequest(fiber.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for empty credentials, got %d", resp.StatusCode)
	}
}
