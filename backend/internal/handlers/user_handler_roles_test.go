package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/models"
)

type fakeUserServiceForRoles struct {
	users        map[uuid.UUID]*models.User
	createCalled bool
	createdUser  *models.User
	updateCalled bool
	lastUpdates  map[string]interface{}
	deleteCalled bool
	deleteID     uuid.UUID
}

func (f *fakeUserServiceForRoles) List(_ context.Context, _ *models.Rol, _ *bool, _ *models.EstadoAprobacion) ([]*models.User, error) {
	return nil, nil
}

func (f *fakeUserServiceForRoles) Approve(_ context.Context, _ uuid.UUID, _ *models.Rol) (*models.User, error) {
	return nil, nil
}

func (f *fakeUserServiceForRoles) Reject(_ context.Context, _ uuid.UUID) (*models.User, error) {
	return nil, nil
}

func (f *fakeUserServiceForRoles) GetVisitantes(_ context.Context) ([]*models.User, error) {
	return nil, nil
}

func (f *fakeUserServiceForRoles) GetByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return nil, context.Canceled
}

func (f *fakeUserServiceForRoles) Create(_ context.Context, user *models.User) error {
	f.createCalled = true
	f.createdUser = user
	return nil
}

func (f *fakeUserServiceForRoles) Update(_ context.Context, id uuid.UUID, updates map[string]interface{}) (*models.User, error) {
	f.updateCalled = true
	f.lastUpdates = updates
	return &models.User{ID: id, Nombre: "Updated", Email: "updated@example.com", Rol: models.RolAnciano, Activo: true}, nil
}

func (f *fakeUserServiceForRoles) Delete(_ context.Context, id uuid.UUID) error {
	f.deleteCalled = true
	f.deleteID = id
	return nil
}

func newRolesApp(svc *fakeUserServiceForRoles) *fiber.App {
	app := fiber.New()
	h := NewUserHandler(svc)
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", c.Get("X-Test-User-ID"))
		c.Locals("user_rol", c.Get("X-Test-Rol"))
		return c.Next()
	})
	app.Post("/users", h.Create)
	app.Put("/users/:id", h.Update)
	app.Delete("/users/:id", h.Delete)
	return app
}

func rolesRequest(method, path, callerID, callerRol string, body interface{}) *http.Request {
	var reader *bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-User-ID", callerID)
	req.Header.Set("X-Test-Rol", callerRol)
	return req
}

func TestUserHandler_SuperintendenteCannotEscalateOwnRole(t *testing.T) {
	callerID := uuid.New()
	svc := &fakeUserServiceForRoles{
		users: map[uuid.UUID]*models.User{
			callerID: {ID: callerID, Rol: models.RolSuperintendente, Activo: true},
		},
	}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodPut, "/users/"+callerID.String(), callerID.String(), "SUPERINTENDENTE", map[string]interface{}{
		"rol": "SUPER_ADMIN",
	})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	if svc.updateCalled {
		t.Fatal("Update should not be called when escalating role")
	}
}

func TestUserHandler_SuperAdminCanChangeRole(t *testing.T) {
	callerID := uuid.New()
	targetID := uuid.New()
	svc := &fakeUserServiceForRoles{
		users: map[uuid.UUID]*models.User{
			targetID: {ID: targetID, Rol: models.RolAnciano, Activo: true},
		},
	}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodPut, "/users/"+targetID.String(), callerID.String(), "SUPER_ADMIN", map[string]interface{}{
		"rol": "SUPER_ADMIN",
	})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !svc.updateCalled {
		t.Fatal("Update should be called")
	}
	if got, ok := svc.lastUpdates["rol"]; !ok || got != models.Rol("SUPER_ADMIN") {
		t.Fatalf("expected rol update to SUPER_ADMIN, got %#v", svc.lastUpdates["rol"])
	}
}

