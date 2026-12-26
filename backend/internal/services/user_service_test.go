package services

import (
	"context"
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

func (m *mockUserRepoForUserService) List(ctx context.Context, rol *models.Rol, activo *bool) ([]*models.User, error) {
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
