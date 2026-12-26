package services

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/internal/repositories"
	"cong-alameda-backend/pkg/jwt"
)

var (
	ErrInvalidCredentials = errors.New("credenciales inválidas")
	ErrUserInactive       = errors.New("usuario inactivo")
	ErrPendingApproval    = errors.New("pending approval")
	ErrAccountRejected    = errors.New("account rejected")
	ErrUserNotPending     = errors.New("usuario no está pendiente de aprobación")
)

// UserRepository is the persistence contract UserService depends on.
// *repositories.UserRepository satisfies it; tests can inject a mock.
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	List(ctx context.Context, rol *models.Rol, activo *bool, estadoAprobacion *models.EstadoAprobacion) ([]*models.User, error)
	GetVisitantes(ctx context.Context) ([]*models.User, error)
	Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*models.User, error)
	UpdateByEmail(ctx context.Context, email string, updates map[string]interface{}) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type UserService struct {
	userRepo UserRepository
	jwtMgr   *jwt.JWTManager
}

func NewUserService(userRepo UserRepository, jwtMgr *jwt.JWTManager) *UserService {
	return &UserService{
		userRepo: userRepo,
		jwtMgr:   jwtMgr,
	}
}

type LoginResult struct {
	Token string
	User  *models.User
}

func (s *UserService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !repositories.CheckPassword(password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	switch user.EstadoAprobacion {
	case models.EstadoAprobacionPendiente:
		return nil, ErrPendingApproval
	case models.EstadoAprobacionRechazado:
		return nil, ErrAccountRejected
	}

	if !user.Activo {
		return nil, ErrUserInactive
	}

	token, err := s.jwtMgr.GenerateToken(user.ID, user.Email, string(user.Rol))
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token: token,
		User:  user,
	}, nil
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return s.userRepo.GetByID(ctx, id)
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}

func (s *UserService) List(ctx context.Context, rol *models.Rol, activo *bool, estadoAprobacion *models.EstadoAprobacion) ([]*models.User, error) {
	return s.userRepo.List(ctx, rol, activo, estadoAprobacion)
}

func (s *UserService) GetVisitantes(ctx context.Context) ([]*models.User, error) {
	return s.userRepo.GetVisitantes(ctx)
}

func (s *UserService) Create(ctx context.Context, user *models.User) error {
	hashedPassword, err := repositories.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	if user.Rol == "" {
		user.Rol = models.RolVisitante // Default rol solo si no se especificó uno
	}
	user.Activo = true
	if user.EstadoAprobacion == "" {
		user.EstadoAprobacion = models.EstadoAprobacionAprobado
	}

	return s.userRepo.Create(ctx, user)
}

func (s *UserService) Register(ctx context.Context, nombre, email, password string, telefono *string) (*models.User, error) {
	hashedPassword, err := repositories.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Nombre:           nombre,
		Telefono:         telefono,
		Email:            email,
		Password:         hashedPassword,
		Rol:              models.RolVisitante,
		Activo:           false,
		EstadoAprobacion: models.EstadoAprobacionPendiente,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	user.Password = ""
	return user, nil
}

func (s *UserService) Approve(ctx context.Context, id uuid.UUID, rol *models.Rol) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user.EstadoAprobacion != models.EstadoAprobacionPendiente {
		return nil, ErrUserNotPending
	}

	updates := map[string]interface{}{
		"estado_aprobacion": models.EstadoAprobacionAprobado,
		"activo":            true,
	}
	if rol != nil && rol.IsValid() {
		updates["rol"] = *rol
	}

	return s.userRepo.Update(ctx, id, updates)
}

func (s *UserService) Reject(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user.EstadoAprobacion != models.EstadoAprobacionPendiente {
		return nil, ErrUserNotPending
	}

	return s.userRepo.Update(ctx, id, map[string]interface{}{
		"estado_aprobacion": models.EstadoAprobacionRechazado,
		"activo":            false,
	})
}

func (s *UserService) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*models.User, error) {
	// If password is being updated, hash it
	if pwd, ok := updates["password"].(string); ok && pwd != "" {
		hashedPassword, err := repositories.HashPassword(pwd)
		if err != nil {
			return nil, err
		}
		updates["password"] = hashedPassword
	}

	return s.userRepo.Update(ctx, id, updates)
}

func (s *UserService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.userRepo.Delete(ctx, id)
}

func (s *UserService) GetByEmailForRecovery(ctx context.Context, email string) (*models.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}

func (s *UserService) UpdatePassword(ctx context.Context, email, password string) error {
	hashedPassword, err := repositories.HashPassword(password)
	if err != nil {
		return err
	}
	return s.userRepo.UpdateByEmail(ctx, email, map[string]interface{}{
		"password": hashedPassword,
	})
}

func (s *UserService) ValidateToken(tokenString string) (*jwt.Claims, error) {
	return s.jwtMgr.ValidateToken(tokenString)
}
