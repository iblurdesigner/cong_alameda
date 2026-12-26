package services

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/internal/repositories"
)

type mockUserRepoForUserService struct {
	createdUser *models.User
}

func (m *mockUserRepoForUserService) Create(ctx context.Context, user *models.User) error {
	m.createdUser = user
	return nil
}

func (m *mockUserRepoForUserService) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return nil, repositories.ErrUserNotFound
}

func (m *mockUserRepoForUserService) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return nil, repositories.ErrUserNotFound
}

func (m *mockUserRepoForUserService) List(ctx context.Context, rol *models.Rol, activo *bool, estadoAprobacion *models.EstadoAprobacion) ([]*models.User, error) {
	return nil, nil
}

func (m *mockUserRepoForUserService) GetVisitantes(ctx context.Context) ([]*models.User, error) {
	return nil, nil
}

func (m *mockUserRepoForUserService) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*models.User, error) {
	return nil, repositories.ErrUserNotFound
}

func (m *mockUserRepoForUserService) UpdateByEmail(ctx context.Context, email string, updates map[string]interface{}) error {
	return nil
}

func (m *mockUserRepoForUserService) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func TestUserService_Create_PreservesRequestedRole(t *testing.T) {
	roles := []models.Rol{
		models.RolSuperAdmin,
		models.RolSuperintendente,
		models.RolAnciano,
		models.RolVisitante,
	}

	for _, want := range roles {
		repo := &mockUserRepoForUserService{}
		svc := NewUserService(repo, nil)

		user := &models.User{
			Nombre:   "Test User",
			Email:    "test@example.com",
			Password: "secret123",
			Rol:      want,
		}

		if err := svc.Create(context.Background(), user); err != nil {
			t.Fatalf("Create(%s): unexpected error: %v", want, err)
		}
		if repo.createdUser == nil {
			t.Fatalf("Create(%s): repo.Create was not called", want)
		}
		if repo.createdUser.Rol != want {
			t.Errorf("Create(%s): requested role was not preserved, got %s", want, repo.createdUser.Rol)
		}
	}
}

func TestUserService_Create_DefaultsToVisitanteWhenRoleEmpty(t *testing.T) {
	repo := &mockUserRepoForUserService{}
	svc := NewUserService(repo, nil)

	user := &models.User{
		Nombre:   "Test User",
		Email:    "test@example.com",
		Password: "secret123",
	}

	if err := svc.Create(context.Background(), user); err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if repo.createdUser == nil {
		t.Fatal("Create: repo.Create was not called")
	}
	if repo.createdUser.Rol != models.RolVisitante {
		t.Errorf("Create: expected default role VISITANTE, got %s", repo.createdUser.Rol)
	}
}

type mockLoginUserRepo struct {
	user *models.User
}

func (m *mockLoginUserRepo) Create(ctx context.Context, user *models.User) error { return nil }
func (m *mockLoginUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return nil, repositories.ErrUserNotFound
}
func (m *mockLoginUserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.user == nil {
		return nil, repositories.ErrUserNotFound
	}
	return m.user, nil
}
func (m *mockLoginUserRepo) List(ctx context.Context, rol *models.Rol, activo *bool, estadoAprobacion *models.EstadoAprobacion) ([]*models.User, error) {
	return nil, nil
}
func (m *mockLoginUserRepo) GetVisitantes(ctx context.Context) ([]*models.User, error) { return nil, nil }
func (m *mockLoginUserRepo) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*models.User, error) {
	return nil, repositories.ErrUserNotFound
}
func (m *mockLoginUserRepo) UpdateByEmail(ctx context.Context, email string, updates map[string]interface{}) error {
	return nil
}
func (m *mockLoginUserRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }

func TestUserService_Login_PendingAfterValidPassword(t *testing.T) {
	hash, err := repositories.HashPassword("secret123")
	if err != nil {
		t.Fatal(err)
	}
	repo := &mockLoginUserRepo{user: &models.User{
		Email:              "user@example.com",
		Password:           hash,
		Activo:             false,
		EstadoAprobacion:   models.EstadoAprobacionPendiente,
		Rol:                models.RolVisitante,
	}}
	svc := NewUserService(repo, nil)

	_, err = svc.Login(context.Background(), "user@example.com", "secret123")
	if !errors.Is(err, ErrPendingApproval) {
		t.Fatalf("expected ErrPendingApproval, got %v", err)
	}
}

func TestUserService_Login_InactiveApprovedAfterValidPassword(t *testing.T) {
	hash, _ := repositories.HashPassword("secret123")
	repo := &mockLoginUserRepo{user: &models.User{
		Email:            "user@example.com",
		Password:         hash,
		Activo:           false,
		EstadoAprobacion: models.EstadoAprobacionAprobado,
	}}
	svc := NewUserService(repo, nil)

	_, err := svc.Login(context.Background(), "user@example.com", "secret123")
	if !errors.Is(err, ErrUserInactive) {
		t.Fatalf("expected ErrUserInactive, got %v", err)
	}
}

func TestUserService_Register_CreatesPendingInactiveVisitante(t *testing.T) {
	repo := &mockUserRepoForUserService{}
	svc := NewUserService(repo, nil)

	tel := "+593991234567"
	user, err := svc.Register(context.Background(), "Nuevo", "nuevo@example.com", "password123", &tel)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if user.EstadoAprobacion != models.EstadoAprobacionPendiente {
		t.Fatalf("expected PENDIENTE, got %s", user.EstadoAprobacion)
	}
	if repo.createdUser == nil {
		t.Fatal("repo.Create not called")
	}
	if repo.createdUser.Activo {
		t.Fatal("expected activo false")
	}
	if repo.createdUser.Rol != models.RolVisitante {
		t.Fatalf("expected VISITANTE, got %s", repo.createdUser.Rol)
	}
}
