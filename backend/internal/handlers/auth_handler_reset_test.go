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

type resetTestEnv struct {
	app          *fiber.App
	userSvc      *mockRecoveryUserService
	updateCalled bool
	lastUpdates  map[string]interface{}
}

func newResetTestEnv(t *testing.T, user *models.User) *resetTestEnv {
	t.Helper()
	env := &resetTestEnv{}
	env.userSvc = &mockRecoveryUserService{
		getByIDFunc: func(_ context.Context, id uuid.UUID) (*models.User, error) {
			if user != nil && user.ID == id {
				return user, nil
			}
			return nil, context.Canceled
		},
		updateFunc: func(_ context.Context, id uuid.UUID, updates map[string]interface{}) (*models.User, error) {
			env.updateCalled = true
			env.lastUpdates = updates
			return &models.User{ID: id}, nil
		},
	}
	jwtMgr := jwt.NewJWTManager("test-secret-key", 24)
	handler := NewAuthHandler(env.userSvc, jwtMgr, &mockRecoveryEmailService{}, services.NewRateLimiter(time.Second))
	env.app = fiber.New()
	env.app.Post("/reset", handler.ResetPassword)
	return env
}

func postReset(t *testing.T, app *fiber.App, token, password string) int {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"token": token, "password": password})
	req := httptest.NewRequest(fiber.MethodPost, "/reset", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	return resp.StatusCode
}

func TestResetPassword_RejectsInactiveUser(t *testing.T) {
	userID := uuid.New()
	user := &models.User{ID: userID, Email: "u@example.com", Activo: false, UpdatedAt: time.Now().Add(-time.Hour)}
	env := newResetTestEnv(t, user)
	token, err := jwt.NewJWTManager("test-secret-key", 24).GenerateResetToken(userID, user.Email)
	if err != nil {
		t.Fatalf("token: %v", err)
	}

	status := postReset(t, env.app, token, "newpassword123")

	if status != fiber.StatusForbidden {
		t.Fatalf("expected 403 for inactive user, got %d", status)
	}
	if env.updateCalled {
		t.Fatal("Update should not be called for inactive user")
	}
}

func TestResetPassword_RejectsReusedTokenAfterUserUpdate(t *testing.T) {
	userID := uuid.New()
	// Simulates updated_at after the reset password update: token was issued earlier.
	user := &models.User{ID: userID, Email: "u@example.com", Activo: true, UpdatedAt: time.Now().Add(time.Minute)}
	env := newResetTestEnv(t, user)
	token, err := jwt.NewJWTManager("test-secret-key", 24).GenerateResetToken(userID, user.Email)
	if err != nil {
		t.Fatalf("token: %v", err)
	}

	status := postReset(t, env.app, token, "newpassword123")

	if status != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for reused token, got %d", status)
	}
	if env.updateCalled {
		t.Fatal("Update should not be called for reused token")
	}
}

func TestResetPassword_AcceptsFreshToken(t *testing.T) {
	userID := uuid.New()
	user := &models.User{ID: userID, Email: "u@example.com", Activo: true, UpdatedAt: time.Now().Add(-time.Hour)}
	env := newResetTestEnv(t, user)
	token, err := jwt.NewJWTManager("test-secret-key", 24).GenerateResetToken(userID, user.Email)
	if err != nil {
		t.Fatalf("token: %v", err)
	}

	status := postReset(t, env.app, token, "newpassword123")

	if status != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
	if !env.updateCalled {
		t.Fatal("Update should be called")
	}
	if _, ok := env.lastUpdates["password"]; !ok {
		t.Fatal("password update missing")
	}
}

func TestResetPassword_EnforcesMinimumPasswordLength(t *testing.T) {
	userID := uuid.New()
	user := &models.User{ID: userID, Email: "u@example.com", Activo: true, UpdatedAt: time.Now().Add(-time.Hour)}
	env := newResetTestEnv(t, user)
	token, err := jwt.NewJWTManager("test-secret-key", 24).GenerateResetToken(userID, user.Email)
	if err != nil {
		t.Fatalf("token: %v", err)
	}

	status := postReset(t, env.app, token, "1234567")

	if status != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for 7-char password, got %d", status)
	}
	if env.updateCalled {
		t.Fatal("Update should not be called for weak password")
	}
}
