package middleware

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/pkg/jwt"
)

type fakeUserLookup struct {
	users map[uuid.UUID]*models.User
}

func (f *fakeUserLookup) GetByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return nil, errors.New("user not found")
}

func activeUser(id uuid.UUID, rol models.Rol) *models.User {
	return &models.User{ID: id, Email: "test@example.com", Rol: rol, Activo: true}
}

// newTestApp builds a Fiber app with Authenticate + RequireRole wired,
// mirroring how main.go protects privileged routes.
func newTestApp(t *testing.T, jwtManager *jwt.JWTManager, users *fakeUserLookup, roles ...string) *fiber.App {
	t.Helper()
	app := fiber.New()
	mw := NewAuthMiddleware(jwtManager, users)

	app.Use(mw.Authenticate())
	app.Use(mw.RequireRole(roles...))
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"ok":       true,
			"user_rol": c.Locals("user_rol"),
		})
	})
	return app
}

func makeToken(t *testing.T, mgr *jwt.JWTManager, userID uuid.UUID, rol string) string {
	t.Helper()
	tok, err := mgr.GenerateToken(userID, "test@example.com", rol)
	if err != nil {
		t.Fatalf("generar token: %v", err)
	}
	return tok
}

func TestAuthenticate_AcceptsSuperAdmin_WhenMultiRoleConfigured(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	userID := uuid.New()
	users := &fakeUserLookup{users: map[uuid.UUID]*models.User{userID: activeUser(userID, models.RolSuperAdmin)}}
	app := newTestApp(t, mgr, users, "SUPERINTENDENTE", "SUPER_ADMIN")

	token := makeToken(t, mgr, userID, "SUPER_ADMIN")

	resp, err := app.Test(newTestRequest(token))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("SUPER_ADMIN deberia ser aceptado, got status %d", resp.StatusCode)
	}
}

func TestAuthenticate_AcceptsSuperintendente_Unchanged(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	userID := uuid.New()
	users := &fakeUserLookup{users: map[uuid.UUID]*models.User{userID: activeUser(userID, models.RolSuperintendente)}}
	app := newTestApp(t, mgr, users, "SUPERINTENDENTE", "SUPER_ADMIN")

	token := makeToken(t, mgr, userID, "SUPERINTENDENTE")

	resp, err := app.Test(newTestRequest(token))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("SUPERINTENDENTE deberia seguir aceptado, got status %d", resp.StatusCode)
	}
}

func TestAuthenticate_RejectsLesserRole_With403(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	userID := uuid.New()
	users := &fakeUserLookup{users: map[uuid.UUID]*models.User{userID: activeUser(userID, models.RolVisitante)}}
	app := newTestApp(t, mgr, users, "SUPERINTENDENTE", "SUPER_ADMIN")

	token := makeToken(t, mgr, userID, "VISITANTE")

	resp, err := app.Test(newTestRequest(token))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("rol menor deberia ser rechazado con 403, got status %d", resp.StatusCode)
	}
}

func TestAuthenticate_RejectsMissingToken_With401(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	users := &fakeUserLookup{}
	app := newTestApp(t, mgr, users, "SUPERINTENDENTE", "SUPER_ADMIN")

	resp, err := app.Test(newTestRequest(""))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("sin token deberia ser 401, got status %d", resp.StatusCode)
	}
}

func TestAuthenticate_RejectsDeactivatedUser_With401(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	userID := uuid.New()
	user := activeUser(userID, models.RolSuperAdmin)
	user.Activo = false
	users := &fakeUserLookup{users: map[uuid.UUID]*models.User{userID: user}}
	app := newTestApp(t, mgr, users, "SUPER_ADMIN")

	token := makeToken(t, mgr, userID, "SUPER_ADMIN")

	resp, err := app.Test(newTestRequest(token))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("deactivated user should get 401, got %d", resp.StatusCode)
	}
}

func TestAuthenticate_RejectsUnknownUser_With401(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	users := &fakeUserLookup{users: map[uuid.UUID]*models.User{}}
	app := newTestApp(t, mgr, users, "SUPER_ADMIN")

	token := makeToken(t, mgr, uuid.New(), "SUPER_ADMIN")

	resp, err := app.Test(newTestRequest(token))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("unknown user should get 401, got %d", resp.StatusCode)
	}
}

func TestAuthenticate_UsesCurrentDatabaseRoleNotTokenClaim(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	userID := uuid.New()
	// Token still claims SUPER_ADMIN, but the user was demoted to VISITANTE.
	users := &fakeUserLookup{users: map[uuid.UUID]*models.User{userID: activeUser(userID, models.RolVisitante)}}
	app := newTestApp(t, mgr, users, "SUPER_ADMIN")

	token := makeToken(t, mgr, userID, "SUPER_ADMIN")

	resp, err := app.Test(newTestRequest(token))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("demoted user must be rejected using DB role, got %d", resp.StatusCode)
	}
}

func TestRequireRole_MissingLocal_Returns403WithoutPanic(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	app := fiber.New()
	mw := NewAuthMiddleware(mgr, &fakeUserLookup{})
	// No Authenticate before RequireRole: user_rol local is missing.
	app.Use(mw.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"))
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"ok": true})
	})

	resp, err := app.Test(newTestRequest(""))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("missing user_rol local should yield 403, got status %d", resp.StatusCode)
	}
}

func TestRequireRole_NonStringLocal_Returns403WithoutPanic(t *testing.T) {
	mgr := jwt.NewJWTManager("test-secret", 1)
	app := fiber.New()
	mw := NewAuthMiddleware(mgr, &fakeUserLookup{})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_rol", 12345)
		return c.Next()
	})
	app.Use(mw.RequireRole("SUPERINTENDENTE", "SUPER_ADMIN"))
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"ok": true})
	})

	resp, err := app.Test(newTestRequest(""))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("non-string user_rol local should yield 403, got status %d", resp.StatusCode)
	}
}

// newTestRequest builds a Fiber test request with an optional Bearer token.
func newTestRequest(token string) *http.Request {
	var header string
	if token != "" {
		header = "Bearer " + token
	}
	req, err := http.NewRequest(fiber.MethodGet, "/", nil)
	if err != nil {
		panic(err)
	}
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	return req
}
