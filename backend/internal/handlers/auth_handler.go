package handlers

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"errors"

	"cong-alameda-backend/internal/dto"
	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/internal/repositories"
	"cong-alameda-backend/internal/services"
	"cong-alameda-backend/pkg/jwt"
)

// userService defines the interface for user operations used by AuthHandler.
// The concrete *services.UserService satisfies this interface.
type userService interface {
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*models.User, error)
	Login(ctx context.Context, email, password string) (*services.LoginResult, error)
	Register(ctx context.Context, nombre, email, password string, telefono *string) (*models.User, error)
}

type AuthHandler struct {
	userService  userService
	jwtMgr       *jwt.JWTManager
	emailService services.EmailService
	rateLimiter  *services.RateLimiter
}

func NewAuthHandler(userService userService, jwtMgr *jwt.JWTManager,
	emailService services.EmailService, rateLimiter *services.RateLimiter) *AuthHandler {
	return &AuthHandler{
		userService:  userService,
		jwtMgr:       jwtMgr,
		emailService: emailService,
		rateLimiter:  rateLimiter,
	}
}

const (
	loginMaxAttempts   = 5
	loginIPMaxAttempts = 20
	loginAttemptWindow = 5 * time.Minute
)

// Login handles user authentication
// POST /api/auth/login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "bad_request",
			Message: "Datos de solicitud inválidos",
		})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Email y contraseña son requeridos",
		})
	}

	normalizedEmail := strings.ToLower(strings.TrimSpace(req.Email))
	ipKey := "login-ip:" + c.IP()
	pairKey := "login:" + c.IP() + ":" + normalizedEmail
	if h.rateLimiter != nil && (h.rateLimiter.IsBlocked(pairKey, loginMaxAttempts, loginAttemptWindow) ||
		h.rateLimiter.IsBlocked(ipKey, loginIPMaxAttempts, loginAttemptWindow)) {
		return c.Status(fiber.StatusTooManyRequests).JSON(dto.ErrorResponse{
			Error:   "rate_limit",
			Message: "Demasiados intentos. Intente nuevamente en unos minutos.",
		})
	}

	result, err := h.userService.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		switch err {
		case services.ErrInvalidCredentials, services.ErrUserInactive:
			if h.rateLimiter != nil {
				h.rateLimiter.RecordFailure(pairKey, loginAttemptWindow)
				h.rateLimiter.RecordFailure(ipKey, loginAttemptWindow)
			}
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{
				Error:   "invalid_credentials",
				Message: "Credenciales inválidas",
			})
		case services.ErrPendingApproval:
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
				Error:   "pending_approval",
				Message: "Tu cuenta está pendiente de aprobación por un administrador. Te notificaremos cuando puedas ingresar.",
			})
		case services.ErrAccountRejected:
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
				Error:   "account_rejected",
				Message: "Tu solicitud de registro fue rechazada. Contacta al superintendente de servicio si crees que es un error.",
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
				Error:   "internal_error",
				Message: "Error interno del servidor",
			})
		}
	}

	if h.rateLimiter != nil {
		h.rateLimiter.Reset(pairKey)
	}

	return c.Status(fiber.StatusOK).JSON(dto.LoginResponse{
		Token: result.Token,
		User:  dto.ToUserResponsePtr(result.User),
	})
}

const (
	registerMaxAttempts   = 5
	registerIPMaxAttempts = 20
	registerAttemptWindow = 15 * time.Minute
)

// Register creates a pending self-service account.
// POST /api/auth/register
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "bad_request",
			Message: "Datos de solicitud inválidos",
		})
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Nombre = strings.TrimSpace(req.Nombre)

	if req.Nombre == "" || req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Nombre, email y contraseña son requeridos",
		})
	}
	if len(req.Password) < MinPasswordLength {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "weak_password",
			Message: "La contraseña debe tener al menos 8 caracteres",
		})
	}

	ipKey := "register-ip:" + c.IP()
	emailKey := "register:" + c.IP() + ":" + req.Email
	if h.rateLimiter != nil && (h.rateLimiter.IsBlocked(emailKey, registerMaxAttempts, registerAttemptWindow) ||
		h.rateLimiter.IsBlocked(ipKey, registerIPMaxAttempts, registerAttemptWindow)) {
		return c.Status(fiber.StatusTooManyRequests).JSON(dto.ErrorResponse{
			Error:   "rate_limit",
			Message: "Demasiados intentos. Intente nuevamente más tarde.",
		})
	}

	user, err := h.userService.Register(c.Context(), req.Nombre, req.Email, req.Password, req.Telefono)
	if err != nil {
		if h.rateLimiter != nil {
			h.rateLimiter.RecordFailure(emailKey, registerAttemptWindow)
			h.rateLimiter.RecordFailure(ipKey, registerAttemptWindow)
		}
		if errors.Is(err, repositories.ErrUserEmailExists) {
			return c.Status(fiber.StatusConflict).JSON(dto.ErrorResponse{
				Error:   "duplicate_email",
				Message: "El correo ya está registrado",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al registrar usuario",
		})
	}

	if h.rateLimiter != nil {
		h.rateLimiter.Reset(emailKey)
	}

	return c.Status(fiber.StatusCreated).JSON(dto.RegisterResponse{
		Message: "Registro recibido. Un administrador revisará tu solicitud antes de activar tu cuenta.",
		User:    dto.ToUserResponsePtr(user),
	})
}