func TestUserHandler_CreateRejectsWeakPassword(t *testing.T) {
	svc := &fakeUserServiceForRoles{}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodPost, "/users", uuid.NewString(), "SUPER_ADMIN", map[string]interface{}{
		"nombre":   "Short Pass",
		"email":    "short@example.com",
		"password": "1234567",
		"rol":      "ANCIANO",
	})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for 7-char password, got %d", resp.StatusCode)
	}
	if svc.createCalled {
		t.Fatal("Create should not be called for weak password")
	}
}

func TestUserHandler_SuperintendenteCannotCreateSuperAdmin(t *testing.T) {
	svc := &fakeUserServiceForRoles{}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodPost, "/users", uuid.NewString(), "SUPERINTENDENTE", map[string]interface{}{
		"nombre":   "New Admin",
		"email":    "admin2@example.com",
		"password": "password123",
		"rol":      "SUPER_ADMIN",
	})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	if svc.createCalled {
		t.Fatal("Create should not be called")
	}
}

func TestUserHandler_SuperintendenteCanCreateLowerRole(t *testing.T) {
	svc := &fakeUserServiceForRoles{}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodPost, "/users", uuid.NewString(), "SUPERINTENDENTE", map[string]interface{}{
		"nombre":   "New Anciano",
		"email":    "anciano2@example.com",
		"password": "password123",
		"rol":      "ANCIANO",
	})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	if !svc.createCalled {
		t.Fatal("Create should be called")
	}
}

func TestUserHandler_SuperintendenteCannotModifySuperAdmin(t *testing.T) {
	callerID := uuid.New()
	targetID := uuid.New()
	svc := &fakeUserServiceForRoles{
		users: map[uuid.UUID]*models.User{
			targetID: {ID: targetID, Rol: models.RolSuperAdmin, Activo: true},
		},
	}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodPut, "/users/"+targetID.String(), callerID.String(), "SUPERINTENDENTE", map[string]interface{}{
		"nombre": "Hacked",
	})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	if svc.updateCalled {
		t.Fatal("Update should not be called")
	}
}

func TestUserHandler_SuperintendenteCannotDeleteSuperAdmin(t *testing.T) {
	callerID := uuid.New()
	targetID := uuid.New()
	svc := &fakeUserServiceForRoles{
		users: map[uuid.UUID]*models.User{
			targetID: {ID: targetID, Rol: models.RolSuperAdmin, Activo: true},
		},
	}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodDelete, "/users/"+targetID.String(), callerID.String(), "SUPERINTENDENTE", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	if svc.deleteCalled {
		t.Fatal("Delete should not be called")
	}
}

func TestUserHandler_SuperAdminCanDeleteOtherUser(t *testing.T) {
	callerID := uuid.New()
	targetID := uuid.New()
	svc := &fakeUserServiceForRoles{
		users: map[uuid.UUID]*models.User{
			targetID: {ID: targetID, Rol: models.RolVisitante, Activo: true},
		},
	}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodDelete, "/users/"+targetID.String(), callerID.String(), "SUPER_ADMIN", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}
	if !svc.deleteCalled || svc.deleteID != targetID {
		t.Fatal("Delete should be called with target id")
	}
}

func TestUserHandler_CannotDeleteSelf(t *testing.T) {
	callerID := uuid.New()
	svc := &fakeUserServiceForRoles{}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodDelete, "/users/"+callerID.String(), callerID.String(), "SUPER_ADMIN", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	if svc.deleteCalled {
		t.Fatal("Delete should not be called for self")
	}
}

func TestUserHandler_CannotDeactivateSelf(t *testing.T) {
	callerID := uuid.New()
	svc := &fakeUserServiceForRoles{}
	app := newRolesApp(svc)

	req := rolesRequest(http.MethodPut, "/users/"+callerID.String(), callerID.String(), "SUPER_ADMIN", map[string]interface{}{
		"activo": false,
	})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	if svc.updateCalled {
		t.Fatal("Update should not be called for self-deactivation")
	}
}