// GetCurrentUser returns the current authenticated user
// GET /api/auth/me
func (h *AuthHandler) GetCurrentUser(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{
			Error: "unauthorized",
		})
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{
			Error: "invalid_user_id",
		})
	}

	user, err := h.userService.GetByID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
			Error: "user_not_found",
		})
	}

	return c.JSON(dto.ToUserResponse(user))
}

// RequestRecovery initiates a password recovery flow
// POST /api/auth/recover-request
func (h *AuthHandler) RequestRecovery(c *fiber.Ctx) error {
	var req dto.RecoverRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "bad_request",
			Message: "Datos de solicitud inválidos",
		})
	}

	if req.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Email es requerido",
		})
	}

	// Rate limiting check (normalized & prefixed so case changes cannot bypass)
	normalizedEmail := strings.ToLower(strings.TrimSpace(req.Email))
	if h.rateLimiter != nil && !h.rateLimiter.Allow("recover:"+normalizedEmail) {
		return c.Status(fiber.StatusTooManyRequests).JSON(dto.ErrorResponse{
			Error:   "rate_limit",
			Message: "Demasiadas solicitudes. Intente nuevamente en 5 minutos.",
		})
	}

	// Attempt to find user — silently ignore errors to prevent email enumeration
	user, err := h.userService.GetByEmail(c.Context(), req.Email)
	if err == nil && user.Activo {
		token, tokenErr := h.jwtMgr.GenerateResetToken(user.ID, user.Email)
		if tokenErr == nil {
			if sendErr := h.emailService.SendPasswordReset(req.Email, token); sendErr != nil {
				log.Printf("[Password Recovery] Error sending recovery email: %v", sendErr)
			}
		}
	}

	return c.Status(fiber.StatusOK).JSON(dto.RecoverResponse{
		Message: "Si el email está registrado, recibirás instrucciones",
	})
}

// ResetPassword resets a user's password using a valid recovery token
// POST /api/auth/recover-password
func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req dto.ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "bad_request",
			Message: "Datos de solicitud inválidos",
		})
	}

	// Validate password length
	if len(req.Password) < MinPasswordLength {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "weak_password",
			Message: "La contraseña debe tener al menos 8 caracteres",
		})
	}

	// Validate reset token
	claims, err := h.jwtMgr.ValidateResetToken(req.Token)
	if err != nil {
		switch err {
		case jwt.ErrExpiredToken:
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "token_expired",
				Message: "El token de recuperación ha expirado",
			})
		default:
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "invalid_token",
				Message: "El token de recuperación es inválido",
			})
		}
	}

	// The token must belong to an existing active user and must predate the
	// user's last update (a password reset updates updated_at, making the token
	// single-use).
	user, err := h.userService.GetByID(c.Context(), claims.UserID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid_token",
			Message: "El token de recuperación es inválido",
		})
	}
	if !user.Activo {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
			Error:   "user_inactive",
			Message: "Usuario inactivo",
		})
	}
	if claims.IssuedAt == nil || user.UpdatedAt.After(claims.IssuedAt.Time.Add(time.Second)) {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "token_used",
			Message: "El token de recuperación ya fue utilizado o es inválido",
		})
	}

	// Update password (service hashes internally)
	_, err = h.userService.Update(c.Context(), claims.UserID, map[string]interface{}{
		"password": req.Password,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error interno del servidor",
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.RecoverResponse{
		Message: "Contraseña actualizada exitosamente",
	})
}
